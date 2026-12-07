package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/pantalla"
)

// novedades enseña las notas de las versiones publicadas después de la que
// está en uso, de la más nueva a la más vieja; al día, las de la que está en
// uso. Es lo que la pantalla lanza con «n» cuando avisa de una versión nueva.
//
//	nubeiro novedades [--canal preview|estable] [--version v]
func (a *app) novedades(args []string) int {
	uso := "nubeiro novedades [--canal preview|estable] [--version 0.1.0]"
	fs := flag.NewFlagSet("novedades", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	canal := fs.String("canal", "", "preview o estable")
	pedida := fs.String("version", "", "una versión concreta")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) > 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", uso)
	}
	if *canal != "" && *pedida != "" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "--canal y --version no van juntos: una versión concreta no se elige por canal")
	}
	p := entrega.Peticion{Version: *pedida}
	if *canal != "" {
		if p.Canal, err = entrega.LeerCanal(*canal); err != nil {
			return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
		}
	}
	// La versión en uso es la instalada; sin instalador, la de este binario,
	// salvo que sea una construida en casa: esa no es ninguna de las publicadas.
	enUso := version
	if pantalla.VersionCorta(version) != version {
		enUso = ""
	}
	if e, hay, err := a.entrega.Estado(); err == nil && hay {
		enUso = e.Version
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancelar()
	notas, posteriores, err := a.entrega.Novedades(ctx, p, enUso)
	if err != nil {
		return a.falloEntrega(err)
	}

	titulo := notas[0].Version
	switch {
	case posteriores:
		titulo = enUso + " → " + titulo
	case *pedida == "" && titulo == enUso:
		titulo += " · al día"
	}
	fmt.Fprintf(a.sal, "nubeiro · novedades · %s\n", titulo)
	for _, n := range notas {
		fmt.Fprintf(a.sal, "\n// %s\n\n%s\n", n.Version, cuerpoDeNotas(n))
	}
	return 0
}

// cuerpoDeNotas son las notas de una versión sin su línea de título, que ya
// va en la cabecera; sin notas, dónde leerlas.
func cuerpoDeNotas(n entrega.Nota) string {
	texto := strings.TrimSpace(strings.ReplaceAll(n.Texto, "\r\n", "\n"))
	if primera, resto, _ := strings.Cut(texto, "\n"); strings.HasPrefix(primera, "# ") {
		texto = strings.TrimSpace(resto)
	}
	if texto == "" {
		return "notas no disponibles: https://github.com/" + repositorio + "/releases/tag/v" + n.Version
	}
	return texto
}
