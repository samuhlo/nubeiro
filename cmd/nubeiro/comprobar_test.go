package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const recetaComprobar = `receta: web
titulo: web de prueba
programas: [aws, curl]
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: cloud-samu }
pasos:
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
comprobaciones:
  - titulo: la vpc tiene su cidr
    orden: aws ec2 describe-vpcs --vpc-ids {vpc_id}
    extrae: "Vpcs[0].CidrBlock"
    es: 10.0.0.0/16
  - titulo: la web responde
    orden: curl -s -m 5 http://web
    contiene: hola
  - titulo: ssh
    manual: entra por ssh
`

func conRecetaComprobar(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	escribirPropia(t, p, "aws/recetas/web/receta.yaml", recetaComprobar)
	p.hay = func(string) bool { return true }
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-0a1b2c3d"}]}`)
	p.responde("aws ec2 describe-vpcs --vpc-ids vpc-0a1b2c3d"+awsAcademy, `{"Vpcs":[{"CidrBlock":"10.0.0.0/16"}]}`)
	p.responde("curl -s -m 5 http://web", "adiós")
}

func TestComprobarUnaRecetaContraLoQueHay(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaComprobar(t, p)
	if codigo := p.correr("comprobar", "web", "--informe"); codigo != 1 {
		t.Errorf("hay una que no cumple: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · academy · us-east-1 · 4712…8830 · comprobar · web de prueba\n",
		"[ok]   vpc                    vpc-0a1b2c3d\n",
		"[ok]   la vpc tiene su cidr   10.0.0.0/16\n",
		"[ERR] :: NO_CUMPLE :: comprobación: la web responde · reason: no contiene «hola»\n",
		"[--]   ssh                    a mano: entra por ssh\n",
		"2 bien · 1 mal · 1 a mano\n",
		"informe: ~/.local/state/nubeiro/comprobaciones/",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	entradas, _ := os.ReadDir(filepath.Join(p.rutas.Estado, "comprobaciones"))
	if len(entradas) != 1 {
		t.Fatalf("informes = %v", entradas)
	}
	md, _ := os.ReadFile(filepath.Join(p.rutas.Estado, "comprobaciones", entradas[0].Name()))
	if !strings.Contains(string(md), "| ✗ | la web responde | no contiene «hola» |") {
		t.Errorf("informe:\n%s", md)
	}
}

func TestComprobarUnaEjecucion(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaComprobar(t, p)
	p.responde("curl -s -m 5 http://web", "hola")
	p.correr("receta", "web", "--si")
	if codigo := p.correr("comprobar", "1", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"comprobar · ejecución 0001 · web de prueba\n",
		"[ok]   vpc                    vpc-0a1b2c3d\n       $ aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu" + awsAcademy + "\n",
		"3 bien · 1 a mano\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestComprobarElCosteDeS3SinContexto(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	if codigo := p.correr("comprobar", "coste-s3", "--variante", "ud2-costes-franquicia"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · cálculo · comprobar · coste de s3 · variante ud2-costes-franquicia\n",
		"[ok]   bucket 2 en standard con franquicia propia      1.030,36 $\n",
		"[ok]   bucket 2 en standard-ia con franquicia propia   976,60 $\n",
		"2 bien\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

// En el lab, «comprobar red-publica-privada» sin --variante miró los valores
// por defecto y nada estaba: tiene que verse que se puede elegir.
func TestComprobarSinVarianteLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaComprobar(t, p)
	escribirPropia(t, p, "aws/recetas/web/receta.yaml", recetaComprobar+"variantes:\n  lab: { describe: el lab, vpc_nombre: cloud-samu }\n  otra: { describe: otra, vpc_nombre: cloud-samu }\n")
	p.correr("comprobar", "web")
	if !strings.Contains(p.sal.String(), "sin variante: con los valores por defecto · hay lab, otra: --variante <nombre>\n") {
		t.Errorf("sin variante:\n%s", p.sal)
	}
	p.sal.Reset()
	p.correr("comprobar", "web", "--variante", "lab")
	if !strings.Contains(p.sal.String(), "comprobar · web de prueba · variante lab\n") || strings.Contains(p.sal.String(), "sin variante") {
		t.Errorf("con variante:\n%s", p.sal)
	}
}
