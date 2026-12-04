// =============================================================================
// [DATA] PROVEEDOR
// Una nube vista por nubeiro: su programa oficial, cómo se sabe su versión,
// quién eres en ella y dónde está su consola (ADR 0005). Cada carpeta de primer
// nivel con un proveedor.yaml es un proveedor.
// =============================================================================

package archivo

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"

	"go.yaml.in/yaml/v3"
)

// Proveedor es el contenido de proveedor.yaml.
type Proveedor struct {
	Proveedor     string        `yaml:"proveedor"`
	Programa      string        `yaml:"programa"`
	VersionMinima string        `yaml:"version_minima"`
	Version       VersionOrden  `yaml:"version"`
	QuienSoy      QuienSoyOrden `yaml:"quien_soy"`
	Consola       string        `yaml:"consola"`
}

// VersionOrden dice cómo preguntar la versión del programa y dónde leerla en
// la respuesta: Patron es una expresión regular cuyo primer grupo es la versión.
type VersionOrden struct {
	Orden  string `yaml:"orden"`
	Patron string `yaml:"patron"`
}

// QuienSoyOrden dice qué orden contesta quién eres y en qué campos.
type QuienSoyOrden struct {
	Orden     string `yaml:"orden"`
	Cuenta    string `yaml:"cuenta"`
	Identidad string `yaml:"identidad"`
}

// LeerProveedores lee el proveedor.yaml de cada carpeta de primer nivel de
// fsys, en orden alfabético. Una carpeta sin proveedor.yaml no es un proveedor.
func LeerProveedores(fsys fs.FS) ([]Proveedor, error) {
	entradas, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	var provs []Proveedor
	for _, e := range entradas {
		if !e.IsDir() {
			continue
		}
		ruta := path.Join(e.Name(), "proveedor.yaml")
		datos, err := fs.ReadFile(fsys, ruta)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		var p Proveedor
		if err := decodificarEstricto(datos, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", ruta, err)
		}
		provs = append(provs, p)
	}
	sort.Slice(provs, func(i, j int) bool { return provs[i].Proveedor < provs[j].Proveedor })
	return provs, nil
}

// decodificarEstricto falla ante claves que el formato no conoce.
// BLINDAJE -> Una errata en una clave no se ignora en silencio.
func decodificarEstricto(datos []byte, destino any) error {
	dec := yaml.NewDecoder(bytes.NewReader(datos))
	dec.KnownFields(true)
	return dec.Decode(destino)
}
