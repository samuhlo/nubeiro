// Package design lleva dentro del ejecutable el formato de los archivos de
// nubeiro (recetas.md): es lo que se le da al agente para que escriba una
// receta, y así es siempre el de esta versión.
package design

import _ "embed"

// Recetas es docs/design/recetas.md: el formato de recetas, piezas, tipos de
// recurso, tarifas y proveedores.
//
//go:embed recetas.md
var Recetas string
