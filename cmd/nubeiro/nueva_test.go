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
	ruta := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")
	for _, trozo := range []string{
		"nubeiro · receta nueva · mi-red\n",
		"[ok]   receta     ~/.config/nubeiro/aws/borradores/mi-red/receta.yaml · corregida una vez\n",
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

// Una receta hecha con la ia trae su esquema y su explicación: si el agente
// se los deja, nubeiro se lo dice en la vuelta de corrección aunque para el
// validador solo sean avisos.
func TestLaRecetaDeLaIATraeEsquemaYExplicacion(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	sinDibujo := strings.Replace(recetaDelAgente, "esquema: |\n  vpc\n", "", 1)
	sinDibujo = strings.Replace(sinDibujo, "    explica: Una VPC es tu red privada.\n", "", 1)
	p.doble.Secuencias = map[string][]orden.Respuesta{lineaAgente: {{Salida: []byte(sinDibujo)}, {Salida: []byte(recetaDelAgente)}}}
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc", "sola"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	dir := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red")
	b, _ := os.ReadFile(filepath.Join(dir, "receta.yaml"))
	if !strings.Contains(string(b), "esquema: |") || !strings.Contains(string(b), "explica: Una VPC es tu red privada.") {
		t.Errorf("la receta queda sin esquema o sin explica:\n%s", b)
	}
	if !strings.Contains(p.sal.String(), "· corregida una vez\n") || strings.Contains(p.sal.String(), "le falta") {
		t.Errorf("salida:\n%s", p.sal)
	}
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{"«esquema»", "no tiene «esquema»", "el paso «vpc» no lleva «explica»"} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}
	// Lo que se pidió queda junto a la receta: dice de dónde salió.
	if e, err := os.ReadFile(filepath.Join(dir, "enunciado.txt")); err != nil || string(e) != "una vpc sola\n" {
		t.Errorf("enunciado.txt: %v %q", err, e)
	}
}

// Si tras la corrección sigue sin esquema, la receta vale igual y se dice
// qué le falta.
func TestLaRecetaDeLaIAQueSigueSinEsquemaLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, strings.Replace(recetaDelAgente, "esquema: |\n  vpc\n", "", 1))
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[--]   le falta   su esquema · complétala con «nubeiro receta editar mi-red»\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

// La ia elige pieza por lo que la pieza hace, no por su título: le llega la
// descripción (ahí dice que el entorno de batch es de fargate) y cada valor
// con su tipo, sus opciones y su defecto.
func TestALaIALeLlegaQueHaceCadaPieza(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, recetaDelAgente)
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc", "sola"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{
		"- batch-entorno · crear un entorno de cómputo de batch\n",
		"Crea un entorno de cómputo de Batch sobre Fargate: de dónde salen la cpu y la memoria de los trabajos, sin máquinas que cuidar.",
		"vcpu (eleccion: 0.25, 0.5, 1 · defecto 0.25)",
		"subred_id (recurso: subred)",
		"vpc_cidr (cidr · defecto 10.0.0.0/16)",
		"guarda: entorno_arn",
		"si ninguna pieza hace exactamente lo pedido",
		// Los ficheros de un adjunto: la carpeta que se crea y el paso a mano.
		"«crea: sí»", "«sugiere:»",
		"| `sugiere` | solo en un paso `manual`",
	} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}
}

// La receta se escribe para la cuenta en la que se va a lanzar: en un
// learner lab no se crean roles, diga lo que diga el enunciado. Lo que sabe
// de cada clase de cuenta es un dato del proveedor.
func TestALaIALeLlegaDondeSeVaALanzar(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	conAgente(t, p)
	p.responde(lineaAgente, recetaDelAgente)
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc", "sola"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{
		"# Dónde se va a lanzar\nUna cuenta de clase «learner lab», en la región us-east-1.",
		"No deja crear roles ni perfiles de instancia",
		"LabInstanceProfile",
		"usa lo que la cuenta trae",
	} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}

	// Una cuenta de la que el proveedor no dice nada no añade nada.
	q := nuevaPrueba(t)
	conPerfiles(q)
	conAgente(t, q)
	q.responde(lineaAgente, recetaDelAgente)
	q.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc", "sola")
	if strings.Contains(q.doble.Entradas[lineaAgente], "# Dónde se va a lanzar") {
		t.Error("sin límites que contar no hay sección")
	}
}
