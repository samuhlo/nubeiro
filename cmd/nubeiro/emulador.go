package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/emulador"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] EMULADOR
// nubeiro emulador [estado|arrancar|parar|vaciar]: el emulador de la nube en
// este equipo. Arrancar deja además su contexto al día (ADR 0008).
// =============================================================================

// emulador mira, arranca, para o vacía el emulador.
//
//	nubeiro emulador [estado]
//	nubeiro emulador arrancar [--reconstruir] [--ordenes] [--en-seco]
//	nubeiro emulador parar|vaciar [--ordenes] [--en-seco]
func (a *app) emulador(args []string) int {
	fs := flag.NewFlagSet("emulador", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	enSeco := fs.Bool("en-seco", false, "enseña lo que haría")
	reconstruir := fs.Bool("reconstruir", false, "construye la imagen otra vez")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	que := "estado"
	if len(sueltos) > 0 {
		que = sueltos[0]
	}
	if len(sueltos) > 1 || (que != "estado" && que != "arrancar" && que != "parar" && que != "vaciar") {
		return a.fallo(2, "ORDEN_NO_VALE", "reason", "nubeiro emulador [estado|arrancar|parar|vaciar]")
	}
	m, err := a.motorEmulador()
	if err != nil {
		return a.informar(err)
	}
	cabecera := "nubeiro · emulador"
	if que != "estado" {
		cabecera += " · " + que
	}
	fmt.Fprintln(a.sal, cabecera)

	if *enSeco {
		fmt.Fprintln(a.sal, "en seco · no se lanza nada")
		var plan []string
		if que == "parar" || que == "vaciar" {
			plan = append(plan, m.PlanParar()...)
		}
		if que == "arrancar" || que == "vaciar" {
			plan = append(plan, m.Plan()...)
		}
		for _, o := range plan {
			fmt.Fprintln(a.sal, "       $ "+o)
		}
		return 0
	}

	m.Avisar = func(p contexto.Paso) {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Esperando, Clave: p.Clave, Valor: p.Valor}})
	}
	ctx := context.Background()
	var pasos []contexto.Paso
	switch que {
	case "estado":
		pasos, err = m.Estado(ctx)
	case "parar":
		pasos, err = m.Parar(ctx)
	case "arrancar", "vaciar":
		if que == "vaciar" {
			pasos, err = m.Parar(ctx)
		}
		if err == nil {
			var mas []contexto.Paso
			var g contexto.Guardado
			mas, g, err = m.Arrancar(ctx, *reconstruir)
			pasos = append(pasos, mas...)
			if err == nil {
				err = a.guardarEmulador(m.Def.Contexto, g)
			}
		}
	}
	filas := make([]plano.Fila, len(pasos))
	for i, p := range pasos {
		filas[i] = filaDePaso(p, *ordenes)
		if p.Estado == contexto.PasoNota {
			filas[i].Marca = plano.Nada
		}
	}
	plano.Escribir(a.sal, filas)
	if err != nil {
		return a.informar(err)
	}
	if que == "arrancar" || que == "vaciar" {
		fmt.Fprintf(a.sal, "trabaja ahí con «nubeiro contexto %s», o añade «--contexto %s» a una orden\n", m.Def.Contexto, m.Def.Contexto)
	}
	return 0
}

// motorEmulador monta el motor del emulador del primer proveedor que lo tiene.
func (a *app) motorEmulador() (*emulador.Motor, error) {
	cat := a.catalogo()
	for _, nombre := range cat.Nombres() {
		n := cat.Nubes[nombre]
		if n.Emulador == nil {
			continue
		}
		if avisos := erroresDe(n.ValidarTodo(archivo.OpcionesValidar{}), n.Emulador.Ruta); len(avisos) > 0 {
			return nil, &errorOrden{1, "CATALOGO_ROTO", []string{"archivo", n.Emulador.Ruta, "reason", avisos[0]}}
		}
		libre := a.libre
		if libre == nil {
			libre = a.lanzador
		}
		eq := a.equipo()
		conocido := false
		if arch, err := contexto.LeerArchivo(a.rutas.ArchivoContextos()); err == nil {
			g, ok := arch.Contextos[n.Emulador.Valor.Contexto]
			conocido = ok && g.Perfil == n.Emulador.Valor.Contexto && g.Clase == n.Emulador.Valor.Clase
		}
		return &emulador.Motor{
			Conocido: conocido,
			Def:      n.Emulador.Valor, Proveedor: n.Proveedor,
			Lanzador: a.lanzador, Libre: libre, Equipo: eq,
			Hay:    a.tiene,
			Dormir: a.esperar,
			Ahora:  a.ahora,
			Leer:   os.ReadFile,
		}, nil
	}
	return nil, &errorOrden{1, "SIN_EMULADOR", []string{"reason", "el catálogo no tiene emulador de ninguna nube"}}
}

// erroresDe son los textos de los errores de un archivo.
func erroresDe(avisos []archivo.Aviso, ruta string) []string {
	var out []string
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError && av.Ruta == ruta {
			out = append(out, av.Texto)
		}
	}
	return out
}

// equipo es este equipo, visto por el emulador.
func (a *app) equipo() emulador.Equipo {
	eq := emulador.Equipo{Home: a.home, SO: a.so, Arq: a.arq, UID: a.uid, GID: a.gid}
	if eq.SO == "" {
		eq.SO, eq.Arq, eq.UID, eq.GID = runtime.GOOS, runtime.GOARCH, os.Getuid(), os.Getgid()
	}
	return eq
}

// esperar duerme, o hace como que duerme en las pruebas.
func (a *app) esperar(ctx context.Context, d time.Duration) error {
	if a.dormir != nil {
		return a.dormir(ctx, d)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// guardarEmulador deja el contexto del emulador en contextos.yaml. No lo
// elige: arrancar el emulador no cambia dónde se trabaja.
func (a *app) guardarEmulador(nombre string, g contexto.Guardado) error {
	if _, err := a.hogar(); err != nil {
		return &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	ruta := a.rutas.ArchivoContextos()
	arch, err := contexto.LeerArchivo(ruta)
	if err != nil {
		return &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	if arch.Contextos == nil {
		arch.Contextos = map[string]contexto.Guardado{}
	}
	arch.Contextos[nombre] = g
	if err := arch.Escribir(ruta); err != nil {
		return &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	return nil
}

// falloEmulador pasa un fallo del motor a la línea [ERR].
func falloEmulador(err error) (*errorOrden, bool) {
	var f *emulador.Fallo
	if !errors.As(err, &f) {
		return nil, false
	}
	return &errorOrden{1, f.Codigo, []string{f.Clave, f.Valor, "reason", f.Razon}}, true
}

// doctorEmulador es la fila del emulador en doctor. Solo la hay si existe un
// contexto de emulador: quien no lo usa no necesita docker.
func (a *app) doctorEmulador(ctx context.Context) (doctor.Fila, bool) {
	m, err := a.motorEmulador()
	if err != nil {
		return doctor.Fila{}, false
	}
	arch, err := contexto.LeerArchivo(a.rutas.ArchivoContextos())
	if err != nil {
		return doctor.Fila{}, false
	}
	if g, ok := arch.Contextos[m.Def.Contexto]; !ok || g.Clase != m.Def.Clase {
		return doctor.Fila{}, false
	}
	fila := doctor.Fila{Clave: "emulador", Origen: m.Def.Programas[0]}
	valor, err := m.Doctor(ctx)
	var f *emulador.Fallo
	switch {
	case errors.As(err, &f):
		fila.Estado, fila.Codigo, fila.Razon = doctor.Mal, f.Codigo, f.Razon
	case err != nil:
		fila.Estado, fila.Codigo, fila.Razon = doctor.Mal, "EMULADOR_NO_SE_MIRA", err.Error()
	default:
		fila.Valor = valor
	}
	return fila, true
}
