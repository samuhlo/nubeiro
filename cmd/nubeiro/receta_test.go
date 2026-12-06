package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escribirPropia(t *testing.T, p *prueba, ruta, texto string) {
	t.Helper()
	completa := filepath.Join(p.rutas.Config, ruta)
	if err := os.MkdirAll(filepath.Dir(completa), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(completa, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRecetaComprobarTodoElCatalogoDeSerie(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("receta", "comprobar"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.HasPrefix(p.sal.String(), "nubeiro · receta comprobar\n") || !strings.Contains(p.sal.String(), "[ok]   aws ") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestRecetaComprobarUnaPropiaConErrores(t *testing.T) {
	p := nuevaPrueba(t)
	escribirPropia(t, p, "aws/recetas/mia/receta.yaml", `receta: mia
titulo: mía
pasos:
  - id: vpc
    orden: aws ec2 create-vpc --cidr-block {cidr}
`)
	if codigo := p.correr("receta", "comprobar", "mia"); codigo != 1 {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ruta := "~/.config/nubeiro/aws/recetas/mia/receta.yaml"
	for _, trozo := range []string{
		"nubeiro · receta comprobar · mia\n",
		"[ERR] :: ARCHIVO_MAL :: archivo: " + ruta + " · línea: 4 · reason: paso «vpc»: «{cidr}» no es un valor ni algo guardado antes\n",
		"[--]   " + ruta + ":1   no dice qué servicios usa (servicios: [vpc, …]): no saldrá en ninguno\n",
		"[--]   " + ruta + ":1   no tiene «esquema»: el dibujo de lo que monta, para su ficha\n",
		"[--]   " + ruta + ":4   paso «vpc»: no dice cómo se deshace",
		"1 error · 3 avisos\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestRecetaComprobarUnaQueNoSeLee(t *testing.T) {
	p := nuevaPrueba(t)
	escribirPropia(t, p, "aws/recetas/rota/receta.yaml", "receta: rota\ntitlo: x\n")
	if codigo := p.correr("receta", "comprobar"); codigo != 1 {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
	if !strings.Contains(p.sal.String(), "[ERR] :: ARCHIVO_MAL :: archivo: ~/.config/nubeiro/aws/recetas/rota/receta.yaml · línea: 2 · reason: clave desconocida «titlo»") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestRecetaComprobarUnaQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("receta", "comprobar", "nada"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: receta: nada · reason: no hay ninguna receta ni pieza «nada»") {
		t.Errorf("errores = %q", p.err)
	}
}

func TestRecetaQueNoExisteOSinNombre(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("receta", "bailar"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: receta: bailar · reason: no hay ninguna receta «bailar»; mira «nubeiro recetas»") {
		t.Errorf("código %d, errores %q", codigo, p.err)
	}
	if codigo := p.correr("receta", "--si"); codigo != 2 {
		t.Errorf("sin nombre: código %d", codigo)
	}
	if codigo := p.correr("receta"); codigo != 2 {
		t.Errorf("sin nada: código %d", codigo)
	}
}
