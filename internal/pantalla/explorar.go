package pantalla

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"nubeiro/internal/explorar"
)

// =============================================================================
// [UI] 007 · EXPLORAR
// Lo que hay en la cuenta: tipos con cuántos hay, la lista de un tipo y un
// recurso con sus campos, sus listas y lo relacionado; → salta al recurso
// relacionado sin copiar ids. R cambia la región que se mira.
// =============================================================================

// Exploracion es lo que comparten las vistas del explorador: la región que
// se mira y si solo se ven las mías.
type Exploracion struct {
	region string
	mias   bool
}

func (e *Exploracion) explorador(a *App) (*explorar.Explorador, string, bool, error) {
	return a.F.Explorador(e.region)
}

// elegirRegion abre la lista de regiones; al elegir una se recarga.
type elegirRegion struct {
	opciones []string
	cursor   int
}

// -----------------------------------------------------------------------------
// TIPOS
// -----------------------------------------------------------------------------

// ExplorarTipos es la vista 007 de arriba.
type ExplorarTipos struct {
	ex       *Exploracion
	tipos    []explorar.TipoResumen
	err      error
	cargado  bool
	cursor   int
	linea    string
	real     bool
	region   string
	buscar   string
	buscando bool
	regiones *elegirRegion
}

type tiposCargados struct {
	tipos  []explorar.TipoResumen
	err    error
	linea  string
	real   bool
	region string
}

func (v *ExplorarTipos) Nombre() string    { return "explorar" }
func (v *ExplorarTipos) escribiendo() bool { return v.buscando }

func (v *ExplorarTipos) Cargar(a *App) tea.Msg {
	if v.ex == nil {
		v.ex = &Exploracion{}
	}
	x, linea, real, err := v.ex.explorador(a)
	if err != nil {
		return tiposCargados{err: err, linea: linea, real: real}
	}
	return tiposCargados{tipos: x.Tipos(context.Background()), linea: linea, real: real, region: x.Region}
}

func (v *ExplorarTipos) visibles() []explorar.TipoResumen {
	if v.buscar == "" {
		return v.tipos
	}
	var out []explorar.TipoResumen
	for _, t := range v.tipos {
		if strings.Contains(strings.ToLower(t.Plural+" "+t.Titulo+" "+t.Resumen), strings.ToLower(v.buscar)) {
			out = append(out, t)
		}
	}
	return out
}

func (v *ExplorarTipos) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case tiposCargados:
		v.tipos, v.err, v.linea, v.real, v.region, v.cargado = m.tipos, m.err, m.linea, m.real, m.region, true
	case tea.KeyPressMsg:
		tecla := m.String()
		if v.regiones != nil {
			if mover(&v.regiones.cursor, len(v.regiones.opciones), tecla) {
				return nil
			}
			switch tecla {
			case "esc":
				v.regiones = nil
			case "enter":
				v.ex.region = v.regiones.opciones[v.regiones.cursor]
				v.regiones, v.cargado = nil, false
				return func() tea.Msg { return v.Cargar(a) }
			}
			return nil
		}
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
		ts := v.visibles()
		if mover(&v.cursor, len(ts), tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc":
			return a.Cambiar("inicio")
		case "f", "/":
			v.buscando = true
		case "r":
			v.cargado = false
			return func() tea.Msg { return v.Cargar(a) }
		case "R":
			v.regiones = &elegirRegion{opciones: a.F.Regiones()}
			for i, r := range v.regiones.opciones {
				if r == v.region {
					v.regiones.cursor = i
				}
			}
		case "m":
			v.ex.mias = !v.ex.mias
			if v.ex.mias {
				a.Aviso = "solo las mías"
			} else {
				a.Aviso = "todas"
			}
		case "enter":
			if len(ts) == 0 {
				return nil
			}
			return a.Abrir(&ExplorarLista{ex: v.ex, tipo: ts[v.cursor].Nombre, titulo: ts[v.cursor].Plural})
		}
	}
	return nil
}

func (v *ExplorarTipos) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(cabecera("explorar", v.linea, v.real) + "\n\n")
	detalle := ""
	if v.region != "" {
		detalle = v.region
	}
	if v.ex != nil && v.ex.mias {
		detalle = strings.TrimPrefix(detalle+" · solo las mías", " · ")
	}
	b.WriteString(titulo("007", "explorar", detalle) + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("mirando la cuenta…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	ts := v.visibles()
	var aP, aC, aR int
	for _, t := range ts {
		aP, aC, aR = max(aP, ancho(t.Plural)), max(aC, ancho(fmt.Sprint(t.Cuenta))), max(aR, ancho(t.Resumen))
	}
	grupo := "\x00"
	for i, t := range ts {
		if t.Grupo != grupo {
			grupo = t.Grupo
			b.WriteString("    " + gris(grupo) + "\n")
		}
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		cuenta, resumen := fmt.Sprint(t.Cuenta), t.Resumen
		if t.Err != "" {
			cuenta, resumen = "·", "no se puede mirar"
		}
		b.WriteString("  " + marca + rellenar(texto(t.Plural), aP+3) + rellenar(texto(cuenta), aC+3) + rellenar(gris(resumen), aR+3) + gris("["+t.Servicio+"]") + "\n")
	}
	if v.regiones != nil {
		b.WriteString("\n  " + texto("región que se mira") + "\n")
		for i, r := range v.regiones.opciones {
			marca := "    "
			if i == v.regiones.cursor {
				marca = "  " + amarillo("▸") + " "
			}
			b.WriteString("  " + marca + texto(r) + "\n")
		}
	}
	if v.buscando || v.buscar != "" {
		b.WriteString("\n  " + amarillo("f") + " " + texto(v.buscar) + "\n")
	}
	b.WriteString("\n  " + gris("mías = creadas en una ejecución de nubeiro") + "\n")
	b.WriteString(pie("enter ver", "f buscar", "r refrescar", "R región", "m solo las mías", "v ver órdenes", "q salir") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// LISTA DE UN TIPO
// -----------------------------------------------------------------------------

// ExplorarLista son los recursos de un tipo.
type ExplorarLista struct {
	ex      *Exploracion
	tipo    string
	titulo  string
	lista   explorar.Lista
	err     error
	cargado bool
	cursor  int
	ver     bool
	linea   string
	real    bool
}

type listaCargada struct {
	l     explorar.Lista
	err   error
	linea string
	real  bool
}

func (v *ExplorarLista) Nombre() string { return "explorar" }

func (v *ExplorarLista) Cargar(a *App) tea.Msg {
	x, linea, real, err := v.ex.explorador(a)
	if err != nil {
		return listaCargada{err: err, linea: linea, real: real}
	}
	l, err := x.Lista(context.Background(), v.tipo, "")
	return listaCargada{l, err, linea, real}
}

func (v *ExplorarLista) elementos() []explorar.Elemento {
	if !v.ex.mias {
		return v.lista.Elementos
	}
	var out []explorar.Elemento
	for _, e := range v.lista.Elementos {
		if e.Mia != "" {
			out = append(out, e)
		}
	}
	return out
}

func (v *ExplorarLista) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case listaCargada:
		v.lista, v.err, v.linea, v.real, v.cargado = m.l, m.err, m.linea, m.real, true
		v.ver = v.ver || a.F.VerSiempre()
	case tea.KeyPressMsg:
		es := v.elementos()
		tecla := m.String()
		if mover(&v.cursor, len(es), tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc":
			return a.Volver()
		case "v", "V":
			v.ver = !v.ver
		case "m":
			v.ex.mias = !v.ex.mias
			v.cursor = 0
		case "r":
			v.cargado = false
			return func() tea.Msg { return v.Cargar(a) }
		case "enter", "right":
			if len(es) == 0 {
				return nil
			}
			return a.Abrir(&ExplorarRecurso{ex: v.ex, tipo: v.tipo, id: es[v.cursor].ID})
		}
	}
	return nil
}

func (v *ExplorarLista) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(cabecera("explorar", v.linea, v.real) + "\n\n")
	b.WriteString(titulo("007", "explorar", v.titulo) + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("mirando…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	case len(v.elementos()) == 0:
		b.WriteString("  " + gris("ninguno") + "\n")
	}
	if v.ver && v.lista.Orden != "" {
		b.WriteString("      " + gris("$ "+v.lista.Orden) + "\n")
	}
	es := v.elementos()
	n := len(v.lista.Columnas)
	anchos := make([]int, n+2)
	for _, e := range es {
		anchos[0], anchos[1] = max(anchos[0], ancho(e.ID)), max(anchos[1], ancho(e.Nombre))
		for i, c := range e.Columnas {
			anchos[i+2] = max(anchos[i+2], ancho(c))
		}
	}
	for i, c := range v.lista.Columnas {
		anchos[i+2] = max(anchos[i+2], ancho(c))
	}
	if len(es) > 0 && n > 0 {
		cab := "    " + strings.Repeat(" ", anchos[0]+3+anchos[1]+3)
		for i, c := range v.lista.Columnas {
			cab += rellenar(gris(c), anchos[i+2]+3)
		}
		b.WriteString(strings.TrimRight(cab, " ") + "\n")
	}
	for i, e := range es {
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		l := "  " + marca + rellenar(texto(e.ID), anchos[0]+3) + rellenar(texto(e.Nombre), anchos[1]+3)
		for j, c := range e.Columnas {
			l += rellenar(texto(c), anchos[j+2]+3)
		}
		if e.Mia != "" {
			l += gris("mía · " + e.Mia)
		}
		b.WriteString(strings.TrimRight(l, " ") + "\n")
	}
	b.WriteString("\n" + pie("enter ver", "r refrescar", "m solo las mías", "v ver órdenes", "esc volver") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// UN RECURSO
// -----------------------------------------------------------------------------

// ExplorarRecurso es un recurso entero.
type ExplorarRecurso struct {
	ex      *Exploracion
	tipo    string
	id      string
	d       explorar.Detalle
	titulo  string
	err     error
	cargado bool
	cursor  int
	ver     bool
	linea   string
	real    bool
}

type recursoCargado struct {
	d      explorar.Detalle
	titulo string
	err    error
	linea  string
	real   bool
}

// salto es una línea del recurso a la que se puede ir.
type salto struct{ tipo, id string }

func (v *ExplorarRecurso) Nombre() string { return "explorar" }

func (v *ExplorarRecurso) Cargar(a *App) tea.Msg {
	x, linea, real, err := v.ex.explorador(a)
	if err != nil {
		return recursoCargado{err: err, linea: linea, real: real}
	}
	d, err := x.Ver(context.Background(), v.tipo, v.id)
	titulo := v.tipo
	if e, ok := x.Nube.BuscarRecurso(v.tipo); ok {
		titulo = e.Valor.Titulo
	}
	return recursoCargado{d, titulo, err, linea, real}
}

// saltos son las líneas a las que se puede ir, en orden de pantalla.
func (v *ExplorarRecurso) saltos() []salto {
	var s []salto
	for _, c := range v.d.Campos {
		if c.Recurso != "" && c.Valor != "" {
			s = append(s, salto{c.Recurso, c.Valor})
		}
	}
	for _, r := range v.d.Relacionados {
		for _, e := range r.Elementos {
			s = append(s, salto{r.Recurso, e.ID})
		}
	}
	return s
}

func (v *ExplorarRecurso) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case recursoCargado:
		v.d, v.titulo, v.err, v.linea, v.real, v.cargado = m.d, m.titulo, m.err, m.linea, m.real, true
		v.ver = v.ver || a.F.VerSiempre()
	case tea.KeyPressMsg:
		ss := v.saltos()
		tecla := m.String()
		if mover(&v.cursor, len(ss), tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Volver()
		case "v", "V":
			v.ver = !v.ver
		case "o":
			if v.d.Enlace == "" {
				a.Aviso = "no hay página de la consola para esto"
				return nil
			}
			if err := a.F.AbrirEnlace(v.d.Enlace); err != nil {
				a.Aviso = err.Error()
			}
		case "enter", "right":
			if len(ss) == 0 {
				return nil
			}
			s := ss[v.cursor]
			return a.Abrir(&ExplorarRecurso{ex: v.ex, tipo: s.tipo, id: s.id})
		case "a", "d", "t", "B":
			a.Aviso = "todavía no está"
		}
	}
	return nil
}

func (v *ExplorarRecurso) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(cabecera("explorar", v.linea, v.real) + "\n\n")
	nombre := v.d.Nombre
	if nombre == "" {
		nombre = v.id
	}
	b.WriteString(titulo("007", "explorar", strings.TrimPrefix(v.titulo+" · "+nombre, " · ")) + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("mirando…") + "\n")
		return b.String()
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n\n" + pie("esc volver") + "\n")
		return b.String()
	}
	k := 0 // índice de salto
	var fs []Fila
	fs = append(fs, Fila{Clave: "id", Valor: v.d.ID})
	if v.d.Mia != "" {
		fs = append(fs, Fila{Clave: "creado por", Valor: "ejecución " + v.d.Mia, Origen: "nubeiro"})
	}
	cursorFila := -1
	for _, c := range v.d.Campos {
		if c.Valor == "" {
			continue
		}
		val := c.Valor
		if c.Recurso != "" {
			val += "  →"
			if k == v.cursor {
				cursorFila = len(fs)
			}
			k++
		}
		fs = append(fs, Fila{Clave: c.Titulo, Valor: val})
	}
	if v.ver && len(fs) > 0 {
		for _, o := range v.d.Ordenes {
			fs[0].Debajo = append(fs[0].Debajo, "$ "+o)
		}
	}
	for _, l := range filas(fs, cursorFila) {
		b.WriteString(l + "\n")
	}
	for _, l := range v.d.Listas {
		if len(l.Elementos) == 0 {
			continue
		}
		b.WriteString("\n    " + gris(l.Titulo) + "\n")
		for _, e := range l.Elementos {
			b.WriteString("    " + texto(e) + "\n")
		}
	}
	for _, r := range v.d.Relacionados {
		if len(r.Elementos) == 0 {
			continue
		}
		b.WriteString("\n    " + gris(r.Titulo) + "\n")
		for _, e := range r.Elementos {
			marca := "  "
			if k == v.cursor {
				marca = amarillo("▸") + " "
			}
			k++
			n := e.Nombre
			if n == "" {
				n = e.ID
			} else {
				n += "  " + gris(e.ID)
			}
			b.WriteString("  " + marca + texto(n) + "  →\n")
		}
	}
	b.WriteString("\n" + pie("a acciones", "t etiquetas", "→ ir", "o ↗ consola", "v ver órdenes") + "\n")
	b.WriteString(pie("B borrar", "esc volver") + "\n")
	return b.String()
}
