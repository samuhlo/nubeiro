package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/samuhlo/nubeiro/internal/plano"
)

// piezas lista las piezas: cada una es una operación suelta y, si dice
// «sobre», una acción del explorador sobre ese tipo de recurso.
func (a *app) piezas() int {
	cat := a.catalogo()
	var filas [][]string
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		var nombres []string
		for k := range n.Piezas {
			nombres = append(nombres, k)
		}
		sort.Strings(nombres)
		for _, k := range nombres {
			p := n.Piezas[k]
			sobre := ""
			if p.Valor.Sobre != "" {
				sobre = "sobre " + p.Valor.Sobre
			}
			filas = append(filas, []string{"", k, p.Valor.Titulo, sobre, "[" + p.Fuente + "]"})
		}
	}
	fmt.Fprintln(a.sal, "nubeiro · piezas")
	if len(filas) == 0 {
		fmt.Fprintln(a.sal, "  ninguna")
		return 0
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// etiquetar pone o quita una etiqueta a un recurso.
//
//	nubeiro etiquetar <tipo> <id> clave=valor
//	nubeiro etiquetar <tipo> <id> -clave
func (a *app) etiquetar(args []string) int {
	fs := flag.NewFlagSet("etiquetar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 3 {
		// MOTIVO -> «-clave» se parece a una opción: si flag se la come, se
		// mira en los argumentos tal cual.
		if len(args) == 3 && strings.HasPrefix(args[2], "-") {
			sueltos = args
		} else {
			return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro etiquetar <tipo> <id> clave=valor  (o -clave para quitarla)")
		}
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	x, _, err := a.explorador(h, "", *region)
	if err != nil {
		return a.informar(err)
	}
	tipo, err := a.tipoDe(x.Nube, sueltos[0])
	if err != nil {
		return a.informar(err)
	}
	id, etiqueta := sueltos[1], sueltos[2]
	ctx := context.Background()
	if clave, ok := strings.CutPrefix(etiqueta, "-"); ok {
		if err := x.Desetiquetar(ctx, tipo, id, clave); err != nil {
			return a.fallo(1, "ETIQUETA_FALLA", "reason", err.Error())
		}
		fmt.Fprintln(a.sal, "[ok]   etiqueta   quitada «"+clave+"» · "+id)
		return 0
	}
	clave, valor, ok := strings.Cut(etiqueta, "=")
	if !ok || clave == "" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "la etiqueta se escribe clave=valor")
	}
	if err := x.Etiquetar(ctx, tipo, id, clave, valor); err != nil {
		return a.fallo(1, "ETIQUETA_FALLA", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "[ok]   etiqueta   "+clave+"="+valor+" · "+id)
	return 0
}

// borrar borra un recurso tras escribir su nombre (o su id si no tiene),
// avisando antes de lo que lo usa.
//
//	nubeiro borrar <tipo> <id> [--confirmar <nombre>]
func (a *app) borrar(args []string) int {
	fs := flag.NewFlagSet("borrar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región")
	confirmar := fs.String("confirmar", "", "el nombre del recurso")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 2 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro borrar <tipo> <id> [--confirmar <nombre>]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	x, _, err := a.explorador(h, "", *region)
	if err != nil {
		return a.informar(err)
	}
	tipo, err := a.tipoDe(x.Nube, sueltos[0])
	if err != nil {
		return a.informar(err)
	}
	id := sueltos[1]
	ctx := context.Background()
	d, err := x.Ver(ctx, tipo, id)
	if err != nil {
		return a.fallo(1, "NO_SE_PUEDE_MIRAR", "tipo", tipo, "id", id, "reason", err.Error())
	}
	nombre := d.Nombre
	if nombre == "" {
		nombre = id
	}
	if usan := x.QuienLoUsa(ctx, tipo, id); len(usan) > 0 {
		fmt.Fprintln(a.sal, "lo usan: "+strings.Join(usan, " · "))
	}
	conf := *confirmar
	if conf == "" {
		fmt.Fprintf(a.sal, "escribe %s para borrar: ", nombre)
		conf, _ = a.leerLinea()
	}
	if strings.TrimSpace(conf) != nombre {
		return a.fallo(1, "SIN_CONFIRMAR", "recurso", nombre, "reason", "no se ha escrito «"+nombre+"»; no se borra nada")
	}
	if err := x.Borrar(ctx, tipo, id); err != nil {
		return a.fallo(1, "BORRAR_FALLA", "recurso", nombre, "reason", err.Error())
	}
	titulo := tipo
	if e, ok := x.Nube.BuscarRecurso(tipo); ok {
		titulo = e.Valor.Titulo
	}
	fmt.Fprintln(a.sal, "[ok]   borrado   "+titulo+" "+nombre)
	return 0
}
