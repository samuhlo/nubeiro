package archivo

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// =============================================================================
// [DATA] EMULADOR
// emulador.yaml dice en qué equipo del homelab corre el emulador de una nube
// y cómo: con qué se construye su imagen, cómo se arranca y se para, cómo se
// llega a él, cómo se sabe que contesta, cómo se escribe su perfil y qué hay
// que dejarle puesto. El motor (internal/emulador) no sabe nada de ninguno.
//
// En sus órdenes se cambian «{home}», «{carpeta}», «{ficheros}», «{puerto}»,
// «{imagen}», «{contenedor}», «{memoria}», «{reposo}», «{paquete}»,
// «{perfil}», «{region}», «{uid}», «{gid}» y «{usuario}»; en las de «remoto»,
// además, «{equipo}», «{zocalo}» y «{fichero}».
// =============================================================================

// Emulador es el contenido de emulador.yaml.
type Emulador struct {
	Nombre   string `yaml:"emulador"`
	Titulo   string `yaml:"titulo"`
	Contexto string `yaml:"contexto"` // el contexto que crea y el perfil que escribe
	Clase    string `yaml:"clase"`    // su clase en proveedor.yaml
	Region   string `yaml:"region"`
	// Equipo es el equipo del homelab donde corre, con el nombre con el que
	// se entra por ssh. El emulador no corre en el equipo donde se usa
	// nubeiro: sus órdenes van a este.
	Equipo    string   `yaml:"equipo"`
	Puerto    int      `yaml:"puerto"`
	Programas []string `yaml:"programas"`
	Carpeta   string   `yaml:"carpeta"`  // donde deja sus ficheros; se monta en el contenedor
	Ficheros  string   `yaml:"ficheros"` // la carpeta de los de este puerto

	Imagen     ImagenEmulador     `yaml:"imagen"`
	Contenedor ContenedorEmulador `yaml:"contenedor"`
	Salud      SaludEmulador      `yaml:"salud"`
	Perfil     PerfilEmulador     `yaml:"perfil"`
	// Siembra es lo que se crea tras cada arranque: el emulador nace vacío.
	Siembra []ComprobacionClase `yaml:"siembra"`
	// Remoto dice cómo se llega a Equipo y cómo se trae su puerto.
	Remoto RemotoEmulador `yaml:"remoto"`
}

// RemotoEmulador dice cómo se maneja el emulador en su equipo, al que se
// entra por ssh: las órdenes de la imagen y del contenedor se lanzan allí,
// los ficheros de cada arranque se traen aquí y el puerto llega por un túnel.
type RemotoEmulador struct {
	// Lanza recibe por la entrada un guion de sh con la orden: así da igual
	// qué shell tenga el equipo. «{equipo}» es el nombre con el que se entra.
	Lanza string `yaml:"lanza"`
	// Camino se pone delante del PATH de ese guion: donde suele estar lo que
	// una orden por ssh no encuentra.
	Camino string `yaml:"camino"`
	// ComoEs es un guion que contesta, una por línea: home, sistema,
	// arquitectura, uid y gid del equipo.
	ComoEs  string `yaml:"como_es"`
	Memoria string `yaml:"memoria"` // el tope allí, si no es el de «contenedor»
	// Trae son los ficheros de cada arranque que se traen a «{ficheros}» de
	// aquí; Lee contesta uno («{fichero}» es su ruta allí).
	Trae  []string      `yaml:"trae"`
	Lee   string        `yaml:"lee"`
	Tunel TunelEmulador `yaml:"tunel"`
}

// TunelEmulador dice cómo se trae el puerto del emulador a este equipo.
// «{zocalo}» es el fichero por el que se maneja el túnel abierto.
type TunelEmulador struct {
	Abre   string `yaml:"abre"`
	Esta   string `yaml:"esta"` // sale bien si está abierto
	Cierra string `yaml:"cierra"`
}

// ImagenEmulador dice cómo se construye la imagen en el equipo donde corre.
type ImagenEmulador struct {
	Nombre     string            `yaml:"nombre"`
	Paquete    map[string]string `yaml:"paquete"`    // por arquitectura: amd64, arm64
	Dockerfile string            `yaml:"dockerfile"` // entra por la entrada estándar de Construye
	Hay        string            `yaml:"hay"`        // sale bien si la imagen está
	Construye  string            `yaml:"construye"`
	Version    VersionOrden      `yaml:"version"`
}

// ContenedorEmulador dice cómo se arranca y se para.
type ContenedorEmulador struct {
	Nombre  string `yaml:"nombre"`
	Memoria string `yaml:"memoria"`
	Reposo  int    `yaml:"reposo"` // segundos sin llamadas tras los que se para solo
	Corre   string `yaml:"corre"`  // contesta algo si está en marcha
	// Prepara se lanza antes de Arranca: lo que tiene que estar hecho ya.
	Prepara []string `yaml:"prepara"`
	Arranca string   `yaml:"arranca"`
	// Usuario es lo que «{usuario}» añade a Arranca según el sistema del
	// equipo (linux, darwin); donde no dice nada, nada.
	Usuario map[string]string `yaml:"usuario"`
	Para    string            `yaml:"para"`
	// Queda contesta algo mientras el contenedor parado sigue ahí; Parar
	// espera a que no conteste nada.
	Queda string `yaml:"queda"`
	// Registro contesta lo último que dijo el emulador; la última línea va a
	// la razón cuando arranca y no llega a contestar.
	Registro string `yaml:"registro"`
}

// SaludEmulador dice cómo se sabe que contesta.
type SaludEmulador struct {
	Orden  string        `yaml:"orden"`
	Dice   string        `yaml:"dice"`   // lo que contesta cuando está bien
	Espera time.Duration `yaml:"espera"` // cuánto se le espera al arrancar
}

// PerfilEmulador dice cómo se escribe el perfil del programa de la nube con
// las credenciales de un arranque. En Escribe, además, «{<clave>}» es cada
// clave leída de Credenciales.
type PerfilEmulador struct {
	Donde        string            `yaml:"donde"`
	Credenciales string            `yaml:"credenciales"` // fichero «clave = valor» que deja el emulador
	Claves       []ClaveCredencial `yaml:"claves"`
	Escribe      []string          `yaml:"escribe"`
}

var nombreDeEquipo = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@-]*$`)

// LeerEmulador lee un emulador.yaml.
func LeerEmulador(datos []byte) (Emulador, error) { return leer[Emulador](datos) }

// validarEmulador mira que al emulador no le falte nada de lo que el motor usa
// y que su clase sea una de emulador del proveedor.
func (n *Nube) validarEmulador(e Entrada[Emulador]) []Aviso {
	var avisos []Aviso
	mal := func(formato string, args ...any) {
		avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Linea: 1, Texto: fmt.Sprintf(formato, args...)})
	}
	em := e.Valor
	for _, f := range []struct{ clave, valor string }{
		{"emulador", em.Nombre}, {"titulo", em.Titulo}, {"contexto", em.Contexto}, {"clase", em.Clase}, {"region", em.Region},
		{"carpeta", em.Carpeta}, {"ficheros", em.Ficheros},
		{"imagen.nombre", em.Imagen.Nombre}, {"imagen.dockerfile", em.Imagen.Dockerfile}, {"imagen.hay", em.Imagen.Hay}, {"imagen.construye", em.Imagen.Construye},
		{"contenedor.nombre", em.Contenedor.Nombre}, {"contenedor.corre", em.Contenedor.Corre}, {"contenedor.arranca", em.Contenedor.Arranca}, {"contenedor.para", em.Contenedor.Para},
		{"salud.orden", em.Salud.Orden}, {"salud.dice", em.Salud.Dice},
		{"perfil.credenciales", em.Perfil.Credenciales},
	} {
		if strings.TrimSpace(f.valor) == "" {
			mal("falta «%s»", f.clave)
		}
	}
	if em.Puerto <= 0 || em.Puerto > 65535 {
		mal("«puerto: %d» no es un puerto", em.Puerto)
	}
	if len(em.Imagen.Paquete) == 0 {
		mal("«imagen.paquete» no dice de dónde se baja para ninguna arquitectura")
	}
	if len(em.Perfil.Escribe) == 0 || len(em.Perfil.Claves) == 0 {
		mal("«perfil» necesita «claves» y «escribe»")
	}
	if p := em.Imagen.Version.Patron; p != "" {
		if _, err := regexp.Compile(p); err != nil {
			mal("«imagen.version.patron» no es una expresión regular: %v", err)
		}
	}
	if cl, ok := n.Proveedor.Contextos.Clases[em.Clase]; !ok || !bool(cl.Emulador) {
		mal("«clase: %s» no es una clase de emulador de %s (contextos.clases, con «emulador: sí»)", em.Clase, n.Proveedor.Proveedor)
	}
	// GUARD -> El motor solo lanza los programas declarados: una orden de otro
	// es un error del archivo, no una sorpresa al arrancar.
	ordenes := append([]string{em.Imagen.Hay, em.Imagen.Construye, em.Imagen.Version.Orden,
		em.Contenedor.Corre, em.Contenedor.Arranca, em.Contenedor.Para, em.Contenedor.Queda, em.Contenedor.Registro, em.Salud.Orden}, em.Perfil.Escribe...)
	ordenes = append(ordenes, em.Contenedor.Prepara...)
	for _, s := range em.Siembra {
		ordenes = append(ordenes, s.Orden)
	}
	// BLINDAJE -> El equipo acaba como argumento de ssh: un nombre, nunca
	// algo que ssh lea como una opción.
	if !nombreDeEquipo.MatchString(em.Equipo) {
		mal("«equipo: %s» no es un nombre de equipo: el de ~/.ssh/config, o usuario@equipo", em.Equipo)
	}
	{
		r := em.Remoto
		for _, f := range []struct{ clave, valor string }{
			{"remoto.lanza", r.Lanza}, {"remoto.como_es", r.ComoEs}, {"remoto.lee", r.Lee},
			{"remoto.tunel.abre", r.Tunel.Abre}, {"remoto.tunel.esta", r.Tunel.Esta}, {"remoto.tunel.cierra", r.Tunel.Cierra},
		} {
			if strings.TrimSpace(f.valor) == "" {
				mal("falta «%s»", f.clave)
			}
		}
		if len(r.Trae) == 0 {
			mal("«remoto.trae» no dice qué ficheros se traen")
		}
		ordenes = append(ordenes, r.Lanza, r.Lee, r.Tunel.Abre, r.Tunel.Esta, r.Tunel.Cierra)
	}
	permitidos := append([]string{n.Proveedor.Programa}, em.Programas...)
	for _, o := range ordenes {
		campos := strings.Fields(o)
		if len(campos) == 0 {
			continue
		}
		vale := false
		for _, p := range permitidos {
			vale = vale || p == campos[0]
		}
		if !vale {
			mal("la orden «%s …» usa un programa que no está en «programas»", campos[0])
		}
	}
	return avisos
}
