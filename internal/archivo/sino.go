package archivo

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

// SiNo es un sí o un no tal como se escribe en los archivos de nubeiro: «sí»,
// «si» o «no», y también true/false.
// MOTIVO -> YAML 1.2 no lee «no» como falso; sin este tipo, «real: no» sería un error.
type SiNo bool

func (s *SiNo) UnmarshalYAML(n *yaml.Node) error {
	v, err := LeerSiNo(n.Value)
	if err != nil {
		return fmt.Errorf("línea %d: %w", n.Line, err)
	}
	*s = v
	return nil
}

// LeerSiNo lee un sí o un no escrito a mano (una opción, una respuesta).
func LeerSiNo(texto string) (SiNo, error) {
	switch strings.ToLower(strings.TrimSpace(texto)) {
	case "sí", "si", "s", "true", "yes":
		return true, nil
	case "no", "n", "false":
		return false, nil
	}
	return false, fmt.Errorf("«%s» no es sí ni no", texto)
}

// MarshalYAML lo escribe sin comillas.
// MOTIVO -> Como texto, la librería lo escribiría «"no"» por si alguien lo lee
// con YAML 1.1; nubeiro siempre lo lee con este tipo.
func (s SiNo) MarshalYAML() (any, error) {
	return &yaml.Node{Kind: yaml.ScalarNode, Value: s.String()}, nil
}

// String da «sí» o «no».
func (s SiNo) String() string {
	if s {
		return "sí"
	}
	return "no"
}

// Condicion lee un «cuando»: el valor sí/no del que depende y si va negado
// («no nat» se cumple con nat a no).
func Condicion(cuando string) (valor string, negada bool) {
	c := strings.TrimSpace(cuando)
	if v, ok := strings.CutPrefix(c, "no "); ok {
		return strings.TrimSpace(v), true
	}
	return c, false
}

// Cuando son los sí/no de los que depende un paso o una comprobación: uno
// («cuando: nat») o una lista que tiene que cumplirse entera
// («cuando: [privada, maquinas]»). Vacío se cumple siempre.
type Cuando []string

func (c *Cuando) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		if strings.TrimSpace(n.Value) != "" {
			*c = Cuando{n.Value}
		}
		return nil
	case yaml.SequenceNode:
		var l []string
		if err := n.Decode(&l); err != nil {
			return fmt.Errorf("línea %d: «cuando» es un sí/no o una lista de ellos", n.Line)
		}
		*c = l
		return nil
	}
	return fmt.Errorf("línea %d: «cuando» es un sí/no o una lista de ellos", n.Line)
}

// String escribe el cuando como en el archivo.
func (c Cuando) String() string {
	if len(c) == 1 {
		return c[0]
	}
	return "[" + strings.Join(c, ", ") + "]"
}
