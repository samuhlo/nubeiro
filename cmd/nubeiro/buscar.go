package main

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// buscar busca en recetas, acciones y tipos de recurso a la vez, con las
// palabras del catálogo o con las de la consola del proveedor.
//
//	nubeiro buscar <texto…> [--json]
func (a *app) buscar(args []string) int {
	fs := flag.NewFlagSet("buscar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	comoJSON := fs.Bool("json", false, "una línea json por cosa")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) == 0 {
		return a.fallo(2, "FALTA_TEXTO", "reason", "di qué buscas: nubeiro buscar <texto> (vale «target group» y vale «grupo de destino»)")
	}
	buscado := strings.Join(sueltos, " ")
	type hallado struct{ tipo, nombre, titulo, lanzar string }
	var hallados []hallado
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		servicios := func(c *archivo.Cabecera, sobre string) string {
			return strings.Join(n.TitulosDeServicios(n.ServiciosDe(c, sobre)), " ")
		}
		for _, k := range ordenadas(n.Recetas) {
			r := n.Recetas[k].Valor
			// Una receta también es lo que hacen sus pasos: la que usa la
			// pieza «crear un grupo de destino» sale al buscarlo.
			texto := []string{k, r.Titulo, r.Resumen, r.Describe, r.Origen, servicios(&r.Cabecera, "")}
			for _, p := range r.Pasos {
				texto = append(texto, p.Titulo)
				if pz, ok := n.BuscarPieza(p.Usa); ok && p.Usa != "" {
					texto = append(texto, pz.Valor.Titulo)
				}
			}
			if !n.Proveedor.Coincide(strings.Join(texto, " · "), buscado) {
				continue
			}
			lanzar := "nubeiro receta " + k
			if ejecucion.SoloCalcula(r) {
				lanzar = "nubeiro coste " + nombreCorto(k)
			}
			hallados = append(hallados, hallado{"receta", k, r.Titulo, lanzar})
		}
		for _, k := range ordenadas(n.Piezas) {
			pz := n.Piezas[k].Valor
			if n.Proveedor.Coincide(strings.Join([]string{k, pz.Titulo, pz.Resumen, pz.Describe, servicios(&pz.Cabecera, pz.Sobre)}, " "), buscado) {
				hallados = append(hallados, hallado{"pieza", k, pz.Titulo, "nubeiro pieza " + k})
			}
		}
		for _, k := range ordenadas(n.Recursos) {
			r := n.Recursos[k].Valor
			if n.Proveedor.Coincide(strings.Join([]string{k, r.Titulo, r.Plural, r.QueEs}, " "), buscado) {
				hallados = append(hallados, hallado{"tipo_recurso", k, r.Titulo, "nubeiro ver " + k})
			}
		}
	}
	if *comoJSON {
		for _, h := range hallados {
			a.escribirJSON(map[string]string{"tipo": h.tipo, "nombre": h.nombre, "titulo": h.titulo, "lanzar": h.lanzar})
		}
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · buscar · "+buscado)
	if len(hallados) == 0 {
		fmt.Fprintln(a.sal, "  nada: ni recetas, ni acciones, ni tipos de recurso; para una orden suelta, «nubeiro orden -- aws …»")
		return 0
	}
	apartados := map[string]string{"receta": "recetas", "pieza": "acciones", "tipo_recurso": "tipos de recurso"}
	sort.SliceStable(hallados, func(i, j int) bool {
		orden := map[string]int{"receta": 0, "pieza": 1, "tipo_recurso": 2}
		return orden[hallados[i].tipo] < orden[hallados[j].tipo]
	})
	var filas [][]string
	tipo := ""
	for _, h := range hallados {
		if h.tipo != tipo {
			tipo = h.tipo
			filas = append(filas, []string{"", apartados[tipo]})
		}
		filas = append(filas, []string{"", h.nombre, h.titulo, h.lanzar})
	}
	plano.Tabla(a.sal, filas)
	return 0
}
