// =============================================================================
// [DATA] PROVEEDOR
// Una nube vista por nubeiro: su programa oficial, cómo se sabe su versión,
// quién eres en ella y dónde está su consola (ADR 0005). Cada carpeta de primer
// nivel con un proveedor.yaml es un proveedor (ver Cargar).
// =============================================================================

package archivo

import (
	"regexp"
	"strings"
	"time"
)

// Proveedor es el contenido de proveedor.yaml.
type Proveedor struct {
	Proveedor     string            `yaml:"proveedor"`
	Programa      string            `yaml:"programa"`
	VersionMinima string            `yaml:"version_minima"`
	Version       VersionOrden      `yaml:"version"`
	QuienSoy      QuienSoyOrden     `yaml:"quien_soy"`
	Consola       string            `yaml:"consola"`
	Regiones      []string          `yaml:"regiones"` // las que se pueden escribir tal cual en un paso
	Grupos        []string          `yaml:"grupos"`   // orden de los grupos en la lista de recetas
	Etiquetas     Etiquetas         `yaml:"etiquetas"`
	MiIP          string            `yaml:"mi_ip"`   // orden que contesta la ip pública desde la que se trabaja
	Entorno       map[string]string `yaml:"entorno"` // variables que lleva cada orden del programa
	Guion         Guion             `yaml:"guion"`
	Anade         Anade             `yaml:"anade"`
	Errores       Errores           `yaml:"errores"`
	Contextos     Contextos         `yaml:"contextos"`
	// SoloLee es una expresión regular sobre una orden: las que la cumplen
	// solo preguntan y no cambian nada (ver OrdenSoloLee).
	SoloLee string `yaml:"solo_lee"`
	// Servicios son los servicios de la nube como los enseña su consola, en
	// el orden en que se listan (ver servicios.go).
	Servicios []Servicio `yaml:"servicios"`
	// Palabras son las de la consola del proveedor y cómo dice eso el
	// catálogo («target group: grupo de destino»), para buscar con ellas.
	Palabras map[string]string `yaml:"palabras"`
	// Instalacion dice cómo instala nubeiro el programa cuando falta, por
	// plataforma («linux-amd64», «darwin-arm64»).
	Instalacion map[string]InstalacionPrograma `yaml:"instalacion"`
}

// OrdenSoloLee dice si una orden solo pregunta. Sin SoloLee, o si no es una
// expresión regular, ninguna: ante la duda no se repite nada.
func (p Proveedor) OrdenSoloLee(orden string) bool {
	if p.SoloLee == "" {
		return false
	}
	re, err := regexp.Compile(p.SoloLee)
	return err == nil && re.MatchString(strings.Join(strings.Fields(orden), " "))
}

// InstalacionPrograma es la instalación del programa en una plataforma, como
// usuario y sin sudo: qué se descarga (un zip se descomprime), qué fichero de
// opciones se escribe y qué órdenes se lanzan. En Escribe y en Ordenes,
// «{descarga}» es lo descargado (la carpeta, si era un zip), «{carpeta}»
// donde queda instalado, «{enlaces}» donde van los enlaces y «{fichero}» el
// fichero de Escribe.
type InstalacionPrograma struct {
	Descarga string   `yaml:"descarga"`
	Escribe  string   `yaml:"escribe"`
	Ordenes  []string `yaml:"ordenes"`
}

// Contextos dice cómo ve nubeiro los perfiles del programa. En cada orden,
// «{perfil}» es el perfil por el que se pregunta. Estas órdenes se lanzan tal
// cual, sin lo de Anade.
type Contextos struct {
	Donde    string           `yaml:"donde"`    // dónde guarda el programa sus perfiles, para enseñarlo
	Perfiles string           `yaml:"perfiles"` // contesta un perfil por línea
	Region   string           `yaml:"region"`   // contesta la región del perfil, o nada
	SSO      []string         `yaml:"sso"`      // si alguna contesta algo, el perfil es de sso
	Clases   map[string]Clase `yaml:"clases"`
	Conectar Conectar         `yaml:"conectar"`
	// Quitar dice de qué archivos se borra un perfil al quitar un contexto
	// temporal: el programa no tiene orden para eso.
	Quitar []QuitaPerfil `yaml:"quitar"`
}

// QuitaPerfil es un archivo del programa y cómo se llama en él la sección de
// un perfil («{perfil}» es su nombre). Variable es la del entorno que cambia
// el archivo de sitio. Con Solo, vale solo para el perfil que se llama así.
type QuitaPerfil struct {
	Archivo  string `yaml:"archivo"`
	Variable string `yaml:"variable"`
	Seccion  string `yaml:"seccion"`
	Solo     string `yaml:"solo"`
}

// Conectar dice cómo se guardan en un perfil unas credenciales pegadas. En
// Escribe, «{perfil}», «{region}» y «{<clave>}» se cambian por lo suyo; los
// valores de las claves son secretos.
type Conectar struct {
	Donde   string            `yaml:"donde"` // dónde quedan, para enseñarlo
	Claves  []ClaveCredencial `yaml:"claves"`
	Escribe []string          `yaml:"escribe"`
}

// ClaveCredencial es una línea «clave=valor» del bloque que se pega.
type ClaveCredencial struct {
	Nombre  string `yaml:"nombre"`
	Muestra int    `yaml:"muestra"` // cuántos caracteres del principio se pueden enseñar
}

// ComprobacionClase es algo que tiene que existir en un contexto de esa clase.
type ComprobacionClase struct {
	Titulo string `yaml:"titulo"`
	Orden  string `yaml:"orden"`
	Origen string `yaml:"origen"`
}

// Clase es un tipo de contexto con reglas propias (por ejemplo, un laboratorio
// cuya sesión dura unas horas desde que se pegan las credenciales).
type Clase struct {
	Dura      time.Duration       `yaml:"dura"`      // cuánto dura la sesión desde que se conecta
	Pega      SiNo                `yaml:"pega"`      // se conecta pegando un bloque de credenciales
	Como      string              `yaml:"como"`      // de dónde se copia ese bloque
	Comprueba []ComprobacionClase `yaml:"comprueba"` // lo que se mira al conectar
	Inicia    string              `yaml:"inicia"`    // orden interactiva que inicia la sesión («{perfil}»)
	// Temporal: sus contextos son de usar y tirar (un laboratorio que se
	// acaba). Salen aparte de los fijos y se pueden quitar.
	Temporal SiNo `yaml:"temporal"`
	// Emulador: sus contextos no son una cuenta sino un emulador de este
	// equipo, que se arranca y se para. Endpoint contesta a dónde apunta el
	// perfil («{perfil}»): si no es este equipo, no se lanza nada.
	Emulador SiNo   `yaml:"emulador"`
	Endpoint string `yaml:"endpoint"`
	// Parado son los textos de error que quieren decir que no contesta nadie.
	Parado []string `yaml:"parado"`
	// DeOtro son los que quieren decir que contesta un emulador que no es el
	// del perfil: su certificado es de otro arranque.
	DeOtro []string `yaml:"de_otro"`
	// NoLanza son los programas que no se lanzan en un contexto de esta
	// clase, cada uno con su porqué.
	NoLanza map[string]string `yaml:"no_lanza"`
	// Limites es lo que una receta tiene que saber de las cuentas de esta
	// clase: lo que no dejan hacer y lo que traen en su lugar. Se le dice a
	// la ia que escribe una receta para un contexto de esta clase.
	Limites string `yaml:"limites"`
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
	// SinConectar son los códigos que quieren decir que el perfil no tiene
	// credenciales que valgan.
	SinConectar []string `yaml:"sin_conectar"`
	// NoExiste son los códigos que quieren decir que el recurso ya no está;
	// «*.NotFound» vale para todos los que acaban así. Al limpiar, borrar lo
	// que ya no está cuenta como hecho.
	NoExiste []string `yaml:"no_existe"`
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
	Corta     string `yaml:"corta"`  // expresión regular: su primer grupo es la identidad para enseñar
	Origen    string `yaml:"origen"` // el servicio que contesta, para la columna de origen
}

// Etiquetas dice cómo se escribe {etiquetas:<tipo>} en una orden: la opción y
// su argumento. En Forma, «{tipo}» y «{lista}» se cambian por el tipo y las
// etiquetas, cada una escrita con Una («{clave}», «{valor}») y separadas por comas.
type Etiquetas struct {
	Opcion string `yaml:"opcion"`
	Forma  string `yaml:"forma"`
	Una    string `yaml:"una"`
}

// EsNoExiste dice si un código de error quiere decir «ya no está».
func (e Errores) EsNoExiste(codigo string) bool {
	for _, c := range e.NoExiste {
		if sufijo, ok := strings.CutPrefix(c, "*"); ok && strings.HasSuffix(codigo, sufijo) {
			return true
		}
		if c == codigo {
			return true
		}
	}
	return false
}

// Guion dice cómo sacar un dato de una respuesta en un guion de bash: las
// opciones que se añaden («{consulta}» es la expresión), lo que sobra de
// Anade.Siempre al hacerlo, y cómo escribe el programa «no hay nada».
type Guion struct {
	Extrae []string `yaml:"extrae"`
	Quita  []string `yaml:"quita"`
	Nulo   string   `yaml:"nulo"`
	// Si y No son cómo escribe el programa un sí y un no al sacar un dato
	// así: una espera que busca «true» los compara con esto.
	Si string `yaml:"si"`
	No string `yaml:"no"`
}

// EnTexto es cómo sale en un guion un valor que una espera busca: un sí o un
// no, como los escribe el programa; lo demás, tal cual.
func (g Guion) EnTexto(valor string) string {
	switch {
	case valor == "true" && g.Si != "":
		return g.Si
	case valor == "false" && g.No != "":
		return g.No
	}
	return valor
}
