package main

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// =============================================================================
// [FLOW] ORDEN LIBRE
// nubeiro orden -- aws <servicio> <operación> … lanza una orden de la nube
// tal cual, para lo que el catálogo no tiene. Queda como una ejecución más:
// apuntada, dentro del encargo abierto y, si se dice cómo, deshecha al limpiar.
// =============================================================================

// ordenLibre es el nombre de la pieza que se monta al vuelo para una orden
// libre; no está en el catálogo.
const ordenLibre = "orden-libre"

// orden lanza una orden de la nube escrita entera.
//
//	nubeiro orden [--deshace "aws …"]… [opciones de receta] -- aws <servicio> <operación> …
func (a *app) orden(args []string) int {
	antes, linea := cortarEn(args, "--")
	fs := flag.NewFlagSet("orden", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var deshace []string
	fs.Func("deshace", "orden que lo deshace", func(s string) error { deshace = append(deshace, s); return nil })
	// Lo demás son las opciones de una receta: se le pasan tal cual.
	var o opcionesEjecutar
	o.flags(fs)
	if _, err := leerOpciones(fs, antes); err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	if len(linea) == 0 {
		return a.fallo(2, "FALTA_ORDEN", "reason", "di qué orden, tras «--»: nubeiro orden [--deshace \"aws …\"] -- aws <servicio> <operación> …")
	}
	provs, err := a.proveedores()
	if err != nil || len(provs) == 0 {
		return a.fallo(1, "CATALOGO_ROTO", "reason", "no hay ningún proveedor")
	}
	programa := provs[0].Programa

	// MOTIVO -> Cada argumento viaja como un valor y no como texto de la
	// orden: así llega tal cual, con sus llaves y sus espacios (un JSON en
	// --tags), sin que nubeiro lo tome por una sustitución.
	pz := archivo.Pieza{Nombre: ordenLibre}
	pz.Titulo, pz.Proveedor = "orden libre", provs[0].Proveedor
	pz.Valores.Mapa = map[string]archivo.Valor{}
	var valores []string
	plantilla := func(prefijo string, palabras []string) (string, int) {
		if palabras[0] != programa {
			return "", a.fallo(2, "ORDEN_NO_VALE", "programa", palabras[0], "reason", "aquí solo se lanzan órdenes de "+programa)
		}
		partes := []string{programa}
		for i, x := range palabras[1:] {
			nombre := fmt.Sprintf("%s%d", prefijo, i+1)
			pz.Valores.Claves = append(pz.Valores.Claves, nombre)
			pz.Valores.Mapa[nombre] = archivo.Valor{Titulo: nombre, Avanzado: true}
			valores = append(valores, "--valor", nombre+"="+x)
			partes = append(partes, "{"+nombre+"}")
		}
		return strings.Join(partes, " "), 0
	}
	paso := archivo.Paso{ID: "orden", Titulo: strings.Join(linea[:min(3, len(linea))], " "),
		Explica: "Una orden lanzada tal cual, fuera de cualquier receta."}
	var codigo int
	if paso.Orden, codigo = plantilla("a", linea); codigo != 0 {
		return codigo
	}
	paso.Guarda = archivo.Ordenado[string]{Claves: []string{"respuesta"}, Mapa: map[string]string{"respuesta": "@"}}
	paso.Deshace = archivo.Lineas{"no"}
	for i, d := range deshace {
		palabras, err := orden.Partir(d)
		if err != nil || len(palabras) == 0 {
			return a.fallo(2, "OPCION_NO_VALE", "opción", "--deshace "+d, "reason", "no se entiende como una orden")
		}
		l, codigo := plantilla(fmt.Sprintf("d%d_", i+1), palabras)
		if codigo != 0 {
			return codigo
		}
		if i == 0 {
			paso.Deshace = nil
		}
		paso.Deshace = append(paso.Deshace, l)
	}
	pz.Pasos = []archivo.Paso{paso}
	a.piezaSuelta = &pz
	defer func() { a.piezaSuelta = nil }()

	// Sigue como cualquier pieza: lo que va a pasar, confirmar, ejecutar.
	var resto []string
	for i := 0; i < len(antes); i++ {
		if antes[i] == "--deshace" || antes[i] == "-deshace" {
			i++
			continue
		}
		if strings.HasPrefix(antes[i], "--deshace=") || strings.HasPrefix(antes[i], "-deshace=") {
			continue
		}
		resto = append(resto, antes[i])
	}
	return a.recetaEjecutar(append(append([]string{ordenLibre}, valores...), resto...))
}
