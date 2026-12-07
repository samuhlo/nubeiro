package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditarUnaRecetaDeSerieHaceUnaCopiaPropia(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	destino := filepath.Join(p.rutas.Config, "aws", "recetas", "coste-s3", "receta.yaml")
	p.responde("true "+destino, "")
	if codigo := p.correr("receta", "editar", "coste-s3"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"copia propia de «coste-s3» en ~/.config/nubeiro/aws/recetas/coste-s3; gana a la de serie\n",
		"nubeiro · receta comprobar · coste-s3\nsin errores · sin avisos\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if _, err := os.Stat(destino); err != nil {
		t.Fatal(err)
	}
	if e := p.catalogo().Nubes["aws"].Recetas["coste-s3"]; e.Fuente != "propia" {
		t.Errorf("la copia propia gana: %s", e.Fuente)
	}
	// La segunda vez ya es propia: no se vuelve a copiar.
	p.correr("receta", "editar", "coste-s3")
	if strings.Contains(p.sal.String(), "copia propia") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestRecetaNuevaDesdeLaPlantilla(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	destino := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")
	p.responde("true "+destino, "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	datos, _ := os.ReadFile(destino)
	if !strings.Contains(string(datos), "receta: mi-red\n") {
		t.Errorf("receta:\n%s", datos)
	}
	if !strings.Contains(p.sal.String(), "nubeiro · receta comprobar · mi-red\nsin errores · sin avisos\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 1 || !strings.Contains(p.err.String(), "ya hay una receta «mi-red»") {
		t.Errorf("no pisa una que existe: %d %q", codigo, p.err)
	}
	if codigo := p.correr("receta", "nueva", "Mi Red"); codigo != 2 {
		t.Errorf("nombre con mayúsculas o espacios: %d", codigo)
	}
}

func TestAlGuardarConErroresLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	escribirPropia(t, p, "aws/recetas/rota/receta.yaml", "receta: rota\ntitulo: rota\npasos:\n  - id: a\n    orden: aws ec2 x {nada}\n    deshace: \"no\"\n")
	p.responde("true "+filepath.Join(p.rutas.Config, "aws", "recetas", "rota", "receta.yaml"), "")
	if codigo := p.correr("receta", "editar", "rota"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.sal.String(), "«{nada}» no es un valor ni algo guardado antes") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
