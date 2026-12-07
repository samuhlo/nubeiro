package pantalla

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 013 · AYUDA
// Las teclas, las vistas y por dónde seguir sin pantalla. Sale con «?» desde
// el inicio y desde las vistas de arriba.
// =============================================================================

// ayuda son las secciones: título y filas «tecla · qué hace».
var ayuda = []struct {
	titulo string
	filas  [][2]string
}{
	{"moverse", [][2]string{
		{"j/k · flechas", "mover el cursor; g y G van al primero y al último"},
		{"enter · →", "abrir lo señalado"},
		{"esc · ←", "volver; en una vista de arriba, al inicio"},
		{"tab · shift+tab", "vista siguiente y anterior, entre las de arriba"},
		{"f", "buscar mientras escribes; enter deja el filtro y esc lo quita"},
		{"q · ctrl+c", "salir; con una ejecución en marcha, ctrl+c la pausa"},
	}},
	{"en cualquier receta o acción", [][2]string{
		{"v · V", "ver la orden de aws de esa fila · de todas"},
		{"?", "el porqué de ese paso o de ese valor"},
		{"x", "seguir adelante: de los valores a lo que va a pasar, y a hacerlo"},
	}},
	{"las vistas", [][2]string{
		{"recetas", "una práctica entera: valores, lo que va a pasar, ejecutar"},
		{"acciones", "una sola operación, sin receta: crear algo o tocar lo que hay"},
		{"calculadora", "cuánto cuesta al mes, con precios de lista; no toca la nube"},
		{"explorar", "lo que hay en la cuenta por tipo; entrar, cambiar, borrar"},
		{"comprobar", "una receta contra lo que hay, aunque se montara a mano"},
		{"ejecuciones", "lo hecho: ver, seguir una a medias, limpiar lo creado"},
		{"contexto", "la cuenta y la región: usar, pegar credenciales, sso"},
		{"opciones", "tu perfil y tus preferencias: identidad, nombres, etiquetas, ia"},
		{"sistema", "aws cli, reloj y carpetas; instalar lo que falta, actualizar, volver"},
	}},
	{"sin pantalla", [][2]string{
		{"nubeiro ayuda", "todas las órdenes del modo plano, para guiones y agentes"},
		{"nubeiro doctor", "lo mismo que la vista de sistema, línea a línea"},
		{"nubeiro opciones", "lo mismo que la vista de opciones, línea a línea"},
		{"nubeiro -vista <vista>", "abre la pantalla en esa vista"},
	}},
}

// Ayuda es la vista 013.
type Ayuda struct {
	desde int
}

func (v *Ayuda) Nombre() string        { return "ayuda" }
func (v *Ayuda) Cargar(a *App) tea.Msg { return nil }

func (v *Ayuda) lineas() []string {
	var fs []Fila
	var out []string
	for _, s := range ayuda {
		fs = fs[:0]
		for _, f := range s.filas {
			fs = append(fs, Fila{Clave: f[0], Valor: f[1]})
		}
		out = append(out, "  "+gris(s.titulo))
		out = append(out, filasAyuda(fs)...)
		out = append(out, "")
	}
	return out[:len(out)-1]
}

// filasAyuda pinta «tecla   qué hace» con la tecla en claro y lo demás en gris,
// con el mismo ancho de tecla en todas las secciones.
func filasAyuda(fs []Fila) []string {
	const aClave = 25
	out := make([]string, len(fs))
	for i, f := range fs {
		out[i] = "    " + rellenar(texto(f.Clave), aClave) + gris(f.Valor)
	}
	return out
}

// alto es cuántas líneas caben entre el título y el pie; sin alto, todas.
func (v *Ayuda) alto(a *App) int {
	if a.Alto <= 0 {
		return len(v.lineas())
	}
	return max(a.Alto-7, 5)
}

func (v *Ayuda) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	ultimo := max(len(v.lineas())-v.alto(a), 0)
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
	case "q":
		return tea.Quit
	case "esc", "left", "?":
		if len(a.pila) == 1 {
			return a.Cambiar("inicio")
		}
		return a.Volver()
	}
	return nil
}

func (v *Ayuda) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(titulo("013", "ayuda", "") + "\n\n")
	ls := v.lineas()
	hasta := min(v.desde+v.alto(a), len(ls))
	for _, l := range ls[min(v.desde, hasta):hasta] {
		b.WriteString(l + "\n")
	}
	teclas := []string{"esc volver", "q salir"}
	if hasta < len(ls) || v.desde > 0 {
		b.WriteString("  " + gris("…") + "\n")
		teclas = append([]string{"j/k mover", "espacio página"}, teclas...)
	}
	b.WriteString("\n" + a.pie(teclas...) + "\n")
	return "\n" + b.String()
}
