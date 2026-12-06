// =============================================================================
// [UI] ESTILO
// Lo que comparten todas las vistas, con las reglas de n_ein (terminal.md):
// cuatro colores, cabecera «nubeiro   vista   contexto», título «// 00N»,
// filas «clave   valor   [origen]», pie de teclas separadas por « · ».
// =============================================================================

package pantalla

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Los cuatro colores de brand.json de n_ein. No hay más.
var (
	carbon    = lipgloss.Color("#0B0B0B") // fondo
	concrete  = lipgloss.Color("#FAF3F0") // texto
	structure = lipgloss.Color("#737373") // origen, ayudas, pendiente, órdenes
	yellow    = lipgloss.Color("#FFCA40") // cursor, marcas, logo, lo que pide atención

	estiloTexto    = lipgloss.NewStyle().Foreground(concrete)
	estiloGris     = lipgloss.NewStyle().Foreground(structure)
	estiloAmarillo = lipgloss.NewStyle().Foreground(yellow)
)

func texto(s string) string    { return estiloTexto.Render(s) }
func gris(s string) string     { return estiloGris.Render(s) }
func amarillo(s string) string { return estiloAmarillo.Render(s) }

// ancho es lo que ocupa un texto en la terminal, sin contar los colores.
func ancho(s string) int { return ansi.StringWidth(s) }

// rellenar alarga un texto (con o sin color) hasta n columnas.
func rellenar(s string, n int) string {
	if d := n - ancho(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// recortar corta un texto a n columnas, con «…» si no cabe.
func recortar(s string, n int) string {
	if n <= 0 || ancho(s) <= n {
		return s
	}
	return ansi.Truncate(s, n, "…")
}

// centrar pone un texto en medio de un ancho.
func centrar(s string, total int) string {
	if d := (total - ancho(s)) / 2; d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

// cabecera es la primera línea de las vistas de dentro:
// «  nubeiro   contexto        academy · us-east-1 · …». En una cuenta real,
// la línea de contexto va en amarillo.
func cabecera(vista, linea string, real bool) string {
	ctx := gris(linea)
	if real {
		ctx = amarillo(linea)
	}
	return "  " + texto("nubeiro") + "   " + rellenar(texto(vista), 16) + ctx
}

// titulo es «  // 001  CONTEXTO», con las barras en amarillo; detalle va
// después, en minúsculas («· academy · pegar credenciales»).
func titulo(numero, nombre, detalle string) string {
	t := "  " + amarillo("//") + " " + texto(numero+"  "+strings.ToUpper(nombre))
	if detalle != "" {
		t += texto(" · " + detalle)
	}
	return t
}

// pie son las teclas de la vista: «enter usar · p pegar · q salir».
func pie(teclas ...string) string {
	return "  " + gris(strings.Join(teclas, " · "))
}

// Fila es una línea de tres columnas: clave, valor y origen.
type Fila struct {
	Marca  string // «✓», «✗», «·»; vacía en las listas con cursor
	Clave  string
	Valor  string
	Estado string // cuarta columna opcional (contexto: «conectado · 3 h»)
	Origen string
	Aviso  bool // el valor pide atención: va en amarillo
	// OrigenLibre pinta el origen sin corchetes: es un dato más, no de
	// dónde sale el valor (el contexto de una ejecución).
	OrigenLibre bool
	Debajo      []string // líneas debajo (órdenes, porqué)
}

// filas pinta filas alineadas; cursor señala una con «▸» (-1: ninguna).
func filas(fs []Fila, cursor int) []string {
	var aClave, aValor, aEstado int
	for _, f := range fs {
		aClave = max(aClave, ancho(f.Clave))
		aValor = max(aValor, ancho(f.Valor))
		aEstado = max(aEstado, ancho(f.Estado))
	}
	var out []string
	for i, f := range fs {
		marca := "  "
		switch {
		case i == cursor:
			marca = amarillo("▸") + " "
		case f.Marca == "✗":
			marca = amarillo("✗") + " "
		case f.Marca == "·":
			marca = gris("·") + " "
		case f.Marca != "":
			marca = texto(f.Marca) + " "
		}
		valor := texto(f.Valor)
		if f.Aviso {
			valor = amarillo(f.Valor)
		}
		linea := "  " + marca + rellenar(texto(f.Clave), aClave+3) + rellenar(valor, aValor+3)
		if aEstado > 0 {
			linea += rellenar(texto(f.Estado), aEstado+3)
		}
		switch {
		case f.Origen != "" && f.OrigenLibre:
			linea += gris(f.Origen)
		case f.Origen != "":
			linea += gris("[" + f.Origen + "]")
		}
		out = append(out, strings.TrimRight(linea, " "))
		for _, d := range f.Debajo {
			out = append(out, "      "+gris(d))
		}
	}
	return out
}
