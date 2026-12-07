package pantalla

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 011 · ACCIONES
// Las piezas, vistas como lo que hacen: una sola operación, sin receta. Van
// por servicio de la nube, en dos niveles: primero el servicio y, dentro, sus
// acciones. A la derecha, la ficha de lo señalado: qué es el servicio y qué
// se puede hacer con él, o qué hace la acción y qué pregunta. Buscar en el
// primer nivel mira en todas.
// =============================================================================

// sinServicio es el grupo de las acciones a las que no se les conoce servicio
// (una pieza propia que no lo dice).
const sinServicio = "sin servicio"

// Acciones es la vista 011: los servicios o, con servicio, sus acciones.
type Acciones struct {
	servicio  string // título del servicio abierto; vacío: el primer nivel
	cursor    int
	filas     []FilaReceta
	servicios []Servicio
	err       error
	buscar    string
	buscando  bool
	cargado   bool
	linea     string
	real      bool
}

type accionesCargadas struct {
	filas     []FilaReceta
	servicios []Servicio
	err       error
	linea     string
	real      bool
}

func (v *Acciones) Nombre() string    { return "acciones" }
func (v *Acciones) escribiendo() bool { return v.buscando }

func (v *Acciones) Cargar(a *App) tea.Msg {
	fs, err := a.F.Piezas("")
	linea, real := a.F.Linea()
	return accionesCargadas{fs, a.F.Servicios(), err, linea, real}
}

// es dice si una acción es de un servicio (por su título).
func es(f FilaReceta, servicio string) bool {
	if len(f.Servicios) == 0 {
		return servicio == sinServicio
	}
	for _, s := range f.Servicios {
		if s == servicio {
			return true
		}
	}
	return false
}

// conAcciones son los servicios que tienen alguna acción, en el orden del
// proveedor; al final, «sin servicio» si alguna no dice el suyo.
func (v *Acciones) conAcciones() []Servicio {
	var out []Servicio
	for _, s := range append(append([]Servicio{}, v.servicios...), Servicio{Titulo: sinServicio, Grupo: "otros",
		QueEs: "Acciones que no dicen qué servicio usan. Se arregla con «servicios: […]» en su pieza."}) {
		for _, f := range v.filas {
			if es(f, s.Titulo) {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// acciones son las que se ven como acciones: las del servicio abierto o, en
// el primer nivel con algo escrito en buscar, las que casan de todas. Van
// primero las que no parten de un recurso y después por tipo de recurso.
func (v *Acciones) acciones() []FilaReceta {
	var out []FilaReceta
	for _, f := range v.filas {
		if v.servicio != "" && !es(f, v.servicio) {
			continue
		}
		if v.buscar != "" && !coincide(f.Nombre+" "+f.Titulo+" "+f.Resumen+" "+f.Describe+" "+strings.Join(f.Servicios, " "), v.buscar) {
			continue
		}
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if (out[i].Sobre == "") != (out[j].Sobre == "") {
			return out[i].Sobre == ""
		}
		return out[i].Grupo < out[j].Grupo
	})
	return out
}

// enServicios dice si se está viendo el primer nivel sin buscar.
func (v *Acciones) enServicios() bool { return v.servicio == "" && v.buscar == "" }

func (v *Acciones) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case accionesCargadas:
		v.filas, v.servicios, v.err, v.linea, v.real, v.cargado = m.filas, m.servicios, m.err, m.linea, m.real, true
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
		if v.enServicios() {
			total = len(v.conAcciones())
		}
		if mover(&v.cursor, total, tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			if v.buscar != "" {
				v.buscar, v.cursor = "", 0
				return nil
			}
			if v.servicio != "" {
				return a.Volver()
			}
			return a.Cambiar("inicio")
		case "f", "/":
			v.buscando = true
		case "enter", "right", "l", "e":
			if total == 0 {
				return nil
			}
			if tecla == "right" {
				tecla = "enter"
			}
			if v.enServicios() {
				if tecla != "enter" {
					return nil
				}
				return a.Abrir(&Acciones{servicio: v.conAcciones()[v.cursor].Titulo})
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

// fichaServicio es la ficha de un servicio: qué es y qué se puede hacer.
func (v *Acciones) fichaServicio(s Servicio, n int) []string {
	out := cabeceraFicha(s.Titulo, nil, n)
	out = append(out, parrafo(strings.ToLower(s.QueEs), n)...)
	var cero, sobre []string
	for _, f := range v.filas {
		if !es(f, s.Titulo) {
			continue
		}
		if f.Sobre == "" {
			cero = append(cero, f.Titulo)
		} else {
			sobre = append(sobre, f.Titulo)
		}
	}
	for _, bloque := range []struct {
		titulo string
		ts     []string
	}{{"de cero", cero}, {"sobre lo que ya hay", sobre}} {
		if len(bloque.ts) == 0 {
			continue
		}
		out = append(out, "", gris(bloque.titulo))
		for _, t := range bloque.ts {
			out = append(out, elemento(t, n)...)
		}
	}
	return out
}

// fichaAccion es la ficha de una acción: qué hace, de qué parte y qué pregunta.
func fichaAccion(f FilaReceta, n int) []string {
	out := cabeceraFicha(f.Titulo, f.Servicios, n)
	que := f.Describe
	if que == "" {
		que = f.Resumen
	}
	out = append(out, parrafo(strings.ToLower(que), n)...)
	out = append(out, "")
	if f.Sobre != "" {
		out = append(out, gris("parte de   ")+texto(recortar(f.Grupo+", ya creado", n-11)))
	} else {
		out = append(out, gris("parte de   ")+texto("nada: lo crea o lo consulta"))
	}
	if len(f.Pide) > 0 {
		for i, l := range partir(strings.Join(f.Pide, ", "), n-11) {
			if i == 0 {
				out = append(out, gris("pregunta   ")+texto(l))
			} else {
				out = append(out, strings.Repeat(" ", 11)+texto(l))
			}
		}
	}
	if f.Pasos > 0 {
		out = append(out, gris("pasos      ")+texto(fmt.Sprint(f.Pasos)))
	}
	out = append(out, "", gris("sin pantalla"), texto(recortar("nubeiro pieza "+f.Nombre, n)))
	if f.Sobre != "" {
		out = append(out, gris(recortar("en explorar: a, sobre el recurso", n)))
	}
	return out
}

func (v *Acciones) Pintar(a *App) string {
	var b strings.Builder
	detalle := "por servicio"
	if v.servicio != "" {
		detalle = v.servicio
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
	var ficha func(int) []string
	if v.enServicios() {
		ss := v.conAcciones()
		aT := 0
		for _, s := range ss {
			aT = max(aT, ancho(s.Titulo))
		}
		grupo := "\x00"
		for i, s := range ss {
			if s.Grupo != grupo {
				grupo = s.Grupo
				lineas = append(lineas, "    "+gris(grupo))
			}
			cuantas := 0
			for _, f := range v.filas {
				if es(f, s.Titulo) {
					cuantas++
				}
			}
			lineas = append(lineas, "  "+marca(i)+rellenar(texto(s.Titulo), aT+3)+gris(fmt.Sprintf("%2d", cuantas)))
		}
		if v.cursor < len(ss) {
			s := ss[v.cursor]
			ficha = func(n int) []string { return v.fichaServicio(s, n) }
		}
	} else {
		fs := v.acciones()
		grupo := "\x00"
		for i, f := range fs {
			g := "de cero"
			if f.Sobre != "" {
				g = "sobre " + f.Grupo
			}
			if v.servicio != "" && g != grupo {
				grupo = g
				lineas = append(lineas, "    "+gris(grupo))
			}
			lineas = append(lineas, "  "+marca(i)+texto(f.Titulo))
		}
		if v.cargado && v.err == nil && len(fs) == 0 {
			lineas = append(lineas, "  "+gris("ninguna"))
		}
		if v.cursor < len(fs) {
			f := fs[v.cursor]
			ficha = func(n int) []string { return fichaAccion(f, n) }
		}
	}
	if ficha == nil {
		ficha = func(int) []string { return nil }
	}
	fijas := 8
	if v.buscando || v.buscar != "" {
		fijas += 2
	}
	for _, l := range a.columnas(lineas, foco, fijas, ficha) {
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
	case v.enServicios():
		b.WriteString("\n" + a.pie("enter abrir", "f buscar en todas", "esc inicio", "q salir") + "\n")
	case v.servicio == "":
		b.WriteString("\n" + a.pie("enter abrir", "l leer", "e editar", "esc quitar el filtro", "q salir") + "\n")
	default:
		b.WriteString("\n" + a.pie("enter abrir", "l leer", "e editar", "f buscar", "esc volver") + "\n")
	}
	return b.String()
}
