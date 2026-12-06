package archivo

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// =============================================================================
// [DATA] HOJA DE VALORES
// Los valores de una receta en un fichero suelto, «valor: dato» por línea,
// para rellenarlos de una vez con lo que pide un enunciado. Tiene la forma de
// una variante sin nombre; el comentario de cada línea es solo para leer.
// =============================================================================

// LineaHoja es un valor de una hoja.
type LineaHoja struct {
	Clave      string
	Dato       Dato
	Linea      int    // al leer: en qué línea está
	Comentario string // al escribir: qué es, tras «#»
}

// LeerHoja lee una hoja en el orden en que está escrita. Una hoja vacía (o
// con todo comentado) no trae ninguna línea.
func LeerHoja(datos []byte) ([]LineaHoja, error) {
	var n yaml.Node
	if err := yaml.Unmarshal(datos, &n); err != nil {
		return nil, traducir(err)
	}
	if n.Kind == 0 || (n.Kind == yaml.DocumentNode && len(n.Content) == 0) {
		return nil, nil
	}
	raiz := n.Content[0]
	if raiz.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("línea %d: una hoja son pares «clave: valor»", raiz.Line)
	}
	var lineas []LineaHoja
	vistas := map[string]bool{}
	for i := 0; i+1 < len(raiz.Content); i += 2 {
		k := raiz.Content[i]
		if vistas[k.Value] {
			return nil, fmt.Errorf("línea %d: «%s» está dos veces", k.Line, k.Value)
		}
		vistas[k.Value] = true
		l := LineaHoja{Clave: k.Value, Linea: k.Line}
		if err := l.Dato.UnmarshalYAML(raiz.Content[i+1]); err != nil {
			return nil, err
		}
		lineas = append(lineas, l)
	}
	return lineas, nil
}

// EscribirHoja escribe una hoja: la cabecera como comentarios y una línea por
// valor, con su comentario detrás.
func EscribirHoja(cabecera []string, lineas []LineaHoja) ([]byte, error) {
	var b strings.Builder
	for _, c := range cabecera {
		b.WriteString("# " + c + "\n")
	}
	for _, l := range lineas {
		// MOTIVO -> El dato pasa por el escritor de YAML para que salga con
		// comillas solo cuando las necesita («a: b», un texto vacío).
		dato, err := yaml.Marshal(nodoDato(l.Dato))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", l.Clave, err)
		}
		b.WriteString(l.Clave + ": " + strings.TrimRight(string(dato), "\n"))
		if l.Comentario != "" {
			b.WriteString(" # " + l.Comentario)
		}
		b.WriteString("\n")
	}
	return []byte(b.String()), nil
}
