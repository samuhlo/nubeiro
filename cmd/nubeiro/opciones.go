package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] OPCIONES
// nubeiro opciones [<clave> [<dato>|--quitar|--renombrar <nombre>]]
// Lo que hay en perfil.yaml y en preferencias.yaml, por apartados, y cambiar,
// quitar o renombrar una clave sin abrir el archivo: solo se tocan sus líneas.
// =============================================================================

func (a *app) opciones(args []string) int {
	fs := flag.NewFlagSet("opciones", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	comoJSON := fs.Bool("json", false, "una línea json por opción")
	quitar := fs.Bool("quitar", false, "borra la clave")
	renombrar := fs.String("renombrar", "", "nombre nuevo de una etiqueta o de un patrón")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) > 2 || ((*quitar || *renombrar != "") && (len(sueltos) != 1 || (*quitar && *renombrar != ""))) {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro opciones [<clave> [<dato>|--quitar|--renombrar <nombre>]] [--json]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	switch {
	case *quitar:
		if err := hogar.QuitarOpcion(a.rutas, sueltos[0]); err != nil {
			return a.opcionNoVale(err)
		}
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: sueltos[0], Valor: "quitada"}})
		return 0
	case *renombrar != "":
		o, err := hogar.RenombrarOpcion(a.rutas, sueltos[0], *renombrar)
		if err != nil {
			return a.opcionNoVale(err)
		}
		return a.enseñarOpcion(o, *comoJSON)
	case len(sueltos) == 0:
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
	case len(sueltos) == 1:
		o, ok := h.Opcion(sueltos[0])
		if !ok {
			return a.opcionNoVale(h.SinOpcion(sueltos[0]))
		}
		return a.enseñarOpcion(o, *comoJSON)
	}
	o, err := a.cambiarOpcion(sueltos[0], sueltos[1])
	if err != nil {
		return a.opcionNoVale(err)
	}
	return a.enseñarOpcion(o, *comoJSON)
}

// cambiarOpcion cambia una opción desde cualquier sitio (la orden, la
// pantalla). Las de ia se miran antes contra los motores, que el hogar no
// conoce.
func (a *app) cambiarOpcion(clave, dato string) (hogar.Opcion, error) {
	if !strings.HasPrefix(clave, "ia.") {
		return hogar.CambiarOpcion(a.rutas, clave, dato)
	}
	dato, err := a.prepararIA(clave, dato)
	if err != nil {
		return hogar.Opcion{}, err
	}
	antes := hogar.Preferencias{}
	if clave == "ia.motor" {
		if antes, err = hogar.LeerPreferencias(a.rutas); err != nil {
			return hogar.Opcion{}, err
		}
	}
	o, err := hogar.CambiarOpcion(a.rutas, clave, dato)
	if err != nil || clave != "ia.motor" || antes.IA.Motor == dato {
		return o, err
	}
	// MOTIVO -> El modelo es de su motor: al cambiar de motor se quita, y el
	// esfuerzo se queda solo si el nuevo lo admite.
	if err := hogar.QuitarOpcion(a.rutas, "ia.modelo"); err != nil {
		return o, err
	}
	if ms, err := a.motoresIA(); err == nil && antes.IA.Esfuerzo != "" {
		if m, ok := ms.Motor(dato); !ok || esfuerzoVale(m, antes.IA.Esfuerzo) != nil {
			if err := hogar.QuitarOpcion(a.rutas, "ia.esfuerzo"); err != nil {
				return o, err
			}
		}
	}
	return o, nil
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
	var eo *errorOrden
	if errors.As(err, &eo) {
		return a.informar(err)
	}
	if !errors.As(err, &nv) {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	if nv.Desconocida {
		return a.fallo(2, "OPCION_DESCONOCIDA", "opción", nv.Clave, "reason", nv.Razon)
	}
	return a.fallo(2, "OPCION_NO_VALE", "opción", nv.Clave, "dato", nv.Dato, "reason", nv.Razon)
}
