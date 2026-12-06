package orden

import (
	"errors"
	"strings"
)

// Partir separa una orden escrita como en la terminal en sus argumentos, con
// las reglas de comillas de bash: comillas simples literales, dobles con
// \" y \\ escapados, barra invertida fuera de comillas y «\» + salto de línea
// como continuación. No hay expansión de variables ni comodines: lo que se
// lanza es exactamente lo escrito.
func Partir(orden string) ([]string, error) {
	var (
		args   []string
		actual strings.Builder
		hayArg bool // distingue '' (argumento vacío) de nada
		r      = []rune(orden)
		simple bool
		doble  bool
	)
	cerrar := func() {
		if hayArg {
			args = append(args, actual.String())
		}
		actual.Reset()
		hayArg = false
	}
	for i := 0; i < len(r); i++ {
		c := r[i]
		switch {
		case simple:
			if c == '\'' {
				simple = false
			} else {
				actual.WriteRune(c)
			}
		case doble:
			switch {
			case c == '"':
				doble = false
			case c == '\\' && i+1 < len(r) && (r[i+1] == '"' || r[i+1] == '\\'):
				i++
				actual.WriteRune(r[i])
			default:
				actual.WriteRune(c)
			}
		case c == '\'':
			simple, hayArg = true, true
		case c == '"':
			doble, hayArg = true, true
		case c == '\\' && i+1 < len(r):
			i++
			if r[i] != '\n' {
				actual.WriteRune(r[i])
				hayArg = true
			}
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			cerrar()
		default:
			actual.WriteRune(c)
			hayArg = true
		}
	}
	if simple || doble {
		return nil, errors.New("comilla sin cerrar")
	}
	cerrar()
	if len(args) == 0 {
		return nil, errors.New("orden vacía")
	}
	return args, nil
}
