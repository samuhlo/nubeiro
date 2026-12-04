// Package catalogo lleva dentro del ejecutable los archivos que trae nubeiro:
// una carpeta por proveedor con su proveedor.yaml, recetas, piezas, tipos de
// recurso y tarifas (ADR 0003). Los de ~/.config/nubeiro tienen preferencia.
package catalogo

import "embed"

//go:embed aws
var FS embed.FS
