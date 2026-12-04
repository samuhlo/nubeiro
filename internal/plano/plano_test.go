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

func TestTablaAlineaTodasLasColumnasMenosLaUltima(t *testing.T) {
	var b strings.Builder
	Tabla(&b, [][]string{
		{"▸", "academy", "learner lab · us-east-1", "conectado · 3 h 12 min", "[~/.aws]"},
		{"", "ud4", "sso · eu-north-1", "sesión caducada", "[~/.aws]"},
	})
	want := "" +
		"▸ academy   learner lab · us-east-1   conectado · 3 h 12 min   [~/.aws]\n" +
		"  ud4       sso · eu-north-1          sesión caducada          [~/.aws]\n"
	if b.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", b.String(), want)
	}
}

func TestEscribirPoneLasOrdenesDebajo(t *testing.T) {
	var b strings.Builder
	Escribir(&b, []Fila{
		{Marca: Ok, Clave: "vpc", Valor: "vpc-0a1b2c3d", Ordenes: []string{"aws ec2 create-vpc --cidr-block 10.0.0.0/16"}},
		{Error: &Error{Codigo: "X", Campos: [][2]string{{"reason", "y"}}}, Ordenes: []string{"aws ec2 run-instances"}},
	})
	want := "" +
		"[ok]   vpc   vpc-0a1b2c3d\n" +
		"       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16\n" +
		"[ERR] :: X :: reason: y\n" +
		"       $ aws ec2 run-instances\n"
	if b.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", b.String(), want)
	}
}
