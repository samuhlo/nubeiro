package ejecucion

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [CORE] MOTOR
// Hace los pasos de una receta en orden: mira si ya existe, lanza la orden,
// guarda lo que hace falta, espera y apunta cómo se borra. Un fallo para la
// ejecución y no borra nada: queda «a medias» para seguir o limpiar.
// =============================================================================

// Contexto es dónde caen las órdenes de la ejecución.
type Contexto struct {
	Nombre string
	Perfil string
	Region string
	Cuenta string
}

// TipoEvento de lo que va pasando.
type TipoEvento string

const (
	Empieza   TipoEvento = "empieza"
	OrdenTipo TipoEvento = "orden"
	Esperando TipoEvento = "esperando"
	HechoTipo TipoEvento = "hecho"
	Reutiliza TipoEvento = "reutilizado"
	Salta     TipoEvento = "saltado"
	FallaTipo TipoEvento = "fallado"
	AManoTipo TipoEvento = "a mano" // Texto es lo que tiene que hacer la persona
)

// Evento es algo que pasa en una ejecución, para pintarlo.
type Evento struct {
	Tipo   TipoEvento
	Paso   string
	Titulo string
	Tramo  string
	Orden  string // la orden lanzada, tal como se enseña
	Texto  string // qué se espera, el resumen o el error
	Region string
	// Sugiere es la orden que un paso a mano enseña para copiarla.
	Sugiere string
}

// Motor ejecuta recetas de una nube en un contexto.
type Motor struct {
	Nube       *archivo.Nube
	Lanzador   orden.Lanzador
	Contexto   Contexto
	Dir        string // carpeta de las ejecuciones
	Ahora      func() time.Time
	Dormir     func(ctx context.Context, d time.Duration) error
	Hay        func(programa string) bool
	Avisar     func(Evento)
	Reconectar func(ctx context.Context, f *orden.Fallo) bool
	// Pausa se mira entre tramos y en las esperas: si dice true, la ejecución
	// se para y queda a medias. Nunca corta una orden a mitad.
	Pausa func() bool
	MiIP  func() (string, error)
	// Hasta es el id del paso tras el que la ejecución para aunque queden
	// más (para hacer algo a mano y seguir). Vacío: hasta el final.
	Hasta string
	// Encargo es el encargo abierto: las ejecuciones nuevas quedan dentro.
	Encargo string
	// NoLanza son los programas que no se lanzan en este contexto, con su
	// porqué: en un emulador, lo que saldría hacia una dirección inventada.
	NoLanza map[string]string
}

// CodigoNoSeLanza es el código del fallo de una orden que no se lanza aquí.
const CodigoNoSeLanza = "NO_SE_LANZA"

// NoSeLanza dice si esa orden es de un programa que no se lanza en este
// contexto, y por qué.
func (m *Motor) NoSeLanza(linea string) (string, bool) {
	campos := strings.Fields(linea)
	if len(campos) == 0 {
		return "", false
	}
	porque, ok := m.NoLanza[campos[0]]
	if !ok {
		return "", false
	}
	return "aquí no se lanza «" + campos[0] + "»: " + porque, true
}

// ErrPausa es una ejecución parada a petición; sigue con «seguir».
var ErrPausa = errors.New("pausada")

func (m *Motor) pausada() bool { return m.Pausa != nil && m.Pausa() }

// Parada es una ejecución que para donde tenía que parar: tras el paso de
// «Hasta» o en un paso a mano. No es un fallo; sigue con «seguir».
type Parada struct {
	Paso   string
	Titulo string
	Manual string // lo que hay que hacer, si paró en un paso a mano
	// Sugiere es la orden que ese paso enseña para copiarla; no se lanza.
	Sugiere string
}

func (e *Parada) Error() string {
	if e.Manual != "" {
		return "parada en «" + e.Titulo + "»: " + e.Manual
	}
	return "parada tras «" + e.Titulo + "»"
}

// ErrorPaso es un paso que falló; la ejecución queda a medias.
type ErrorPaso struct {
	Paso  string
	Tramo string
	Fallo *ErrorTramo
}

func (e *ErrorPaso) Error() string { return "paso «" + e.Paso + "»: " + e.Fallo.Claro }

func (m *Motor) ahora() time.Time {
	if m.Ahora != nil {
		return m.Ahora()
	}
	return time.Now()
}

func (m *Motor) avisar(e Evento) {
	if m.Avisar != nil {
		m.Avisar(e)
	}
}

func (m *Motor) dormir(ctx context.Context, d time.Duration) error {
	if m.Dormir != nil {
		return m.Dormir(ctx, d)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

func (m *Motor) hay(programa string) bool {
	if m.Hay != nil {
		return m.Hay(programa)
	}
	_, err := exec.LookPath(programa)
	return err == nil
}

// -----------------------------------------------------------------------------
// NUEVA
// -----------------------------------------------------------------------------

// Nueva crea la ejecución de una receta con los valores del formulario y la
// deja en disco con el número siguiente.
func (m *Motor) Nueva(receta string, f *valores.Formulario) (*Ejecucion, error) {
	e, ok := m.Nube.Ejecutable(receta)
	if !ok {
		return nil, fmt.Errorf("no hay ninguna receta «%s»", receta)
	}
	if err := os.MkdirAll(m.Dir, 0o700); err != nil {
		return nil, err
	}
	ej := &Ejecucion{
		Receta: receta, Titulo: e.Valor.Titulo, Proveedor: m.Nube.Proveedor.Proveedor,
		Contexto: m.Contexto.Nombre, Perfil: m.Contexto.Perfil, Region: m.Contexto.Region, Cuenta: m.Contexto.Cuenta,
		Variante: f.Variante, Encargo: m.Encargo, Identidad: f.Perfil().EnUso(), Estado: SinEmpezar, Inicio: m.ahora(), Guardados: map[string]any{},
	}
	for _, v := range f.Valores() {
		ej.Valores = append(ej.Valores, ValorGuardado{Nombre: v.Nombre, Dato: v.Dato, Origen: string(v.Origen)})
	}
	for _, p := range e.Valor.Pasos {
		ej.Pasos = append(ej.Pasos, &Paso{ID: p.ID, Titulo: titulo(p), Estado: Pendiente})
	}
	for intento := 0; intento < 100; intento++ {
		numero := fmt.Sprintf("%04d", m.siguiente())
		dir := filepath.Join(m.Dir, numero)
		if err := os.Mkdir(dir, 0o700); errors.Is(err, os.ErrExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		ej.Numero, ej.dir = numero, dir
		return ej, ej.Guardar()
	}
	return nil, errors.New("no se pudo numerar la ejecución")
}

func (m *Motor) siguiente() int {
	entradas, _ := os.ReadDir(m.Dir)
	mayor := 0
	for _, e := range entradas {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() && n > mayor {
			mayor = n
		}
	}
	return mayor + 1
}

// Ejecuciones lee todas las ejecuciones, de la más nueva a la más vieja.
func Ejecuciones(dir string) ([]*Ejecucion, error) {
	entradas, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ejs []*Ejecucion
	for _, en := range entradas {
		if _, err := strconv.Atoi(en.Name()); err != nil || !en.IsDir() {
			continue
		}
		if e, err := Leer(filepath.Join(dir, en.Name())); err == nil {
			ejs = append(ejs, e)
		}
	}
	sort.Slice(ejs, func(i, j int) bool { return ejs[i].Numero > ejs[j].Numero })
	return ejs, nil
}

func titulo(p archivo.Paso) string {
	if p.Titulo != "" {
		return p.Titulo
	}
	return p.ID
}

// -----------------------------------------------------------------------------
// EJECUTAR
// -----------------------------------------------------------------------------

// Ejecutar hace los pasos que falten. Sirve igual para empezar que para
// seguir: lo terminado no se vuelve a hacer.
func (m *Motor) Ejecutar(ctx context.Context, ej *Ejecucion, f *valores.Formulario) error {
	entrada, ok := m.Nube.Ejecutable(ej.Receta)
	if !ok {
		return fmt.Errorf("no hay ninguna receta «%s»", ej.Receta)
	}
	cab := &entrada.Valor.Cabecera
	programas := cab.Programas
	if len(programas) == 0 && !SoloCalcula(entrada.Valor) {
		programas = []string{m.Nube.Proveedor.Programa}
	}
	for _, p := range programas {
		if !m.hay(p) {
			return fmt.Errorf("la receta usa «%s» y no está instalado", p)
		}
	}

	r := &corrida{m: m, ej: ej, f: f, entrada: entrada, programas: programas,
		registro: &orden.Registro{
			Ruta:     filepath.Join(ej.dir, "ordenes.sh"),
			Cabecera: fmt.Sprintf("nubeiro · ejecución %s · %s · %s", ej.Numero, ej.Receta, ej.Contexto),
			Ahora:    m.Ahora,
		}}
	ej.Estado = EnMarcha
	if err := ej.Guardar(); err != nil {
		return err
	}
	// MOTIVO -> Una carpeta con «crea» es donde un paso a mano pide copiar
	// ficheros: tiene que estar antes de llegar a él. Limpiar no la toca.
	for _, c := range f.CarpetasPorCrear() {
		if err := os.MkdirAll(c, 0o755); err != nil {
			return fmt.Errorf("no se puede crear la carpeta «%s»: %w", c, err)
		}
	}
	for i := range cab.Pasos {
		p := &cab.Pasos[i]
		pe := ej.Paso(p.ID)
		if pe == nil {
			pe = &Paso{ID: p.ID, Titulo: titulo(*p), Estado: Pendiente}
			ej.Pasos = append(ej.Pasos, pe)
		}
		// MOTIVO -> Al seguir con un sí/no cambiado, lo que antes se saltó y
		// ahora toca se hace: si no, la ejecución vuelve a fallar donde falló
		// (visto en el lab: se siguió con vpc_nueva a sí y la vpc no se creó).
		// Lo que saltó una persona («saltar») sigue saltado.
		ahoraToca := pe.Estado == Saltado && pe.PorCuando && f.CumpleTodo(p.Cuando)
		if !pe.Estado.Terminado() || ahoraToca {
			if err := r.paso(ctx, p, pe); err != nil {
				ej.Estado = AMedias
				ej.Guardar()
				return err
			}
		}
		if m.Hasta == p.ID && i < len(cab.Pasos)-1 {
			ej.Estado = AMedias
			if err := ej.Guardar(); err != nil {
				return err
			}
			return &Parada{Paso: p.ID, Titulo: pe.Titulo}
		}
	}
	ej.Estado, ej.Fin = Hecha, m.ahora()
	return ej.Guardar()
}

// corrida es una pasada del motor sobre una ejecución.
type corrida struct {
	m         *Motor
	ej        *Ejecucion
	f         *valores.Formulario
	entrada   archivo.Entrada[archivo.Receta]
	programas []string
	registro  *orden.Registro
}

func (r *corrida) evento(e Evento) { r.m.avisar(e) }

// paso hace un paso de la receta, tramo a tramo.
func (r *corrida) paso(ctx context.Context, p *archivo.Paso, pe *Paso) error {
	r.evento(Evento{Tipo: Empieza, Paso: p.ID, Titulo: pe.Titulo})
	pe.Error = nil
	if pe.Inicio.IsZero() {
		pe.Inicio = r.m.ahora()
	}
	if !r.f.CumpleTodo(p.Cuando) {
		pe.Estado, pe.Fin, pe.PorCuando = Saltado, r.m.ahora(), true
		r.evento(Evento{Tipo: Salta, Paso: p.ID, Titulo: pe.Titulo})
		return r.ej.Guardar()
	}

	if p.Calcula != nil {
		return r.calcula(p, pe)
	}

	base := r.entorno(r.ej.Guardados, r.m.Contexto.Region)
	if p.Manual != "" {
		return r.aMano(p, pe, base)
	}
	region := r.m.Contexto.Region
	if p.Region != "" {
		reg, err := base.Texto(p.Region)
		if err != nil {
			return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
		}
		region = reg
	}
	pe.Region = region

	elementos := []any{nil}
	if p.Repite != "" {
		lista, err := r.elementos(p.Repite)
		if err != nil {
			return r.fallaPaso(pe, &ErrorTramo{Codigo: "REPITE", Claro: err.Error()})
		}
		elementos = lista
	}

	for i, el := range elementos {
		local := map[string]any{}
		subpasos := []archivo.Paso{*p}
		form, leer := r.f, r.entrada.Fichero
		if p.Usa != "" {
			pieza, ok := r.m.Nube.BuscarPieza(p.Usa)
			if !ok {
				return r.fallaPaso(pe, &ErrorTramo{Codigo: "PIEZA", Claro: "no hay ninguna pieza «" + p.Usa + "»"})
			}
			pf, err := r.formPieza(pieza.Valor, p.Con, el, p.Repite != "", region)
			if err != nil {
				return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
			}
			subpasos, form, leer = pieza.Valor.Pasos, pf, pieza.Fichero
		}
		for _, sp := range subpasos {
			// GUARD -> El «cuando» de un paso de la pieza se mira con los
			// valores de la pieza: sin esto, una pieza con dos formas de
			// hacer lo mismo hacía la primera y reutilizaba su resultado.
			if p.Usa != "" && !form.CumpleTodo(sp.Cuando) {
				continue
			}
			clave := claveTramo(p, i, sp.ID)
			t := pe.tramo(clave, titulo(sp))
			if !t.Estado.Terminado() {
				// GUARD -> Una pieza ve sus valores y lo que guardan sus pasos,
				// no lo guardado por la receta: un «subred_id» de otra pieza
				// anterior taparía el que le da el «con».
				guardados := unir(r.ej.Guardados, local)
				if p.Usa != "" {
					guardados = local
				}
				// Un paso de la pieza puede ir a otra región (el MRAP, siempre
				// a us-west-2); si no dice, va a la del paso de la receta.
				regionSub := region
				if p.Usa != "" && sp.Region != "" {
					rs, err := r.entornoCon(form, leer, guardados, region).Texto(sp.Region)
					if err != nil {
						return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
					}
					regionSub = rs
				}
				ent := r.entornoCon(form, leer, guardados, regionSub)
				if p.Repite != "" {
					ent.Elemento, ent.HayElemento = el, true
				}
				fuera, err := r.etiquetasDe(p, el, p.Repite != "", regionSub, false)
				if err != nil {
					return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
				}
				ent.EtiquetasDeFuera = fuera
				if err := r.tramo(ctx, p.ID, &sp, t, ent, regionSub); err != nil {
					if t.Error != nil && t.Error.Arreglo != nil {
						t.Error.Arreglo.Cambia = valorDeLaReceta(*p, t.Error.Arreglo.Cambia)
						r.ej.Guardar()
					}
					r.fundir(p, pe)
					return err
				}
			}
			for k, v := range t.Guardados {
				local[k] = v
			}
		}
		// En un paso con «usa», «guarda» renombra lo que guardó la pieza
		// («publica_id: subred_id»): va en el último tramo del elemento.
		if p.Usa != "" && len(p.Guarda.Claves) > 0 && len(pe.Tramos) > 0 {
			ultimo := pe.Tramos[len(pe.Tramos)-1]
			g, _ := extraerTodo(local, p.Guarda, nil)
			for k, v := range g {
				ultimo.Guardados[k] = v
			}
		}
	}
	r.fundir(p, pe)
	pe.Estado, pe.Fin = Hecho, r.m.ahora()
	if len(pe.Tramos) > 0 && todos(pe.Tramos, Reutilizado) {
		pe.Estado = Reutilizado
	}
	return r.ej.Guardar()
}

// aMano es un paso que hace una persona. La primera vez lo dice y para; al
// seguir, la persona ya lo ha hecho y el paso queda hecho.
func (r *corrida) aMano(p *archivo.Paso, pe *Paso, ent *valores.Entorno) error {
	if pe.Estado == AMano {
		pe.Estado, pe.Fin = Hecho, r.m.ahora()
		r.evento(Evento{Tipo: HechoTipo, Paso: p.ID, Titulo: pe.Titulo, Texto: "hecho a mano"})
		return r.ej.Guardar()
	}
	texto, err := ent.Texto(strings.Join(strings.Fields(p.Manual), " "))
	if err != nil {
		return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
	}
	sugiere, err := ent.Texto(strings.Join(strings.Fields(p.Sugiere), " "))
	if err != nil {
		return r.fallaPaso(pe, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
	}
	pe.Estado = AMano
	r.evento(Evento{Tipo: AManoTipo, Paso: p.ID, Titulo: pe.Titulo, Texto: texto, Sugiere: sugiere})
	if err := r.ej.Guardar(); err != nil {
		return err
	}
	return &Parada{Paso: p.ID, Titulo: pe.Titulo, Manual: texto, Sugiere: sugiere}
}

func claveTramo(p *archivo.Paso, i int, sub string) string {
	var partes []string
	if p.Repite != "" {
		partes = append(partes, strconv.Itoa(i))
	}
	if p.Usa != "" {
		partes = append(partes, sub)
	}
	return strings.Join(partes, "/")
}

func (pe *Paso) tramo(clave, titulo string) *Tramo {
	for _, t := range pe.Tramos {
		if t.Clave == clave {
			return t
		}
	}
	t := &Tramo{Clave: clave, Titulo: titulo, Estado: Pendiente}
	pe.Tramos = append(pe.Tramos, t)
	return t
}

func todos(ts []*Tramo, e EstadoPaso) bool {
	for _, t := range ts {
		if t.Estado != e {
			return false
		}
	}
	return true
}

func unir(a, b map[string]any) map[string]any {
	u := make(map[string]any, len(a)+len(b))
	for k, v := range a {
		u[k] = v
	}
	for k, v := range b {
		u[k] = v
	}
	return u
}

// fundir pasa lo guardado por los tramos a la ejecución. En un «repite», cada
// cosa guardada es la lista de lo que guardó cada elemento, en orden.
func (r *corrida) fundir(p *archivo.Paso, pe *Paso) {
	// GUARD -> Con «usa» y «guarda», a la receta solo le llega lo renombrado:
	// la misma pieza usada dos veces no pisa lo que guardó la primera.
	llega := func(k string) bool {
		return p.Usa == "" || len(p.Guarda.Claves) == 0 || slices.Contains(p.Guarda.Claves, k)
	}
	if p.Repite == "" {
		for _, t := range pe.Tramos {
			for k, v := range t.Guardados {
				if llega(k) {
					r.ej.Guardados[k] = v
				}
			}
		}
		return
	}
	listas := map[string][]any{}
	var claves []string
	for _, t := range pe.Tramos {
		for k, v := range t.Guardados {
			if !llega(k) {
				continue
			}
			if _, ok := listas[k]; !ok {
				claves = append(claves, k)
			}
			listas[k] = append(listas[k], v)
		}
	}
	for _, k := range claves {
		r.ej.Guardados[k] = listas[k]
	}
}

// elementos son los elementos sobre los que repite un paso: un valor de tipo
// lista o algo guardado antes.
func (r *corrida) elementos(nombre string) ([]any, error) {
	if g, ok := r.ej.Guardados[nombre]; ok {
		if l, ok := g.([]any); ok {
			return l, nil
		}
		return []any{g}, nil
	}
	if v := r.f.Valor(nombre); v != nil {
		var l []any
		for _, e := range v.Dato.Lista {
			l = append(l, e)
		}
		if !v.Dato.EsLista && v.Dato.Texto != "" {
			l = append(l, v.Dato.Texto)
		}
		return l, nil
	}
	return nil, fmt.Errorf("«repite: %s» no es una lista ni nada guardado", nombre)
}

// formPieza monta los valores de una pieza con lo que le da el paso.
func (r *corrida) formPieza(pz archivo.Pieza, con archivo.Ordenado[archivo.Dato], el any, hayEl bool, region string) (*valores.Formulario, error) {
	pf, err := valores.Nuevo(&pz.Cabecera, r.f.Perfil(), r.m.Nube.Proveedor)
	if err != nil {
		return nil, err
	}
	// MOTIVO -> Sin esto, un defecto como «arn:aws:iam::{cuenta}:role/LabRole»
	// se queda en «<cuenta>» (visto en el lab con Batch).
	if err := pf.PonerContexto(r.m.Contexto.Cuenta, region); err != nil {
		return nil, err
	}
	ent := r.entorno(r.ej.Guardados, region)
	ent.Elemento, ent.HayElemento = el, hayEl
	pendientes := map[string]error{}
	for _, k := range con.Claves {
		d := con.Mapa[k]
		texto := d.Texto
		if d.EsLista {
			texto = strings.Join(d.Lista, ",")
		}
		v, err := ent.Texto(texto)
		if err != nil {
			pendientes[k] = err
			continue
		}
		if err := pf.Poner(k, v, valores.Receta); err != nil {
			return nil, err
		}
	}
	// MOTIVO -> Lo que no se sabe (el efs que no se creó) solo hace falta si
	// la pieza lo pregunta con lo que ya se le ha dado (con_efs a sí).
	for _, k := range con.Claves {
		if err, ok := pendientes[k]; ok && pf.Visible(k) {
			return nil, err
		}
	}
	return pf, nil
}

// etiquetasDe son las etiquetas que un paso añade a lo que crea: las de la
// receta si va por «usa» (dentro de la pieza manda el formulario de la pieza)
// y las del propio paso, sustituidas con lo de la receta.
func (r *corrida) etiquetasDe(p *archivo.Paso, el any, hayEl bool, region string, pendiente bool) (archivo.Ordenado[string], error) {
	out := archivo.Ordenado[string]{Mapa: map[string]string{}}
	ent := r.entorno(r.ej.Guardados, region)
	ent.Elemento, ent.HayElemento, ent.Pendiente = el, hayEl, pendiente
	var fuentes []archivo.Ordenado[string]
	if p.Usa != "" {
		fuentes = append(fuentes, r.entrada.Valor.Cabecera.Etiquetas)
	}
	fuentes = append(fuentes, p.Etiquetas)
	for _, f := range fuentes {
		for _, k := range f.Claves {
			v, err := ent.Texto(f.Mapa[k])
			if err != nil {
				return out, err
			}
			if _, ya := out.Mapa[k]; !ya {
				out.Claves = append(out.Claves, k)
			}
			out.Mapa[k] = v
		}
	}
	return out, nil
}

// FormDePieza monta el formulario de una pieza con lo que le da «con»,
// sustituido con el formulario y lo guardado de quien la llama.
func (m *Motor) FormDePieza(pz archivo.Pieza, con archivo.Ordenado[archivo.Dato], f *valores.Formulario, guardados map[string]any, region string) (*valores.Formulario, error) {
	if region == "" {
		region = m.Contexto.Region
	}
	r := &corrida{m: m, f: f, ej: &Ejecucion{Guardados: guardados}}
	return r.formPieza(pz, con, nil, false, region)
}

func (r *corrida) entorno(guardados map[string]any, region string) *valores.Entorno {
	return r.entornoCon(r.f, r.entrada.Fichero, guardados, region)
}

// entornoCon monta las sustituciones de un paso. leer da los ficheros de
// quien escribe el paso: la receta, o la pieza si va por «usa».
func (r *corrida) entornoCon(f *valores.Formulario, leer func(string) ([]byte, error), guardados map[string]any, region string) *valores.Entorno {
	return &valores.Entorno{
		Form: f, Guardados: guardados, Cuenta: r.m.Contexto.Cuenta, Region: region, MiIP: r.m.MiIP,
		LeerFichero: leer,
		EscribirFichero: func(nombre string, datos []byte) (string, error) {
			dir := filepath.Join(r.ej.dir, "ficheros")
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return "", err
			}
			ruta := filepath.Join(dir, filepath.Base(nombre))
			return ruta, os.WriteFile(ruta, datos, 0o600)
		},
	}
}

// -----------------------------------------------------------------------------
// UN TRAMO
// -----------------------------------------------------------------------------

func (r *corrida) ejecutor(region string, registrar bool) *orden.Ejecutor {
	e := &orden.Ejecutor{Lanzador: r.m.Lanzador, Proveedor: r.m.Nube.Proveedor,
		Perfil: r.m.Contexto.Perfil, Region: region, Reconectar: r.m.Reconectar}
	if registrar {
		e.Registro = r.registro
	}
	return e
}

// lanzar sustituye, comprueba el programa, lanza y apunta la orden en el tramo.
func (r *corrida) lanzar(ctx context.Context, paso string, t *Tramo, ent *valores.Entorno, plantilla, region string, registrar bool) (orden.Resultado, error) {
	return r.lanzarCon(ctx, paso, t, ent, plantilla, region, registrar, nil)
}

// lanzarCon lanza con algo por la entrada estándar: es secreto, no se enseña.
func (r *corrida) lanzarCon(ctx context.Context, paso string, t *Tramo, ent *valores.Entorno, plantilla, region string, registrar bool, entrada []byte) (orden.Resultado, error) {
	linea, err := ent.Sustituir(plantilla)
	if err != nil {
		return orden.Resultado{}, &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()}
	}
	if campos := strings.Fields(linea); len(campos) > 0 && !contiene(r.programas, campos[0]) {
		return orden.Resultado{}, &ErrorTramo{Codigo: "PROGRAMA", Claro: "la receta no declara «" + campos[0] + "» en «programas»"}
	}
	if claro, no := r.m.NoSeLanza(linea); no {
		return orden.Resultado{}, &ErrorTramo{Codigo: CodigoNoSeLanza, Claro: claro, Orden: linea}
	}
	e := r.ejecutor(region, registrar)
	o := orden.Orden{Titulo: t.Titulo, Linea: linea, Entrada: entrada}
	if len(entrada) > 0 {
		o.Secretos = []string{string(entrada)}
	}
	mostrada := linea
	if args, err := e.Preparar(o); err == nil {
		mostrada = orden.Mostrar(args, nil)
	}
	t.Ordenes = append(t.Ordenes, mostrada)
	r.evento(Evento{Tipo: OrdenTipo, Paso: paso, Titulo: t.Titulo, Tramo: t.Clave, Orden: mostrada, Region: region})
	res, err := e.Lanzar(ctx, o)
	var f *orden.Fallo
	switch {
	case errors.As(err, &f):
		return res, &ErrorTramo{Codigo: f.Codigo, Claro: f.Claro, Mensaje: f.Mensaje, Orden: f.Orden, Caducada: f.Caducada}
	case errors.Is(err, orden.ErrNoEncontrado):
		return res, &ErrorTramo{Codigo: "PROGRAMA", Claro: err.Error(), Orden: mostrada}
	case err != nil:
		return res, &ErrorTramo{Codigo: "ORDEN", Claro: err.Error(), Orden: mostrada}
	}
	return res, nil
}

var soloUnValor = regexp.MustCompile(`^\{([A-Za-z_][A-Za-z0-9_]*)\}$`)

// valorDeLaReceta dice cómo llama la receta al valor que una pieza propone
// cambiar: si el paso se lo pasa tal cual («subred_cidr: "{subred_a_cidr}"»),
// el de la receta; si no, el de la pieza.
// MOTIVO -> Quien sigue la ejecución cambia valores de la receta: con el
// nombre de la pieza, «seguir --valor» no valía (visto en el lab).
func valorDeLaReceta(p archivo.Paso, cambia string) string {
	if m := soloUnValor.FindStringSubmatch(strings.TrimSpace(p.Con.Mapa[cambia].Texto)); m != nil {
		return m[1]
	}
	return cambia
}

func contiene(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// tramo hace una unidad: existe, orden, guarda, deshace y espera.
func (r *corrida) tramo(ctx context.Context, paso string, sp *archivo.Paso, t *Tramo, ent *valores.Entorno, region string) error {
	if r.m.pausada() {
		return ErrPausa
	}
	t.Error = nil
	if t.Guardados == nil {
		t.Guardados = map[string]any{}
	}
	fallo := func(e *ErrorTramo) error {
		if a, ok := sp.SiFalla[e.Codigo]; ok {
			e.Arreglo = &a
		}
		t.Estado, t.Error = Fallado, e
		r.evento(Evento{Tipo: FallaTipo, Paso: paso, Titulo: t.Titulo, Tramo: t.Clave, Texto: e.Claro, Region: region})
		r.ej.Guardar()
		return &ErrorPaso{Paso: paso, Tramo: t.Clave, Fallo: e}
	}
	comoError := func(err error) *ErrorTramo {
		var et *ErrorTramo
		if errors.As(err, &et) {
			return et
		}
		return &ErrorTramo{Codigo: "ORDEN", Claro: err.Error()}
	}

	reutilizado := false
	if !t.Esperando {
		if sp.Existe != "" {
			res, err := r.lanzar(ctx, paso, t, ent, sp.Existe, region, true)
			// MOTIVO -> Que «existe» falle en la nube quiere decir «no está»;
			// pero una orden mal sustituida o una sesión caducada es un fallo.
			if err != nil {
				if et := comoError(err); et.Codigo == "SUSTITUCION" || et.Codigo == "PROGRAMA" || et.Caducada {
					return fallo(et)
				}
			}
			if err == nil {
				if g, ok := extraerTodo(res.JSON, sp.GuardaSiExiste, ent); ok {
					reutilizado = true
					for k, v := range g {
						t.Guardados[k] = v
					}
				}
			}
		}
		if !reutilizado && sp.Orden != "" {
			var rutaSecreto string
			if g := sp.GuardaEnFichero; g != nil {
				// GUARD -> Antes de crear nada: si el fichero ya existe no se
				// pisa (puede ser una clave tuya), y no se lanza la orden.
				ruta, err := rutaFichero(ent, g.Ruta)
				if err != nil {
					return fallo(&ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()})
				}
				if _, err := os.Stat(ruta); err == nil {
					return fallo(&ErrorTramo{Codigo: "FICHERO_EXISTE", Claro: "ya existe " + Abreviar(ruta) + "; no se pisa. Cambia el nombre o muévelo"})
				}
				rutaSecreto = ruta
			}
			var entrada []byte
			if sp.Entrada != "" {
				re, err := r.lanzar(ctx, paso, t, ent, sp.Entrada, region, true)
				if err != nil {
					return fallo(comoError(err))
				}
				entrada = bytes.TrimSpace(re.Salida)
			}
			res, err := r.lanzarCon(ctx, paso, t, ent, sp.OrdenCon(ent.Form.Cumple), region, true, entrada)
			if err != nil {
				return fallo(comoError(err))
			}
			if rutaSecreto != "" {
				x, _ := Expresion(sp.GuardaEnFichero.Extrae, ent)
				v, _ := orden.Extraer(res.JSON, x)
				// GUARD -> Vacío no se escribe: un fichero vacío bloquearía el
				// reintento (no se pisa lo que ya existe).
				if strings.TrimSpace(orden.Texto(v)) == "" {
					return fallo(&ErrorTramo{Codigo: "FICHERO_VACIO", Claro: "aún no hay nada que guardar en " + Abreviar(rutaSecreto) + "; vuelve a intentarlo en unos minutos"})
				}
				if err := escribirSecreto(rutaSecreto, orden.Texto(v)); err != nil {
					return fallo(&ErrorTramo{Codigo: "FICHERO", Claro: "no se pudo escribir " + rutaSecreto + ": " + err.Error()})
				}
				t.Ficheros = append(t.Ficheros, rutaSecreto)
			}
			g, _ := extraerTodo(res.JSON, sp.Guarda, ent)
			for k, v := range g {
				t.Guardados[k] = v
			}
			ent.Guardados = unir(ent.Guardados, t.Guardados)
			if len(sp.Deshace) > 0 && !sp.Deshace.No() {
				d := Deshacer{Paso: paso, Titulo: t.Titulo, Region: region}
				for i, plantilla := range sp.Deshace {
					o, err := ent.Sustituir(plantilla)
					if err == nil {
						if pr := sp.DeshacePreguntas[i]; pr != nil {
							err = d.ponerPregunta(i, pr, ent)
						}
					}
					if err != nil {
						return fallo(&ErrorTramo{Codigo: "SUSTITUCION", Claro: "no se puede saber cómo se borra: " + err.Error()})
					}
					d.Ordenes = append(d.Ordenes, o)
				}
				t.Deshacer = append(t.Deshacer, d)
			}
		}
		t.Esperando = sp.Espera != nil
		r.ej.Guardar()
	}
	if sp.Espera != nil {
		ent.Guardados = unir(ent.Guardados, t.Guardados)
		if err := r.esperar(ctx, paso, sp.Espera, t, ent, region); err != nil {
			if errors.Is(err, ErrPausa) {
				return err
			}
			return fallo(comoError(err))
		}
		t.Esperando = false
	}
	t.Estado, t.Resumen = Hecho, resumen(sp, t)
	tipo := HechoTipo
	if reutilizado && !sp.SoloLee() {
		t.Estado, tipo = Reutilizado, Reutiliza
	}
	r.evento(Evento{Tipo: tipo, Paso: paso, Titulo: t.Titulo, Tramo: t.Clave, Texto: t.Resumen, Region: region})
	return r.ej.Guardar()
}

// Expresion pone los valores en una expresión de «guarda»
// («Associations[?SubnetId=='{subred_id}']»): van como texto de un literal
// de JMESPath. Solo marcas laxas, que no chocan con los «{a: b}» de JMESPath.
func Expresion(x string, ent *valores.Entorno) (string, error) {
	if ent == nil || len(archivo.MarcasLaxas(x)) == 0 {
		return x, nil
	}
	return archivo.ReemplazarLaxas(x, func(m archivo.Marca) (string, error) {
		v, err := ent.Texto("{" + m.Texto + "}")
		return strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(v), err
	})
}

// extraerTodo saca cada cosa que se guarda. Si alguna no viene (o viene
// vacía), ok es false: así «existe» sabe que no hay nada.
func extraerTodo(datos any, guarda archivo.Ordenado[string], ent *valores.Entorno) (map[string]any, bool) {
	g := map[string]any{}
	ok := true
	for _, k := range guarda.Claves {
		x, err := Expresion(guarda.Mapa[k], ent)
		if err != nil {
			ok = false
			continue
		}
		v, err := orden.Extraer(datos, x)
		if err != nil || v == nil || v == "" {
			ok = false
			continue
		}
		if l, esLista := v.([]any); esLista && len(l) == 0 {
			ok = false
			continue
		}
		g[k] = v
	}
	return g, ok
}

// resumen es lo que se enseña de un tramo hecho: lo primero que guardó.
// textoResumen escribe un guardado para leerlo: una lista con sus elementos
// separados (no como JSON) y sin las comillas que AWS pone a un ETag.
func textoResumen(v any) string {
	if l, ok := v.([]any); ok {
		var xs []string
		for _, x := range l {
			xs = append(xs, textoResumen(x))
		}
		return strings.Join(xs, " · ")
	}
	t := orden.Texto(v)
	if len(t) >= 2 && t[0] == '"' && t[len(t)-1] == '"' {
		return t[1 : len(t)-1]
	}
	return t
}

func resumen(sp *archivo.Paso, t *Tramo) string {
	var partes []string
guardados:
	for _, claves := range [][]string{sp.Guarda.Claves, sp.GuardaSiExiste.Claves} {
		for _, k := range claves {
			if v, ok := t.Guardados[k]; ok {
				partes = append(partes, textoResumen(v))
				break guardados
			}
		}
	}
	for _, f := range t.Ficheros {
		partes = append(partes, "en "+Abreviar(f))
	}
	// Guardaba algo y no llegó nada: la ip pública de una máquina sin ella.
	if len(partes) == 0 && len(sp.Guarda.Claves) > 0 {
		return "no hay"
	}
	return strings.Join(partes, " · ")
}

// abreviar escribe una ruta de tu carpeta personal con «~».
// Abreviar escribe una ruta de tu carpeta personal con «~».
func Abreviar(ruta string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(ruta, home+string(os.PathSeparator)) {
		return "~" + ruta[len(home):]
	}
	return ruta
}

// esperar espera con «wait» o preguntando hasta el estado buscado.
func (r *corrida) esperar(ctx context.Context, paso string, e *archivo.Espera, t *Tramo, ent *valores.Entorno, region string) error {
	if e.EsWait {
		r.evento(Evento{Tipo: Esperando, Paso: paso, Titulo: t.Titulo, Tramo: t.Clave, Region: region})
		_, err := r.lanzar(ctx, paso, t, ent, e.Orden, region, true)
		return err
	}
	cada, maximo := e.Cada, e.Maximo
	if cada <= 0 {
		cada = 15 * time.Second
	}
	if maximo <= 0 {
		maximo = 10 * time.Minute
	}
	// Lo que se busca puede ser un valor («{final}»: SUCCEEDED o FAILED).
	hasta, err := ent.Texto(e.Hasta)
	if err != nil {
		return &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()}
	}
	fallaSi, err := ent.Texto(e.FallaSi)
	if err != nil {
		return &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()}
	}
	r.evento(Evento{Tipo: Esperando, Paso: paso, Titulo: t.Titulo, Tramo: t.Clave, Texto: "esperando «" + hasta + "»", Region: region})
	var llevado time.Duration
	for primera := true; ; primera = false {
		// MOTIVO -> Se apunta la primera pregunta; las demás son la misma.
		res, err := r.lanzar(ctx, paso, t, ent, e.Orden, region, primera)
		if !primera && len(t.Ordenes) > 0 {
			t.Ordenes = t.Ordenes[:len(t.Ordenes)-1]
		}
		var estado string
		if err != nil {
			// MOTIVO -> Lo recién creado puede tardar en verse (el punto de
			// acceso multirregión, en el lab): mientras se espera, «no
			// existe» es «todavía no».
			var et *ErrorTramo
			if !errors.As(err, &et) || !r.m.Nube.Proveedor.Errores.EsNoExiste(et.Codigo) {
				return err
			}
			estado = "todavía no se ve"
		} else {
			x, err := Expresion(e.Extrae, ent)
			if err != nil {
				return &ErrorTramo{Codigo: "SUSTITUCION", Claro: err.Error()}
			}
			v, _ := orden.Extraer(res.JSON, x)
			estado = orden.Texto(v)
		}
		switch {
		case err == nil && estado == hasta:
			g, _ := extraerTodo(res.JSON, e.Guarda, ent)
			for k, x := range g {
				t.Guardados[k] = x
			}
			return nil
		case fallaSi != "" && estado == fallaSi:
			e2 := &ErrorTramo{Codigo: "ESPERA_FALLA", Claro: "la espera terminó en «" + estado + "»"}
			if e.Dice != "" {
				// Lo que dijo: la primera línea en la razón y todo en el mensaje.
				if v, err := orden.Extraer(res.JSON, e.Dice); err == nil && v != nil {
					if dicho := strings.TrimSpace(orden.Texto(v)); dicho != "" {
						e2.Mensaje = dicho
						e2.Claro += ": " + strings.SplitN(dicho, "\n", 2)[0]
					}
				}
			}
			return e2
		case llevado+cada > maximo:
			return &ErrorTramo{Codigo: "ESPERA_AGOTADA", Claro: fmt.Sprintf("tras %s sigue en «%s» y se buscaba «%s»", contexto.Duracion(maximo), estado, hasta)}
		}
		if r.m.pausada() {
			return ErrPausa
		}
		if err := r.m.dormir(ctx, cada); err != nil {
			return &ErrorTramo{Codigo: "PAUSA", Claro: "se paró mientras esperaba «" + hasta + "»"}
		}
		llevado += cada
	}
}

// fallaPaso marca un paso como fallado antes de llegar a sus tramos.
func (r *corrida) fallaPaso(pe *Paso, e *ErrorTramo) error {
	pe.Estado, pe.Error = Fallado, e
	r.evento(Evento{Tipo: FallaTipo, Paso: pe.ID, Titulo: pe.Titulo, Texto: e.Claro})
	r.ej.Guardar()
	return &ErrorPaso{Paso: pe.ID, Fallo: e}
}

// Error de ErrorTramo, para usarlo como error.
func (e *ErrorTramo) Error() string { return e.Claro }

// -----------------------------------------------------------------------------
// PLAN
// -----------------------------------------------------------------------------

// PasoPlan es un paso tal como se va a hacer, sin lanzar nada.
type PasoPlan struct {
	Numero  int
	ID      string
	Titulo  string
	Explica string
	Region  string
	Hace    bool     // false si «cuando» lo deja fuera
	Ordenes []string // las órdenes que lanzaría, con lo que aún no se sabe como «<nombre>»
	Manual  string   // si es un paso a mano: lo que hay que hacer
	Sugiere string   // y la orden que enseña para copiarla
}

// Plan dice qué haría la receta con estos valores y qué órdenes lanzaría.
// No lanza nada.
func (m *Motor) Plan(receta string, f *valores.Formulario) ([]PasoPlan, error) {
	entrada, ok := m.Nube.Ejecutable(receta)
	if !ok {
		return nil, fmt.Errorf("no hay ninguna receta «%s»", receta)
	}
	r := &corrida{m: m, f: f, entrada: entrada, ej: &Ejecucion{Guardados: map[string]any{}}}
	var plan []PasoPlan
	for i, p := range entrada.Valor.Pasos {
		pp := PasoPlan{Numero: i + 1, ID: p.ID, Titulo: titulo(p), Explica: p.Explica, Region: m.Contexto.Region,
			Hace: f.CumpleTodo(p.Cuando)}
		ent := r.entorno(map[string]any{}, m.Contexto.Region)
		ent.Pendiente = true
		if p.Region != "" {
			if reg, err := ent.Texto(p.Region); err == nil {
				pp.Region = reg
				ent.Region = reg
			}
		}
		if p.Repite != "" {
			ent.Elemento, ent.HayElemento = "<"+p.Repite+">", true
		}
		if p.Manual != "" {
			texto, err := ent.Texto(strings.Join(strings.Fields(p.Manual), " "))
			if err != nil {
				return nil, fmt.Errorf("paso %s: %w", p.ID, err)
			}
			pp.Manual = texto
			if pp.Sugiere, err = ent.Texto(strings.Join(strings.Fields(p.Sugiere), " ")); err != nil {
				return nil, fmt.Errorf("paso %s: %w", p.ID, err)
			}
			plan = append(plan, pp)
			continue
		}
		subpasos, form, leer := []archivo.Paso{p}, f, entrada.Fichero
		if p.Usa != "" {
			if pz, ok := m.Nube.BuscarPieza(p.Usa); ok {
				if pf, err := r.formPiezaPendiente(pz.Valor, p.Con, ent); err == nil {
					subpasos, form, leer = pz.Valor.Pasos, pf, pz.Fichero
				}
			}
		}
		for _, sp := range subpasos {
			if p.Usa != "" && !form.CumpleTodo(sp.Cuando) {
				continue
			}
			regionSub := pp.Region
			if p.Usa != "" && sp.Region != "" {
				if rs, err := r.entornoCon(form, leer, ent.Guardados, pp.Region).Texto(sp.Region); err == nil {
					regionSub = rs
				}
			}
			e := r.entornoCon(form, leer, ent.Guardados, regionSub)
			e.Pendiente, e.Elemento, e.HayElemento = true, ent.Elemento, ent.HayElemento
			if fuera, err := r.etiquetasDe(&p, ent.Elemento, ent.HayElemento, regionSub, true); err == nil {
				e.EtiquetasDeFuera = fuera
			}
			// GUARD -> El plan no escribe nada: el fichero se prepara (así
			// salen sus errores) y se enseña dónde iría.
			e.EscribirFichero = func(nombre string, _ []byte) (string, error) { return "ficheros/" + nombre, nil }
			existe := sp.Existe
			if sp.SoloLee() {
				existe = "" // la misma orden que la del paso: sale una vez
			}
			for _, plantilla := range []string{existe, sp.OrdenCon(e.Form.Cumple), ordenEspera(sp.Espera)} {
				if plantilla == "" {
					continue
				}
				linea, err := e.Sustituir(plantilla)
				if err != nil {
					// GUARD -> Lo que aún no se sabe sale como «<nombre>»; un
					// error aquí es de la receta y enseñar la plantilla cruda
					// lo escondería.
					return nil, fmt.Errorf("paso %s: %w", p.ID, err)
				}
				ej := r.ejecutor(regionSub, false)
				if args, err := ej.Preparar(orden.Orden{Linea: linea}); err == nil {
					linea = orden.Mostrar(args, nil)
				}
				pp.Ordenes = append(pp.Ordenes, linea)
			}
		}
		plan = append(plan, pp)
	}
	return plan, nil
}

func ordenEspera(e *archivo.Espera) string {
	if e == nil {
		return ""
	}
	return e.Orden
}

// formPiezaPendiente es formPieza para el plan: lo que no se sabe queda «<nombre>».
func (r *corrida) formPiezaPendiente(pz archivo.Pieza, con archivo.Ordenado[archivo.Dato], ent *valores.Entorno) (*valores.Formulario, error) {
	pf, err := valores.Nuevo(&pz.Cabecera, r.f.Perfil(), r.m.Nube.Proveedor)
	if err != nil {
		return nil, err
	}
	if err := pf.PonerContexto(ent.Cuenta, ent.Region); err != nil {
		return nil, err
	}
	for _, k := range con.Claves {
		v, err := ent.Texto(con.Mapa[k].Texto)
		if err != nil {
			continue
		}
		pf.Poner(k, v, valores.Receta)
	}
	return pf, nil
}

// -----------------------------------------------------------------------------
// CALCULA
// -----------------------------------------------------------------------------

// SoloCalcula dice si una receta no toca la nube: todos sus pasos calculan y
// sus comprobaciones miran totales. Vale sin conectar.
func SoloCalcula(r archivo.Receta) bool {
	for _, p := range r.Pasos {
		if p.Calcula == nil {
			return false
		}
	}
	for _, c := range r.Comprobaciones {
		if c.Orden != "" || c.Usa != "" {
			return false
		}
	}
	return len(r.Pasos) > 0
}

// calcula hace la tabla de un paso «calcula»: resuelve cada línea por
// escenario (con {escenario}), pasa las cantidades a GB y aplica la tarifa.
func (r *corrida) calcula(p *archivo.Paso, pe *Paso) error {
	t := pe.tramo("", titulo(*p))
	fallo := func(err error) error {
		e := &ErrorTramo{Codigo: "CALCULO", Claro: err.Error()}
		t.Estado, t.Error = Fallado, e
		r.evento(Evento{Tipo: FallaTipo, Paso: p.ID, Titulo: pe.Titulo, Texto: e.Claro})
		r.ej.Guardar()
		return &ErrorPaso{Paso: p.ID, Fallo: e}
	}
	tf, ok := r.m.Nube.BuscarTarifa(p.Calcula.Tarifa)
	if !ok {
		return fallo(fmt.Errorf("no hay ninguna tarifa «%s»", p.Calcula.Tarifa))
	}
	ent := r.entorno(r.ej.Guardados, r.m.Contexto.Region)
	textoEsc, err := ent.Texto(p.Calcula.Escenarios)
	if err != nil {
		return fallo(err)
	}
	var escenarios []string
	for _, e := range strings.Split(textoEsc, ",") {
		if e = strings.TrimSpace(e); e != "" {
			escenarios = append(escenarios, e)
		}
	}
	if len(escenarios) == 0 {
		escenarios = []string{""}
	}
	porGrupo := false
	if p.Calcula.CuentaPorGrupo != "" {
		v, err := ent.Texto(p.Calcula.CuentaPorGrupo)
		if err != nil {
			return fallo(err)
		}
		s, _ := archivo.LeerSiNo(v)
		porGrupo = bool(s)
	}
	tb := tf.Valor.TBenGB
	if tb == 0 {
		tb = 1024
	}
	lineas := map[string][]calculo.Linea{}
	for _, esc := range escenarios {
		ent.Escenario = esc
		for _, l := range p.Calcula.Lineas {
			if !todasSi(r.f, l.Cuando) {
				continue
			}
			var campos [4]string
			for i, x := range []string{l.Grupo, l.Region, l.Concepto, l.Cantidad} {
				if campos[i], err = ent.Texto(x); err != nil {
					return fallo(err)
				}
			}
			gb, err := valores.Gigas(campos[3], tb)
			if err != nil {
				return fallo(fmt.Errorf("%s: %w", campos[2], err))
			}
			lineas[esc] = append(lineas[esc], calculo.Linea{Grupo: campos[0], Region: campos[1], Concepto: campos[2], GB: gb, Cantidad: campos[3]})
		}
	}
	res, err := calculo.Calcular(tf.Valor, escenarios, lineas, porGrupo)
	if err != nil {
		return fallo(err)
	}
	t.Calculo, t.Estado, t.Error = &res, Hecho, nil
	t.Resumen = fmt.Sprintf("%d grupos · %d escenarios", len(res.Grupos), len(escenarios))
	pe.Estado, pe.Fin = Hecho, r.m.ahora()
	r.evento(Evento{Tipo: HechoTipo, Paso: p.ID, Titulo: pe.Titulo, Texto: t.Resumen})
	return r.ej.Guardar()
}

// todasSi dice si todos los sí/no de un «cuando» (uno o una lista) están a sí.
func todasSi(f *valores.Formulario, cuando archivo.Dato) bool {
	nombres := cuando.Lista
	if !cuando.EsLista && cuando.Texto != "" {
		nombres = []string{cuando.Texto}
	}
	for _, n := range nombres {
		if !f.Cumple(n) {
			return false
		}
	}
	return true
}

// -----------------------------------------------------------------------------
// PIEZA SUELTA
// -----------------------------------------------------------------------------

// EjecutarPieza hace los pasos de una pieza con lo que le da con (sustituido
// con los guardados y el formulario de quien la llama) y devuelve lo que
// guarda. No deja ejecución en disco: es para comprobaciones y acciones que
// solo miran.
func (m *Motor) EjecutarPieza(ctx context.Context, ref string, con archivo.Ordenado[archivo.Dato], f *valores.Formulario, guardados map[string]any, region string) (map[string]any, error) {
	pz, ok := m.Nube.BuscarPieza(ref)
	if !ok {
		return nil, fmt.Errorf("no hay ninguna pieza «%s»", ref)
	}
	if region == "" {
		region = m.Contexto.Region
	}
	// MOTIVO -> Sin ejecución no hay carpeta: sus ficheros caían en ./ficheros
	// del directorio desde el que se lanzaba nubeiro.
	dir, err := os.MkdirTemp("", "nubeiro-pieza-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ej := &Ejecucion{Guardados: map[string]any{}, Estado: EnMarcha, dir: dir}
	for k, v := range guardados {
		ej.Guardados[k] = v
	}
	r := &corrida{m: m, ej: ej, f: f, entrada: archivo.Entrada[archivo.Receta]{}, programas: m.programasDe(pz.Valor.Cabecera)}
	pf, err := r.formPieza(pz.Valor, con, nil, false, region)
	if err != nil {
		return nil, err
	}
	local := map[string]any{}
	for i := range pz.Valor.Pasos {
		sp := pz.Valor.Pasos[i]
		t := &Tramo{Titulo: titulo(sp), Guardados: map[string]any{}}
		ent := r.entornoCon(pf, pz.Fichero, local, region)
		if err := r.tramo(ctx, pz.Nombre, &sp, t, ent, region); err != nil {
			return local, err
		}
		for k, v := range t.Guardados {
			local[k] = v
		}
	}
	return local, nil
}

func (m *Motor) programasDe(cab archivo.Cabecera) []string {
	if len(cab.Programas) > 0 {
		return cab.Programas
	}
	return []string{m.Nube.Proveedor.Programa}
}

// rutaFichero resuelve la ruta de un guarda_en_fichero, con ~ como el home.
func rutaFichero(ent *valores.Entorno, plantilla string) (string, error) {
	ruta, err := ent.Texto(plantilla)
	if err != nil {
		return "", err
	}
	if resto, ok := strings.CutPrefix(ruta, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		ruta = filepath.Join(home, resto)
	}
	return ruta, nil
}

// escribirSecreto escribe un dato secreto en un fichero que solo lees tú.
func escribirSecreto(ruta, datos string) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	if !strings.HasSuffix(datos, "\n") {
		datos += "\n"
	}
	return os.WriteFile(ruta, []byte(datos), 0o600)
}

// ponerPregunta apunta, ya sustituida, la pregunta del elemento i de deshace.
func (d *Deshacer) ponerPregunta(i int, e *archivo.Espera, ent *valores.Entorno) error {
	x, err := Expresion(e.Extrae, ent)
	if err != nil {
		return err
	}
	hasta, err := ent.Texto(e.Hasta)
	if err != nil {
		return err
	}
	falla, err := ent.Texto(e.FallaSi)
	if err != nil {
		return err
	}
	if d.Preguntas == nil {
		d.Preguntas = map[int]Pregunta{}
	}
	d.Preguntas[i] = Pregunta{Extrae: x, Hasta: hasta, FallaSi: falla, Cada: e.Cada, Maximo: e.Maximo}
	return nil
}
