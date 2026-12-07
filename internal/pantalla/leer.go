package pantalla

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/documento"
)

// =============================================================================
// [UI] 008 · LEER UNA RECETA
// La receta como documento, para estudiar; j/k la recorren.
// =============================================================================

// Leer es la vista 008.
type Leer struct {
	r      Receta
	desde  int
	origen string
	ls     []documento.Linea
}

func (v *Leer) Nombre() string { return "receta" }

// leerCargado trae el documento de la receta.
type leerCargado struct {
	origen string
	ls     []documento.Linea
}

// Cargar trae el documento como mensaje.
// MOTIVO -> Ponerlo aquí mismo y devolver nil no repinta: abierta sola, sin
// tecla de por medio, la receta salía en blanco.
func (v *Leer) Cargar(a *App) tea.Msg {
	if v.ls != nil {
		return leerCargado{v.origen, v.ls}
	}
	origen, ls := v.r.Documento()
	return leerCargado{origen, ls}
}

// alto es cuántas líneas del documento caben entre la cabecera y el pie.
func (v *Leer) alto(a *App) int { return max(a.Alto-8, 5) }

func (v *Leer) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	if e, ok := msg.(editadoMsg); ok {
		a.Aviso = e.aviso
		return nil
	}
	if c, ok := msg.(leerCargado); ok {
		v.origen, v.ls = c.origen, c.ls
		return nil
	}
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	ultimo := max(len(v.ls)-v.alto(a), 0)
	switch m.String() {
	case "j", "down":
		v.desde = min(v.desde+1, ultimo)
	case "k", "up":
		v.desde = max(v.desde-1, 0)
	case "space", "pgdown":
		v.desde = min(v.desde+v.alto(a), ultimo)
	case "pgup":
		v.desde = max(v.desde-v.alto(a), 0)
	case "g":
		v.desde = 0
	case "G":
		v.desde = ultimo
	case "x":
		a.pila[len(a.pila)-1] = &Valores{r: v.r}
	case "s":
		a.Aviso = guionEscrito(v.r)
	case "e":
		return editar(a, v.r.Nombre())
	case "q":
		return tea.Quit
	case "esc", "left":
		return a.Volver()
	}
	return nil
}

func (v *Leer) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	detalle := v.r.Titulo()
	if v.origen != "" {
		detalle += " · " + v.origen
	}
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("008", "receta", detalle) + "\n\n")
	hasta := min(v.desde+v.alto(a), len(v.ls))
	for _, l := range v.ls[min(v.desde, hasta):hasta] {
		sangria := strings.Repeat(" ", 2+l.Sangria)
		switch l.Tipo {
		case documento.Blanco:
			b.WriteString("\n")
		case documento.Paso, documento.Seccion:
			b.WriteString(sangria + amarillo(l.Texto) + "\n")
		case documento.Orden:
			b.WriteString(sangria + texto(l.Texto) + "\n")
		case documento.Nota, documento.Aparte, documento.Dibujo:
			b.WriteString(sangria + gris(l.Texto) + "\n")
		default:
			b.WriteString(sangria + texto(l.Texto) + "\n")
		}
	}
	if hasta < len(v.ls) {
		b.WriteString("  " + gris("…") + "\n")
	}
	b.WriteString("\n" + a.pie("j/k mover", "e editar", "s exportar guion", "x ejecutar", "esc volver") + "\n")
	return b.String()
}
