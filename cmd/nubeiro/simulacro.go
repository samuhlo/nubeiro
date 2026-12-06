package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] SIMULACROS
// nubeiro simulacros · simulacro <nombre> [--corregir|--solucion]
// Enunciados para practicar sin instrucciones. El enunciado no dice cómo; lo
// corrige la receta que lo resolvería, sobre lo que haya en la cuenta.
// =============================================================================

// simulacros lista los simulacros.
func (a *app) simulacros(args []string) int {
	if len(args) > 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro simulacros")
	}
	cat := a.catalogo()
	fmt.Fprintln(a.sal, "nubeiro · simulacros")
	var filas [][]string
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, k := range ordenadas(n.Simulacros) {
			e := n.Simulacros[k]
			filas = append(filas, []string{"", k, e.Valor.Titulo, e.Valor.Tiempo, e.Valor.Origen, "[" + e.Fuente + "]"})
		}
	}
	if len(filas) == 0 {
		fmt.Fprintln(a.sal, "  ninguno")
		return 0
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// simulacro enseña un enunciado, lo corrige o enseña su solución.
//
//	nubeiro simulacro <nombre> [--corregir [--json] [--ordenes]] [--solucion]
func (a *app) simulacro(args []string) int {
	fs := flag.NewFlagSet("simulacro", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	corregir := fs.Bool("corregir", false, "pasa las comprobaciones sobre lo montado")
	solucion := fs.Bool("solucion", false, "enseña cómo lo haría nubeiro")
	comoJSON := fs.Bool("json", false, "al corregir, una línea json por comprobación")
	ordenes := fs.Bool("ordenes", false, "al corregir, enseña las órdenes")
	region := fs.String("region", "", "región")
	contextoF := fs.String("contexto", "", "contexto")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 || (*corregir && *solucion) {
		return a.fallo(2, "FALTA_SIMULACRO", "reason", "di cuál: nubeiro simulacro <nombre> [--corregir|--solucion]; mira «nubeiro simulacros»")
	}
	var s archivo.Simulacro
	hallado := false
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		if e, ok := cat.Nubes[prov].Simulacros[sueltos[0]]; ok {
			s, hallado = e.Valor, true
		}
	}
	if !hallado {
		return a.fallo(1, "NO_EXISTE", "simulacro", sueltos[0], "reason", "no hay ningún simulacro «"+sueltos[0]+"»; mira «nubeiro simulacros»")
	}
	// Los valores del simulacro son los de su receta: con ellos se corrige y
	// con ellos se enseña la solución.
	var suyos []string
	if s.Variante != "" {
		suyos = append(suyos, "--variante", s.Variante)
	}
	for _, k := range s.Valores.Claves {
		d := s.Valores.Mapa[k]
		texto := d.Texto
		if d.EsLista {
			texto = strings.Join(d.Lista, ",")
		}
		suyos = append(suyos, "--valor", k+"="+texto)
	}
	donde := []string{}
	if *region != "" {
		donde = append(donde, "--region", *region)
	}
	if *contextoF != "" {
		donde = append(donde, "--contexto", *contextoF)
	}

	switch {
	case *corregir:
		orden := append(append([]string{s.Receta}, suyos...), donde...)
		if *comoJSON {
			orden = append(orden, "--json")
		}
		if *ordenes {
			orden = append(orden, "--ordenes")
		}
		return a.comprobar(orden)
	case *solucion:
		codigo := a.recetaEjecutar(append(append([]string{s.Receta}, suyos...), append(donde, "--en-seco")...))
		if codigo == 0 {
			fmt.Fprintln(a.sal, "para que lo monte nubeiro: nubeiro receta "+s.Receta+" "+strings.Join(citarTodos(suyos), " "))
		}
		return codigo
	}
	cab := "nubeiro · simulacro · " + s.Titulo
	if s.Tiempo != "" {
		cab += " · " + s.Tiempo
	}
	fmt.Fprintln(a.sal, cab)
	fmt.Fprintln(a.sal)
	fmt.Fprintln(a.sal, strings.TrimRight(s.Enunciado, "\n"))
	fmt.Fprintln(a.sal)
	fmt.Fprintln(a.sal, "móntalo como quieras: en la consola, con aws o con nubeiro")
	fmt.Fprintln(a.sal, "corrígelo:   nubeiro simulacro "+s.Nombre+" --corregir")
	fmt.Fprintln(a.sal, "la solución: nubeiro simulacro "+s.Nombre+" --solucion")
	return 0
}

// citarTodos escribe unos argumentos para copiarlos a la terminal.
func citarTodos(args []string) []string {
	out := make([]string, len(args))
	for i, x := range args {
		out[i] = x
		if strings.ContainsAny(x, " \t'\"$`\\*?[]{}()<>|&;") {
			out[i] = "'" + strings.ReplaceAll(x, "'", `'\''`) + "'"
		}
	}
	return out
}
