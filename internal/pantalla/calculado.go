package pantalla

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
)

// =============================================================================
// [UI] 006 · CALCULADO
// Una receta que solo calcula: de los valores se pasa al resultado, sin «va a
// crear» ni nada que limpiar. v enseña las cuentas de cada celda.
// =============================================================================

// Calculado es la vista 006 de una receta de cálculo.
type Calculado struct {
	r       Receta
	ej      *ejecucion.Ejecucion
	res     []tramoCalculo
	err     error
	cuentas bool
	explica bool
}

type tramoCalculo struct {
	titulo  string
	explica string
	r       *calculo.Resultado
}

type tarifaActualizadaMsg struct{}

type calculadoMsg struct {
	ej  *ejecucion.Ejecucion
	err error
}

func (v *Calculado) Nombre() string { return "receta" }

func (v *Calculado) Cargar(a *App) tea.Msg {
	if v.ej != nil {
		return nil
	}
	ej, err := v.r.Nueva()
	if err != nil {
		return calculadoMsg{err: err}
	}
	err = v.r.Ejecutar(context.Background(), ej, func(ejecucion.Evento) {}, func() bool { return false })
	return calculadoMsg{ej: ej, err: err}
}

func (v *Calculado) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case calculadoMsg:
		v.ej, v.err, v.res = m.ej, m.err, nil
		if v.ej != nil {
			planes := planDe(v.r)
			for _, p := range v.ej.Pasos {
				for _, t := range p.Tramos {
					if t.Calculo != nil {
						tc := tramoCalculo{titulo: p.Titulo, r: t.Calculo}
						for _, pl := range planes {
							if pl.ID == p.ID {
								tc.explica = pl.Explica
							}
						}
						v.res = append(v.res, tc)
					}
				}
			}
		}
	case tarifaActualizadaMsg:
		// MOTIVO -> La tarifa guardada es una copia propia: hay que volver a
		// leer el catálogo para que el cálculo la use.
		if err := v.r.Recargar(); err != nil {
			a.Aviso = err.Error()
		}
		v.ej = nil
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		switch m.String() {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Cambiar("inicio")
		case "v":
			v.cuentas = !v.cuentas
		case "?":
			v.explica = !v.explica
		case "r":
			f := v.r.Form()
			if f.Valor("recuperacion") == nil {
				a.Aviso = "esta receta no tiene «recuperacion»"
				return nil
			}
			nuevo := "sí"
			if f.Si("recuperacion") {
				nuevo = "no"
			}
			if err := f.Cambiar("recuperacion", nuevo); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			v.ej = nil
			return func() tea.Msg { return v.Cargar(a) }
		case "t":
			nombre, datos, err := v.r.Tarifa()
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return a.F.VerTexto(nombre, datos)
		case "a":
			cmd, err := v.r.ActualizarTarifa()
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return tea.ExecProcess(cmd, func(error) tea.Msg { return tarifaActualizadaMsg{} })
		case "m":
			if v.ej == nil {
				return nil
			}
			ruta, err := v.r.Informe(v.ej)
			if err != nil {
				a.Aviso = err.Error()
			} else {
				a.Aviso = "informe en " + ruta
			}
		}
	}
	return nil
}

// tarifaVieja dice si la fecha de la tarifa tiene más de unos meses.
func tarifaVieja(fecha string) bool {
	t, err := time.Parse("2006-01-02", fecha)
	return err == nil && time.Since(t) > 120*24*time.Hour
}

func (v *Calculado) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	b.WriteString(a.cabecera("calculadora", linea, real) + "\n\n")
	detalle := v.r.Titulo() + " · al mes"
	fecha := ""
	if len(v.res) > 0 {
		fecha = v.res[0].r.Fecha
	}
	t := titulo("006", "calculado", detalle)
	if fecha != "" {
		f := texto(" · tarifas del " + fecha)
		if tarifaVieja(fecha) {
			f = amarillo(" · tarifas del " + fecha)
		}
		t += f
	}
	b.WriteString(t + "\n\n")
	switch {
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	case v.ej == nil:
		b.WriteString("  " + gris("calculando…") + "\n")
	}
	for _, tc := range v.res {
		if v.explica && tc.explica != "" {
			for _, l := range partir(strings.ToLower(strings.TrimSpace(tc.explica)), 70) {
				b.WriteString("  " + texto(l) + "\n")
			}
			b.WriteString("\n")
		}
		for i, l := range calculo.Tabla(*tc.r, v.cuentas) {
			switch {
			case i == 0:
				b.WriteString("  " + gris(l) + "\n")
			case strings.HasPrefix(l, "      "):
				b.WriteString("  " + gris(l) + "\n")
			case strings.HasPrefix(l, "  total"):
				b.WriteString("  " + amarillo(l) + "\n")
			case !strings.HasPrefix(l, " "):
				b.WriteString("    " + texto(l) + "\n")
			default:
				b.WriteString("    " + texto(l) + "\n")
			}
		}
		b.WriteString("\n")
		for _, n := range tc.r.Notas {
			b.WriteString("  " + gris(n) + "\n")
		}
	}
	if v.r.Form().Valor("recuperacion") != nil && !v.r.Form().Si("recuperacion") {
		b.WriteString("  " + gris("sin contar: la recuperación · peticiones · impuestos") + "\n")
	} else {
		b.WriteString("  " + gris("sin contar: peticiones · impuestos") + "\n")
	}
	b.WriteString("\n" + a.pie("r con recuperación", "v ver cuentas", "? explica", "t tarifas", "a actualizar tarifas", "m informe", "esc inicio") + "\n")
	return b.String()
}
