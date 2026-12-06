package archivo

import (
	"bytes"
	"fmt"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// =============================================================================
// [DATA] ESCRIBIR UNA TARIFA
// Al actualizar precios se cambian solo la fecha, la fuente y el precio o los
// tramos de los conceptos nuevos. Lo demás del archivo (comentarios, orden,
// lo que no se pidió) queda como estaba.
// =============================================================================

// EscribirTarifa devuelve el archivo de tarifa con la fecha, la fuente (si no
// está vacía) y los precios de los conceptos dados.
func EscribirTarifa(datos []byte, fecha, fuente string, conceptos map[string]Concepto) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(datos, &doc); err != nil {
		return nil, traducir(err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("la tarifa no es un mapa de YAML")
	}
	raiz := doc.Content[0]
	poner(raiz, "fecha", escalar(fecha))
	if fuente != "" {
		poner(raiz, "fuente", escalar(fuente))
	}
	todos := valorDe(raiz, "conceptos")
	if todos == nil || todos.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("la tarifa no tiene «conceptos»")
	}
	for nombre, c := range conceptos {
		n := valorDe(todos, nombre)
		if n == nil || n.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("la tarifa no tiene el concepto «%s»", nombre)
		}
		// El precio nuevo va donde estaba el viejo (antes de «pide»).
		donde := min(quitar(n, "precio"), quitar(n, "tramos"))
		if c.Precio != nil {
			meter(n, donde, "precio", numeroYAML(*c.Precio))
			continue
		}
		// Un concepto escrito en una línea pasa a varias para que sus
		// tramos se lean uno por línea.
		n.Style = 0
		lista := &yaml.Node{Kind: yaml.SequenceNode}
		for _, tr := range c.Tramos {
			m := &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
			if tr.GB != 0 {
				m.Content = append(m.Content, escalar("gb"), numeroYAML(tr.GB))
			}
			m.Content = append(m.Content, escalar("precio"), numeroYAML(tr.Precio))
			lista.Content = append(lista.Content, m)
		}
		meter(n, donde, "tramos", lista)
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	return b.Bytes(), enc.Close()
}

func numeroYAML(v float64) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: strconv.FormatFloat(v, 'f', -1, 64)}
}

// valorDe da el valor de una clave de un mapa, o nil.
func valorDe(m *yaml.Node, clave string) *yaml.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == clave {
			return m.Content[i+1]
		}
	}
	return nil
}

// poner cambia el valor de una clave, conservando su comentario, o la añade
// al final.
func poner(m *yaml.Node, clave string, v *yaml.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == clave {
			viejo := m.Content[i+1]
			v.LineComment, v.HeadComment, v.FootComment = viejo.LineComment, viejo.HeadComment, viejo.FootComment
			m.Content[i+1] = v
			return
		}
	}
	m.Content = append(m.Content, escalar(clave), v)
}

// quitar borra una clave de un mapa y da dónde estaba; si no estaba, el final.
func quitar(m *yaml.Node, clave string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == clave {
			m.Content = append(m.Content[:i], m.Content[i+2:]...)
			return i
		}
	}
	return len(m.Content)
}

// meter pone una clave nueva en esa posición del mapa.
func meter(m *yaml.Node, i int, clave string, v *yaml.Node) {
	i = min(i, len(m.Content))
	m.Content = append(m.Content[:i], append([]*yaml.Node{escalar(clave), v}, m.Content[i:]...)...)
}
