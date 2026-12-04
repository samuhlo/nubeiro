// =============================================================================
// [FLOW] ENTRADA
// nubeiro y sus subórdenes, con flag de la librería estándar y el reparto a
// mano, como n_ein. Cada subórden vive en su propio fichero de este paquete.
// =============================================================================

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"nubeiro/catalogo"
	"nubeiro/internal/archivo"
	"nubeiro/internal/doctor"
	"nubeiro/internal/hogar"
	"nubeiro/internal/orden"
	"nubeiro/internal/plano"
)

const version = "0.1.0"

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// ejecutar reparte a la subórden y devuelve el código de salida:
// 0 bien, 1 algo de lo mirado o hecho está mal, 2 la orden no se entiende.
func ejecutar(args []string, sal, errs io.Writer) int {
	if len(args) == 0 {
		return ayuda(sal)
	}
	switch args[0] {
	case "version", "-version", "--version":
		fmt.Fprintln(sal, "nubeiro "+version)
		return 0
	case "ayuda", "-h", "-help", "--help":
		return ayuda(sal)
	case "doctor":
		return ordenDoctor(sal)
	}
	fmt.Fprintln(errs, plano.LineaError(plano.Error{
		Codigo: "ORDEN_DESCONOCIDA",
		Campos: [][2]string{{"orden", args[0]}, {"reason", "mira «nubeiro ayuda»"}},
	}))
	return 2
}

func ayuda(sal io.Writer) int {
	fmt.Fprint(sal, `nubeiro `+version+` · el que lleva las nubes

  nubeiro doctor     programa de cada nube y su versión, reloj, carpetas
  nubeiro version    la versión de nubeiro
  nubeiro ayuda      esto
`)
	return 0
}

func ordenDoctor(sal io.Writer) int {
	provs, err := archivo.LeerProveedores(catalogo.FS)
	if err != nil {
		fmt.Fprintln(sal, plano.LineaError(plano.Error{
			Codigo: "CATALOGO_ROTO",
			Campos: [][2]string{{"reason", err.Error()}},
		}))
		return 1
	}
	home, _ := os.UserHomeDir()
	filas := doctor.Comprobar(context.Background(), doctor.Entorno{
		Lanzador:    orden.Sistema{},
		Proveedores: provs,
		Rutas:       hogar.RutasDelSistema(),
		Home:        home,
		Ahora:       time.Now(),
	})

	fmt.Fprintln(sal, "nubeiro · doctor · "+version)
	salida := make([]plano.Fila, len(filas))
	for i, f := range filas {
		salida[i] = filaPlana(f)
	}
	plano.Escribir(sal, salida)
	if doctor.HayFallos(filas) {
		return 1
	}
	return 0
}

func filaPlana(f doctor.Fila) plano.Fila {
	switch f.Estado {
	case doctor.Mal:
		return plano.Fila{Error: &plano.Error{
			Codigo: f.Codigo,
			Campos: [][2]string{{"comprobación", f.Clave}, {"reason", f.Razon}},
		}}
	case doctor.Desconocido:
		return plano.Fila{Marca: plano.Nada, Clave: f.Clave, Valor: f.Valor, Origen: f.Origen}
	default:
		return plano.Fila{Marca: plano.Ok, Clave: f.Clave, Valor: f.Valor, Origen: f.Origen}
	}
}
