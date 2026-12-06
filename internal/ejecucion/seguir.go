package ejecucion

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] SEGUIR Y LIMPIAR
// Seguir es volver a ejecutar con los mismos valores: lo terminado no se
// repite y una espera a medias se retoma sin lanzar otra vez su orden.
// Limpiar borra, en orden inverso, lo que creó la ejecución y nada más, y
// solo tras escribir su número.
// =============================================================================

// Restaurar monta el formulario de la receta con los valores que tenía la
// ejecución, cada uno con su origen.
func Restaurar(ej *Ejecucion, nube *archivo.Nube, perfil hogar.Perfil) (*valores.Formulario, error) {
	e, ok := nube.Ejecutable(ej.Receta)
	if !ok {
		return nil, fmt.Errorf("la receta «%s» de la ejecución %s ya no existe", ej.Receta, ej.Numero)
	}
	f, err := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	if err != nil {
		return nil, err
	}
	f.Variante = ej.Variante
	for _, v := range ej.Valores {
		if f.Valor(v.Nombre) == nil {
			continue
		}
		texto := v.Dato.Texto
		if v.Dato.EsLista {
			texto = strings.Join(v.Dato.Lista, ",")
		}
		if err := f.Poner(v.Nombre, texto, valores.Origen(v.Origen)); err != nil {
			return nil, fmt.Errorf("valor «%s» de la ejecución %s: %w", v.Nombre, ej.Numero, err)
		}
	}
	return f, nil
}

// ApuntarValores deja en la ejecución los valores actuales del formulario
// (por ejemplo, tras corregir uno para seguir).
func (e *Ejecucion) ApuntarValores(f *valores.Formulario) {
	e.Valores = nil
	for _, v := range f.Valores() {
		e.Valores = append(e.Valores, ValorGuardado{Nombre: v.Nombre, Dato: v.Dato, Origen: string(v.Origen)})
	}
}

// Borrando es el tipo de evento de una orden de borrado; Borrado, el de un
// recurso que ha terminado de borrarse.
const (
	Borrando TipoEvento = "borrando"
	Borrado  TipoEvento = "borrado"
)

// Limpiar borra lo creado, en orden inverso, si confirmacion es el número de
// la ejecución. Si un borrado falla, para y lo hecho queda apuntado; al
// volver a limpiar sigue por ahí. Lo que ya no existe cuenta como borrado.
func (m *Motor) Limpiar(ctx context.Context, ej *Ejecucion, confirmacion string) error {
	if strings.TrimSpace(confirmacion) != ej.Numero {
		return fmt.Errorf("para borrar hay que escribir %s", ej.Numero)
	}
	perfil := ej.Perfil
	if perfil == "" {
		perfil = m.Contexto.Perfil
	}
	for _, d := range ej.aDeshacer() {
		for d.Hechas < len(d.Ordenes) {
			o := orden.Orden{Titulo: "borrar " + d.Titulo, Linea: d.Ordenes[d.Hechas]}
			e := &orden.Ejecutor{Lanzador: m.Lanzador, Proveedor: m.Nube.Proveedor, Perfil: perfil, Region: d.Region,
				Reconectar: m.Reconectar, Registro: &orden.Registro{
					Ruta: ej.dir + "/ordenes.sh", Ahora: m.Ahora,
					Cabecera: fmt.Sprintf("nubeiro · ejecución %s · %s · %s", ej.Numero, ej.Receta, ej.Contexto),
				}}
			mostrada := o.Linea
			if args, err := e.Preparar(o); err == nil {
				mostrada = orden.Mostrar(args, nil)
			}
			m.avisar(Evento{Tipo: Borrando, Paso: d.Paso, Titulo: d.Titulo, Orden: mostrada, Region: d.Region})
			var err error
			if p, ok := d.Preguntas[d.Hechas]; ok {
				err = m.preguntarHasta(ctx, e, o, p)
			} else {
				_, err = e.Lanzar(ctx, o)
			}
			var f *orden.Fallo
			if err != nil && !(errors.As(err, &f) && m.Nube.Proveedor.Errores.EsNoExiste(f.Codigo)) {
				ej.Guardar()
				if f != nil {
					return fmt.Errorf("borrar %s: %s · %s", d.Titulo, f.Claro, f.Codigo)
				}
				return fmt.Errorf("borrar %s: %w", d.Titulo, err)
			}
			d.Hechas++
			if err := ej.Guardar(); err != nil {
				return err
			}
			if d.Hechas == len(d.Ordenes) {
				m.avisar(Evento{Tipo: Borrado, Paso: d.Paso, Titulo: d.Titulo, Region: d.Region})
			}
		}
	}
	// MOTIVO -> Al final y no con su paso: si limpiar se corta, la clave
	// sigue ahí para entrar en lo que aún no se ha borrado.
	for _, f := range ej.FicherosABorrar() {
		if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
			ej.Guardar()
			return fmt.Errorf("borrar %s: %w", Abreviar(f), err)
		}
		m.avisar(Evento{Tipo: Borrado, Titulo: Abreviar(f)})
	}
	ej.Estado, ej.Fin = Limpiada, m.ahora()
	return ej.Guardar()
}

// SaltarPaso da por saltado un paso que falló o no se ha hecho, para seguir
// sin él. Lo que ese paso ya hubiera creado se sigue borrando al limpiar.
func (e *Ejecucion) SaltarPaso(id string) error {
	p := e.Paso(id)
	if p == nil {
		return fmt.Errorf("no hay ningún paso «%s»", id)
	}
	if p.Estado.Terminado() {
		return fmt.Errorf("el paso «%s» ya está %s", id, p.Estado)
	}
	p.Estado, p.Error = Saltado, nil
	for _, t := range p.Tramos {
		if t.Estado == Fallado {
			t.Error = nil
		}
	}
	return e.Guardar()
}

// preguntarHasta repite una orden hasta que lo que saca es Hasta. Que ya no
// exista también vale: lo que se esperaba que se borrara, se ha borrado.
func (m *Motor) preguntarHasta(ctx context.Context, e *orden.Ejecutor, o orden.Orden, p Pregunta) error {
	cada, maximo := p.Cada, p.Maximo
	if cada <= 0 {
		cada = 15 * time.Second
	}
	if maximo <= 0 {
		maximo = 10 * time.Minute
	}
	var esperado time.Duration
	for {
		res, err := e.Lanzar(ctx, o)
		var f *orden.Fallo
		if errors.As(err, &f) && m.Nube.Proveedor.Errores.EsNoExiste(f.Codigo) {
			return nil
		}
		if err != nil {
			return err
		}
		v, _ := orden.Extraer(res.JSON, p.Extrae)
		estado := orden.Texto(v)
		switch {
		case estado == p.Hasta:
			return nil
		case p.FallaSi != "" && estado == p.FallaSi:
			return fmt.Errorf("la espera terminó en «%s»", estado)
		case esperado >= maximo:
			return fmt.Errorf("tras %s sigue en «%s» y se buscaba «%s»", contexto.Duracion(maximo), estado, p.Hasta)
		}
		if err := m.dormir(ctx, cada); err != nil {
			return err
		}
		esperado += cada
	}
}
