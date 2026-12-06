// Package catalogo lleva dentro del ejecutable los archivos que trae nubeiro:
// una carpeta por proveedor con su proveedor.yaml, recetas, piezas, tipos de
// recurso y tarifas (ADR 0003). Los de ~/.config/nubeiro tienen preferencia.
package catalogo

import "embed"

//go:embed aws
var FS embed.FS

// Plantillas de perfil.yaml y preferencias.yaml, que se escriben en
// ~/.config/nubeiro la primera vez. En el perfil, «{usuario}» se cambia por
// el usuario del sistema.
var (
	//go:embed perfil.yaml
	PlantillaPerfil []byte
	//go:embed preferencias.yaml
	PlantillaPreferencias []byte
)

// MotoresIA son los motores de ia de serie: los programas con los que
// nubeiro pregunta y las órdenes de cada uno. Uno propio con el mismo nombre
// en ~/.config/nubeiro/ia.yaml gana.
//
//go:embed ia.yaml
var MotoresIA []byte
