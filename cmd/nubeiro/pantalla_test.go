package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"nubeiro/internal/pantalla"
)

// conducir lanza un comando de la pantalla y los que vengan detrás.
func conducir(a *pantalla.App, cmd tea.Cmd) {
	pend := []tea.Cmd{cmd}
	for i := 0; len(pend) > 0 && i < 100; i++ {
		c := pend[0]
		pend = pend[1:]
		if c == nil {
			continue
		}
		switch m := c().(type) {
		case nil, tea.QuitMsg:
		case tea.BatchMsg:
			pend = append(pend, m...)
		default:
			_, sig := a.Update(m)
			pend = append(pend, sig)
		}
	}
}

func pulsar(a *pantalla.App, teclas ...string) {
	for _, t := range teclas {
		k := tea.KeyPressMsg{Code: []rune(t)[0], Text: t}
		if t == "enter" {
			k = tea.KeyPressMsg{Code: tea.KeyEnter}
		}
		_, cmd := a.Update(k)
		conducir(a, cmd)
	}
}

func TestCosteDeS3EnPantalla(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	a, err := pantalla.Nueva(&fuente{a: p.app}, "recetas")
	if err != nil {
		t.Fatal(err)
	}
	conducir(a, a.Init())
	// La busca por nombre: la lista de serie crece y cambia de orden.
	pulsar(a, "f", "c", "o", "s", "t", "e", "enter")
	pulsar(a, "enter", "enter", "enter", "x")
	ver := func() string { return ansi.Strip(a.Pintar()) }
	for _, trozo := range []string{
		"  nubeiro   receta          cálculo",
		"// 006  CALCULADO · coste de s3 · al mes · tarifas del 2026-12-04",
		"bucket 2 · us-west-2",
		"total                            1.039,36 $        985,60 $",
		"los 100 gb gratis de salida son de la cuenta: se gastaron en bucket 1",
		"sin contar: la recuperación · peticiones · impuestos",
		"r con recuperación · v ver cuentas · ? explica · t tarifas · m informe · esc inicio",
	} {
		if !strings.Contains(ver(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, ver())
		}
	}
	pulsar(a, "v")
	if !strings.Contains(ver(), "standard: 10 TB = 10.240 GB · 10.240 × 0,09 = 921,60") {
		t.Errorf("v enseña las cuentas:\n%s", ver())
	}
	pulsar(a, "r")
	if !strings.Contains(ver(), "1.088,00 $") || !strings.Contains(ver(), "7,25 $") {
		t.Errorf("r cuenta la recuperación:\n%s", ver())
	}
	pulsar(a, "m")
	if !strings.Contains(ver(), "informe en ~/.local/state/nubeiro/ejecuciones/0002/informe.md") {
		t.Errorf("m escribe el informe:\n%s", ver())
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Ejecuciones, "0002", "informe.md")); err != nil {
		t.Error(err)
	}
}
