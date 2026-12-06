package valores

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// =============================================================================
// [CORE] SUSTITUIR
// Pone en una orden lo que dicen sus «{…}», justo antes de lanzarla o de
// enseñarla. Lo que se pone se cita como en bash según dónde caiga, para que
// la línea se lea igual que se lanza.
// =============================================================================

// Entorno es todo lo que una sustitución puede necesitar en un paso.
type Entorno struct {
	Form      *Formulario
	Guardados map[string]any // lo que han guardado los pasos anteriores
	Cuenta    string
	Region    string // la del paso

	Elemento    any // el de «repite»
	HayElemento bool
	Escenario   string // el de una línea de «calcula»

	MiIP            func() (string, error)
	LeerFichero     func(nombre string) ([]byte, error)
	EscribirFichero func(nombre string, datos []byte) (ruta string, err error)

	// Pendiente enseña lo que todavía no se sabe como «<nombre>» en vez de fallar.
	Pendiente bool

	// EtiquetasDeFuera van después de las del perfil y las del formulario: las
	// de la receta que llama a una pieza y las del paso, ya sustituidas.
	EtiquetasDeFuera archivo.Ordenado[string]

	miIP string
}

type comillas int

const (
	fuera comillas = iota
	simples
	dobles
)

// Sustituir pone los valores en una orden.
func (e *Entorno) Sustituir(texto string) (string, error) {
	if _, err := archivo.Marcas(texto); err != nil {
		return "", err
	}
	var b strings.Builder
	estado := fuera
	for i := 0; i < len(texto); i++ {
		c := texto[i]
		switch {
		case c == '{':
			// GUARD -> Marcas ya ha comprobado arriba que cada «{» tiene su «}».
			fin := strings.IndexByte(texto[i:], '}')
			ms, _ := archivo.Marcas(texto[i : i+fin+1])
			trozo, err := e.marca(ms[0], estado)
			if err != nil {
				return "", err
			}
			b.WriteString(trozo)
			i += fin
			continue
		case c == '\\' && estado != simples && i+1 < len(texto):
			b.WriteByte(c)
			i++
			c = texto[i]
		case c == '\'' && estado == fuera:
			estado = simples
		case c == '\'' && estado == simples:
			estado = fuera
		case c == '"' && estado == fuera:
			estado = dobles
		case c == '"' && estado == dobles:
			estado = fuera
		}
		b.WriteByte(c)
	}
	return b.String(), nil
}

// Texto sustituye sin citar nada: para datos que no van a una línea de bash
// (la región de un paso, lo que se le da a una pieza).
func (e *Entorno) Texto(texto string) (string, error) {
	if _, err := archivo.Marcas(texto); err != nil {
		return "", err
	}
	return reemplazar(texto, func(m archivo.Marca) (string, error) {
		if m.Clase == "etiquetas" || m.Clase == "fichero" {
			return e.marca(m, fuera)
		}
		vs, _, err := e.resolver(m)
		return strings.Join(vs, ","), err
	})
}

// marca resuelve una sustitución y la escribe según las comillas en las que cae.
func (e *Entorno) marca(m archivo.Marca, estado comillas) (string, error) {
	switch m.Clase {
	case "etiquetas":
		return e.etiquetas(m.Nombre, m.Papel)
	case "fichero":
		ruta, err := e.fichero(m.Nombre)
		if err != nil {
			return "", err
		}
		return citar([]string{ruta}, estado), nil
	case "fichero64":
		b64, err := e.base64(m.Nombre, nil)
		if err != nil {
			return "", err
		}
		return citar([]string{b64}, estado), nil
	}
	valores, pendiente, err := e.resolver(m)
	if err != nil {
		return "", err
	}
	if pendiente {
		return valores[0], nil
	}
	return citar(valores, estado), nil
}

// resolver da el dato (o los datos, si es una lista) de una sustitución.
// pendiente dice que es un «<nombre>» de algo que aún no se sabe.
func (e *Entorno) resolver(m archivo.Marca) (valores []string, pendiente bool, err error) {
	uno := func(s string) ([]string, bool, error) { return []string{s}, false, nil }
	if m.Clase == "patron" {
		s, err := e.Form.Resolver("{" + m.Texto + "}")
		return []string{s}, false, err
	}
	if m.Clase != "" {
		return nil, false, fmt.Errorf("«{%s}» no es una sustitución que nubeiro conozca", m.Texto)
	}
	switch m.Nombre {
	case "perfil":
		if d, ok := e.Form.perfil.Dato(m.Campo); ok {
			return uno(d)
		}
		return nil, false, fmt.Errorf("el perfil no tiene «%s»", m.Campo)
	case "cuenta":
		if e.Cuenta == "" {
			return e.pendiente(m, "sin conectar no se sabe la cuenta")
		}
		if m.Campo == "fin" && len(e.Cuenta) >= 4 {
			return uno(e.Cuenta[len(e.Cuenta)-4:])
		}
		return uno(e.Cuenta)
	case "region":
		return uno(e.Region)
	case "mi_ip":
		if e.miIP == "" {
			if e.MiIP == nil {
				return e.pendiente(m, "no se sabe cómo averiguar tu ip")
			}
			ip, err := e.MiIP()
			if err != nil {
				return nil, false, fmt.Errorf("no se pudo averiguar tu ip: %w", err)
			}
			e.miIP = strings.TrimSpace(ip) + "/32"
		}
		return uno(e.miIP)
	case "escenario":
		return uno(e.Escenario)
	case "elemento":
		if !e.HayElemento {
			return nil, false, fmt.Errorf("«{%s}» solo vale en un paso con «repite»", m.Texto)
		}
		// MOTIVO -> En el plan el elemento es «<lista>»: su campo tampoco se sabe.
		if s, ok := e.Elemento.(string); ok && e.Pendiente && m.Campo != "" && strings.HasPrefix(s, "<") {
			return e.pendiente(m, "")
		}
		return uno(campo(e.Elemento, m.Campo))
	}
	if g, ok := e.Guardados[m.Nombre]; ok {
		if lista, ok := g.([]any); ok && m.Campo == "" {
			var vs []string
			for _, x := range lista {
				vs = append(vs, texto(x))
			}
			return vs, false, nil
		}
		return uno(campo(g, m.Campo))
	}
	if v := e.Form.Valor(m.Nombre); v != nil {
		if v.Dato.EsLista {
			return v.Dato.Lista, false, nil
		}
		return uno(v.Dato.Texto)
	}
	return e.pendiente(m, "ningún paso anterior lo ha guardado")
}

func (e *Entorno) pendiente(m archivo.Marca, porque string) ([]string, bool, error) {
	if e.Pendiente {
		return []string{"<" + m.Texto + ">"}, true, nil
	}
	return nil, false, fmt.Errorf("«{%s}» no se sabe todavía: %s", m.Texto, porque)
}

// etiquetas escribe la opción de etiquetas del proveedor para ese tipo:
// Name (del valor que se diga, o de <tipo>_nombre), las del perfil y las de
// la receta, que ganan si se repiten.
func (e *Entorno) etiquetas(tipo, valorNombre string) (string, error) {
	cfg := e.Form.prov.Etiquetas
	if cfg.Opcion == "" {
		return "", fmt.Errorf("el proveedor %s no dice cómo se ponen etiquetas", e.Form.prov.Proveedor)
	}
	type par struct{ k, v string }
	var pares []par
	poner := func(k, v string) {
		// Una etiqueta vacía no se pone (un «proyecto» que la variante no da).
		if v == "" {
			return
		}
		for i := range pares {
			if pares[i].k == k {
				pares[i].v = v
				return
			}
		}
		pares = append(pares, par{k, v})
	}
	if valorNombre == "" {
		valorNombre = tipo + "_nombre"
	}
	if vs, _, err := e.resolver(archivo.Marca{Texto: valorNombre, Nombre: valorNombre}); err == nil && len(vs) == 1 {
		poner("Name", vs[0])
	}
	for _, p := range e.Form.perfil.Etiquetas {
		v, err := e.Form.Resolver(p.Valor)
		if err != nil {
			return "", err
		}
		poner(p.Clave, v)
	}
	for _, k := range e.Form.cab.Etiquetas.Claves {
		v, err := e.Texto(e.Form.cab.Etiquetas.Mapa[k])
		if err != nil {
			return "", err
		}
		poner(k, v)
	}
	for _, k := range e.EtiquetasDeFuera.Claves {
		poner(k, e.EtiquetasDeFuera.Mapa[k])
	}
	var lista []string
	for _, p := range pares {
		una := strings.ReplaceAll(cfg.Una, "{clave}", p.k)
		lista = append(lista, strings.ReplaceAll(una, "{valor}", p.v))
	}
	arg := strings.ReplaceAll(cfg.Forma, "{tipo}", tipo)
	arg = strings.ReplaceAll(arg, "{lista}", strings.Join(lista, ","))
	return cfg.Opcion + " " + citar([]string{arg}, fuera), nil
}

// fichero escribe el fichero con sus sustituciones hechas y da su ruta.
func (e *Entorno) fichero(nombre string) (string, error) {
	if e.LeerFichero == nil || e.EscribirFichero == nil {
		if e.Pendiente {
			return "<fichero:" + nombre + ">", nil
		}
		return "", fmt.Errorf("no se puede usar el fichero «%s» aquí", nombre)
	}
	hecho, err := e.contenido(nombre, nil)
	if err != nil {
		return "", err
	}
	return e.EscribirFichero(nombre, []byte(hecho))
}

// Contenido es un fichero de junto a la receta con sus sustituciones hechas,
// sin escribirlo en ningún sitio (el guion de una pieza de máquina, para
// mandarlo por ssh).
func (e *Entorno) Contenido(nombre string) (string, error) { return e.contenido(nombre, nil) }

// base64 es el fichero con sus sustituciones hechas, en base64.
func (e *Entorno) base64(nombre string, abiertos []string) (string, error) {
	datos, err := e.contenido(nombre, abiertos)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString([]byte(datos)), nil
}

// contenido es el fichero con sus sustituciones hechas. Puede llevar otro
// fichero en base64 (el user-data de una plantilla de lanzamiento); abiertos
// son los que ya se están leyendo, para no entrar en bucle.
func (e *Entorno) contenido(nombre string, abiertos []string) (string, error) {
	if slices.Contains(abiertos, nombre) {
		return "", fmt.Errorf("el fichero «%s» se usa a sí mismo", nombre)
	}
	abiertos = append(abiertos, nombre)
	if e.LeerFichero == nil {
		return "", fmt.Errorf("no se puede usar el fichero «%s» aquí", nombre)
	}
	datos, err := e.LeerFichero(nombre)
	if err != nil {
		return "", fmt.Errorf("no hay ningún fichero «%s» junto a la receta", nombre)
	}
	hecho, err := archivo.ReemplazarLaxas(string(datos), func(m archivo.Marca) (string, error) {
		if m.Clase == "fichero64" {
			return e.base64(m.Nombre, abiertos)
		}
		vs, _, err := e.resolver(m)
		return strings.Join(vs, ","), err
	})
	if err != nil {
		return "", fmt.Errorf("fichero «%s»: %w", nombre, err)
	}
	return hecho, nil
}

var seguro = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// citar escribe los datos para que caigan bien donde van: fuera de comillas,
// cada uno citado si hace falta y separados por espacios (varios argumentos);
// dentro de comillas, escapados y separados por comas.
func citar(vs []string, estado comillas) string {
	partes := make([]string, len(vs))
	for i, v := range vs {
		switch estado {
		case simples:
			partes[i] = strings.ReplaceAll(v, "'", `'\''`)
		case dobles:
			r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`")
			partes[i] = r.Replace(v)
		default:
			if seguro.MatchString(v) {
				partes[i] = v
			} else {
				partes[i] = "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
			}
		}
	}
	if estado == fuera {
		return strings.Join(partes, " ")
	}
	return strings.Join(partes, ",")
}

// campo saca un campo de un dato guardado («elemento.Key»).
func campo(v any, nombre string) string {
	if nombre == "" {
		return texto(v)
	}
	if m, ok := v.(map[string]any); ok {
		return texto(m[nombre])
	}
	return ""
}

func texto(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return fmt.Sprint(t)
	case bool:
		return fmt.Sprint(t)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// Resolver calcula un texto con los valores actuales del formulario, el
// perfil y los patrones (por ejemplo, el valor de una etiqueta del perfil).
func (f *Formulario) Resolver(texto string) (string, error) {
	hechos := map[string]bool{}
	for _, v := range f.orden {
		hechos[v.Nombre] = true
	}
	return reemplazar(texto, func(m archivo.Marca) (string, error) {
		if m.Clase == "" && m.Nombre == "alumno" && f.por["alumno"] == nil {
			return f.perfil.Alumno, nil
		}
		return f.marcaDeValor(m, hechos, map[string]bool{})
	})
}
