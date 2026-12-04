package main

import (
	"context"
	"strings"
	"testing"

	"nubeiro/internal/ejecucion"
)

func TestFuenteRecetaDeLaListaALoHecho(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	f := &fuente{a: p.app}

	fs, err := f.Recetas()
	if err != nil || len(fs) != 2 || fs[0].Titulo != "red de prueba" || fs[0].Resumen != "vpc, máquina" || fs[0].Origen != "MP5163" || fs[0].Variantes != 1 || fs[1].Grupo != "costes" {
		t.Fatalf("recetas = %+v, %v", fs, err)
	}
	r, err := f.Receta("red")
	if err != nil {
		t.Fatal(err)
	}
	if l, real := r.Linea(); l != "academy · us-east-1 · 4712…8830" || real {
		t.Errorf("línea = %q", l)
	}
	if err := r.Form().ElegirVariante("lab"); err != nil {
		t.Fatal(err)
	}
	plan, err := r.Plan()
	if err != nil || len(plan) != 2 || !strings.Contains(plan[0].Ordenes[1], "create-vpc") {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	if d := r.Destino(); d.Contexto != "academy" || d.Cuenta != "4712…8830" || len(d.Regiones) != 1 {
		t.Errorf("destino = %+v", d)
	}
	ej, err := r.Nueva()
	if err != nil {
		t.Fatal(err)
	}
	var eventos []ejecucion.Evento
	if err := r.Ejecutar(context.Background(), ej, func(e ejecucion.Evento) { eventos = append(eventos, e) }, func() bool { return false }); err != nil {
		t.Fatal(err)
	}
	if ej.Estado != ejecucion.Hecha || len(eventos) == 0 {
		t.Errorf("estado %s, eventos %d", ej.Estado, len(eventos))
	}
	if got := r.Enlace(ej, "vpc"); got != "https://us-east-1.console.aws.amazon.com/vpcconsole/home?region=us-east-1#VpcDetails:VpcId=vpc-0a1b2c3d" {
		t.Errorf("enlace = %q", got)
	}
	if r.Enlace(ej, "maquina") != "" {
		t.Error("la máquina no dice consola")
	}
	if err := r.GuardarVariante("mia"); err != nil || len(r.Variantes().Claves) != 2 {
		t.Errorf("variante: %v, %v", err, r.Variantes().Claves)
	}
	if !strings.Contains(p.leer(t, "aws/variantes/red.yaml"), "mia:") {
		t.Errorf("variantes guardadas:\n%s", p.leer(t, "aws/variantes/red.yaml"))
	}
}

func TestFuenteRecetaSinConectarNoCrea(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.falla("aws sts get-caller-identity --profile academy --region us-east-1"+awsFin, 253, "Unable to locate credentials.")
	r, err := (&fuente{a: p.app}).Receta("red")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Nueva(); err == nil || err.Error() != "academy: sin conectar; conéctate en la vista de contexto" {
		t.Errorf("err = %v", err)
	}
}

func TestOnceVistaRecetas(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("-once", "-vista", "recetas"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "  // 002  RECETAS\n\n    redes\n  ▸ red de prueba   vpc, máquina ") || !strings.Contains(p.sal.String(), "    costes\n    coste de s3     cálculo, no crea nada   MP5162\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
