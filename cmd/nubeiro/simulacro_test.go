package main

import (
	"strings"
	"testing"
)

const simulacroPrueba = `simulacro: red-sola
titulo: una red sola
origen: prueba
tiempo: 20 min
receta: web
valores:
  vpc_nombre: red-sim
enunciado: |
  ENCARGO
  Monta una red llamada red-sim con el rango 10.0.0.0/16.

  01  La VPC existe con ese nombre.
`

func conSimulacro(t *testing.T, p *prueba) {
	t.Helper()
	conRecetaComprobar(t, p)
	escribirPropia(t, p, "aws/simulacros/red-sola.yaml", simulacroPrueba)
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=red-sim"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-0a1b2c3d"}]}`)
	p.responde("curl -s -m 5 http://web", "hola")
}

func TestSimulacrosListaYEnunciado(t *testing.T) {
	p := nuevaPrueba(t)
	conSimulacro(t, p)
	if codigo := p.correr("simulacros"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !coincideRE(`(?m)^  red-sola +una red sola +20 min +prueba +\[propia\]$`, p.sal.String()) ||
		!coincideRE(`(?m)^  servidor-desde-imagen +`, p.sal.String()) {
		t.Errorf("lista:\n%s", p.sal)
	}
	if codigo := p.correr("simulacro", "red-sola"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · simulacro · una red sola · 20 min\n" +
		"\n" +
		"ENCARGO\n" +
		"Monta una red llamada red-sim con el rango 10.0.0.0/16.\n" +
		"\n" +
		"01  La VPC existe con ese nombre.\n" +
		"\n" +
		"móntalo como quieras: en la consola, con aws o con nubeiro\n" +
		"corrígelo:   nubeiro simulacro red-sola --corregir\n" +
		"la solución: nubeiro simulacro red-sola --solucion\n"
	if p.sal.String() != want {
		t.Errorf("enunciado:\n%s\nquiero:\n%s", p.sal, want)
	}
	// El enunciado no enseña ni la receta ni sus órdenes.
	if strings.Contains(p.sal.String(), "aws ec2") || strings.Contains(p.sal.String(), "receta web") {
		t.Errorf("el enunciado no da la solución:\n%s", p.sal)
	}
}

func TestSimulacroCorregirMiraLoMontadoConSusValores(t *testing.T) {
	p := nuevaPrueba(t)
	conSimulacro(t, p)
	if codigo := p.correr("simulacro", "red-sola", "--corregir"); codigo != 0 {
		t.Fatalf("todo cumple: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"[ok]   vpc                    vpc-0a1b2c3d\n",
		"[ok]   la vpc tiene su cidr   10.0.0.0/16\n",
		"3 bien · 1 a mano\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	// Se buscó con el nombre del simulacro, no con el de la receta.
	if cuantasPedidas(p.doble, "Values=red-sim") == 0 || cuantasPedidas(p.doble, "Values=cloud-samu") != 0 {
		t.Errorf("pedidas: %v", p.doble.Pedidas)
	}
	// Sin la vpc, no cumple.
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=red-sim"+awsAcademy, `{"Vpcs":[]}`)
	if codigo := p.correr("simulacro", "red-sola", "--corregir"); codigo != 1 || !strings.Contains(p.sal.String(), "NO_CUMPLE :: comprobación: vpc") {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
}

func TestSimulacroSolucionEnseñaComoLoHariaNubeiro(t *testing.T) {
	p := nuevaPrueba(t)
	conSimulacro(t, p)
	if codigo := p.correr("simulacro", "red-sola", "--solucion"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"en seco · no se lanza nada\n",
		"Name=tag:Name,Values=red-sim",
		"para que lo monte nubeiro: nubeiro receta web --valor vpc_nombre=red-sim\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if cuantasPedidas(p.doble, "create-vpc") != 0 {
		t.Error("la solución no lanza nada")
	}
}

func TestSimulacroQueNoExisteOMalEscrito(t *testing.T) {
	p := nuevaPrueba(t)
	conSimulacro(t, p)
	if codigo := p.correr("simulacro", "nada"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: simulacro: nada") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	escribirPropia(t, p, "aws/simulacros/roto.yaml", "simulacro: roto\ntitulo: roto\nreceta: no-hay\nvalores: { nada: x }\nenunciado: algo\n")
	if codigo := p.correr("receta", "comprobar"); codigo != 1 || !strings.Contains(p.sal.String(), "no hay ninguna receta «no-hay»") {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
	escribirPropia(t, p, "aws/simulacros/roto.yaml", "simulacro: roto\ntitulo: roto\nreceta: web\nvalores: { nada: x }\nenunciado: algo\n")
	if codigo := p.correr("receta", "comprobar"); codigo != 1 || !strings.Contains(p.sal.String(), "la receta «web» no tiene ningún valor «nada»") {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
}

// Los simulacros de serie se corrigen con sus valores sin que ninguno falle
// por estar mal escrito: cada uno da un plan en seco.
func TestLosSimulacrosDeSerieTienenSolucion(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.responde("curl -s -m 5 https://checkip.amazonaws.com", "83.44.12.7\n")
	for _, s := range []string{"servidor-desde-imagen", "web-que-escala", "red-con-bastion"} {
		if codigo := p.correr("simulacro", s, "--solucion"); codigo != 0 {
			t.Errorf("%s: código %d\n%s%s", s, codigo, p.sal, p.err)
		}
		if codigo := p.correr("simulacro", s); codigo != 0 || !strings.Contains(p.sal.String(), "corrígelo:   nubeiro simulacro "+s+" --corregir") {
			t.Errorf("%s: código %d\n%s%s", s, codigo, p.sal, p.err)
		}
	}
}
