// =============================================================================
// [DATA] ENCARGOS
// Un encargo junta las ejecuciones de un mismo ejercicio: lo que se lanza
// mientras está abierto queda dentro, con sus etiquetas, y se comprueba, se
// exporta o se limpia entero. Cada ejecución sigue siendo la que era: el
// encargo solo guarda su nombre en ella.
// =============================================================================

package encargo

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Etiqueta es una etiqueta que el encargo pone a todo lo que se crea dentro.
type Etiqueta struct {
	Clave string `json:"clave"`
	Valor string `json:"valor"`
}

// Encargo es lo que se guarda de un encargo.
type Encargo struct {
	Nombre    string     `json:"nombre"`
	Creado    time.Time  `json:"creado"`
	Etiquetas []Etiqueta `json:"etiquetas,omitempty"`
	// Identidad, si no está vacía, es la identidad que usa lo que se lance
	// con el encargo abierto, sea cual sea la que esté en uso.
	Identidad string `json:"identidad,omitempty"`
}

// Almacen son los encargos de una carpeta de estado.
type Almacen struct{ Dir string }

var reNombre = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// NombreVale dice si un nombre sirve: minúsculas, cifras y guiones.
func NombreVale(nombre string) bool { return reNombre.MatchString(nombre) }

func (a Almacen) ruta(nombre string) string { return filepath.Join(a.Dir, nombre+".json") }
func (a Almacen) rutaAbierto() string       { return filepath.Join(a.Dir, ".abierto") }

// Leer da un encargo; ok es false si no existe.
func (a Almacen) Leer(nombre string) (e Encargo, ok bool, err error) {
	datos, err := os.ReadFile(a.ruta(nombre))
	if errors.Is(err, fs.ErrNotExist) {
		return e, false, nil
	}
	if err != nil {
		return e, false, err
	}
	return e, true, json.Unmarshal(datos, &e)
}

// Guardar escribe un encargo.
func (a Almacen) Guardar(e Encargo) error {
	if err := os.MkdirAll(a.Dir, 0o700); err != nil {
		return err
	}
	datos, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(a.ruta(e.Nombre), append(datos, '\n'), 0o600)
}

// Todos lista los encargos, del más nuevo al más viejo.
func (a Almacen) Todos() ([]Encargo, error) {
	entradas, err := os.ReadDir(a.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var es []Encargo
	for _, en := range entradas {
		nombre, esJSON := strings.CutSuffix(en.Name(), ".json")
		if !esJSON || en.IsDir() {
			continue
		}
		if e, ok, err := a.Leer(nombre); err == nil && ok {
			es = append(es, e)
		}
	}
	sort.SliceStable(es, func(i, j int) bool { return es[i].Creado.After(es[j].Creado) })
	return es, nil
}

// Abierto es el nombre del encargo abierto, o vacío.
func (a Almacen) Abierto() string {
	datos, err := os.ReadFile(a.rutaAbierto())
	if err != nil {
		return ""
	}
	nombre := strings.TrimSpace(string(datos))
	// GUARD -> Un encargo borrado a mano no se queda abierto.
	if _, err := os.Stat(a.ruta(nombre)); err != nil {
		return ""
	}
	return nombre
}

// Abrir deja un encargo como el abierto.
func (a Almacen) Abrir(nombre string) error {
	if err := os.MkdirAll(a.Dir, 0o700); err != nil {
		return err
	}
	return os.WriteFile(a.rutaAbierto(), []byte(nombre+"\n"), 0o600)
}

// Cerrar deja de haber un encargo abierto.
func (a Almacen) Cerrar() error {
	err := os.Remove(a.rutaAbierto())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
