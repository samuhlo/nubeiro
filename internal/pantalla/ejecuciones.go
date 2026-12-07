package pantalla

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
)

// =============================================================================
// [UI] 010 · EJECUCIONES Y LIMPIAR
// Las ejecuciones, de la más nueva a la más vieja; ver una, seguirla, ver sus
// órdenes o limpiarla escribiendo su número.
// =============================================================================

// Ejecuciones es la vista 010.
type Ejecuciones struct {
	cursor  int
	solo    bool // solo las del encargo abierto
	todas   []*ejecucion.Ejecucion
	ejs     []*ejecucion.Ejecucion
	err     error
	cargado bool
	linea   string
	real    bool
}

type ejecucionesCargadas struct {
	ejs   []*ejecucion.Ejecucion
	err   error
	linea string
	real  bool
}

func (v *Ejecuciones) Nombre() string { return "ejecuciones" }

func (v *Ejecuciones) Cargar(a *App) tea.Msg {
	ejs, err := a.F.Ejecuciones()
	linea, real := a.F.Linea()
	return ejecucionesCargadas{ejs, err, linea, real}
}

func (v *Ejecuciones) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case ejecucionesCargadas:
		v.todas, v.err, v.linea, v.real, v.cargado = m.ejs, m.err, m.linea, m.real, true
		v.filtrar(a)
	case tea.KeyPressMsg:
		tecla := m.String()
		if mover(&v.cursor, len(v.ejs), tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Cambiar("inicio")
		case "e":
			if a.encargo() == "" {
				a.Aviso = "no hay ningún encargo abierto: nubeiro encargo abrir <nombre>"
				return nil
			}
			v.solo = !v.solo
			v.filtrar(a)
			return nil
		}
		if len(v.ejs) == 0 {
			return nil
		}
		ej := v.ejs[v.cursor]
		switch tecla {
		case "enter", "right":
			r, err := a.F.RecetaDe(ej)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			if ej.Estado == ejecucion.Hecha {
				return a.Abrir(&Hecho{r: r, ej: ej, plan: planDe(r), dura: ej.Fin.Sub(ej.Inicio)})
			}
			return a.Abrir(&Detalle{r: r, ej: ej})
		case "s":
			if ej.Estado == ejecucion.Hecha || ej.Estado == ejecucion.Limpiada {
				a.Aviso = "la ejecución " + ej.Numero + " está " + string(ej.Estado) + "; no hay nada que seguir"
				return nil
			}
			r, err := a.F.RecetaDe(ej)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			e := &Ejecutando{r: r, ej: ej, plan: planDe(r)}
			a.pila = append(a.pila, e)
			return e.arrancar(a)
		case "o":
			return a.F.VerOrdenes(ej)
		case "L":
			if ej.Estado == ejecucion.Limpiada {
				a.Aviso = "la ejecución " + ej.Numero + " ya está limpiada"
				return nil
			}
			r, err := a.F.RecetaDe(ej)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return a.Abrir(&Limpiar{r: r, ej: ej})
		case "b":
			r, err := a.F.RecetaDe(ej)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return a.Abrir(&Comprobando{r: r, ej: ej})
		}
	}
	return nil
}

// filtrar deja a la vista todas las ejecuciones o solo las del encargo
// abierto.
func (v *Ejecuciones) filtrar(a *App) {
	v.ejs = v.todas
	if e := a.encargo(); v.solo && e != "" {
		v.ejs = nil
		for _, ej := range v.todas {
			if ej.Encargo == e {
				v.ejs = append(v.ejs, ej)
			}
		}
	}
	v.cursor = min(v.cursor, max(len(v.ejs)-1, 0))
}

// planDe es el plan de la receta, o nada si no se puede calcular.
func planDe(r Receta) []ejecucion.PasoPlan {
	p, _ := r.Plan()
	return p
}

func estadoEjecucion(e *ejecucion.Ejecucion) string {
	if e.Estado == ejecucion.Limpiada || e.Estado == ejecucion.SinEmpezar {
		return string(e.Estado)
	}
	return fmt.Sprintf("%s · %d de %d", e.Estado, e.Hechos(), len(e.Pasos))
}

// fichaEjecucion es la ficha de una ejecución, para acordarse de qué se
// hizo: qué receta, dónde, con qué valores cambiados y qué creó cada paso.
func fichaEjecucion(e *ejecucion.Ejecucion, ahora time.Time, n int) []string {
	out := cabeceraFicha(e.Titulo, nil, n)
	ps := []Par{
		{"ejecución", e.Numero + " · " + ejecucion.Cuando(e.Inicio, ahora)},
		{"estado", estadoEjecucion(e)},
		{"dónde", strings.Join(noVacios(e.Contexto, e.Region, contexto.CuentaCorta(e.Cuenta)), " · ")},
	}
	if e.Variante != "" {
		ps = append(ps, Par{"variante", e.Variante})
	}
	if e.Encargo != "" {
		ps = append(ps, Par{"encargo", e.Encargo})
	}
	var tuyos []string
	for _, v := range e.Valores {
		if v.Origen == "tú" {
			dato := v.Dato.Texto
			if v.Dato.EsLista {
				dato = strings.Join(v.Dato.Lista, ", ")
			}
			tuyos = append(tuyos, v.Nombre+"="+dato)
		}
	}
	if len(tuyos) > 0 {
		ps = append(ps, Par{"cambiaste", strings.Join(tuyos, " · ")})
	}
	out = append(out, pares(ps, n)...)
	if len(e.Pasos) > 0 {
		out = append(out, "", gris("lo que hizo"))
	}
	for _, p := range e.Pasos {
		marca := gris("·")
		switch {
		case p.Estado == ejecucion.Fallado:
			marca = amarillo("✗")
		case p.Estado.Terminado():
			marca = texto("✓")
		}
		linea := p.Titulo
		if r := resumenPaso(p); r != "" {
			linea += " · " + r
		}
		for i, l := range partir(linea, n-2) {
			if i > 0 {
				marca = " "
			}
			out = append(out, marca+" "+texto(l))
		}
	}
	return out
}

// noVacios deja los textos que no están vacíos.
func noVacios(ts ...string) []string {
	var out []string
	for _, t := range ts {
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (v *Ejecuciones) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("ejecuciones", v.linea, v.real) + "\n\n")
	detalle := ""
	if e := a.encargo(); v.solo && e != "" {
		detalle = "encargo " + e
	}
	b.WriteString(titulo("010", "ejecuciones", detalle) + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("leyendo las ejecuciones…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	case len(v.ejs) == 0:
		b.WriteString("  " + gris("ninguna") + "\n")
	}
	// La lista lleva el número y la receta; lo demás (cuándo, estado,
	// contexto, lo que creó) se lee en la ficha.
	ahora := time.Now()
	var lineas []string
	for i, e := range v.ejs {
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		titulo := texto(e.Titulo)
		if e.Estado == ejecucion.AMedias {
			titulo = amarillo(e.Titulo)
		}
		lineas = append(lineas, "  "+marca+texto(e.Numero)+"  "+titulo)
	}
	ficha := func(int) []string { return nil }
	if v.cursor < len(v.ejs) {
		e := v.ejs[v.cursor]
		ficha = func(n int) []string { return fichaEjecucion(e, ahora, n) }
	}
	for _, l := range a.columnas(lineas, v.cursor, 8, ficha) {
		b.WriteString(l + "\n")
	}
	teclas := []string{"enter ver", "s seguir", "b comprobar", "o órdenes", "L limpiar"}
	if a.encargo() != "" {
		if v.solo {
			teclas = append(teclas, "e todas")
		} else {
			teclas = append(teclas, "e solo el encargo")
		}
	}
	b.WriteString("\n" + a.pie(append(teclas, "esc inicio", "q salir")...) + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// DETALLE DE UNA EJECUCIÓN A MEDIAS
// -----------------------------------------------------------------------------

// Detalle enseña los pasos de una ejecución que no está hecha, y su fallo.
type Detalle struct {
	r     Receta
	ej    *ejecucion.Ejecucion
	todas bool
}

func (v *Detalle) Nombre() string        { return "ejecuciones" }
func (v *Detalle) Cargar(a *App) tea.Msg { return nil }

func (v *Detalle) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch m.String() {
	case "q":
		return tea.Quit
	case "esc", "left":
		return a.Volver()
	case "v", "V":
		v.todas = !v.todas
	case "s":
		if v.ej.Estado == ejecucion.Limpiada {
			return nil
		}
		e := &Ejecutando{r: v.r, ej: v.ej, plan: planDe(v.r)}
		a.pila[len(a.pila)-1] = e
		return e.arrancar(a)
	case "L":
		a.pila[len(a.pila)-1] = &Limpiar{r: v.r, ej: v.ej}
	case "o":
		return a.F.VerOrdenes(v.ej)
	}
	return nil
}

func (v *Detalle) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	b.WriteString(a.cabecera("ejecuciones", linea, real) + "\n\n")
	b.WriteString(titulo("010", "ejecución "+v.ej.Numero, v.r.Titulo()+" · "+estadoEjecucion(v.ej)) + "\n\n")
	plan := planDe(v.r)
	pasos := map[string]*estadoPaso{}
	for _, p := range v.ej.Pasos {
		e := &estadoPaso{texto: resumenPaso(p)}
		switch p.Estado {
		case ejecucion.Hecho, ejecucion.Reutilizado:
			e.estado = "hecho"
		case ejecucion.Saltado:
			e.estado, e.texto = "saltado", "no se hace"
		case ejecucion.Fallado:
			e.estado = "fallado"
		}
		for _, t := range p.Tramos {
			e.ordenes = append(e.ordenes, t.Ordenes...)
			if t.Error != nil {
				e.estado, e.texto = "fallado", t.Error.Claro
			}
		}
		if p.Error != nil {
			e.estado, e.texto = "fallado", p.Error.Claro
		}
		pasos[p.ID] = e
	}
	b.WriteString(pintarPasos(plan, pasos, v.todas, false, 0))
	b.WriteString("\n" + a.pie("s seguir", "v ver órdenes", "o órdenes", "L limpiar", "esc volver") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// LIMPIAR
// -----------------------------------------------------------------------------

// Limpiar enseña lo que se va a borrar y pide escribir el número.
type Limpiar struct {
	r       Receta
	ej      *ejecucion.Ejecucion
	entrada string
	todas   bool
}

func (v *Limpiar) Nombre() string        { return "ejecuciones" }
func (v *Limpiar) Cargar(a *App) tea.Msg { return nil }
func (v *Limpiar) escribiendo() bool     { return true }

func (v *Limpiar) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch m.String() {
	case "esc":
		return a.Volver()
	case "enter":
		if strings.TrimSpace(v.entrada) != v.ej.Numero {
			a.Aviso = "no se ha escrito " + v.ej.Numero + "; no se borra nada"
			v.entrada = ""
			return nil
		}
		l := &Limpiando{r: v.r, ej: v.ej}
		a.pila[len(a.pila)-1] = l
		return l.arrancar(a, v.entrada)
	case "backspace":
		if r := []rune(v.entrada); len(r) > 0 {
			v.entrada = string(r[:len(r)-1])
		}
	case "V":
		v.todas = !v.todas
	default:
		v.entrada += m.Text
	}
	return nil
}

func (v *Limpiar) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	b.WriteString(a.cabecera("ejecuciones", linea, real) + "\n\n")
	b.WriteString(titulo("010", "limpiar", "ejecución "+v.ej.Numero+" · "+v.r.Titulo()) + "\n\n")
	var pend []ejecucion.Deshacer
	for _, d := range v.ej.Deshacer() {
		if !d.Hecho() {
			pend = append(pend, d)
		}
	}
	if len(pend) == 0 {
		b.WriteString("  " + texto("nada que borrar: esta ejecución no creó nada") + "\n\n")
	} else {
		b.WriteString("  " + texto("se borra, en este orden") + "\n")
		aT := 0
		for _, d := range pend {
			aT = max(aT, ancho(d.Titulo))
		}
		for i, d := range pend {
			b.WriteString(fmt.Sprintf("    %2d  ", i+1) + rellenar(texto(d.Titulo), aT+3) + gris(idsDe(d)) + "\n")
			if v.todas {
				for _, o := range d.Ordenes {
					b.WriteString("        " + gris("$ "+o) + "\n")
				}
			}
		}
		if fs := v.ej.FicherosABorrar(); len(fs) > 0 {
			for i := range fs {
				fs[i] = ejecucion.Abreviar(fs[i])
			}
			b.WriteString("    " + texto("y sus ficheros: ") + gris(strings.Join(fs, " · ")) + "\n")
		}
		b.WriteString("\n  " + gris("no se toca: nada que esta ejecución no haya creado") + "\n\n")
	}
	b.WriteString("  " + amarillo("escribe "+v.ej.Numero+" para borrar: ") + texto(v.entrada) + amarillo("▏") + "\n\n")
	b.WriteString(a.pie("V ver órdenes", "esc volver") + "\n")
	return b.String()
}

var reID = regexp.MustCompile(`^[a-z]+-[0-9a-f]{4,}$`)

// idsDe saca de las órdenes de borrado lo que parece un id («vpc-0a1b2c3d»).
func idsDe(d ejecucion.Deshacer) string {
	var ids []string
	visto := map[string]bool{}
	for _, o := range d.Ordenes {
		for _, c := range strings.Fields(o) {
			c = strings.Trim(c, "'\"")
			if reID.MatchString(c) && !visto[c] {
				visto[c] = true
				ids = append(ids, c)
			}
		}
	}
	return strings.Join(ids, " · ")
}
