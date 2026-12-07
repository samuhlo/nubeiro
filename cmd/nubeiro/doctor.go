package main

import (
	"context"
	"fmt"

	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/pantalla"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// doctor mira si el equipo está listo. Solo mira: no crea el hogar.
func (a *app) doctor() int {
	filas, err := a.filasDoctor()
	if err != nil {
		return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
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

// filasDoctor es lo que mira el doctor, fila a fila, sin escribirlo.
func (a *app) filasDoctor() ([]doctor.Fila, error) {
	provs, err := a.proveedores()
	if err != nil {
		return nil, err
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
	return append(filas, a.doctorVersiones()...), nil
}

// doctorVersiones es la fila del doctor sobre las versiones del canal: si hay
// una más nueva y cómo ponerla. Usa lo que la pantalla apuntó si aún vale y,
// si no, pregunta al canal esperando poco. Sin instalación del instalador no
// hay nada que decir; que haya versión nueva no es un fallo.
// GUARD -> El doctor solo mira: lo que pregunta no lo apunta. El instalador
// lo lanza al terminar, y no toca nada de quien usa nubeiro.
func (a *app) doctorVersiones() []doctor.Fila {
	n := a.mirarNovedadCon(pantalla.SiHaceFalta, false)
	if n.Texto == "" {
		return nil
	}
	f := doctor.Fila{Estado: doctor.Desconocido, Clave: "actualizaciones", Valor: n.Texto, Origen: "canal " + n.Canal}
	switch {
	case n.Hay:
		f.Valor += " · ponla con: nubeiro actualizar"
	case n.Sabe:
		f.Estado = doctor.Bien
	}
	return []doctor.Fila{f}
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
