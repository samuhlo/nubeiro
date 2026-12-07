package main

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/ejecucion"
)

func TestFuenteRecetaDeLaListaALoHecho(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	f := &fuente{a: p.app}

	fs, err := f.Recetas()
	porNombre := map[string]int{}
	for i, x := range fs {
		porNombre[x.Nombre] = i
	}
	red, hayRed := porNombre["red"]
	// Lo que solo calcula no es una receta: va a la calculadora.
	_, hayCoste := porNombre["coste-s3"]
	if err != nil || !hayRed || hayCoste || fs[red].Titulo != "red de prueba" || fs[red].Resumen != "vpc, máquina" || fs[red].Origen != "MP5163" || fs[red].Variantes != 1 {
		t.Fatalf("recetas = %+v, %v", fs, err)
	}
	if cs, err := f.Calculos(); err != nil || len(cs) != 1 || cs[0].Nombre != "coste-s3" || cs[0].Orden != "nubeiro coste s3" {
		t.Fatalf("cálculos = %+v, %v", cs, err)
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
	// La lista a la izquierda, con la entrada para crear una y después por
	// tema, y la ficha de la receta señalada a la derecha, con sus servicios
	// y lo que monta.
	for _, patron := range []string{
		`(?m)  // 002  RECETAS · por tema\n\n    \+ receta nueva +│  RED PÚBLICA Y PRIVADA +VPC · EC2\n    redes +│`,
		`(?m)^    red de prueba +│`,
		`│  una vpc con una subred que sale a internet`,
		`│  variantes  lab-9-pasos, practica-2\.5`,
	} {
		if !regexp.MustCompile(patron).MatchString(p.sal.String()) {
			t.Errorf("falta %q", patron)
		}
	}
}

func TestLasRecetasDeUnGrupoVanPorSuOrden(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	for nombre, orden := range map[string]string{"zeta": "1", "alfa": "2", "media": ""} {
		cuerpo := "receta: " + nombre + "\ntitulo: " + nombre + "\ngrupo: pruebas\n"
		if orden != "" {
			cuerpo += "orden: " + orden + "\n"
		}
		escribirPropia(t, p, "aws/recetas/"+nombre+"/receta.yaml", cuerpo+"pasos:\n  - id: x\n    orden: aws sts get-caller-identity\n    deshace: \"no\"\n")
	}
	fs, err := (&fuente{a: p.app}).Recetas()
	if err != nil {
		t.Fatal(err)
	}
	var nombres []string
	for _, f := range fs {
		if f.Grupo == "pruebas" {
			nombres = append(nombres, f.Nombre)
		}
	}
	if strings.Join(nombres, " ") != "zeta alfa media" {
		t.Errorf("orden = %v", nombres)
	}
	p.correr("recetas")
	if !regexp.MustCompile(`(?s)pruebas\n  zeta .*\n  alfa .*\n  media `).MatchString(p.sal.String()) {
		t.Errorf("recetas:\n%s", p.sal)
	}
}
