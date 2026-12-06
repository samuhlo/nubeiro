package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"strconv"

	"github.com/samuhlo/nubeiro/internal/explorar"
)

// llega mira por qué no se llega a un recurso: lo busca por su nombre o su
// id y pasa las comprobaciones de la pieza que su tipo de recurso señala
// («llega» en su archivo). Solo lee.
//
//	nubeiro llega <máquina o balanceador> [--puerto n] [--ordenes] [--json]
func (a *app) llega(args []string) int {
	fs := flag.NewFlagSet("llega", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	puerto := fs.Int("puerto", 0, "puerto")
	region := fs.String("region", "", "región")
	contextoF := fs.String("contexto", "", "contexto")
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	comoJSON := fs.Bool("json", false, "una línea json por comprobación")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "FALTA_RECURSO", "reason", "di a qué: nubeiro llega <máquina o balanceador> [--puerto n]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	x, _, err := a.explorador(h, *contextoF, *region)
	if err != nil {
		return a.informar(err)
	}
	tipo, e, err := x.Hallar(context.Background(), sueltos[0], func(t string) bool { return x.Nube.Recursos[t].Valor.Llega != "" })
	var sin *explorar.ErrSinAcceso
	var varios *explorar.ErrVarios
	switch {
	case errors.As(err, &sin):
		return a.fallo(1, "NO_EXISTE", "recurso", sueltos[0], "reason", "no hay ninguna máquina ni balanceador «"+sueltos[0]+"»; mira «nubeiro ver»")
	case errors.As(err, &varios):
		return a.fallo(1, "VARIAS", "recurso", sueltos[0], "reason", varios.Error()+"; di cuál por su id")
	case err != nil:
		return a.fallo(1, "NO_SE_PUEDE_MIRAR", "reason", err.Error())
	}
	nombre := x.Nube.Recursos[tipo].Valor.Llega
	pz, ok := x.Nube.BuscarPieza(nombre)
	if !ok {
		return a.fallo(1, "CATALOGO_ROTO", "reason", "el tipo «"+tipo+"» señala la pieza «"+nombre+"», que no existe")
	}
	// El recurso va al valor de la pieza que es de su tipo.
	campo := ""
	for _, k := range pz.Valor.Valores.Claves {
		if v := pz.Valor.Valores.Mapa[k]; v.Tipo == "recurso" && v.De.Texto == tipo {
			campo = k
			break
		}
	}
	if campo == "" {
		return a.fallo(1, "CATALOGO_ROTO", "reason", "la pieza «"+nombre+"» no tiene un valor para un recurso de tipo «"+tipo+"»")
	}
	orden := []string{nombre, "--valor", campo + "=" + e.ID}
	if *puerto != 0 {
		orden = append(orden, "--valor", "puerto="+strconv.Itoa(*puerto))
	}
	for opcion, puesta := range map[string]bool{"--ordenes": *ordenes, "--json": *comoJSON} {
		if puesta {
			orden = append(orden, opcion)
		}
	}
	if *region != "" {
		orden = append(orden, "--region", *region)
	}
	if *contextoF != "" {
		orden = append(orden, "--contexto", *contextoF)
	}
	return a.comprobar(orden)
}
