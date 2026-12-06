package calculo

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// =============================================================================
// [UI] TABLA E INFORME
// La tabla del cálculo como texto (pantalla y modo plano) y como Markdown
// (informe). Una columna por escenario; una fila por concepto; el total de
// cada grupo. Las columnas no se suman entre sí.
// =============================================================================

const (
	anchoConcepto = 16
	anchoCantidad = 9
	anchoColumna  = 16
)

func izq(s string, n int) string {
	if d := n - utf8.RuneCountInString(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func der(s string, n int) string {
	if d := n - utf8.RuneCountInString(s); d > 0 {
		return strings.Repeat(" ", d) + s
	}
	return s
}

// Tabla escribe el resultado en líneas sin color. Con cuentas, cada fila
// lleva debajo cómo sale cada celda.
func Tabla(r Resultado, conCuentas bool) []string {
	var out []string
	cab := strings.Repeat(" ", 2+anchoConcepto+anchoCantidad+2)
	for _, e := range r.Escenarios {
		cab += der(e, anchoColumna)
	}
	out = append(out, strings.TrimRight(cab, " "))
	for _, g := range r.Grupos {
		out = append(out, g.Nombre+" · "+g.Region)
		for _, f := range g.Filas {
			linea := "  " + izq(f.Concepto, anchoConcepto) + der(f.Cantidad, anchoCantidad) + "  "
			for _, e := range r.Escenarios {
				celda := ""
				if c, ok := f.Celdas[e]; ok {
					celda = Dinero(c.Coste, r.Moneda)
				}
				linea += der(celda, anchoColumna)
			}
			out = append(out, strings.TrimRight(linea, " "))
			if conCuentas {
				for _, e := range r.Escenarios {
					if c, ok := f.Celdas[e]; ok {
						out = append(out, "      "+e+": "+strings.Join(c.Cuentas, " · "))
					}
				}
			}
		}
		linea := "  " + izq("total", anchoConcepto) + der("", anchoCantidad) + "  "
		for _, e := range r.Escenarios {
			linea += der(Dinero(g.Totales[e], r.Moneda), anchoColumna)
		}
		out = append(out, strings.TrimRight(linea, " "))
	}
	return out
}

// Markdown escribe el resultado como informe.
func Markdown(r Resultado, titulo string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", titulo)
	fmt.Fprintf(&b, "Tarifa «%s» del %s, en %s. Las columnas son alternativas: no se suman.\n\n", r.Tarifa, r.Fecha, r.Moneda)
	for _, g := range r.Grupos {
		fmt.Fprintf(&b, "## %s · %s\n\n", g.Nombre, g.Region)
		b.WriteString("| concepto | cantidad |")
		alinear := "|---|---:|"
		for _, e := range r.Escenarios {
			b.WriteString(" " + e + " |")
			alinear += "---:|"
		}
		b.WriteString("\n" + alinear + "\n")
		for _, f := range g.Filas {
			fmt.Fprintf(&b, "| %s | %s |", f.Concepto, f.Cantidad)
			for _, e := range r.Escenarios {
				celda := ""
				if c, ok := f.Celdas[e]; ok {
					celda = Dinero(c.Coste, r.Moneda)
				}
				b.WriteString(" " + celda + " |")
			}
			b.WriteString("\n")
		}
		b.WriteString("| **total** | |")
		for _, e := range r.Escenarios {
			b.WriteString(" **" + Dinero(g.Totales[e], r.Moneda) + "** |")
		}
		b.WriteString("\n\n")
		b.WriteString("Cuentas:\n\n")
		for _, f := range g.Filas {
			for _, e := range r.Escenarios {
				if c, ok := f.Celdas[e]; ok {
					fmt.Fprintf(&b, "- %s, %s: %s\n", f.Concepto, e, strings.Join(c.Cuentas, " · "))
				}
			}
		}
		b.WriteString("\n")
	}
	if len(r.Notas) > 0 {
		b.WriteString("## Notas\n\n")
		for _, n := range r.Notas {
			b.WriteString("- " + n + "\n")
		}
	}
	return b.String()
}
