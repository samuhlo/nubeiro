package pantalla

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 016 · RECETA NUEVA
// Se llega desde la lista de recetas, por su entrada «+ receta nueva» o con
// «n». Primero se elige cómo: con la ia, que la escribe a partir de un
// enunciado pegado o de lo que se le cuente, o a mano, desde la plantilla y
// en el editor. Las dos piden el nombre y dejan un borrador. La ia propone y
// no lanza nada (ADR 0007).
// =============================================================================

// RecetaEscrita es cómo quedó una receta que ha escrito la ia.
type RecetaEscrita struct {
	// Aviso es una línea con el resultado: dónde quedó y qué dijo el validador.
	Aviso string
	// Rota: lo que devolvió no se lee como receta. No sale en la lista: se
	// quita o se vuelve a pedir desde aquí.
	Rota bool
}

// Los pasos de la vista, en orden.
const (
	nuevaElegir     = ""
	nuevaNombre     = "nombre"
	nuevaTexto      = "texto"
	nuevaTrabajando = "trabajando"
	nuevaRota       = "rota"
)

// RecetaNueva es la vista 016.
type RecetaNueva struct {
	paso   string
	conIA  bool
	cursor int
	nombre string
	// texto es lo pegado o escrito: el enunciado o la descripción.
	texto string
	// vez numera las peticiones: lo que llega de una que se dejó de esperar
	// no cuenta.
	vez      int
	cancelar context.CancelFunc
	inicio   time.Time
	vuelta   int
	rota     string // qué se dijo de lo que no se lee
	linea    string
	real     bool
}

type nuevaCargada struct {
	linea string
	real  bool
}

// iaEscrita llega cuando la ia termina, bien o mal.
type iaEscrita struct {
	vez     int
	escrita RecetaEscrita
	err     error
}

// recetaCreada va a la lista de recetas cuando esta vista termina: qué
// receta señalar, qué decir y si se abre para leerla.
type recetaCreada struct {
	nombre, aviso string
	leer          bool
}

var reNombreNuevo = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func (v *RecetaNueva) Nombre() string { return "recetas" }

func (v *RecetaNueva) Cargar(a *App) tea.Msg {
	linea, real := a.F.Linea()
	return nuevaCargada{linea, real}
}

func (v *RecetaNueva) escribiendo() bool { return v.paso == nuevaNombre || v.paso == nuevaTexto }

// saltos deja los fines de línea de un texto pegado en «\n».
// MOTIVO -> Al pegar, las terminales mandan cada salto como un retorno de
// carro: quitándolos sin más, el enunciado quedaba en una sola línea.
func saltos(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
}

// enunciado es el texto tal como se manda, sin blancos de más alrededor.
func (v *RecetaNueva) enunciado() string { return strings.TrimSpace(v.texto) }

// terminar quita esta vista y le dice a la lista qué ha pasado.
func (v *RecetaNueva) terminar(a *App, aviso string, leer bool) tea.Cmd {
	nombre := v.nombre
	a.pila = a.pila[:len(a.pila)-1]
	return func() tea.Msg { return recetaCreada{nombre, aviso, leer} }
}

// pedir manda el enunciado a la ia sin parar la pantalla.
func (v *RecetaNueva) pedir(a *App) tea.Cmd {
	ctx, cancelar := context.WithCancel(context.Background())
	v.vez++
	v.paso, v.cancelar, v.inicio, v.vuelta = nuevaTrabajando, cancelar, time.Now(), 0
	vez, nombre, texto := v.vez, v.nombre, v.enunciado()
	return tea.Batch(
		func() tea.Msg {
			escrita, err := a.F.RecetaConIA(ctx, nombre, texto)
			return iaEscrita{vez, escrita, err}
		},
		tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return giroMsg{} }),
	)
}

func (v *RecetaNueva) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case nuevaCargada:
		v.linea, v.real = m.linea, m.real
	case giroMsg:
		if v.paso != nuevaTrabajando {
			return nil
		}
		v.vuelta++
		return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return giroMsg{} })
	case editadoMsg:
		// Vuelve del editor: la receta a mano ya está escrita.
		return v.terminar(a, m.aviso, false)
	case tea.PasteMsg:
		if v.paso == nuevaTexto {
			v.texto += saltos(m.Content)
		}
	case iaEscrita:
		// GUARD -> Lo que llega de una petición que se dejó de esperar no
		// cuenta: ya se está en otra cosa.
		if m.vez != v.vez || v.paso != nuevaTrabajando {
			return nil
		}
		switch {
		case m.err != nil:
			v.paso, a.Aviso = nuevaTexto, m.err.Error()
		case m.escrita.Rota:
			v.paso, v.rota = nuevaRota, m.escrita.Aviso
		default:
			return v.terminar(a, m.escrita.Aviso, true)
		}
	case tea.KeyPressMsg:
		return v.tecla(a, m)
	}
	return nil
}

func (v *RecetaNueva) tecla(a *App, m tea.KeyPressMsg) tea.Cmd {
	tecla := m.String()
	switch v.paso {
	case nuevaElegir:
		if mover(&v.cursor, 2, tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Volver()
		case "enter", "right":
			v.conIA, v.paso = v.cursor == 0, nuevaNombre
		}
	case nuevaNombre:
		switch tecla {
		case "esc":
			v.paso = nuevaElegir
		case "enter":
			v.nombre = strings.TrimSpace(v.nombre)
			if !reNombreNuevo.MatchString(v.nombre) {
				a.Aviso = "el nombre va en minúsculas, con cifras y guiones: cola-mensajes"
				return nil
			}
			if v.conIA {
				v.paso = nuevaTexto
				return nil
			}
			nombre := v.nombre
			cmd, err := a.F.NuevaReceta(nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return tea.ExecProcess(cmd, func(error) tea.Msg { return editadoMsg{a.F.TrasEditar(nombre)} })
		case "backspace":
			if r := []rune(v.nombre); len(r) > 0 {
				v.nombre = string(r[:len(r)-1])
			}
		default:
			v.nombre += m.Text
		}
	case nuevaTexto:
		switch tecla {
		case "esc":
			// El texto se queda: se vuelve solo a cambiar el nombre.
			v.paso = nuevaNombre
		case "enter":
			switch {
			case v.enunciado() == "":
			case strings.HasSuffix(v.texto, "\n"):
				return v.pedir(a)
			default:
				v.texto += "\n"
			}
		case "backspace":
			if r := []rune(v.texto); len(r) > 0 {
				v.texto = string(r[:len(r)-1])
			}
		case "ctrl+u":
			v.texto = ""
		default:
			v.texto += m.Text
		}
	case nuevaTrabajando:
		if tecla == "esc" {
			v.cancelar()
			v.vez++
			v.paso, a.Aviso = nuevaTexto, "se dejó de esperar a la ia"
		}
	case nuevaRota:
		switch tecla {
		case "esc", "left":
			return v.terminar(a, v.rota, false)
		case "r", "d":
			if _, err := a.F.QuitarReceta(v.nombre); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			if tecla == "r" {
				return v.pedir(a)
			}
			v.paso, a.Aviso = nuevaTexto, "«"+v.nombre+"» quitada"
		}
	}
	return nil
}

// cuadro son las últimas líneas del texto que caben, partidas al ancho, con
// su barra a la izquierda; cursor pone el de escribir al final.
func (v *RecetaNueva) cuadro(a *App, pinta func(string) string, cursor bool) []string {
	anchoTexto := max(a.Ancho-6, 20)
	var lineas []string
	for _, l := range strings.Split(v.texto, "\n") {
		r := []rune(l)
		for len(r) > anchoTexto {
			lineas = append(lineas, string(r[:anchoTexto]))
			r = r[anchoTexto:]
		}
		lineas = append(lineas, string(r))
	}
	if caben := max(a.Alto-15, 4); len(lineas) > caben {
		lineas = lineas[len(lineas)-caben:]
	}
	out := make([]string, len(lineas))
	for i, l := range lineas {
		out[i] = "  " + gris("│") + " " + pinta(l)
		if cursor && i == len(lineas)-1 {
			out[i] += amarillo("▏")
		}
	}
	return out
}

func (v *RecetaNueva) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("recetas", v.linea, v.real) + "\n\n")
	detalle := ""
	if v.paso != nuevaElegir {
		detalle = "a mano"
		if v.conIA {
			detalle = "con ia"
		}
		if v.paso != nuevaNombre {
			detalle += " · " + v.nombre
		}
	}
	b.WriteString(titulo("016", "receta nueva", detalle) + "\n\n")
	switch v.paso {
	case nuevaElegir:
		for i, o := range [][2]string{
			{"con ia", "pegas un enunciado o cuentas qué quieres montar, y la ia la escribe"},
			{"a mano", "parte de la plantilla y se abre en tu editor"},
		} {
			marca := "  "
			if i == v.cursor {
				marca = amarillo("▸") + " "
			}
			b.WriteString("  " + marca + rellenar(texto(o[0]), 10) + gris(o[1]) + "\n")
		}
		b.WriteString("\n  " + gris("nace borrador: la pruebas y, si te convence, la fijas; si no, la quitas") + "\n")
		b.WriteString("\n" + a.pie("j/k mover", "enter elegir", "esc volver", "q salir") + "\n")
	case nuevaNombre:
		b.WriteString("  " + texto("nombre: "+v.nombre) + amarillo("▏") + "\n")
		b.WriteString("  " + gris("minúsculas, cifras y guiones: cola-mensajes") + "\n")
		b.WriteString("\n" + a.pie("enter seguir", "esc volver") + "\n")
	case nuevaTexto:
		b.WriteString("  " + texto("pega el enunciado o cuenta con tus palabras qué quieres montar.") + "\n")
		b.WriteString("  " + gris("también vale la ruta de un fichero con él: .txt, .md o .pdf") + "\n\n")
		for _, l := range v.cuadro(a, texto, true) {
			b.WriteString(l + "\n")
		}
		if e := v.enunciado(); e != "" {
			b.WriteString("\n  " + gris(fmt.Sprintf("%s · %s", contarTexto(strings.Count(e, "\n")+1, "línea", "líneas"), contarTexto(len(strings.Fields(e)), "palabra", "palabras"))) + "\n")
		}
		b.WriteString("\n" + a.pie("enter línea nueva", "enter en una línea vacía: pedirla", "ctrl+u vaciar", "esc cambiar el nombre") + "\n")
	case nuevaTrabajando:
		for _, l := range v.cuadro(a, gris, false) {
			b.WriteString(l + "\n")
		}
		segundos := int(time.Since(v.inicio).Seconds())
		b.WriteString("\n  " + amarillo(giro[v.vuelta%len(giro)]) + " " + texto("la ia está escribiendo «"+v.nombre+"»") + gris(fmt.Sprintf(" · %d s", segundos)) + "\n")
		b.WriteString("  " + gris("lee el formato, las piezas y lo que pides, y nubeiro revisa lo que devuelve: puede tardar unos minutos") + "\n")
		b.WriteString("\n" + a.pie("esc dejar de esperar") + "\n")
	case nuevaRota:
		b.WriteString("  " + amarillo("✗ "+v.rota) + "\n")
		b.WriteString("  " + gris("lo que devolvió la ia no se lee como receta: no sale en la lista") + "\n")
		b.WriteString("\n" + a.pie("r pedirla otra vez", "d quitarla", "esc dejarla") + "\n")
	}
	return b.String()
}
