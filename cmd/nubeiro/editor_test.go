package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// nubeiro edita con nvim y con nada más: lo que diga el entorno no cuenta.
func TestElEditorEsSiempreNvim(t *testing.T) {
	t.Setenv("EDITOR", "code --wait")
	t.Setenv("VISUAL", "code --wait")
	p := nuevaPrueba(t)
	p.hay = func(string) bool { return true }
	destino := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")
	p.responde("nvim "+destino, "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "nvim "+destino) != 1 || cuantasPedidas(p.doble, "code") != 0 {
		t.Errorf("lanzado: %q", p.doble.Pedidas)
	}
	// La pantalla, igual.
	cmd, _, err := (&fuente{a: p.app}).EditarReceta("mi-red")
	if err != nil || filepath.Base(cmd.Args[0]) != "nvim" || cmd.Args[len(cmd.Args)-1] != destino {
		t.Errorf("la pantalla edita con %v (%v)", cmd, err)
	}
	// Sin nvim se dice, y no se lanza otra cosa.
	p.hay = func(programa string) bool { return programa != "nvim" }
	if codigo := p.correr("receta", "editar", "mi-red"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_EDITOR") || !strings.Contains(p.err.String(), "nvim") {
		t.Errorf("sin nvim: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if _, _, err := (&fuente{a: p.app}).EditarReceta("mi-red"); err == nil || !strings.Contains(err.Error(), "nvim") {
		t.Errorf("sin nvim, la pantalla: %v", err)
	}
}

const tabDeHerdr = `{"id":"cli:tab:create","result":{"root_pane":{"pane_id":"w1:p9","tab_id":"w1:t9"},"tab":{"tab_id":"w1:t9","label":"x"},"type":"tab_created"}}`

func enHerdr(p *prueba) {
	p.hay = func(string) bool { return true }
	p.entorno = func(k string) string { return map[string]string{"HERDR_ENV": "1", "HERDR_TAB_ID": "w1:t1"}[k] }
	p.dormir = func(context.Context, time.Duration) error { return nil }
}

// Dentro de herdr el editor se abre en otra pestaña: nubeiro espera a que se
// cierre, vuelve a la suya y comprueba la receta como siempre.
func TestEnHerdrElEditorVaEnOtraPestana(t *testing.T) {
	p := nuevaPrueba(t)
	enHerdr(p)
	dir := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red")
	ruta := filepath.Join(dir, "receta.yaml")
	crear := "herdr tab create --label nvim · mi-red --cwd " + dir + " --focus"
	p.responde(crear, tabDeHerdr)
	p.responde("herdr pane run w1:p9 nvim "+ruta+"; exit", "")
	// La pestaña sigue ahí dos miradas y a la tercera ya no está.
	p.doble.Secuencias = map[string][]orden.Respuesta{"herdr tab get w1:t9": {{}, {}, {Codigo: 1}}}
	p.responde("herdr tab focus w1:t1", "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s\nlanzado: %q", codigo, p.sal, p.err, p.doble.Pedidas)
	}
	quiere := []string{crear, "herdr pane run w1:p9 nvim " + ruta + "; exit", "herdr tab get w1:t9", "herdr tab get w1:t9", "herdr tab get w1:t9", "herdr tab focus w1:t1"}
	if strings.Join(p.doble.Pedidas, "\n") != strings.Join(quiere, "\n") {
		t.Errorf("lanzado:\n%s\nquiero:\n%s", strings.Join(p.doble.Pedidas, "\n"), strings.Join(quiere, "\n"))
	}
	for _, trozo := range []string{"editando en otra pestaña de herdr: ~/.config/nubeiro/aws/borradores/mi-red/receta.yaml\n", "nubeiro · receta comprobar · mi-red\nsin errores · sin avisos\n"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	// La pantalla lanza este mismo nubeiro para que haga eso y espere.
	cmd, _, err := (&fuente{a: p.app}).EditarReceta("mi-red")
	if err != nil || len(cmd.Args) != 3 || cmd.Args[1] != "_editar" || cmd.Args[2] != ruta {
		t.Errorf("la pantalla, en herdr: %v (%v)", cmd, err)
	}
}

// Si herdr no deja abrir la pestaña, el editor se abre aquí mismo.
func TestEnHerdrSiLaPestanaFallaSeEditaAqui(t *testing.T) {
	p := nuevaPrueba(t)
	enHerdr(p)
	ruta := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")
	p.falla("herdr tab create --label nvim · mi-red --cwd "+filepath.Dir(ruta)+" --focus", 1, `{"error":{"code":"x"}}`)
	p.responde("nvim "+ruta, "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 || cuantasPedidas(p.doble, "nvim "+ruta) != 1 {
		t.Errorf("código %d, lanzado %q\n%s%s", codigo, p.doble.Pedidas, p.sal, p.err)
	}
}
