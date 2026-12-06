package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// contexto lista los contextos o cambia al que se diga.
//
//	nubeiro contexto
//	nubeiro contexto <nombre> [--real sí|no] [--region <región>]
func (a *app) contexto(args []string) int {
	fs := flag.NewFlagSet("contexto", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	real := fs.String("real", "", "sí o no")
	region := fs.String("region", "", "región del contexto")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	var esReal *archivo.SiNo
	if *real != "" {
		v, err := archivo.LeerSiNo(*real)
		if err != nil {
			return a.fallo(2, "OPCION_NO_VALE", "opción", "--real", "reason", err.Error())
		}
		esReal = &v
	}
	if len(sueltos) == 0 && (esReal != nil || *region != "") {
		return a.fallo(2, "OPCION_NO_VALE", "opción", "--real/--region", "reason", "di qué contexto: nubeiro contexto <nombre> …")
	}

	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	provs, err := a.proveedores()
	if err != nil {
		return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
	ruta := h.Rutas.ArchivoContextos()
	arch, err := contexto.LeerArchivo(ruta)
	if err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	ctx := context.Background()
	cs, err := contexto.Listar(ctx, a.lanzador, provs, arch, h.Perfil.Region)
	if err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}

	if len(sueltos) == 0 {
		return a.listarContextos(ctx, provs, arch, cs)
	}

	nombre := sueltos[0]
	if err := arch.Elegir(cs, nombre); err != nil {
		return a.fallo(1, "CONTEXTO_NO_EXISTE", "contexto", nombre, "reason", err.Error()+"; mira «nubeiro contexto»")
	}
	if esReal != nil || *region != "" {
		arch.Cambiar(cs, nombre, func(g *contexto.Guardado) {
			if esReal != nil {
				g.Real = *esReal
			}
			if *region != "" {
				g.Region = *region
			}
		})
	}
	if err := arch.Escribir(ruta); err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	elegido, _ := arch.ElActual(cs, "")
	if g, ok := arch.Contextos[nombre]; ok {
		elegido.Guardado = g
	}
	fmt.Fprintln(a.sal, "nubeiro · contexto · "+resumen(elegido, true))
	return 0
}

// listarContextos pinta un contexto por línea, con su sesión mirada a la vez.
func (a *app) listarContextos(ctx context.Context, provs []archivo.Proveedor, arch contexto.Archivo, cs []contexto.Contexto) int {
	actual, _ := arch.ElActual(cs, "")
	sesiones := make([]contexto.Sesion, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		p, err := proveedor(provs, c.Proveedor)
		if err != nil {
			sesiones[i] = contexto.Sesion{Motivo: err.Error()}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sesiones[i] = contexto.MirarSesion(ctx, a.lanzador, p, c, a.ahora())
		}()
	}
	wg.Wait()

	fmt.Fprintln(a.sal, "nubeiro · contexto")
	filas := make([][]string, len(cs))
	for i, c := range cs {
		marca := ""
		if c.Nombre == actual.Nombre {
			marca = "▸"
		}
		estado := sesiones[i].Texto()
		if c.SinPerfil {
			estado = "el perfil «" + c.Perfil + "» ya no existe"
		}
		filas[i] = []string{marca, c.Nombre, resumen(c, false), estado, "[" + c.Origen + "]"}
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// resumen es «clase · región · real»; con nombre, empieza por el nombre.
func resumen(c contexto.Contexto, conNombre bool) string {
	partes := []string{c.Clase, c.Region}
	if conNombre {
		partes = []string{c.Nombre, c.Region}
	}
	if c.Real {
		partes = append(partes, "real")
	}
	return strings.Join(partes, " · ")
}

func proveedor(provs []archivo.Proveedor, nombre string) (archivo.Proveedor, error) {
	for _, p := range provs {
		if p.Proveedor == nombre {
			return p, nil
		}
	}
	return archivo.Proveedor{}, errors.New("no hay proveedor «" + nombre + "»")
}
