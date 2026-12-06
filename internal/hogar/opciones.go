package hogar

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// =============================================================================
// [DATA] OPCIONES
// Las opciones son las claves de perfil.yaml y de preferencias.yaml vistas
// juntas, cada una con su apartado, su dato y de dónde sale. Cambiar una
// escribe solo su línea en su archivo (archivo.Poner): no hay un tercer
// archivo, y lo escrito a mano se conserva.
// =============================================================================

// Opcion es una clave que se puede ver y cambiar.
type Opcion struct {
	Clave    string   `json:"clave"`
	Dato     string   `json:"dato"`
	Origen   string   `json:"origen"`   // perfil, preferencias, identidad <nombre>, serie
	Apartado string   `json:"apartado"` // identidad, etiquetas, nombres, por defecto, comportamiento, ia
	Vale     []string `json:"vale,omitempty"`
	// Que dice qué es y dónde se usa: la ficha de la opción en la pantalla.
	Que string `json:"-"`
	// Archivo es el archivo donde se guarda: perfil.yaml o preferencias.yaml.
	Archivo string `json:"-"`
}

// Apartados, en el orden en que se enseñan.
var Apartados = []string{"identidad", "etiquetas", "nombres", "por defecto", "comportamiento", "ia"}

// NoVale es una opción que no existe o un dato que no se puede guardar.
type NoVale struct {
	Clave, Dato, Razon string
	Desconocida        bool
}

func (e *NoVale) Error() string { return "«" + e.Clave + "»: " + e.Razon }

// Opciones son todas las opciones del hogar, por apartados.
func (h *Hogar) Opciones() []Opcion {
	p, pr := h.Perfil, h.Preferencias
	de := func(dato, etiqueta string) string {
		if p.deLaIdentidad(dato, etiqueta) {
			return "identidad " + p.enUso
		}
		return "perfil"
	}
	ops := []Opcion{
		{Clave: "identidad", Dato: p.EnUso(), Origen: cmp.Or(p.OrigenIdentidad, "perfil"), Apartado: "identidad", Vale: p.NombresIdentidades(),
			Que: "La identidad en uso: un juego con nombre de sufijo, nombre completo y etiquetas. Guarda varias (nubeiro identidad guardar) y cambia de una a otra; lo demás del perfil es común a todas."},
		{Clave: "alumno", Dato: p.Alumno, Origen: de("alumno", ""), Apartado: "identidad",
			Que: "El sufijo de tus nombres: es el {alumno} de los patrones y de las etiquetas. Cambiarlo cambia cómo se llama todo lo que se cree después."},
		{Clave: "nombre_completo", Dato: p.NombreCompleto, Origen: de("nombre_completo", ""), Apartado: "identidad",
			Que: "Tu nombre entero, para las recetas que lo piden en un nombre o en una página ({perfil.nombre_completo})."},
	}
	for _, e := range p.Etiquetas {
		ops = append(ops, Opcion{Clave: "etiquetas." + e.Clave, Dato: e.Valor, Origen: de("", e.Clave), Apartado: "etiquetas",
			Que: "Una etiqueta que lleva todo lo que crea nubeiro, además de Name. Las de un encargo abierto se suman a estas."})
	}
	for _, tipo := range claves(p.Patrones) {
		ops = append(ops, Opcion{Clave: "patrones." + tipo, Dato: p.Patrones[tipo], Origen: "perfil", Apartado: "nombres",
			Que: "Cómo se llama un recurso de este tipo si la receta o la variante no dicen otra cosa. {alumno} es tu sufijo y {papel} lo pone cada receta (publica, privada, web…)."})
	}
	ops = append(ops, Opcion{Clave: "region", Dato: p.Region, Origen: escrito(p.datos, "perfil", "region"), Apartado: "por defecto",
		Que: "La región de un contexto que no dice la suya."})
	for _, hoja := range hojas(p.Defecto, "defecto") {
		ops = append(ops, Opcion{Clave: hoja[0], Dato: hoja[1], Origen: "perfil", Apartado: "por defecto",
			Que: "Un valor que usan las recetas cuando no dicen otro ({perfil." + hoja[0] + "})."})
	}
	ops = append(ops,
		Opcion{Clave: "ver_ordenes", Dato: string(pr.VerOrdenes), Origen: escrito(pr.datos, "preferencias", "ver_ordenes"), Apartado: "comportamiento",
			Vale: []string{string(APeticion), string(Siempre)},
			Que:  "«a petición»: las órdenes de aws salen al pulsar v o con --ordenes. «siempre»: salen sin pedirlas."},
		Opcion{Clave: "recetas_por", Dato: pr.RecetasPor, Origen: escrito(pr.datos, "preferencias", "recetas_por"), Apartado: "comportamiento",
			Vale: RecetasPorValidos,
			Que:  "Cómo se agrupan las recetas al abrir su lista. En la pantalla, m cambia de una a otra."},
		Opcion{Clave: "mirar_versiones", Dato: siNo(pr.MiraVersiones()), Origen: escrito(pr.datos, "preferencias", "mirar_versiones"), Apartado: "comportamiento",
			Vale: []string{"sí", "no"},
			Que:  "Si al abrir la pantalla nubeiro mira si hay una versión más nueva en tu canal y lo dice. Es una petición a GitHub, como mucho cada seis horas."},
		Opcion{Clave: "ia.motor", Dato: pr.IA.Motor, Origen: escrito(pr.datos, "preferencias", "ia", "motor"), Apartado: "ia",
			Que: "Con qué motor de ia pregunta nubeiro (nubeiro ia): claude y openai usan la sesión de n_ein. Vacío: no llama a ninguno."},
		Opcion{Clave: "ia.modelo", Dato: pr.IA.Modelo, Origen: escrito(pr.datos, "preferencias", "ia", "modelo"), Apartado: "ia",
			Que: "El modelo del motor elegido (nubeiro ia modelo). Sin elegir, el de serie del motor: opus con claude, gpt-6.2-sol con openai."},
		Opcion{Clave: "ia.esfuerzo", Dato: pr.IA.Esfuerzo, Origen: escrito(pr.datos, "preferencias", "ia", "esfuerzo"), Apartado: "ia",
			Que: "Cuánto piensa el modelo antes de contestar (nubeiro ia esfuerzo). Sin elegir, el de serie del motor: medium."},
		Opcion{Clave: "agente", Dato: pr.Agente, Origen: escrito(pr.datos, "preferencias", "agente"), Apartado: "ia",
			Que: "Una orden escrita a mano que recibe la petición por la entrada y contesta por la salida. Si está puesta, gana al motor."},
	)
	for i := range ops {
		ops[i].Archivo = "perfil.yaml"
		if ap := ops[i].Apartado; ap == "comportamiento" || ap == "ia" {
			ops[i].Archivo = "preferencias.yaml"
		}
	}
	return ops
}

// Opcion busca una opción por su clave.
func (h *Hogar) Opcion(clave string) (Opcion, bool) {
	for _, o := range h.Opciones() {
		if o.Clave == clave {
			return o, true
		}
	}
	return Opcion{}, false
}

// SinOpcion dice por qué una clave no es una opción que enseñar: es un grupo
// (y entonces cuáles son sus claves) o no existe.
func (h *Hogar) SinOpcion(clave string) error {
	c, err := h.dondeVa(clave, "")
	var nv *NoVale
	if errors.As(err, &nv) && c.ruta == nil {
		return err
	}
	return &NoVale{Clave: clave, Desconocida: true, Razon: "no hay ninguna opción con ese nombre; mira «nubeiro opciones»"}
}

func siNo(b bool) string {
	if b {
		return "sí"
	}
	return "no"
}

// escrito dice de dónde sale un dato: de su archivo si la clave está escrita
// en él y, si no, de serie.
func escrito(datos map[string]any, origen string, ruta ...string) string {
	var actual any = datos
	for _, r := range ruta {
		m, ok := actual.(map[string]any)
		if !ok {
			return "serie"
		}
		if actual, ok = m[r]; !ok {
			return "serie"
		}
	}
	return origen
}

func claves[T any](m map[string]T) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// hojas son los datos sueltos de un grupo, con su ruta con puntos.
func hojas(grupo map[string]any, prefijo string) [][2]string {
	var fuera [][2]string
	for _, k := range claves(grupo) {
		switch v := grupo[k].(type) {
		case map[string]any:
			fuera = append(fuera, hojas(v, prefijo+"."+k)...)
		case []any:
		default:
			fuera = append(fuera, [2]string{prefijo + "." + k, texto(v)})
		}
	}
	return fuera
}

func texto(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// -----------------------------------------------------------------------------
// CAMBIAR
// -----------------------------------------------------------------------------

// cambio es dónde se escribe una opción: en qué archivo y con qué ruta.
type cambio struct {
	prefs  bool
	ruta   []string
	dato   string
	quitar bool // la opción se cambia borrando su clave
}

var (
	reAlumno = regexp.MustCompile(`^[\p{L}\p{N}_.-]+$`)
	reRegion = regexp.MustCompile(`^[a-z0-9-]+$`)
)

// CambiarOpcion valida el dato y lo escribe en el archivo de esa opción,
// tocando solo su línea. Devuelve la opción como queda.
func CambiarOpcion(r Rutas, clave, dato string) (Opcion, error) {
	h, err := leer(r)
	if err != nil {
		return Opcion{}, err
	}
	c, err := h.dondeVa(clave, dato)
	if err != nil {
		return Opcion{}, err
	}
	if err := h.escribir(c, clave, func(datos []byte) ([]byte, error) {
		if c.quitar {
			return archivo.Quitar(datos, c.ruta)
		}
		return archivo.Poner(datos, c.ruta, c.dato)
	}); err != nil {
		return Opcion{}, err
	}
	return opcionDe(r, clave)
}

// QuitarOpcion borra una etiqueta, un patrón o un valor por defecto, o deja
// una preferencia como viene de serie.
func QuitarOpcion(r Rutas, clave string) error {
	h, err := leer(r)
	if err != nil {
		return err
	}
	// MOTIVO -> Quitar no pone ningún dato: de dondeVa solo importa dónde
	// está la clave, no si el dato vacío valdría.
	c, err := h.dondeVa(clave, "")
	switch {
	case clave == "alumno" || clave == "identidad":
		return &NoVale{Clave: clave, Razon: "no se puede quitar"}
	case c.ruta == nil:
		return err
	}
	return h.escribir(c, clave, func(datos []byte) ([]byte, error) { return archivo.Quitar(datos, c.ruta) })
}

// RenombrarOpcion cambia el nombre de una etiqueta o de un patrón y deja su dato.
func RenombrarOpcion(r Rutas, clave, nuevo string) (Opcion, error) {
	h, err := leer(r)
	if err != nil {
		return Opcion{}, err
	}
	grupo, _, _ := strings.Cut(clave, ".")
	if grupo != "etiquetas" && grupo != "patrones" || grupo == clave {
		return Opcion{}, &NoVale{Clave: clave, Dato: nuevo, Razon: "solo cambian de nombre las etiquetas y los patrones"}
	}
	if _, ok := h.Opcion(clave); !ok {
		return Opcion{}, &NoVale{Clave: clave, Desconocida: true, Razon: "no hay ninguna opción con ese nombre; mira «nubeiro opciones»"}
	}
	if strings.TrimSpace(nuevo) == "" || strings.ContainsAny(nuevo, "\n\r") {
		return Opcion{}, &NoVale{Clave: clave, Dato: nuevo, Razon: "di el nombre nuevo"}
	}
	c, err := h.dondeVa(clave, "x")
	if err != nil {
		return Opcion{}, err
	}
	if err := h.escribir(c, clave, func(datos []byte) ([]byte, error) { return archivo.Renombrar(datos, c.ruta, nuevo) }); err != nil {
		var nv *NoVale
		if errors.As(err, &nv) {
			nv.Dato = nuevo
		}
		return Opcion{}, err
	}
	return opcionDe(r, grupo+"."+nuevo)
}

func leer(r Rutas) (*Hogar, error) {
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

func opcionDe(r Rutas, clave string) (Opcion, error) {
	h, err := leer(r)
	if err != nil {
		return Opcion{}, err
	}
	o, _ := h.Opcion(clave)
	return o, nil
}

// dondeVa valida el dato de una opción y dice en qué archivo y con qué ruta
// se escribe. Lo que pone la identidad en uso se cambia en ella.
func (h *Hogar) dondeVa(clave, dato string) (cambio, error) {
	noVale := func(c cambio, razon string) (cambio, error) {
		return c, &NoVale{Clave: clave, Dato: dato, Razon: razon}
	}
	p := h.Perfil
	enIdentidad := func(dato, etiqueta string, ruta ...string) []string {
		if p.deLaIdentidad(dato, etiqueta) {
			return append([]string{"identidades", p.enUso}, ruta...)
		}
		return ruta
	}
	grupo, resto, conPunto := strings.Cut(clave, ".")
	switch {
	case clave == "identidad":
		// MOTIVO -> La de base no se nombra en el archivo: volver a ella es
		// quitar la línea, y así cambiarle el sufijo no la deja huérfana.
		con, err := p.Con(dato)
		if err != nil {
			return noVale(cambio{ruta: []string{"identidad"}}, err.Error())
		}
		return cambio{ruta: []string{"identidad"}, dato: dato, quitar: con.enUso == ""}, nil
	case clave == "alumno":
		c := cambio{ruta: enIdentidad("alumno", "", "alumno"), dato: dato}
		switch {
		case strings.TrimSpace(dato) == "":
			return noVale(c, "no puede quedar vacío: es la base de los nombres")
		case !reAlumno.MatchString(dato):
			return noVale(c, "va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»")
		}
		if _, guardada := p.Identidades[dato]; guardada && len(c.ruta) == 1 {
			return noVale(c, "ya hay una identidad guardada que se llama «"+dato+"», y la de base se llama como su alumno")
		}
		return c, nil
	case clave == "nombre_completo":
		return cambio{ruta: enIdentidad("nombre_completo", "", "nombre_completo"), dato: dato}, nil
	case clave == "region":
		c := cambio{ruta: []string{"region"}, dato: dato}
		if !reRegion.MatchString(dato) {
			return noVale(c, "una región se escribe como us-east-1")
		}
		return c, nil
	case grupo == "etiquetas" && conPunto && resto != "":
		return cambio{ruta: enIdentidad("", resto, "etiquetas", resto), dato: dato}, nil
	case grupo == "patrones" && conPunto && resto != "":
		c := cambio{ruta: []string{"patrones", resto}, dato: dato}
		switch {
		case strings.TrimSpace(dato) == "":
			return noVale(c, "un patrón no puede quedar vacío")
		case strings.Count(dato, "{") != strings.Count(dato, "}"):
			return noVale(c, "hay una llave sin cerrar")
		}
		return c, nil
	case grupo == "defecto" && conPunto && resto != "":
		c := cambio{ruta: strings.Split(clave, "."), dato: dato}
		var actual any = map[string]any(p.Defecto)
		for _, parte := range c.ruta[1:] {
			m, _ := actual.(map[string]any)
			actual = m[parte]
		}
		switch actual.(type) {
		case map[string]any:
			return noVale(cambio{}, "es un grupo: di cuál de sus claves ("+strings.Join(nombres(hojas(p.Defecto, "defecto"), clave+"."), ", ")+")")
		case int, float64:
			if _, err := strconv.ParseFloat(dato, 64); err != nil {
				return noVale(c, "aquí va un número")
			}
		}
		return c, nil
	case clave == "etiquetas" || clave == "patrones" || clave == "defecto":
		var suyas []string
		for _, o := range h.Opciones() {
			if strings.HasPrefix(o.Clave, clave+".") {
				suyas = append(suyas, o.Clave)
			}
		}
		razon := "es un grupo: di cuál de sus claves (" + strings.Join(suyas, ", ") + ")"
		if len(suyas) == 0 {
			razon = "es un grupo: di qué clave, como " + clave + ".<nombre>"
		}
		return noVale(cambio{}, razon)
	case clave == "ver_ordenes":
		c := cambio{prefs: true, ruta: []string{clave}, dato: dato}
		switch archivo.Llano(dato) {
		case "a peticion":
			c.dato = string(APeticion)
		case "siempre":
			c.dato = string(Siempre)
		default:
			return noVale(c, "vale «a petición» o «siempre»")
		}
		return c, nil
	case clave == "recetas_por":
		por, vale := LeerRecetasPor(dato)
		c := cambio{prefs: true, ruta: []string{clave}, dato: por}
		if !vale || dato == "" {
			return noVale(c, "vale «tema», «módulo» o «servicio»")
		}
		return c, nil
	case clave == "mirar_versiones":
		c := cambio{prefs: true, ruta: []string{clave}, dato: dato}
		v, err := archivo.LeerSiNo(dato)
		if err != nil {
			return noVale(c, "vale «sí» o «no»")
		}
		c.dato = siNo(bool(v))
		return c, nil
	case clave == "agente":
		return cambio{prefs: true, ruta: []string{clave}, dato: dato}, nil
	case clave == "ia.motor" || clave == "ia.modelo" || clave == "ia.esfuerzo":
		return cambio{prefs: true, ruta: []string{"ia", resto}, dato: dato}, nil
	}
	return cambio{}, &NoVale{Clave: clave, Dato: dato, Desconocida: true, Razon: "no hay ninguna opción con ese nombre; mira «nubeiro opciones»"}
}

// -----------------------------------------------------------------------------
// IDENTIDADES GUARDADAS
// -----------------------------------------------------------------------------

var reIdentidad = regexp.MustCompile(`^[\p{L}\p{N}_-]+$`)

// GuardarIdentidad crea una identidad con ese nombre o cambia lo que se diga
// de una ya guardada. Lo que venga vacío se deja como esté.
func GuardarIdentidad(r Rutas, nombre string, id Identidad) error {
	h, err := leer(r)
	if err != nil {
		return err
	}
	base, _ := h.Perfil.Base()
	switch {
	case !reIdentidad.MatchString(nombre) || nombre == "guardar" || nombre == "quitar":
		return &NoVale{Clave: nombre, Razon: "ese nombre no vale: letras, números, «-» y «_», y ni «guardar» ni «quitar»"}
	case nombre == base:
		// GUARD -> Una guardada con el nombre de la de base la taparía, y ya
		// no habría cómo volver a ella.
		return &NoVale{Clave: nombre, Razon: "es la de base: se cambia con «nubeiro opciones alumno <sufijo>», o guarda otra con otro nombre"}
	case id.Alumno == "" && id.NombreCompleto == "" && len(id.Etiquetas) == 0:
		return &NoVale{Clave: nombre, Razon: "di qué cambia en ella: --alumno, --nombre-completo o --etiqueta clave=valor"}
	}
	if id.Alumno != "" {
		if _, err := h.dondeVa("alumno", id.Alumno); err != nil {
			return err
		}
	}
	en := []string{"identidades", nombre}
	return h.escribir(cambio{}, nombre, func(datos []byte) ([]byte, error) {
		pares := []Par{}
		if id.Alumno != "" {
			pares = append(pares, Par{"alumno", id.Alumno})
		}
		if id.NombreCompleto != "" {
			pares = append(pares, Par{"nombre_completo", id.NombreCompleto})
		}
		for _, p := range pares {
			if datos, err = archivo.Poner(datos, append(en[:2:2], p.Clave), p.Valor); err != nil {
				return nil, err
			}
		}
		for _, e := range id.Etiquetas {
			if datos, err = archivo.Poner(datos, append(en[:2:2], "etiquetas", e.Clave), e.Valor); err != nil {
				return nil, err
			}
		}
		return datos, nil
	})
}

// QuitarIdentidad borra una identidad guardada que no esté en uso.
func QuitarIdentidad(r Rutas, nombre string) error {
	h, err := leer(r)
	if err != nil {
		return err
	}
	base, _ := h.Perfil.Base()
	if _, ok := h.Perfil.Identidades[nombre]; !ok {
		if nombre == base {
			return &NoVale{Clave: nombre, Razon: "es la de base, la escrita arriba en perfil.yaml: no se quita"}
		}
		_, err := h.Perfil.Con(nombre)
		return &NoVale{Clave: nombre, Desconocida: true, Razon: err.Error()}
	}
	if h.Perfil.enUso == nombre {
		return &EnUso{Nombre: nombre, Otra: base}
	}
	return h.escribir(cambio{}, nombre, func(datos []byte) ([]byte, error) {
		ruta := []string{"identidades", nombre}
		if len(h.Perfil.Identidades) == 1 {
			ruta = ruta[:1] // era la última: se va el grupo entero
		}
		return archivo.Quitar(datos, ruta)
	})
}

// EnUso es el intento de quitar la identidad que está puesta.
type EnUso struct{ Nombre, Otra string }

func (e *EnUso) Error() string { return "la identidad «" + e.Nombre + "» está en uso" }

func nombres(hojas [][2]string, prefijo string) []string {
	var ns []string
	for _, h := range hojas {
		if strings.HasPrefix(h[0], prefijo) {
			ns = append(ns, h[0])
		}
	}
	return ns
}

// escribir aplica un cambio al archivo de la opción y lo guarda solo si lo
// que queda se sigue leyendo.
// GUARD -> El archivo nuevo pasa por el lector de siempre antes de pisar el
// de antes: un dato que lo rompería no llega al disco.
func (h *Hogar) escribir(c cambio, clave string, cambiar func([]byte) ([]byte, error)) error {
	ruta := h.Rutas.ArchivoPerfil()
	if c.prefs {
		ruta = h.Rutas.ArchivoPreferencias()
	}
	datos, err := os.ReadFile(ruta)
	if err != nil && !(c.prefs && os.IsNotExist(err)) {
		return err
	}
	nuevos, err := cambiar(datos)
	if err != nil {
		return &NoVale{Clave: clave, Dato: c.dato, Razon: err.Error()}
	}
	if c.prefs {
		_, err = LeerPreferenciasDe(nuevos)
	} else {
		_, err = LeerPerfilDe(nuevos)
	}
	if err != nil {
		return &NoVale{Clave: clave, Dato: c.dato, Razon: err.Error()}
	}
	return guardar(ruta, nuevos)
}

// guardar escribe el archivo entero de una vez: o queda el nuevo o el de antes.
// MOTIVO -> Si el archivo es un enlace (unos dotfiles), se escribe el de
// verdad y con sus permisos: cambiar una opción no rompe el enlace.
func guardar(ruta string, datos []byte) error {
	if real, err := filepath.EvalSymlinks(ruta); err == nil {
		ruta = real
	}
	modo := os.FileMode(0o600)
	if info, err := os.Stat(ruta); err == nil {
		modo = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".opciones-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(modo); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), ruta)
}
