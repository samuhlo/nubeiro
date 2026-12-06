package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] OPCIONES
// nubeiro opciones [<clave> [<dato>]]
// Lo que hay en perfil.yaml y en preferencias.yaml, por apartados, y cambiar
// una clave sin abrir el archivo: solo se toca su línea.
// =============================================================================

func (a *app) opciones(args []string) int {
	fs := flag.NewFlagSet("opciones", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	comoJSON := fs.Bool("json", false, "una línea json por opción")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) > 2 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro opciones [<clave> [<dato>]] [--json]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	switch len(sueltos) {
	case 0:
		ops := h.Opciones()
		if *comoJSON {
			for _, o := range ops {
				a.escribirJSON(o)
			}
			return 0
		}
		fmt.Fprintln(a.sal, "nubeiro · opciones")
		var filas []plano.Fila
		for _, apartado := range hogar.Apartados {
			filas = append(filas, plano.Fila{Apartado: apartado})
			for _, o := range ops {
				if o.Apartado == apartado {
					filas = append(filas, filaOpcion(o))
				}
			}
		}
		plano.Escribir(a.sal, filas)
		fmt.Fprintln(a.sal, "cambia una: nubeiro opciones <clave> <dato>")
		return 0
	case 1:
		o, ok := h.Opcion(sueltos[0])
		if !ok {
			return a.opcionNoVale(h.SinOpcion(sueltos[0]))
		}
		return a.enseñarOpcion(o, *comoJSON)
	}
	o, err := hogar.CambiarOpcion(a.rutas, sueltos[0], sueltos[1])
	if err != nil {
		return a.opcionNoVale(err)
	}
	return a.enseñarOpcion(o, *comoJSON)
}

func filaOpcion(o hogar.Opcion) plano.Fila {
	dato := o.Dato
	if dato == "" {
		dato = `""`
	}
	return plano.Fila{Marca: plano.Ok, Clave: o.Clave, Valor: dato, Origen: o.Origen}
}

func (a *app) enseñarOpcion(o hogar.Opcion, comoJSON bool) int {
	if comoJSON {
		a.escribirJSON(o)
		return 0
	}
	plano.Escribir(a.sal, []plano.Fila{filaOpcion(o)})
	return 0
}

// opcionNoVale pinta el fallo de una opción que no existe o de un dato que
// no se puede guardar: es la orden la que no se entiende, así que sale con 2.
func (a *app) opcionNoVale(err error) int {
	var nv *hogar.NoVale
	if !errors.As(err, &nv) {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	if nv.Desconocida {
		return a.fallo(2, "OPCION_DESCONOCIDA", "opción", nv.Clave, "reason", nv.Razon)
	}
	return a.fallo(2, "OPCION_NO_VALE", "opción", nv.Clave, "dato", nv.Dato, "reason", nv.Razon)
}
