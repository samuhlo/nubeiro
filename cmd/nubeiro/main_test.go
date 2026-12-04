package main

import (
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var sal, err strings.Builder
	codigo := ejecutar(args, &sal, &err)
	return codigo, sal.String(), err.String()
}

func TestVersion(t *testing.T) {
	for _, arg := range []string{"version", "--version", "-version"} {
		codigo, sal, _ := correr(arg)
		if codigo != 0 || sal != "nubeiro "+version+"\n" {
			t.Errorf("%s: código %d, salida %q", arg, codigo, sal)
		}
	}
}

func TestOrdenDesconocida(t *testing.T) {
	codigo, sal, errs := correr("volar")
	if codigo != 2 || sal != "" {
		t.Errorf("código %d, salida %q", codigo, sal)
	}
	want := "[ERR] :: ORDEN_DESCONOCIDA :: orden: volar · reason: mira «nubeiro ayuda»\n"
	if errs != want {
		t.Errorf("errores = %q, quiero %q", errs, want)
	}
}

func TestAyudaListaDoctor(t *testing.T) {
	codigo, sal, _ := correr("ayuda")
	if codigo != 0 || !strings.Contains(sal, "nubeiro doctor") {
		t.Errorf("código %d, salida %q", codigo, sal)
	}
}
