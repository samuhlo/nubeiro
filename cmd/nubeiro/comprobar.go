package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// comprobar pasa las comprobaciones de una ejecución o de una receta contra
// lo que hay en la cuenta.
//
//	nubeiro comprobar <receta|ejecución> [--variante v] [--valor k=v] [--ordenes] [--informe]
func (a *app) comprobar(args []string) int {
	fs := flag.NewFlagSet("comprobar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEjecutar
	o.flags(fs)
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) == 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué comprobar: nubeiro comprobar <receta|ejecución>")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	o.ordenes = o.ordenes || h.Preferencias.VerOrdenes == hogar.Siempre
	q, err := a.prepararComprobar(h, sueltos[0], o)
	if err != nil {
		return a.informar(err)
	}
	ls := q.lanzar(context.Background())
	if o.json {
		for _, l := range ls {
			m := map[string]any{"tipo": "comprobacion", "estado": l.Estado, "titulo": l.Titulo, "detalle": l.Detalle}
			if l.Paso != "" {
				m["paso"] = l.Paso
			}
			if l.ID != "" {
				m["id"] = l.ID
			}
			if o.ordenes && len(l.Ordenes) > 0 {
				m["ordenes"] = l.Ordenes
			}
			a.escribirJSON(m)
		}
		bien, mal, aMano, noSePuede := comprobar.Cuenta(ls)
		a.escribirJSON(map[string]any{"tipo": "fin", "bien": bien, "mal": mal, "a_mano": aMano, "no_se_puede": noSePuede})
		if mal > 0 {
			return 1
		}
		return 0
	}

	fmt.Fprintln(a.sal, "nubeiro · "+q.t.linea()+" · "+q.detalle)
	if vs := q.entrada.Valor.Variantes.Claves; q.guardados == nil && q.form.Variante == "" && len(vs) > 0 {
		fmt.Fprintln(a.sal, "sin variante: con los valores por defecto · hay "+strings.Join(vs, ", ")+": --variante <nombre>")
	}
	var filas []plano.Fila
	for _, l := range ls {
		f := plano.Fila{Marca: plano.Ok, Clave: l.Titulo, Valor: l.Detalle}
		switch l.Estado {
		case comprobar.Mal:
			f = plano.Fila{Error: &plano.Error{Codigo: "NO_CUMPLE", Campos: [][2]string{{"comprobación", l.Titulo}, {"reason", l.Detalle}}}}
		case comprobar.AMano:
			f = plano.Fila{Marca: plano.Nada, Clave: l.Titulo, Valor: "a mano: " + l.Detalle}
		case comprobar.NoSePuede:
			f = plano.Fila{Marca: plano.Nada, Clave: l.Titulo, Valor: "no se puede: " + l.Detalle}
		}
		if o.ordenes {
			f.Ordenes = l.Ordenes
		}
		filas = append(filas, f)
	}
	plano.Escribir(a.sal, filas)
	fmt.Fprintln(a.sal, comprobar.Resumen(ls))
	if o.informe {
		ruta, err := q.informe(ls)
		if err != nil {
			return a.fallo(1, "INFORME_FALLA", "reason", err.Error())
		}
		fmt.Fprintln(a.sal, "informe: "+a.conTilde(ruta))
	}
	if _, mal, _, _ := comprobar.Cuenta(ls); mal > 0 {
		return 1
	}
	return 0
}

// aComprobar es todo lo que hace falta para comprobar algo.
type aComprobar struct {
	a         *app
	t         trabajo
	nube      *archivo.Nube
	entrada   archivo.Entrada[archivo.Receta]
	form      *valores.Formulario
	guardados map[string]any
	calculos  []*calculo.Resultado
	detalle   string // «comprobar · ejecución 0007 · red pública y privada»
	titulo    string
	carpeta   string // dónde va el informe
	archivo   string
}

// prepararComprobar entiende «7» como la ejecución 0007 y cualquier otra cosa
// como el nombre de una receta.
func (a *app) prepararComprobar(h *hogar.Hogar, que string, o opcionesEjecutar) (*aComprobar, error) {
	q := &aComprobar{a: a}
	cat := a.catalogo()
	if _, err := strconv.Atoi(que); err == nil {
		ej, codigo := a.leerEjecucion(que)
		if codigo != 0 {
			return nil, &errorOrden{codigo, "NO_EXISTE", []string{"ejecución", que, "reason", "mira «nubeiro ejecuciones»"}}
		}
		q.nube = cat.Nubes[ej.Proveedor]
		if q.nube == nil {
			return nil, &errorOrden{1, "SIN_PROVEEDOR", []string{"reason", "no hay proveedor «" + ej.Proveedor + "»"}}
		}
		var ok bool
		if q.entrada, ok = q.nube.Ejecutable(ej.Receta); !ok {
			return nil, &errorOrden{1, "NO_EXISTE", []string{"receta", ej.Receta, "reason", "la receta de la ejecución ya no existe"}}
		}
		if err := q.trabajo(h, ej.Contexto, ej.Region); err != nil {
			return nil, err
		}
		f, err := ejecucion.Restaurar(ej, q.nube, q.a.perfilDe(h, ej))
		if err != nil {
			return nil, &errorOrden{1, "RECETA_ROTA", []string{"reason", err.Error()}}
		}
		f.PonerContexto(q.t.s.Cuenta, q.t.c.Region)
		q.form = f
		q.deEjecucion(ej)
		return q, nil
	}

	nube, entrada, ok := buscarReceta(cat, que)
	if !ok {
		return nil, &errorOrden{1, "NO_EXISTE", []string{"receta", que, "reason", "no hay ninguna receta ni ejecución «" + que + "»"}}
	}
	q.nube, q.entrada = nube, entrada
	if err := q.trabajo(h, o.contexto, o.region); err != nil {
		return nil, err
	}
	f, err := valores.Nuevo(&entrada.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return nil, &errorOrden{1, "RECETA_ROTA", []string{"reason", err.Error()}}
	}
	f.PonerContexto(q.t.s.Cuenta, q.t.c.Region)
	if o.variante != "" {
		if err := f.ElegirVariante(o.variante); err != nil {
			return nil, &errorOrden{2, "VARIANTE_NO_EXISTE", []string{"variante", o.variante, "reason", err.Error()}}
		}
	}
	if codigo := a.ponerValores(f, o); codigo != 0 {
		return nil, &errorOrden{codigo, "VALOR_NO_VALE", []string{"reason", "mira el [ERR] de arriba"}}
	}
	q.form = f
	if err := q.deReceta(); err != nil {
		return nil, err
	}
	return q, nil
}

// deReceta deja lista la comprobación de una receta (sin ejecución): título,
// informe y, si calcula, el cálculo hecho en memoria.
func (q *aComprobar) deReceta() error {
	q.guardados, q.calculos = nil, nil
	if q.t.calculo {
		// MOTIVO -> Una receta que calcula se comprueba con su cálculo hecho
		// en memoria: no hay nada en la cuenta que mirar.
		ej := ejecucion.NuevaEn("", "", nil)
		ej.Receta = q.entrada.Nombre
		m := q.a.motor(q.nube, q.t, nil)
		m.Hay = func(string) bool { return true }
		if err := m.Ejecutar(context.Background(), ej, q.form); err != nil {
			return &errorOrden{1, "CALCULO_FALLA", []string{"reason", err.Error()}}
		}
		q.calculos = calculosDe(ej)
	}
	q.titulo = q.entrada.Valor.Titulo
	q.detalle = "comprobar · " + q.titulo
	if q.form.Variante != "" {
		q.detalle += " · variante " + q.form.Variante
	}
	q.carpeta = filepath.Join(q.a.rutas.Estado, "comprobaciones")
	q.archivo = q.a.ahora().Format("2006-01-02-150405") + "-" + q.entrada.Nombre + ".md"
	return nil
}

// deEjecucion deja lista la comprobación de una ejecución: sus guardados y
// sus cálculos, y el informe en su carpeta.
func (q *aComprobar) deEjecucion(ej *ejecucion.Ejecucion) {
	q.guardados, q.calculos = ej.Guardados, calculosDe(ej)
	q.titulo = ej.Titulo
	q.detalle = "comprobar · ejecución " + ej.Numero + " · " + ej.Titulo
	q.carpeta, q.archivo = ej.Dir(), "comprobar.md"
}

func calculosDe(ej *ejecucion.Ejecucion) []*calculo.Resultado {
	var cs []*calculo.Resultado
	for _, p := range ej.Pasos {
		for _, tr := range p.Tramos {
			if tr.Calculo != nil {
				cs = append(cs, tr.Calculo)
			}
		}
	}
	return cs
}

// trabajo elige el contexto: el de la ejecución o el actual. Una receta que
// solo calcula no lo necesita.
func (q *aComprobar) trabajo(h *hogar.Hogar, forzado, region string) error {
	solo := ejecucion.SoloCalcula(q.entrada.Valor)
	t, err := q.a.buscarTrabajo(h, q.nube.Proveedor, forzado, region, !solo)
	switch {
	case err != nil && solo:
		t = trabajo{c: contexto.Contexto{Nombre: "sin contexto", Guardado: contexto.Guardado{Region: h.Perfil.Region}}, p: q.nube.Proveedor}
	case err != nil:
		return err
	}
	t.calculo = solo
	q.t = t
	return nil
}

func (q *aComprobar) lanzar(ctx context.Context) []comprobar.Linea {
	c := &comprobar.Comprobador{Motor: q.a.motor(q.nube, q.t, nil)}
	return c.Receta(ctx, q.entrada, q.form, q.guardados, q.calculos)
}

// informe escribe el informe en Markdown y da su ruta.
func (q *aComprobar) informe(ls []comprobar.Linea) (string, error) {
	if err := os.MkdirAll(q.carpeta, 0o700); err != nil {
		return "", err
	}
	ruta := filepath.Join(q.carpeta, q.archivo)
	md := comprobar.Markdown(q.titulo, q.t.linea(), q.a.ahora().Format("2006-01-02 15:04"), ls)
	return ruta, os.WriteFile(ruta, []byte(md), 0o600)
}
