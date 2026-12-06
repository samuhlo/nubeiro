package main

import (
	"context"
	"fmt"

	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// doctor mira si el equipo está listo. Solo mira: no crea el hogar.
func (a *app) doctor() int {
	provs, err := a.proveedores()
	if err != nil {
		return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
	filas := doctor.Comprobar(context.Background(), doctor.Entorno{
		Lanzador:    a.lanzador,
		Proveedores: provs,
		Rutas:       a.rutas,
		Home:        a.home,
		Ahora:       a.ahora(),
	})
	if fila, hay := a.doctorEmulador(context.Background()); hay {
		filas = append(filas, fila)
	}

	filas = append(filas, a.doctorIA()...)

	fmt.Fprintln(a.sal, "nubeiro · doctor · "+version)
	salida := make([]plano.Fila, len(filas))
	for i, f := range filas {
		salida[i] = filaPlana(f)
	}
	plano.Escribir(a.sal, salida)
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
