// =============================================================================
// [UI] UNA RECETA COMO DOCUMENTO
// Para estudiar: qué hace cada paso y por qué, con sus órdenes sin sustituir
// para ver la forma general. Da líneas con su tipo; la pantalla las colorea y
// el modo plano las escribe tal cual.
// =============================================================================

package documento

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// Tipo de una línea del documento.
type Tipo int

const (
	Parrafo Tipo = iota // texto normal
	Paso                // «1 · vpc»
	Nota                // cuándo, dónde, qué pieza
	Orden               // «$ aws …»
	Aparte              // lo que acompaña a una orden: existe, cómo se borra
	Seccion             // «comprobaciones»
	Blanco
	Dibujo // una línea del esquema, tal cual
)

// Linea es una línea del documento con su sangría.
type Linea struct {
	Tipo    Tipo
	Sangria int
	Texto   string
}

const ancho = 72

// Receta escribe una receta como documento.
func Receta(n *archivo.Nube, e archivo.Entrada[archivo.Receta]) []Linea {
	var ls []Linea
	add := func(t Tipo, sangria int, texto string) { ls = append(ls, Linea{t, sangria, texto}) }
	parrafo := func(sangria int, texto string) {
		for _, l := range partir(strings.ToLower(strings.TrimSpace(texto)), ancho-sangria) {
			add(Parrafo, sangria, l)
		}
	}
	r := e.Valor
	if r.Describe != "" {
		parrafo(0, r.Describe)
		add(Blanco, 0, "")
	}
	if e := strings.Trim(r.Esquema, "\n"); strings.TrimSpace(e) != "" {
		for _, l := range strings.Split(e, "\n") {
			add(Dibujo, 0, strings.TrimRight(l, " "))
		}
		add(Blanco, 0, "")
	}
	titulos := map[string]string{}
	for _, k := range r.Valores.Claves {
		titulos[k] = r.Valores.Mapa[k].Titulo
	}
	for i, p := range r.Pasos {
		t := p.Titulo
		if t == "" {
			t = p.ID
		}
		add(Paso, 0, strconv.Itoa(i+1)+" · "+t)
		var notas []string
		var condiciones []string
		for _, c := range p.Cuando {
			valor, negada := archivo.Condicion(c)
			estado := "sí"
			if negada {
				estado = "no"
			}
			condiciones = append(condiciones, "«"+tituloDe(titulos, valor)+"» está a "+estado)
		}
		if len(condiciones) > 0 {
			notas = append(notas, "solo si "+strings.Join(condiciones, " y "))
		}
		if p.Repite != "" {
			notas = append(notas, "una vez por cada uno de «"+tituloDe(titulos, p.Repite)+"»")
		}
		if p.Region != "" {
			notas = append(notas, "en "+p.Region)
		}
		if p.Usa != "" {
			nota := "usa la pieza «" + p.Usa + "»"
			if pz, ok := n.BuscarPieza(p.Usa); ok && pz.Valor.Titulo != "" {
				nota = "usa la pieza «" + pz.Valor.Titulo + "»"
			}
			var con []string
			for _, k := range p.Con.Claves {
				con = append(con, k+" = "+p.Con.Mapa[k].Texto)
			}
			if len(con) > 0 {
				nota += " con " + strings.Join(con, ", ")
			}
			notas = append(notas, nota)
		}
		if len(notas) > 0 {
			add(Nota, 4, strings.Join(notas, " · "))
		}
		if p.Explica != "" {
			parrafo(4, p.Explica)
		}
		if len(notas) > 0 || p.Explica != "" {
			add(Blanco, 0, "")
		}
		pasos, deLaPieza := []archivo.Paso{p}, titulos
		if p.Usa != "" {
			if pz, ok := n.BuscarPieza(p.Usa); ok {
				pasos = pz.Valor.Pasos
				deLaPieza = map[string]string{}
				for _, k := range pz.Valor.Valores.Claves {
					deLaPieza[k] = pz.Valor.Valores.Mapa[k].Titulo
				}
			}
		}
		for _, sp := range pasos {
			if p.Usa != "" && sp.Explica != "" {
				parrafo(4, sp.Explica)
			}
			ordenes(&ls, sp, deLaPieza)
		}
		if p.Manual != "" {
			parrafo(4, "a mano: "+p.Manual)
			if s := una(p.Sugiere); s != "" {
				add(Orden, 6, "$ "+s)
			}
		}
		if p.Calcula != nil {
			add(Nota, 4, "calcula con la tarifa «"+p.Calcula.Tarifa+"»: una columna por cada uno de "+p.Calcula.Escenarios)
		}
		add(Blanco, 0, "")
	}
	if len(r.Comprobaciones) > 0 {
		add(Seccion, 0, "comprobaciones")
		for _, c := range r.Comprobaciones {
			switch {
			case c.Manual != "":
				add(Parrafo, 4, "· "+c.Titulo+": a mano")
			case c.Total != nil:
				add(Parrafo, 4, "· "+c.Titulo+": "+strings.TrimSpace(c.Total.Grupo+" · "+c.Total.Escenario)+" = "+fmt.Sprint(c.Es))
			default:
				add(Parrafo, 4, "· "+c.Titulo)
				if c.Orden != "" {
					add(Orden, 6, "$ "+una(c.Orden))
				}
			}
		}
	}
	return ls
}

// ordenes añade las órdenes de un paso: existe, orden, espera y cómo se borra.
func ordenes(ls *[]Linea, p archivo.Paso, titulos map[string]string) {
	add := func(t Tipo, sangria int, texto string) { *ls = append(*ls, Linea{t, sangria, texto}) }
	if p.Existe != "" && !p.SoloLee() {
		add(Orden, 4, "$ "+una(p.Existe))
		add(Aparte, 6, "(mira si ya existe; si existe, se reutiliza)")
	}
	if p.Orden != "" {
		if p.Entrada != "" {
			add(Orden, 4, "$ "+una(p.Entrada)+" |")
		}
		add(Orden, 4, "$ "+una(p.Orden))
		for _, c := range p.Opciones.Claves {
			var partes []string
			for _, x := range archivo.CuandoDeOpcion(c) {
				valor, negada := archivo.Condicion(x)
				con := "con"
				if negada {
					con = "sin"
				}
				partes = append(partes, con+" «"+tituloDe(titulos, valor)+"»")
			}
			add(Aparte, 6, "+ "+una(p.Opciones.Mapa[c])+"   ("+strings.Join(partes, " y ")+")")
		}
	}
	if p.Espera != nil {
		add(Orden, 4, "$ "+una(p.Espera.Orden))
		if !p.Espera.EsWait {
			add(Aparte, 6, "(se repite hasta que «"+p.Espera.Extrae+"» sea «"+p.Espera.Hasta+"»)")
		}
	}
	if len(p.Deshace) > 0 && !p.Deshace.No() {
		for i, d := range p.Deshace {
			add(Aparte, 4, "para borrarlo: "+una(d))
			if pr := p.DeshacePreguntas[i]; pr != nil {
				add(Aparte, 6, "(se repite hasta que «"+pr.Extrae+"» sea «"+pr.Hasta+"»)")
			}
		}
	}
}

// una deja una orden en una línea (las de YAML con «>» traen saltos).
func una(s string) string { return strings.Join(strings.Fields(s), " ") }

func tituloDe(titulos map[string]string, nombre string) string {
	if t := titulos[nombre]; t != "" {
		return t
	}
	return nombre
}

// Texto escribe el documento sin colores.
func Texto(ls []Linea) string {
	var b strings.Builder
	for _, l := range ls {
		if l.Tipo == Blanco {
			b.WriteString("\n")
			continue
		}
		b.WriteString(strings.Repeat(" ", l.Sangria) + l.Texto + "\n")
	}
	return b.String()
}

// partir parte un texto en líneas de como mucho n columnas.
func partir(s string, n int) []string {
	var out []string
	actual := ""
	for _, p := range strings.Fields(s) {
		if actual != "" && utf8.RuneCountInString(actual)+1+utf8.RuneCountInString(p) > n {
			out = append(out, actual)
			actual = ""
		}
		if actual != "" {
			actual += " "
		}
		actual += p
	}
	if actual != "" {
		out = append(out, actual)
	}
	return out
}
