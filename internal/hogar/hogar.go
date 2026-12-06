package hogar

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// Hogar es lo que nubeiro sabe de ti al arrancar.
type Hogar struct {
	Rutas        Rutas
	Perfil       Perfil
	Preferencias Preferencias
}

// Plantillas son los archivos que se escriben la primera vez. Vienen del
// catálogo para que el motor no lleve valores de ninguna nube.
type Plantillas struct {
	Perfil       []byte // «{usuario}» se cambia por el usuario del sistema
	Preferencias []byte
}

// Rutas de los archivos de configuración.
func (r Rutas) ArchivoPerfil() string       { return filepath.Join(r.Config, "perfil.yaml") }
func (r Rutas) ArchivoPreferencias() string { return filepath.Join(r.Config, "preferencias.yaml") }
func (r Rutas) ArchivoContextos() string    { return filepath.Join(r.Config, "contextos.yaml") }

// ArchivoIA son los motores de ia propios, que ganan a los de serie.
func (r Rutas) ArchivoIA() string { return filepath.Join(r.Config, "ia.yaml") }

// CarpetaIA es la carpeta de un motor de ia: ahí guarda su sesión el programa
// que no usa la suya de siempre, para no mezclarla con la de otro uso.
func (r Rutas) CarpetaIA(motor string) string { return filepath.Join(r.Config, "ia", motor) }

// Abrir prepara el hogar: crea las carpetas que falten, escribe perfil y
// preferencias desde las plantillas si no existen, y los lee. Lo que ya
// existe no se toca: solo cambia al cambiar una opción (opciones.go).
func Abrir(r Rutas, p Plantillas, usuario string) (*Hogar, error) {
	for _, d := range []string{r.Config, r.Estado, r.Ejecuciones} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return nil, err
		}
	}
	perfil := bytes.ReplaceAll(p.Perfil, []byte("{usuario}"), []byte(usuario))
	if err := escribirSiFalta(r.ArchivoPerfil(), perfil); err != nil {
		return nil, err
	}
	if err := escribirSiFalta(r.ArchivoPreferencias(), p.Preferencias); err != nil {
		return nil, err
	}
	h := &Hogar{Rutas: r}
	var err error
	if h.Perfil, err = LeerPerfil(r); err != nil {
		return nil, err
	}
	if h.Preferencias, err = LeerPreferencias(r); err != nil {
		return nil, err
	}
	return h, nil
}

// escribirSiFalta crea el archivo solo si no existe.
// GUARD -> O_EXCL: si alguien lo crea entre medias, no se pisa.
func escribirSiFalta(ruta string, datos []byte) error {
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(datos); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// =============================================================================
// [DATA] PERFIL
// Quién eres, cómo se llaman tus recursos y qué se usa por defecto. Los «{…}»
// de dentro se sustituyen al usarlos, no aquí.
// =============================================================================

// Perfil es el contenido de perfil.yaml.
type Perfil struct {
	Alumno         string            `yaml:"alumno"`
	NombreCompleto string            `yaml:"nombre_completo"`
	Region         string            `yaml:"region"`
	Etiquetas      Pares             `yaml:"etiquetas"`
	Patrones       map[string]string `yaml:"patrones"`
	Defecto        map[string]any    `yaml:"defecto"`
	// Identidades son las identidades guardadas, por nombre, e Identidad la
	// que está en uso; vacía, vale lo escrito arriba (identidad.go).
	Identidades map[string]Identidad `yaml:"identidades"`
	Identidad   string               `yaml:"identidad"`
	// OrigenIdentidad dice quién puso la identidad si no fue el perfil: el
	// encargo abierto o la orden.
	OrigenIdentidad string `yaml:"-"`

	datos map[string]any // el archivo entero, para Dato
	base  *Identidad     // lo escrito arriba, antes de aplicar ninguna identidad
	enUso string         // la identidad guardada que está puesta, si alguna
}

// LeerPerfil lee perfil.yaml sin crear nada. Si no existe, el error cumple
// os.IsNotExist.
func LeerPerfil(r Rutas) (Perfil, error) {
	datos, err := os.ReadFile(r.ArchivoPerfil())
	if err != nil {
		return Perfil{}, err
	}
	p, err := LeerPerfilDe(datos)
	if err != nil {
		return p, fmt.Errorf("%s: %w", r.ArchivoPerfil(), err)
	}
	return p, nil
}

// LeerPerfilDe lee un perfil ya cargado en memoria.
func LeerPerfilDe(datos []byte) (Perfil, error) {
	var p Perfil
	if err := archivo.Decodificar(datos, &p); err != nil {
		return p, err
	}
	if strings.TrimSpace(p.Alumno) == "" {
		return p, fmt.Errorf("falta «alumno», que es la base de los nombres")
	}
	if err := yaml.Unmarshal(datos, &p.datos); err != nil {
		return p, err
	}
	p.base = &Identidad{Alumno: p.Alumno, NombreCompleto: p.NombreCompleto, Etiquetas: p.Etiquetas}
	return p.Con(p.Identidad)
}

// Dato devuelve un dato del perfil por su ruta con puntos («defecto.disco.gib»),
// como lo pide la sustitución {perfil.…}. Solo devuelve valores sueltos: un
// grupo entero no es un dato.
func (p Perfil) Dato(ruta string) (string, bool) {
	var actual any = p.datos
	for _, parte := range strings.Split(ruta, ".") {
		m, ok := actual.(map[string]any)
		if !ok {
			return "", false
		}
		if actual, ok = m[parte]; !ok {
			return "", false
		}
	}
	switch v := actual.(type) {
	case string:
		return v, true
	case int:
		return strconv.Itoa(v), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		if v {
			return "sí", true
		}
		return "no", true
	}
	return "", false
}

// Par es una clave con su valor.
type Par struct{ Clave, Valor string }

// Pares es un mapa de YAML que conserva el orden en que está escrito.
// MOTIVO -> Las etiquetas acaban en órdenes que se enseñan y se repiten; tienen
// que salir siempre en el mismo orden, el del archivo.
type Pares []Par

func (ps *Pares) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("línea %d: aquí van pares «clave: valor»", n.Line)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		if v.Kind != yaml.ScalarNode {
			return fmt.Errorf("línea %d: el valor de «%s» tiene que ser un texto", v.Line, k.Value)
		}
		*ps = append(*ps, Par{Clave: k.Value, Valor: v.Value})
	}
	return nil
}

// =============================================================================
// [DATA] PREFERENCIAS
// Cómo quieres que se comporte nubeiro, aparte de quién eres.
// =============================================================================

// Cuando dice si algo se enseña siempre o solo al pedirlo.
type Cuando string

const (
	APeticion Cuando = "a petición"
	Siempre   Cuando = "siempre"
)

// Preferencias es el contenido de preferencias.yaml.
type Preferencias struct {
	// VerOrdenes: con «siempre», las órdenes salen sin pulsar «v».
	VerOrdenes Cuando `yaml:"ver_ordenes"`
	// RecetasPor: cómo se agrupan las recetas al abrir su lista: «tema»,
	// «módulo» o «servicio».
	RecetasPor string `yaml:"recetas_por"`
	// Agente es la orden del programa de IA que nubeiro lanza cuando se le
	// pide ayuda: recibe la petición por la entrada y contesta por la salida
	// («claude -p --tools ""»). Escrita, gana al motor elegido en IA.
	Agente string `yaml:"agente"`
	// IA es el motor de IA elegido, con su modelo y su esfuerzo.
	IA IA `yaml:"ia"`
	// MirarVersiones dice si al abrir la pantalla se pregunta al canal por
	// una versión más nueva; sin poner, sí.
	MirarVersiones *archivo.SiNo `yaml:"mirar_versiones"`

	datos map[string]any // el archivo entero, para saber qué está escrito
}

// IA es con qué motor de IA se pregunta, con qué modelo y con cuánto esfuerzo.
// Vacío el motor, nubeiro no llama a ninguno.
type IA struct {
	Motor    string `yaml:"motor"`
	Modelo   string `yaml:"modelo"`
	Esfuerzo string `yaml:"esfuerzo"`
}

// MiraVersiones dice si se puede preguntar al canal por una versión nueva.
func (p Preferencias) MiraVersiones() bool {
	return p.MirarVersiones == nil || bool(*p.MirarVersiones)
}

// RecetasPorValidos son las maneras de agrupar las recetas.
var RecetasPorValidos = []string{"tema", "módulo", "servicio"}

// LeerRecetasPor entiende una manera de agrupar, con o sin tilde; vacía es
// la primera.
func LeerRecetasPor(texto string) (string, bool) {
	switch texto {
	case "", "tema":
		return "tema", true
	case "modulo", "módulo":
		return "módulo", true
	case "servicio":
		return "servicio", true
	}
	return "", false
}

// LeerPreferencias lee preferencias.yaml; si no existe, valen las de serie.
func LeerPreferencias(r Rutas) (Preferencias, error) {
	p := Preferencias{VerOrdenes: APeticion, RecetasPor: RecetasPorValidos[0]}
	datos, err := os.ReadFile(r.ArchivoPreferencias())
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	p, err = LeerPreferenciasDe(datos)
	if err != nil {
		return p, fmt.Errorf("%s: %w", r.ArchivoPreferencias(), err)
	}
	return p, nil
}

// LeerPreferenciasDe lee unas preferencias ya cargadas en memoria.
func LeerPreferenciasDe(datos []byte) (Preferencias, error) {
	p := Preferencias{VerOrdenes: APeticion, RecetasPor: RecetasPorValidos[0]}
	if err := archivo.Decodificar(datos, &p); err != nil {
		return p, err
	}
	if err := yaml.Unmarshal(datos, &p.datos); err != nil {
		return p, err
	}
	switch p.VerOrdenes {
	case "":
		p.VerOrdenes = APeticion
	case APeticion, Siempre:
	default:
		return p, fmt.Errorf("ver_ordenes «%s» no vale; es «%s» o «%s»", p.VerOrdenes, APeticion, Siempre)
	}
	por, vale := LeerRecetasPor(p.RecetasPor)
	if !vale {
		return p, fmt.Errorf("recetas_por «%s» no vale; es «tema», «módulo» o «servicio»", p.RecetasPor)
	}
	p.RecetasPor = por
	return p, nil
}
