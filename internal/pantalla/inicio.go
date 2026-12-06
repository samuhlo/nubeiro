package pantalla

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 000 · INICIO
// Logo, lema, línea de contexto y el menú con sus atajos, todo centrado, como
// el inicio de n_ein.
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
	titulo, valor, atajo, vista string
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

func (v *Inicio) entradas() []entradaInicio {
	return []entradaInicio{
		{"Contexto", v.datos.Contexto, "c", "contexto"},
		{"Recetas", v.datos.Recetas, "r", "recetas"},
		{"Piezas", v.datos.Piezas, "p", "piezas"},
		{"Explorar", v.datos.Explorar, "x", "explorar"},
		{"Comprobar", v.datos.Comprobar, "b", "comprobar"},
		{"Ejecuciones", v.datos.Ejecuciones, "e", "ejecuciones"},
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
	b.WriteString(centrar(linea, total) + "\n\n")

	// GUARD -> El menú es un bloque de ancho fijo centrado entero, para que
	// las columnas queden en su sitio aunque los valores cambien de largo.
	const aTitulo, aValor = 20, 24
	bloque := 2 + aTitulo + aValor + 1
	izq := strings.Repeat(" ", max((total-bloque)/2, 0))
	for i, e := range v.entradas() {
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		valor := recortar(e.valor, aValor-2)
		b.WriteString(izq + marca + rellenar(texto(e.titulo), aTitulo) + rellenar(gris(valor), aValor) + gris(e.atajo) + "\n")
	}
	b.WriteString("\n")
	b.WriteString(centrar(gris("tab vistas · j/k mover · enter abrir · q salir"), total) + "\n")
	b.WriteString(centrar(gris("nubeiro "+v.version), total) + "\n")
	return b.String()
}
