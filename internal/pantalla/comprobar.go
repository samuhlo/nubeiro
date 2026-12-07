package pantalla

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
)

// =============================================================================
// [UI] 009 · COMPROBAR
// Qué cumple lo que hay en la cuenta de lo que dice una receta, o de lo que
// hizo una ejecución. Solo sale ✓ en lo que se ha mirado.
// =============================================================================

// Comprobando es la vista 009.
type Comprobando struct {
	r      Receta
	ej     *ejecucion.Ejecucion
	ls     []comprobar.Linea
	err    error
	listo  bool
	cursor int
	ver    map[int]bool
	todas  bool
}

type comprobadoMsg struct {
	ls  []comprobar.Linea
	err error
}

func (v *Comprobando) Nombre() string { return "comprobar" }

func (v *Comprobando) Cargar(a *App) tea.Msg {
	if v.listo {
		return nil
	}
	ls, err := v.r.Comprobar(context.Background(), v.ej)
	return comprobadoMsg{ls, err}
}

func (v *Comprobando) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case comprobadoMsg:
		v.ls, v.err, v.listo = m.ls, m.err, true
		v.todas = v.todas || a.F.VerSiempre()
	case tea.KeyPressMsg:
		tecla := m.String()
		if mover(&v.cursor, len(v.ls), tecla) {
			return nil
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Volver()
		case "v":
			if v.ver == nil {
				v.ver = map[int]bool{}
			}
			v.ver[v.cursor] = !v.ver[v.cursor]
		case "V":
			v.todas = !v.todas
		case "r":
			v.listo, v.ls = false, nil
			return func() tea.Msg { return v.Cargar(a) }
		case "m":
			ruta, err := v.r.InformeComprobar(v.ls)
			if err != nil {
				a.Aviso = err.Error()
			} else {
				a.Aviso = "informe en " + ruta
			}
		case "enter":
			a.Aviso = "todavía no está"
		}
	}
	return nil
}

func (v *Comprobando) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	detalle := v.r.Titulo() + " · contra lo que hay en la cuenta"
	if v.ej != nil {
		detalle = v.r.Titulo() + " · ejecución " + v.ej.Numero
	}
	b.WriteString(a.cabecera("comprobar", linea, real) + "\n\n")
	b.WriteString(titulo("009", "comprobar", detalle) + "\n\n")
	switch {
	case !v.listo:
		b.WriteString("  " + gris("mirando…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	var fs []Fila
	for i, l := range v.ls {
		f := Fila{Marca: l.Marca(), Clave: l.Titulo, Valor: l.Detalle, Aviso: l.Estado == comprobar.Mal}
		if l.Estado == comprobar.AMano {
			f.Valor = "a mano · " + l.Detalle
		}
		if v.todas || v.ver[i] {
			for _, o := range l.Ordenes {
				f.Debajo = append(f.Debajo, "$ "+o)
			}
		}
		fs = append(fs, f)
	}
	for _, l := range filasMarcadas(fs, v.cursor) {
		b.WriteString(l + "\n")
	}
	if v.listo && v.err == nil {
		b.WriteString("\n  " + texto(comprobar.Resumen(v.ls)) + "\n")
	}
	b.WriteString("\n" + a.pie("enter ver el recurso", "v ver órdenes", "r repetir", "m informe", "esc volver") + "\n")
	return b.String()
}

// filasMarcadas es filas() con la marca de cada línea siempre a la vista y
// el cursor en el sangrado: «▸ ✓ vpc» ocupa lo mismo que «  ✓ vpc».
func filasMarcadas(fs []Fila, cursor int) []string {
	out := filas(fs, -1)
	k := 0
	for i := range fs {
		if i == cursor && k < len(out) {
			out[k] = amarillo("▸") + " " + out[k][2:]
		}
		k += 1 + len(fs[i].Debajo)
	}
	return out
}
