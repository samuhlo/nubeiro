// =============================================================================
// [DATA] PROVEEDOR
// Una nube vista por nubeiro: su programa oficial, cómo se sabe su versión,
// quién eres en ella y dónde está su consola (ADR 0005). Cada carpeta de primer
// nivel con un proveedor.yaml es un proveedor.
// =============================================================================

package archivo

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
)

// Proveedor es el contenido de proveedor.yaml.
type Proveedor struct {
	Proveedor     string        `yaml:"proveedor"`
	Programa      string        `yaml:"programa"`
	VersionMinima string        `yaml:"version_minima"`
	Version       VersionOrden  `yaml:"version"`
	QuienSoy      QuienSoyOrden `yaml:"quien_soy"`
	Consola       string        `yaml:"consola"`
	Anade         Anade         `yaml:"anade"`
	Errores       Errores       `yaml:"errores"`
}

// Anade es lo que nubeiro pone al final de cada orden del programa: el perfil
// y la región del contexto (o la del paso) y lo que va siempre. En Perfil y
// Region, «{perfil}» y «{region}» se cambian por los suyos; si no hay perfil o
// región, esas opciones no se ponen.
type Anade struct {
	Perfil  []string `yaml:"perfil"`
	Region  []string `yaml:"region"`
	Siempre []string `yaml:"siempre"`
}

// Errores dice cómo leer los fallos del programa.
type Errores struct {
	// Forma es una expresión regular sobre el texto de error; sus grupos son
	// código, operación y mensaje.
	Forma string `yaml:"forma"`
	// Textos reconoce fallos que no traen código y les pone uno.
	Textos []TextoError `yaml:"textos"`
	// Caducada son los códigos que quieren decir que la sesión se acabó.
	Caducada []string `yaml:"caducada"`
	// Claros dice en castellano qué quiere decir cada código.
	Claros map[string]string `yaml:"claros"`
}

// TextoError: si el error contiene ese texto, tiene ese código.
type TextoError struct {
	Contiene string `yaml:"contiene"`
	Codigo   string `yaml:"codigo"`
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
		if err := Decodificar(datos, &p); err != nil {
			return nil, fmt.Errorf("%s: %w", ruta, err)
		}
		provs = append(provs, p)
	}
	sort.Slice(provs, func(i, j int) bool { return provs[i].Proveedor < provs[j].Proveedor })
	return provs, nil
}
