package pantalla

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 011 · ACCIONES
// Las piezas, vistas como lo que hacen: una sola operación, sin receta. Van
// en dos niveles para no salir todas de golpe: primero sobre qué (el tipo de
// recurso, o nada si se parte de cero) y dentro, las acciones. Buscar en el
// primer nivel mira en todas.
// =============================================================================

// grupoSinRecurso es el grupo de las acciones que no parten de un recurso.
const grupoSinRecurso = "crear y consultar"

// Acciones es la vista 011: los grupos o, con grupo, sus acciones.
type Acciones struct {
	grupo    string // vacío: el primer nivel
	cursor   int
	filas    []FilaReceta
	err      error
	buscar   string
	buscando bool
	cargado  bool
	linea    string
	real     bool
}

// grupoAcciones es una fila del primer nivel.
type grupoAcciones struct {
	nombre  string
	sobre   bool // sus acciones parten de un recurso que ya existe
	titulos []string
}

func (v *Acciones) Nombre() string    { return "acciones" }
func (v *Acciones) escribiendo() bool { return v.buscando }

func (v *Acciones) Cargar(a *App) tea.Msg {
	fs, err := a.F.Piezas("")
	linea, real := a.F.Linea()
	return recetasCargadas{fs, err, linea, real}
}

func grupoDe(f FilaReceta) string {
	if f.Sobre == "" {
		return grupoSinRecurso
	}
	return f.Grupo
}

// grupos son los del primer nivel: primero el de partir de cero, después
// uno por tipo de recurso, en el orden en que llegan las acciones.
func (v *Acciones) grupos() []grupoAcciones {
	var gs []grupoAcciones
	donde := map[string]int{}
	for _, f := range v.filas {
		g := grupoDe(f)
		i, hay := donde[g]
		if !hay {
			i = len(gs)
			donde[g] = i
			gs = append(gs, grupoAcciones{nombre: g, sobre: f.Sobre != ""})
		}
		gs[i].titulos = append(gs[i].titulos, f.Titulo)
	}
	// Estable: los de partir de cero, delante.
	var cero, resto []grupoAcciones
	for _, g := range gs {
		if g.sobre {
			resto = append(resto, g)
		} else {
			cero = append(cero, g)
		}
	}
	return append(cero, resto...)
}

// acciones son las filas que se ven como acciones: las del grupo o, en el
// primer nivel con algo escrito en buscar, las que casan de todos.
func (v *Acciones) acciones() []FilaReceta {
	var out []FilaReceta
	for _, f := range v.filas {
		if v.grupo != "" && grupoDe(f) != v.grupo {
			continue
		}
		if v.buscar != "" && !strings.Contains(strings.ToLower(f.Nombre+" "+f.Titulo+" "+f.Resumen+" "+grupoDe(f)), strings.ToLower(v.buscar)) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// enGrupos dice si se está viendo el primer nivel sin buscar.
func (v *Acciones) enGrupos() bool { return v.grupo == "" && v.buscar == "" }

func (v *Acciones) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case recetasCargadas:
		v.filas, v.err, v.linea, v.real, v.cargado = m.filas, m.err, m.linea, m.real, true
	case editadoMsg:
		a.Aviso = m.aviso
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		tecla := m.String()
		if v.buscando {
			switch tecla {
			case "enter", "esc":
				v.buscando = false
				if tecla == "esc" {
					v.buscar = ""
				}
			case "backspace":
				if r := []rune(v.buscar); len(r) > 0 {
					v.buscar = string(r[:len(r)-1])
				}
			default:
				v.buscar += m.Text
			}
			v.cursor = 0
			return nil
		}
		total := len(v.acciones())
		if v.enGrupos() {
			total = len(v.grupos())
		}
		if mover(&v.cursor, total, tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc":
			if v.buscar != "" {
				v.buscar, v.cursor = "", 0
				return nil
			}
			if v.grupo != "" {
				return a.Volver()
			}
			return a.Cambiar("inicio")
		case "f", "/":
			v.buscando = true
		case "enter", "l", "e":
			if total == 0 {
				return nil
			}
			if v.enGrupos() {
				if tecla != "enter" {
					return nil
				}
				return a.Abrir(&Acciones{grupo: v.grupos()[v.cursor].nombre})
			}
			nombre := v.acciones()[v.cursor].Nombre
			if tecla == "e" {
				return editar(a, nombre)
			}
			r, err := a.F.Receta(nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			if tecla == "l" {
				return a.Abrir(&Leer{r: r})
			}
			return a.Abrir(&Valores{r: r})
		}
	}
	return nil
}

func (v *Acciones) Pintar(a *App) string {
	var b strings.Builder
	detalle := "una sola operación, sin receta"
	if v.grupo != "" {
		detalle = v.grupo
	}
	b.WriteString(a.cabecera("acciones", v.linea, v.real) + "\n\n")
	b.WriteString(titulo("011", "acciones", detalle) + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("leyendo las acciones…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	var lineas []string
	foco := 0
	marca := func(i int) string {
		if i == v.cursor {
			foco = len(lineas)
			return amarillo("▸") + " "
		}
		return "  "
	}
	if v.enGrupos() {
		gs := v.grupos()
		aN, aC := 0, 0
		for _, g := range gs {
			aN, aC = max(aN, ancho(g.nombre)), max(aC, ancho(fmt.Sprint(len(g.titulos))))
		}
		seccion := ""
		for i, g := range gs {
			s := "sin recurso de partida"
			if g.sobre {
				s = "sobre un recurso que ya existe"
			}
			if s != seccion {
				seccion = s
				lineas = append(lineas, "    "+gris(seccion))
			}
			resto := max(a.Ancho-(4+aN+3+aC+3), 20)
			l := "  " + marca(i) + rellenar(texto(g.nombre), aN+3) + rellenar(texto(fmt.Sprint(len(g.titulos))), aC+3)
			lineas = append(lineas, l+gris(recortar(strings.Join(g.titulos, " · "), resto)))
		}
	} else {
		fs := v.acciones()
		aT := 0
		for _, f := range fs {
			aT = max(aT, ancho(f.Titulo))
		}
		for i, f := range fs {
			derecha := f.Resumen
			if v.grupo == "" { // buscando en todas: de qué grupo es
				derecha = grupoDe(f)
			}
			l := "  " + marca(i) + texto(f.Titulo)
			if derecha != "" {
				l = "  " + marca(i) + rellenar(texto(f.Titulo), aT+3) + gris(derecha)
			}
			lineas = append(lineas, l)
		}
		if v.cargado && v.err == nil && len(fs) == 0 {
			lineas = append(lineas, "  "+gris("ninguna"))
		}
	}
	fijas := 8
	if v.buscando || v.buscar != "" {
		fijas += 2
	}
	if v.grupo != "" {
		fijas += 2 // «también salen en explorar…»
	}
	for _, l := range a.ventana(lineas, foco, fijas) {
		b.WriteString(l + "\n")
	}
	if v.buscando || v.buscar != "" {
		b.WriteString("\n  " + amarillo("f") + " " + texto(v.buscar))
		if v.buscando {
			b.WriteString(amarillo("▏"))
		}
		b.WriteString("\n")
	}
	switch {
	case v.enGrupos():
		b.WriteString("\n" + a.pie("enter abrir", "f buscar en todas", "esc inicio", "q salir") + "\n")
	case v.grupo == "":
		b.WriteString("\n" + a.pie("enter abrir", "l leer", "e editar", "esc quitar el filtro", "q salir") + "\n")
	default:
		if fs := v.acciones(); len(fs) > 0 && fs[0].Sobre != "" {
			b.WriteString("\n  " + gris("también salen en explorar, sobre el recurso, con a") + "\n")
		}
		b.WriteString("\n" + a.pie("enter abrir", "l leer", "e editar", "f buscar", "esc volver") + "\n")
	}
	return b.String()
}
