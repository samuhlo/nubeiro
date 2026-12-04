package archivo

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// =============================================================================
// [DATA] LEER YAML
// Todos los archivos de nubeiro se leen así: las claves que el formato no
// conoce son un error con su línea, también dentro de pasos, valores y
// esperas, y los errores salen en castellano.
// =============================================================================

// Decodificar lee YAML en destino. Un archivo vacío deja destino como estaba.
// BLINDAJE -> Una errata en una clave no se ignora en silencio.
func Decodificar(datos []byte, destino any) error {
	var n yaml.Node
	if err := yaml.Unmarshal(datos, &n); err != nil {
		return traducir(err)
	}
	if n.Kind == 0 || (n.Kind == yaml.DocumentNode && len(n.Content) == 0) {
		return nil
	}
	return DecodificarNodo(&n, destino)
}

// DecodificarNodo es Decodificar sobre un nodo ya leído. Los tipos con
// UnmarshalYAML propio lo usan para no perder la revisión de claves.
func DecodificarNodo(n *yaml.Node, destino any) error {
	if errs := revisarClaves(n, reflect.TypeOf(destino)); len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return traducir(n.Decode(destino))
}

var tipoUnmarshaler = reflect.TypeFor[yaml.Unmarshaler]()

// revisarClaves recorre el nodo a la vez que el tipo de destino y apunta cada
// clave que el tipo no tiene. Los tipos con UnmarshalYAML propio se revisan
// a sí mismos (con DecodificarNodo) y aquí se saltan.
func revisarClaves(n *yaml.Node, t reflect.Type) []string {
	for n.Kind == yaml.DocumentNode && len(n.Content) == 1 {
		n = n.Content[0]
	}
	if n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	for t.Kind() == reflect.Pointer {
		if t.Implements(tipoUnmarshaler) {
			return nil
		}
		t = t.Elem()
	}
	if t.Implements(tipoUnmarshaler) || reflect.PointerTo(t).Implements(tipoUnmarshaler) {
		return nil
	}
	var errs []string
	switch t.Kind() {
	case reflect.Struct:
		if n.Kind != yaml.MappingNode {
			return nil
		}
		campos := camposYAML(t)
		for i := 0; i+1 < len(n.Content); i += 2 {
			k, v := n.Content[i], n.Content[i+1]
			ft, ok := campos[k.Value]
			if !ok {
				errs = append(errs, fmt.Sprintf("línea %d: clave desconocida «%s»%s", k.Line, k.Value, pista(k.Value)))
				continue
			}
			errs = append(errs, revisarClaves(v, ft)...)
		}
	case reflect.Slice, reflect.Array:
		if n.Kind == yaml.SequenceNode {
			for _, e := range n.Content {
				errs = append(errs, revisarClaves(e, t.Elem())...)
			}
		}
	case reflect.Map:
		if n.Kind == yaml.MappingNode {
			for i := 1; i < len(n.Content); i += 2 {
				errs = append(errs, revisarClaves(n.Content[i], t.Elem())...)
			}
		}
	}
	return errs
}

// camposYAML da el nombre YAML de cada campo del struct y su tipo, con los
// campos «,inline» abiertos.
func camposYAML(t reflect.Type) map[string]reflect.Type {
	campos := map[string]reflect.Type{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		etiqueta := f.Tag.Get("yaml")
		nombre, opciones, _ := strings.Cut(etiqueta, ",")
		if nombre == "-" {
			continue
		}
		if strings.Contains(opciones, "inline") {
			for k, v := range camposYAML(f.Type) {
				campos[k] = v
			}
			continue
		}
		if nombre == "" {
			nombre = strings.ToLower(f.Name)
		}
		campos[nombre] = f.Type
	}
	return campos
}

var (
	reClave    = regexp.MustCompile(`^line (\d+): field (.+) not found in type .+$`)
	reTipo     = regexp.MustCompile("^line (\\d+): cannot unmarshal !!\\w+ `(.*)` into .+$")
	reLinea    = regexp.MustCompile(`^line (\d+): (.+)$`)
	reSintaxis = regexp.MustCompile(`^yaml: line (\d+): (.+)$`)
)

// traducir pasa los errores de la librería de YAML a frases cortas en castellano.
func traducir(err error) error {
	if err == nil {
		return nil
	}
	var te *yaml.TypeError
	if errors.As(err, &te) {
		frases := make([]string, len(te.Errors))
		for i, e := range te.Errors {
			frases[i] = traducirLinea(e)
		}
		return errors.New(strings.Join(frases, "; "))
	}
	if m := reSintaxis.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Errorf("línea %s: el yaml no se entiende (%s)", m[1], m[2])
	}
	return err
}

// pista explica una clave que no parece una clave: en un mapa entre llaves,
// una coma sin comillas parte el texto y lo de después pasa por una clave.
func pista(clave string) string {
	if strings.ContainsAny(clave, " ()«»") {
		return ": ¿una coma dentro de un texto sin comillas? ponlo entre comillas"
	}
	return ""
}

func traducirLinea(e string) string {
	if m := reClave.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: clave desconocida «%s»", m[1], m[2])
	}
	if m := reTipo.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: «%s» no vale aquí", m[1], m[2])
	}
	if m := reLinea.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: %s", m[1], m[2])
	}
	return e
}
