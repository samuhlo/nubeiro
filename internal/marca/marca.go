// =============================================================================
// [UI] MARCA EN TERMINAL
// La marca de nubeiro fuera de la pantalla y dentro de ella: los cuatro
// colores, el título «// 00N», el logo con su apertura y el indicador de
// trabajo. El logo se dibuja en un lienzo de medios bloques, con la gramática
// del de n_ein: un píxel es una celda de ancho y media de alto.
// Las propuestas y su fuente están en docs/design/marca/.
// =============================================================================

package marca

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/term"
)

// Los cuatro colores de brand.json de n_ein (docs/design/terminal.md).
const (
	Carbon    = "#0B0B0B"
	Concrete  = "#FAF3F0"
	Structure = "#737373"
	Yellow    = "#FFCA40"
)

// Pintor decide una vez si hay color: sin terminal, con NO_COLOR o con
// TERM=dumb todo sale en texto solo.
type Pintor struct{ Color bool }

// ParaSalida da el pintor de una salida: con color solo si es una terminal.
func ParaSalida(w io.Writer) Pintor {
	f, ok := w.(*os.File)
	return Pintor{Color: ok && term.IsTerminal(f.Fd()) && ConColor()}
}

// ConColor dice si el entorno deja pintar con color.
func ConColor() bool {
	_, sin := os.LookupEnv("NO_COLOR")
	return !sin && os.Getenv("TERM") != "dumb"
}

func rgb(hex string) (r, g, b int64) {
	r, _ = strconv.ParseInt(hex[1:3], 16, 64)
	g, _ = strconv.ParseInt(hex[3:5], 16, 64)
	b, _ = strconv.ParseInt(hex[5:7], 16, 64)
	return r, g, b
}

// Tinta pinta un texto de un color.
func (p Pintor) Tinta(hex, texto string) string {
	if !p.Color || texto == "" || len(hex) != 7 {
		return texto
	}
	r, g, b := rgb(hex)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[39m", r, g, b, texto)
}

func (p Pintor) fondo(hex, texto string) string {
	if !p.Color || texto == "" || len(hex) != 7 {
		return texto
	}
	r, g, b := rgb(hex)
	return fmt.Sprintf("\x1b[48;2;%d;%d;%dm%s\x1b[49m", r, g, b, texto)
}

// Fuerte pone un texto en negrita.
func (p Pintor) Fuerte(texto string) string {
	if !p.Color || texto == "" {
		return texto
	}
	return "\x1b[1m" + texto + "\x1b[22m"
}

// Titulo es «// 00N  TÍTULO», con las barras en amarillo y el número en gris.
func (p Pintor) Titulo(numero int, titulo string) string {
	return p.Tinta(Yellow, "//") + " " + p.Tinta(Structure, fmt.Sprintf("%03d", numero)) + "  " + p.Tinta(Concrete, titulo)
}

// =============================================================================
// [UI] LIENZO
// =============================================================================

// Lienzo es una rejilla de píxeles con el color de cada uno; vacío, apagado.
// Dos filas de píxeles hacen una fila de celdas.
type Lienzo struct {
	Ancho, Alto int // en píxeles; Alto es par
	px          [][]string
}

func nuevoLienzo(ancho, alto int) Lienzo {
	px := make([][]string, alto)
	for y := range px {
		px[y] = make([]string, ancho)
	}
	return Lienzo{Ancho: ancho, Alto: alto, px: px}
}

func (l Lienzo) pon(x, y int, color string) {
	if x >= 0 && x < l.Ancho && y >= 0 && y < l.Alto {
		l.px[y][x] = color
	}
}

// Celda es una celda de la terminal: su glifo y sus colores. Sin glifo es un
// blanco; sin Fondo, el de la terminal.
type Celda struct{ Glifo, Tinta, Fondo string }

// Celdas es el lienzo en medios bloques, celda a celda. Una celda con dos
// píxeles de distinto color lleva el de arriba como tinta y el de abajo
// como fondo.
func Celdas(l Lienzo) [][]Celda {
	filas := make([][]Celda, l.Alto/2)
	for f := range filas {
		filas[f] = make([]Celda, l.Ancho)
		for x := range filas[f] {
			arriba, abajo := l.px[2*f][x], l.px[2*f+1][x]
			switch {
			case arriba == "" && abajo == "":
			case abajo == "":
				filas[f][x] = Celda{Glifo: "▀", Tinta: arriba}
			case arriba == "":
				filas[f][x] = Celda{Glifo: "▄", Tinta: abajo}
			case arriba == abajo:
				filas[f][x] = Celda{Glifo: "█", Tinta: arriba}
			default:
				filas[f][x] = Celda{Glifo: "▀", Tinta: arriba, Fondo: abajo}
			}
		}
	}
	return filas
}

// Lineas escribe el lienzo en medios bloques, una línea por fila de celdas y
// sin blancos al final. Sin color, una celda de dos colores sale entera.
func (p Pintor) Lineas(l Lienzo) []string {
	celdas := Celdas(l)
	lineas := make([]string, len(celdas))
	for f, fila := range celdas {
		var b strings.Builder
		// Los blancos se guardan hasta que llega algo pintado: así no
		// quedan al final de la línea.
		blancos := 0
		for _, c := range fila {
			switch {
			case c.Glifo == "":
				blancos++
				continue
			case c.Fondo != "" && !p.Color:
				c.Glifo = "█"
			}
			b.WriteString(strings.Repeat(" ", blancos))
			blancos = 0
			pintada := p.Tinta(c.Tinta, c.Glifo)
			if c.Fondo != "" {
				pintada = p.fondo(c.Fondo, pintada)
			}
			b.WriteString(pintada)
		}
		lineas[f] = b.String()
	}
	return lineas
}

// Letras de 5 × 7 píxeles (la i mide 3): las de n_ein, más la b.
var letras = map[rune][7]string{
	'n': {".....", ".....", "####.", "#...#", "#...#", "#...#", "#...#"},
	'u': {".....", ".....", "#...#", "#...#", "#...#", "#...#", ".####"},
	'b': {"#....", "#....", "####.", "#...#", "#...#", "#...#", "####."},
	'e': {".....", ".....", ".###.", "#...#", "#####", "#....", ".###."},
	'i': {".#.", "...", "##.", ".#.", ".#.", ".#.", "###"},
	'r': {".....", ".....", "#.##.", "##..#", "#....", "#....", "#...."},
	'o': {".....", ".....", ".###.", "#...#", "#...#", "#...#", ".###."},
}

var palabra = []rune("nubeiro")

// sitio es dónde cae una letra de la palabra.
type sitio struct {
	letra rune
	x     int
}

// sitios coloca las letras de la palabra con ese hueco entre ellas y dice
// cuánto ocupan.
func sitios(hueco int) (donde []sitio, total int) {
	x := 0
	for _, r := range palabra {
		donde = append(donde, sitio{r, x})
		x += len(letras[r][0]) + hueco
	}
	return donde, x - hueco
}

// cadaPixel recorre los píxeles encendidos de una letra: su columna en el
// lienzo y su fila dentro de la letra.
func cadaPixel(s sitio, fn func(x, fila int)) {
	for fila, linea := range letras[s.letra] {
		for col, p := range linea {
			if p == '#' {
				fn(s.x+col, fila)
			}
		}
	}
}

// azar es el mismo de n_ein: parece al azar y es siempre el mismo, para que
// la apertura se pueda comprobar fotograma a fotograma.
func azar(x, y, semilla int) float64 {
	h := uint32(int32(x)*374761393) ^ uint32(int32(y)*668265263) ^ uint32(int32(semilla)*982451653)
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / 4294967296
}
