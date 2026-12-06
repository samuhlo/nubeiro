// =============================================================================
// [UI] MODO PLANO
// Salida línea a línea para scripts, agentes y quien no quiere pantalla
// completa: «[ok]   clave   valor   [origen]» y, para los fallos,
// «[ERR] :: CODIGO :: clave: valor · reason: …».
// =============================================================================

package plano

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// Marcas de una fila.
const (
	Ok        = "[ok]"
	Nada      = "[--]" // no se pudo mirar o no se sabe
	Esperando = "[..]"
)

// Error es una línea de fallo: un código fijo y pares clave-valor.
type Error struct {
	Codigo string
	Campos [][2]string
}

// Fila es una línea de salida: una fila normal o, si Error no es nil, un fallo.
type Fila struct {
	Marca   string
	Clave   string
	Valor   string
	Origen  string
	Error   *Error
	Ordenes []string // se escriben debajo como «       $ orden» (--ordenes)
	// Apartado, si no está vacío, hace de la fila un título («// identidad»)
	// que separa las que siguen sin romper su alineado.
	Apartado string
}

// Escribir saca las filas alineando clave y valor entre todas las normales.
func Escribir(w io.Writer, filas []Fila) {
	anchoClave, anchoValor := 0, 0
	for _, f := range filas {
		if f.Error == nil && f.Apartado == "" {
			anchoClave = max(anchoClave, ancho(f.Clave))
			if f.Origen != "" {
				anchoValor = max(anchoValor, ancho(f.Valor))
			}
		}
	}
	for _, f := range filas {
		if f.Apartado != "" {
			fmt.Fprintln(w, "// "+f.Apartado)
			continue
		}
		if f.Error != nil {
			fmt.Fprintln(w, LineaError(*f.Error))
		} else {
			linea := relleno(f.Marca, 7) + relleno(f.Clave, anchoClave+3)
			if f.Origen == "" {
				linea += f.Valor
			} else {
				linea += relleno(f.Valor, anchoValor+3) + "[" + f.Origen + "]"
			}
			fmt.Fprintln(w, strings.TrimRight(linea, " "))
		}
		for _, o := range f.Ordenes {
			fmt.Fprintln(w, "       $ "+o)
		}
	}
}

// LineaError escribe un fallo en su forma fija.
func LineaError(e Error) string {
	pares := make([]string, len(e.Campos))
	for i, c := range e.Campos {
		pares[i] = c[0] + ": " + c[1]
	}
	return "[ERR] :: " + e.Codigo + " :: " + strings.Join(pares, " · ")
}

func ancho(s string) int { return utf8.RuneCountInString(s) }

func relleno(s string, n int) string {
	if d := n - ancho(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// Tabla saca filas de columnas alineadas. La primera columna es una marca de
// un carácter («▸» o nada) y va pegada; entre las demás hay tres espacios.
func Tabla(w io.Writer, filas [][]string) {
	anchos := map[int]int{}
	for _, f := range filas {
		for i, c := range f {
			anchos[i] = max(anchos[i], ancho(c))
		}
	}
	for _, f := range filas {
		var b strings.Builder
		for i, c := range f {
			switch {
			case i == 0:
				b.WriteString(relleno(c, 1) + " ")
			case i == len(f)-1:
				b.WriteString(c)
			default:
				b.WriteString(relleno(c, anchos[i]+3))
			}
		}
		fmt.Fprintln(w, strings.TrimRight(b.String(), " "))
	}
}
