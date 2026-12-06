// =============================================================================
// [DATA] HOGAR
// Dónde vive nubeiro en el disco (ADR 0004): configuración, perfil y archivos
// propios en ~/.config/nubeiro; ejecuciones y registro en ~/.local/state/nubeiro.
// El programa instalado va aparte: versiones en ~/.local/share/nubeiro y un
// enlace en ~/.local/bin.
// =============================================================================

package hogar

import (
	"os"
	"path/filepath"
)

// Rutas son las carpetas de nubeiro.
type Rutas struct {
	Config      string // perfil.yaml, contextos.yaml y archivos propios por proveedor
	Estado      string // lo que nubeiro va apuntando
	Ejecuciones string // una carpeta por ejecución
	Programa    string // las versiones instaladas de nubeiro
	Enlaces     string // donde va el enlace «nubeiro»: ~/.local/bin
}

// RutasDe calcula las rutas a partir de las variables de entorno que da getenv.
func RutasDe(getenv func(string) string) Rutas {
	home := getenv("HOME")
	config := xdg(getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config"))
	estado := xdg(getenv("XDG_STATE_HOME"), filepath.Join(home, ".local", "state"))
	r := Rutas{
		Config: filepath.Join(config, "nubeiro"),
		Estado: filepath.Join(estado, "nubeiro"),
	}
	r.Ejecuciones = filepath.Join(r.Estado, "ejecuciones")
	r.Programa = filepath.Join(xdg(getenv("XDG_DATA_HOME"), filepath.Join(home, ".local", "share")), "nubeiro")
	r.Enlaces = filepath.Join(home, ".local", "bin")
	return r
}

// Calculos es donde quedan los informes de la calculadora, que no son
// ejecuciones.
func (r Rutas) Calculos() string { return filepath.Join(r.Estado, "calculos") }

// Encargos es donde se guardan los encargos y cuál está abierto.
func (r Rutas) Encargos() string { return filepath.Join(r.Estado, "encargos") }

// RutasDelSistema son las rutas con el entorno del proceso.
func RutasDelSistema() Rutas { return RutasDe(os.Getenv) }

// xdg devuelve la variable si es absoluta; si no, la ruta por defecto.
func xdg(valor, defecto string) string {
	if filepath.IsAbs(valor) {
		return valor
	}
	return defecto
}
