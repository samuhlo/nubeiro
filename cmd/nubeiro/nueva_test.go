package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const recetaDelAgente = "Aquí la tienes:\n```yaml\n" + `receta: otra-cosa
titulo: una red mínima
servicios: [vpc]
grupo: redes
describe: Una vpc sola.
esquema: |
  vpc
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: "{patron:vpc}" }
  vpc_cidr:   { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada.
    usa: vpc-crear
    con: { vpc_nombre: "{vpc_nombre}", vpc_cidr: "{vpc_cidr}" }
` + "```\n"

func TestRecetaNuevaDesdeUnaDescripcion(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	// La primera vez usa una pieza que no existe; nubeiro se lo dice y la
	// segunda la trae bien.
	p.doble.Secuencias = map[string][]orden.Respuesta{lineaAgente: {
		{Salida: []byte(strings.Replace(recetaDelAgente, "usa: vpc-crear", "usa: vpc-crea", 1))},
		{Salida: []byte(recetaDelAgente)},
	}}
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc", "sola,", "con", "su", "nombre"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ruta := filepath.Join(p.rutas.Config, "aws", "recetas", "mi-red", "receta.yaml")
	for _, trozo := range []string{
		"nubeiro · receta nueva · mi-red\n",
		"[ok]   receta     ~/.config/nubeiro/aws/recetas/mi-red/receta.yaml · corregida una vez\n",
		"[ok]   revisión   sin errores",
		"mírala y, si te convence, en seco: nubeiro receta mi-red --en-seco\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	// El archivo lleva el nombre pedido, no el que puso el agente.
	b, err := os.ReadFile(ruta)
	if err != nil || !strings.HasPrefix(string(b), "receta: mi-red\n") || strings.Contains(string(b), "```") {
		t.Fatalf("archivo: %v\n%s", err, b)
	}
	// La receta existe y se ve en seco, sin haber lanzado nada.
	if codigo := p.correr("receta", "mi-red", "--en-seco"); codigo != 0 || !strings.Contains(p.sal.String(), "aws ec2 create-vpc --cidr-block 10.0.0.0/16") {
		t.Errorf("en seco: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "create-vpc") != 0 {
		t.Error("no se lanza nada")
	}
	// Al agente le llegan la descripción, el formato y las piezas con sus
	// valores; al corregir, también lo que estaba mal.
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{"una vpc sola, con su nombre", "# nubeiro · formato de los archivos", "vpc-crear", "vpc_cidr", "guarda: vpc_id", "no hay ninguna pieza «vpc-crea»"} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}
}

func TestRecetaNuevaQueSigueConErroresSeQuedaYLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, strings.Replace(recetaDelAgente, "usa: vpc-crear", "usa: vpc-crea", 1))
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc"); codigo != 1 {
		t.Errorf("con errores sale con 1: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{"ARCHIVO_MAL", "no hay ninguna pieza «vpc-crea»", "queda con errores: arréglala con «nubeiro receta editar mi-red»"} {
		if !strings.Contains(p.sal.String()+p.err.String(), trozo) {
			t.Errorf("falta %q en:\n%s%s", trozo, p.sal, p.err)
		}
	}
}

func TestRecetaNuevaDesdeNoPisaUnaQueYaExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	if codigo := p.correr("receta", "nueva", "servidor-web", "--desde", "algo"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: YA_EXISTE") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if cuantasPedidas(p.doble, "mi-agente") != 0 {
		t.Error("no se pregunta al agente por una receta que ya existe")
	}
}
