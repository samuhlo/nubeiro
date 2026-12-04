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
	Marca  string
	Clave  string
	Valor  string
	Origen string
	Error  *Error
}

// Escribir saca las filas alineando clave y valor entre todas las normales.
func Escribir(w io.Writer, filas []Fila) {
	anchoClave, anchoValor := 0, 0
	for _, f := range filas {
		if f.Error == nil {
			anchoClave = max(anchoClave, ancho(f.Clave))
			anchoValor = max(anchoValor, ancho(f.Valor))
		}
	}
	for _, f := range filas {
		if f.Error != nil {
			fmt.Fprintln(w, LineaError(*f.Error))
			continue
		}
		linea := relleno(f.Marca, 7) + relleno(f.Clave, anchoClave+3)
		if f.Origen == "" {
			linea += f.Valor
		} else {
			linea += relleno(f.Valor, anchoValor+3) + "[" + f.Origen + "]"
		}
		fmt.Fprintln(w, linea)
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
