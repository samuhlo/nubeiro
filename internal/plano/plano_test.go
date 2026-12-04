package plano

import (
	"strings"
	"testing"
)

func TestEscribirAlineaColumnasYPoneErroresEnSuSitio(t *testing.T) {
	var b strings.Builder
	Escribir(&b, []Fila{
		{Marca: Ok, Clave: "aws", Valor: "2.37.9 · mínima 2.15", Origen: "aws --version"},
		{Error: &Error{Codigo: "RELOJ_SIN_SINCRONIZAR", Campos: [][2]string{{"comprobación", "reloj"}, {"reason", "hora desfasada"}}}},
		{Marca: Nada, Clave: "configuración", Valor: "~/.config/nubeiro", Origen: "hogar"},
		{Marca: Ok, Clave: "sin origen", Valor: "x"},
	})
	want := "" +
		"[ok]   aws             2.37.9 · mínima 2.15   [aws --version]\n" +
		"[ERR] :: RELOJ_SIN_SINCRONIZAR :: comprobación: reloj · reason: hora desfasada\n" +
		"[--]   configuración   ~/.config/nubeiro      [hogar]\n" +
		"[ok]   sin origen      x\n"
	if b.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", b.String(), want)
	}
}
