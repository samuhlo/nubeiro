package pantalla

import (
	"context"
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/explorar"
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
	acciones []FilaReceta // las piezas, para decir qué se puede hacer con cada tipo
}

type tiposCargados struct {
	tipos    []explorar.TipoResumen
	err      error
	linea    string
	real     bool
	region   string
	acciones []FilaReceta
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
	// Los tipos van por servicio, en el orden del proveedor; dentro de cada
	// uno, como venían. El que no es de ningún servicio va por su grupo.
	tipos := x.Tipos(context.Background())
	orden := map[string]int{}
	for i, s := range a.F.Servicios() {
		orden[s.Titulo] = i + 1
	}
	sort.SliceStable(tipos, func(i, j int) bool {
		oi, oj := orden[tipos[i].De], orden[tipos[j].De]
		if oi == 0 || oj == 0 {
			return oi != 0 && oj == 0
		}
		return oi < oj
	})
	acciones, _ := a.F.Piezas("")
	return tiposCargados{tipos: tipos, linea: linea, real: real, region: x.Region, acciones: acciones}
}

// fichaTipo es la ficha de un tipo de recurso: qué es, cuántos hay y cuáles,
// quién lo contesta y qué se puede hacer con uno.
func (v *ExplorarTipos) fichaTipo(t explorar.TipoResumen, n int) []string {
	var de []string
	if t.De != "" {
		de = []string{t.De}
	}
	out := cabeceraFicha(t.Plural, de, n)
	out = append(out, parrafo(strings.ToLower(t.QueEs), n)...)
	out = append(out, "")
	switch {
	case t.Err != "":
		out = append(out, gris("hay        ")+amarillo("no se puede mirar"))
		for _, l := range partir(t.Err, n) {
			out = append(out, gris(l))
		}
	case t.Cuenta == 0:
		out = append(out, gris("hay        ")+texto("ninguno"))
	default:
		out = append(out, gris("hay        ")+texto(fmt.Sprint(t.Cuenta)))
		for _, l := range partir(t.Resumen, n) {
			out = append(out, texto(recortar(l, n)))
		}
	}
	out = append(out, gris("origen     ")+gris("["+t.Servicio+"]"))
	var puede []string
	for _, f := range v.acciones {
		if f.Sobre == t.Nombre {
			puede = append(puede, f.Titulo)
		}
	}
	if len(puede) > 0 {
		out = append(out, "", gris("con uno se puede (enter, y luego a)"))
		for _, p := range puede {
			out = append(out, elemento(p, n)...)
		}
	}
	return out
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
		v.tipos, v.err, v.linea, v.real, v.region, v.cargado, v.acciones = m.tipos, m.err, m.linea, m.real, m.region, true, m.acciones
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
	b.WriteString(a.cabecera("explorar", v.linea, v.real) + "\n\n")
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
	var aP, aC int
	for _, t := range ts {
		aP, aC = max(aP, ancho(t.Plural)), max(aC, ancho(fmt.Sprint(t.Cuenta)))
	}
	var lineas []string
	foco := 0
	grupo := "\x00"
	for i, t := range ts {
		g := t.De
		if g == "" {
			g = t.Grupo
		}
		if g != grupo {
			grupo = g
			lineas = append(lineas, "    "+gris(grupo))
		}
		marca := "  "
		if i == v.cursor {
			marca, foco = amarillo("▸")+" ", len(lineas)
		}
		cuenta := texto(fmt.Sprint(t.Cuenta))
		switch {
		case t.Err != "":
			cuenta = amarillo("·")
		case t.Cuenta == 0:
			cuenta = gris("0")
		}
		lineas = append(lineas, "  "+marca+rellenar(texto(t.Plural), aP+3)+cuenta)
	}
	ficha := func(int) []string { return nil }
	if v.cursor < len(ts) {
		t := ts[v.cursor]
		ficha = func(n int) []string { return v.fichaTipo(t, n) }
	}
	fijas := 9
	if v.buscando || v.buscar != "" {
		fijas += 2
	}
	if v.regiones != nil {
		fijas += len(v.regiones.opciones) + 2
	}
	for _, l := range a.columnas(lineas, foco, fijas, ficha) {
		b.WriteString(l + "\n")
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
	b.WriteString(a.pie("enter ver", "f buscar", "r refrescar", "R región", "m solo las mías", "v ver órdenes", "esc inicio", "q salir") + "\n")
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
	b.WriteString(a.cabecera("explorar", v.linea, v.real) + "\n\n")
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
	var lineas []string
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
		lineas = append(lineas, strings.TrimRight(l, " "))
	}
	for _, l := range a.ventana(lineas, v.cursor, 8) {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n" + a.pie("enter ver", "r refrescar", "m solo las mías", "v ver órdenes", "esc volver") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// UN RECURSO
// -----------------------------------------------------------------------------

// ExplorarRecurso es un recurso entero.
type ExplorarRecurso struct {
	modo     string // «», «acciones», «etiqueta», «borrar»
	acciones []FilaReceta
	opcion   int
	entrada  string
	usan     []string
	ex       *Exploracion
	tipo     string
	id       string
	d        explorar.Detalle
	titulo   string
	err      error
	cargado  bool
	cursor   int
	ver      bool
	linea    string
	real     bool
	entrable bool // su tipo dice cómo se entra por ssh
}

type recursoCargado struct {
	d        explorar.Detalle
	titulo   string
	err      error
	linea    string
	real     bool
	entrable bool
}

// entradoMsg llega al volver de una sesión de ssh.
type entradoMsg struct {
	orden string
	err   error
}

// salto es una línea del recurso a la que se puede ir.
type salto struct{ tipo, id string }

func (v *ExplorarRecurso) Nombre() string    { return "explorar" }
func (v *ExplorarRecurso) escribiendo() bool { return v.modo == "etiqueta" || v.modo == "borrar" }

type usanMsg []string
type hechoMsg struct {
	aviso  string
	volver bool
}

func (v *ExplorarRecurso) Cargar(a *App) tea.Msg {
	x, linea, real, err := v.ex.explorador(a)
	if err != nil {
		return recursoCargado{err: err, linea: linea, real: real}
	}
	d, err := x.Ver(context.Background(), v.tipo, v.id)
	titulo, entrable := v.tipo, false
	if e, ok := x.Nube.BuscarRecurso(v.tipo); ok {
		titulo, entrable = e.Valor.Titulo, e.Valor.Entrar != nil
	}
	return recursoCargado{d, titulo, err, linea, real, entrable}
}

// nombre es el del recurso, o su id si no tiene.
func (v *ExplorarRecurso) nombre() string {
	if v.d.Nombre != "" {
		return v.d.Nombre
	}
	return v.id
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
		v.entrable = m.entrable
		v.ver = v.ver || a.F.VerSiempre()
	case entradoMsg:
		switch {
		case m.err != nil:
			a.Aviso = "ssh terminó mal: " + m.err.Error()
		case v.ver:
			a.Aviso = "$ " + m.orden
		default:
			a.Aviso = "de vuelta de " + v.nombre()
		}
	case usanMsg:
		v.usan = m
	case hechoMsg:
		a.Aviso = m.aviso
		if m.volver {
			return a.Volver()
		}
		v.cargado = false
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		if v.modo != "" {
			return v.teclaModo(a, m)
		}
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
		case "a":
			as, err := a.F.Piezas(v.tipo)
			if err != nil || len(as) == 0 {
				a.Aviso = "no hay acciones para este tipo; las piezas con «sobre: " + v.tipo + "» salen aquí"
				return nil
			}
			v.modo, v.acciones, v.opcion = "acciones", as, 0
		case "e":
			if !v.entrable {
				a.Aviso = "a esto no se entra: solo a lo que su tipo de recurso dice cómo («entrar»)"
				return nil
			}
			cmd, orden, err := a.F.Entrar(v.ex.region, v.id)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return tea.ExecProcess(cmd, func(err error) tea.Msg { return entradoMsg{orden, err} })
		case "t":
			v.modo, v.entrada = "etiqueta", ""
		case "B":
			v.modo, v.entrada, v.usan = "borrar", "", nil
			tipo, id := v.tipo, v.id
			return func() tea.Msg {
				x, _, _, err := v.ex.explorador(a)
				if err != nil {
					return usanMsg(nil)
				}
				return usanMsg(x.QuienLoUsa(context.Background(), tipo, id))
			}
		}
	}
	return nil
}

// teclaModo atiende las teclas mientras se elige una acción, se escribe una
// etiqueta o se confirma un borrado.
func (v *ExplorarRecurso) teclaModo(a *App, m tea.KeyPressMsg) tea.Cmd {
	tecla := m.String()
	if v.modo == "acciones" {
		if mover(&v.opcion, len(v.acciones), tecla) {
			return nil
		}
		switch tecla {
		case "esc":
			v.modo = ""
		case "enter":
			v.modo = ""
			r, err := a.F.Receta(v.acciones[v.opcion].Nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			// El recurso va puesto en el valor de la pieza que es de su tipo.
			for _, x := range r.Form().Valores() {
				if x.Def.Tipo == "recurso" && strings.TrimPrefix(x.Def.De.Texto, "aws/") == v.tipo {
					r.Form().Cambiar(x.Nombre, v.id)
				}
			}
			return a.Abrir(&Valores{r: r})
		}
		return nil
	}
	switch tecla {
	case "esc":
		v.modo = ""
		return nil
	case "backspace":
		if r := []rune(v.entrada); len(r) > 0 {
			v.entrada = string(r[:len(r)-1])
		}
		return nil
	case "enter":
	default:
		v.entrada += m.Text
		return nil
	}
	modo, entrada, tipo, id := v.modo, strings.TrimSpace(v.entrada), v.tipo, v.id
	v.modo = ""
	nombre := v.d.Nombre
	if nombre == "" {
		nombre = v.id
	}
	if modo == "borrar" && entrada != nombre {
		a.Aviso = "no se ha escrito «" + nombre + "»; no se borra nada"
		return nil
	}
	return func() tea.Msg {
		x, _, _, err := v.ex.explorador(a)
		if err != nil {
			return hechoMsg{aviso: err.Error()}
		}
		ctx := context.Background()
		if modo == "borrar" {
			if err := x.Borrar(ctx, tipo, id); err != nil {
				return hechoMsg{aviso: err.Error()}
			}
			return hechoMsg{aviso: "borrado «" + nombre + "»", volver: true}
		}
		if clave, ok := strings.CutPrefix(entrada, "-"); ok {
			if err := x.Desetiquetar(ctx, tipo, id, clave); err != nil {
				return hechoMsg{aviso: err.Error()}
			}
			return hechoMsg{aviso: "etiqueta «" + clave + "» quitada"}
		}
		clave, valor, ok := strings.Cut(entrada, "=")
		if !ok || clave == "" {
			return hechoMsg{aviso: "la etiqueta se escribe clave=valor (o -clave para quitarla)"}
		}
		if err := x.Etiquetar(ctx, tipo, id, clave, valor); err != nil {
			return hechoMsg{aviso: err.Error()}
		}
		return hechoMsg{aviso: "etiqueta " + clave + "=" + valor + " puesta"}
	}
}

func (v *ExplorarRecurso) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("explorar", v.linea, v.real) + "\n\n")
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
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n\n" + a.pie("esc volver") + "\n")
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
	switch v.modo {
	case "acciones":
		b.WriteString("\n  " + texto("acciones") + "\n")
		for i, x := range v.acciones {
			marca := "    "
			if i == v.opcion {
				marca = "  " + amarillo("▸") + " "
			}
			b.WriteString("  " + marca + texto(x.Titulo) + "\n")
		}
	case "etiqueta":
		b.WriteString("\n  " + texto("etiqueta (clave=valor, o -clave para quitarla): "+v.entrada) + amarillo("▏") + "\n")
	case "borrar":
		if len(v.usan) > 0 {
			b.WriteString("\n  " + amarillo("lo usan: "+strings.Join(v.usan, " · ")) + "\n")
		}
		nombre := v.d.Nombre
		if nombre == "" {
			nombre = v.id
		}
		b.WriteString("\n  " + amarillo("escribe "+nombre+" para borrar: ") + texto(v.entrada) + amarillo("▏") + "\n")
	}
	b.WriteString("\n" + a.pie("a acciones", "t etiquetas", "→ ir", "o ↗ consola", "v ver órdenes") + "\n")
	if v.entrable {
		b.WriteString(a.pie("e entrar por ssh", "B borrar", "esc volver") + "\n")
	} else {
		b.WriteString(a.pie("B borrar", "esc volver") + "\n")
	}
	return b.String()
}
