package pantalla

import (
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 000 · INICIO
// Logo, lema, línea de contexto y el menú, centrado como el inicio de n_ein.
// El menú va en secciones, en el orden en que se trabaja; cada entrada dice
// qué es, cómo está ahora y su atajo.
// =============================================================================

// logo con la gramática de medios bloques del de n_ein.
var logo = []string{
	"                █                ▀",
	"█▀▀▀▄   █   █   █▀▀▀▄   ▄▀▀▀▄   ▀█    █▄▀▀▀   ▄▀▀▀▄",
	"█   █   █   █   █   █   █▀▀▀▀    █    █       █   █",
	"▀   ▀    ▀▀▀    ▀▀▀▀     ▀▀▀    ▀▀▀   ▀        ▀▀▀",
}

const lema = "el que lleva las nubes"

type entradaInicio struct {
	seccion             string // se pinta encima de la primera entrada que la lleva
	titulo, que, estado string
	atajo, vista        string
}

// Inicio es la vista 000.
type Inicio struct {
	cargado bool
	cursor  int
	datos   DatosInicio
	linea   string
	real    bool
	version string
}

type inicioCargado struct {
	datos   DatosInicio
	linea   string
	real    bool
	version string
}

func (v *Inicio) Nombre() string { return "inicio" }

func (v *Inicio) Cargar(a *App) tea.Msg {
	// GUARD -> Inicio antes que Linea: Inicio ya mira la sesión y la deja
	// guardada; al revés se preguntaría dos veces.
	datos := a.F.Inicio()
	linea, real := a.F.Linea()
	return inicioCargado{datos: datos, linea: linea, real: real, version: a.F.Version()}
}

// entradas es el menú, en el orden de las vistas de arriba (el de tab).
func (v *Inicio) entradas() []entradaInicio {
	d := v.datos
	return []entradaInicio{
		{"montar", "Recetas", "una práctica entera, paso a paso", d.Recetas, "r", "recetas"},
		{"montar", "Acciones", "una sola operación, sin receta", d.Acciones, "a", "acciones"},
		{"montar", "Calculadora", "cuánto cuesta, antes de montar", d.Calculadora, "p", "calculadora"},
		{"revisar", "Explorar", "lo que hay en la cuenta, y cambiarlo", d.Explorar, "x", "explorar"},
		{"revisar", "Comprobar", "una receta contra lo que hay", d.Comprobar, "b", "comprobar"},
		{"revisar", "Ejecuciones", "lo hecho: ver, seguir y limpiar", d.Ejecuciones, "e", "ejecuciones"},
		{"ajustes", "Contexto", "la cuenta y la región de trabajo", d.Contexto, "c", "contexto"},
		{"ajustes", "Sistema", "aws cli, versión y actualizar", d.Sistema, "s", "sistema"},
	}
}

func (v *Inicio) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case inicioCargado:
		v.datos, v.linea, v.real, v.version, v.cargado = m.datos, m.linea, m.real, m.version, true
	case tea.KeyPressMsg:
		es := v.entradas()
		tecla := m.String()
		if mover(&v.cursor, len(es), tecla) {
			return nil
		}
		switch tecla {
		case "q", "esc":
			return tea.Quit
		case "enter":
			return a.Cambiar(es[v.cursor].vista)
		}
		for _, e := range es {
			if e.atajo == tecla {
				return a.Cambiar(e.vista)
			}
		}
	}
	return nil
}

// pseudoVersion es la versión que Go pone a lo construido sin tag: número,
// fecha y commit.
var pseudoVersion = regexp.MustCompile(`^(.+?)[-.]0\.\d{14}-[0-9a-f]{12}(\+.*)?$`)

// VersionCorta deja la versión de una construcción hecha en casa en su
// número y «en desarrollo», sin la fecha ni el commit.
func VersionCorta(version string) string {
	if m := pseudoVersion.FindStringSubmatch(version); m != nil {
		return m[1] + " · en desarrollo"
	}
	return version
}

func (v *Inicio) Pintar(a *App) string {
	var b strings.Builder
	total := a.Ancho
	b.WriteString("\n")
	anchoLogo := 0
	for _, l := range logo {
		anchoLogo = max(anchoLogo, ancho(l))
	}
	margen := strings.Repeat(" ", max((total-anchoLogo)/2, 0))
	for _, l := range logo {
		b.WriteString(margen + amarillo(l) + "\n")
	}
	b.WriteString("\n\n")
	b.WriteString(centrar(texto(lema), total) + "\n")
	linea := gris(v.linea)
	if !v.cargado {
		linea = gris("mirando el contexto…")
	}
	if v.real {
		linea = amarillo(v.linea)
	}
	b.WriteString(centrar(linea, total) + "\n")
	if v.datos.Aviso != "" {
		b.WriteString(centrar(amarillo(v.datos.Aviso), total) + "\n")
	}
	b.WriteString("\n")

	// GUARD -> El menú es un bloque de ancho fijo centrado entero, para que
	// las columnas queden en su sitio aunque los estados cambien de largo.
	// En una terminal estrecha se queda sin la columna de qué es cada cosa.
	const aTitulo, aQue, aEstado = 14, 38, 22
	conQue := total >= 2+aTitulo+aQue+aEstado+1+2
	bloque := 2 + aTitulo + aEstado + 1
	if conQue {
		bloque += aQue
	}
	izq := strings.Repeat(" ", max((total-bloque)/2, 0))
	seccion := ""
	for i, e := range v.entradas() {
		if e.seccion != seccion {
			seccion = e.seccion
			b.WriteString(izq + "  " + gris(seccion) + "\n")
		}
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		l := izq + marca + rellenar(texto(e.titulo), aTitulo)
		if conQue {
			l += rellenar(gris(e.que), aQue)
		}
		estado := texto(recortar(e.estado, aEstado-1))
		if e.vista == "sistema" && v.datos.Aviso != "" {
			estado = amarillo(recortar(e.estado, aEstado-1))
		}
		b.WriteString(l + rellenar(estado, aEstado) + gris(e.atajo) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(centrar(gris("j/k mover · enter abrir · tab vistas · ? ayuda · q salir"), total) + "\n")
	b.WriteString(centrar(gris("nubeiro "+VersionCorta(v.version)), total) + "\n")
	return b.String()
}
