package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const (
	awsEmulador      = " --profile emulador --region us-east-1 --output json --no-cli-pager"
	quienSoyEmulador = "aws sts get-caller-identity" + awsEmulador
	endpointEmulador = "aws configure get endpoint_url --profile emulador"
	noConecta        = `aws: [ERROR]: Could not connect to the endpoint URL: "https://127.0.0.1:9297/"`
)

// recetaConWeb crea una vpc, sube una imagen con docker y mira una web.
const recetaConWeb = `receta: web
titulo: web de prueba
grupo: redes
origen: prueba
programas: [aws, curl, docker]
valores:
  imagen: { titulo: subir la imagen, tipo: si_no, defecto: no }
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada dentro de AWS.
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values=web
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: imagen
    titulo: imagen
    cuando: imagen
    orden: docker push 000000000000.dkr.ecr.us-east-1.amazonaws.com/web:1
    deshace: "no"
comprobaciones:
  - titulo: la vpc tiene su cidr
    orden: aws ec2 describe-vpcs --vpc-ids {vpc_id}
    extrae: "Vpcs[0].CidrBlock"
    es: 10.0.0.0/16
  - titulo: la web responde
    orden: curl -s -m 5 http://3.0.0.2
    contiene: hola
`

// conEmulador deja el emulador elegido y en marcha, con el lab al lado, y
// pone delante el guardia, como en el programa de verdad.
func conEmulador(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	p.responde("aws configure list-profiles", "academy\nemulador\n")
	p.responde("aws configure get region --profile emulador", "us-east-1\n")
	p.falla("aws configure get sso_session --profile emulador", 1, "")
	p.falla("aws configure get sso_start_url --profile emulador", 1, "")
	p.responde(endpointEmulador, "https://127.0.0.1:9297\n")
	p.responde(quienSoyEmulador, `{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:user/emulator"}`)
	escribirPropia(t, p, "contextos.yaml", "actual: emulador\ncontextos:\n  emulador:\n    proveedor: aws\n    perfil: emulador\n    region: us-east-1\n    clase: emulador\n    real: no\n")
	escribirPropia(t, p, "aws/recetas/web/receta.yaml", recetaConWeb)
	p.hay = func(string) bool { return true }
	p.lanzador = p.conGuardia(p.doble)
}

func (p *prueba) vpcDelEmulador() {
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=web"+awsEmulador, `{"Vpcs":[]}`)
	p.responde("aws ec2 create-vpc --cidr-block 10.0.0.0/16"+awsEmulador, `{"Vpc":{"VpcId":"vpc-000000000000000df"}}`)
	p.responde("aws ec2 describe-vpcs --vpc-ids vpc-000000000000000df"+awsEmulador, `{"Vpcs":[{"VpcId":"vpc-000000000000000df","CidrBlock":"10.0.0.0/16"}]}`)
}

// nubePedida dice si salió alguna orden que llegaría a una nube.
func (p *prueba) nubePedida() []string {
	var out []string
	for _, l := range p.doble.Pedidas {
		if !strings.HasPrefix(l, "aws configure ") {
			out = append(out, l)
		}
	}
	return out
}

func TestContextoListaElEmuladorConSuEstado(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.correr("contexto")
	if !strings.Contains(p.sal.String(), "▸ emulador   emulador · us-east-1   en marcha") || !strings.Contains(p.sal.String(), "  academy    perfil · us-east-1     conectado") {
		t.Errorf("en marcha:\n%s", p.sal)
	}
	p.falla(quienSoyEmulador, 255, noConecta)
	p.correr("contexto")
	if !strings.Contains(p.sal.String(), "▸ emulador   emulador · us-east-1   parado") {
		t.Errorf("parado:\n%s", p.sal)
	}
}

func TestRecetaEnElEmulador(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.vpcDelEmulador()
	if codigo := p.correr("receta", "web", "--si", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// La orden es la de siempre: el emulador está en el perfil, no en la orden.
	if !strings.Contains(p.sal.String(), "$ aws ec2 create-vpc --cidr-block 10.0.0.0/16 --profile emulador --region us-east-1 --output json --no-cli-pager\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if !strings.Contains(p.sal.String(), "nubeiro · emulador · us-east-1 · 0000…0000 · ejecución 0001") {
		t.Errorf("cabecera:\n%s", p.sal)
	}
}

func TestRecetaConElEmuladorParadoDiceComoArrancarlo(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.falla(quienSoyEmulador, 255, noConecta)
	if codigo := p.correr("receta", "web", "--si"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if got, want := p.err.String(), "[ERR] :: EMULADOR_PARADO :: contexto: emulador · reason: parado · arráncalo con «nubeiro emulador arrancar»\n"; got != want {
		t.Errorf("errores = %q", got)
	}
}

func TestRecetaConClavesDeOtroArranque(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.falla(quienSoyEmulador, 254, "aws: [ERROR]: An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: The security token included in the request is invalid.")
	if codigo := p.correr("receta", "web", "--si"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if got, want := p.err.String(), "[ERR] :: EMULADOR_SIN_PERFIL :: contexto: emulador · reason: claves de otro arranque · ponlo al día con «nubeiro emulador arrancar»\n"; got != want {
		t.Errorf("errores = %q", got)
	}
}

// Lo que más importa: un emulador cuyo perfil no apunta a este equipo no
// lanza nada, tenga las credenciales que tenga.
func TestUnEmuladorSinEndpointNoLanzaNada(t *testing.T) {
	for _, endpoint := range []orden.Respuesta{{Codigo: 1}, {Salida: []byte("https://sts.us-east-1.amazonaws.com\n")}} {
		p := nuevaPrueba(t)
		conEmulador(t, p)
		p.vpcDelEmulador()
		p.doble.Respuestas[endpointEmulador] = endpoint
		for _, args := range [][]string{
			{"receta", "web", "--si"},
			{"ver", "vpc"},
			{"comprobar", "web"},
			{"orden", "--", "aws", "ec2", "describe-vpcs"},
			{"contexto"},
		} {
			p.correr(args...)
			if args[0] != "contexto" && !strings.Contains(p.err.String(), "[ERR] :: EMULADOR_SIN_PERFIL :: contexto: emulador · reason: el perfil «emulador» ") {
				t.Errorf("%v: errores = %q", args, p.err)
			}
		}
		if !strings.Contains(p.sal.String(), "▸ emulador   emulador · us-east-1   sin endpoint") {
			t.Errorf("contexto:\n%s", p.sal)
		}
		if pedidas := p.nubePedida(); len(pedidas) > 0 {
			// academy sí pregunta quién soy al listar: es otro contexto.
			pedidas = slices.DeleteFunc(pedidas, func(l string) bool { return strings.Contains(l, "--profile academy") })
			if len(pedidas) > 0 {
				t.Errorf("salieron órdenes: %q", pedidas)
			}
		}
	}
}

func TestEnElEmuladorLoQueSaleAUnaDireccionInventadaQuedaAMano(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.vpcDelEmulador()
	p.responde("curl -s -m 5 http://3.0.0.2", "hola")
	if codigo := p.correr("receta", "web", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=web"+awsEmulador, `{"Vpcs":[{"VpcId":"vpc-000000000000000df"}]}`)
	p.correr("comprobar", "1")
	if !strings.Contains(p.sal.String(), "[ok]   la vpc tiene su cidr") ||
		!strings.Contains(p.sal.String(), "[--]   la web responde") ||
		!strings.Contains(p.sal.String(), "a mano: aquí no se lanza «curl»: la dirección que da el emulador es inventada y en internet es de otro") ||
		!strings.Contains(p.sal.String(), "2 bien · 1 a mano") {
		t.Errorf("comprobar:\n%s%s", p.sal, p.err)
	}
	if slices.Contains(p.doble.Pedidas, "curl -s -m 5 http://3.0.0.2") {
		t.Errorf("se lanzó curl: %q", p.doble.Pedidas)
	}
}

func TestEnElEmuladorUnPasoConDockerSeNiega(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.vpcDelEmulador()
	p.responde("docker push 000000000000.dkr.ecr.us-east-1.amazonaws.com/web:1", "")
	if codigo := p.correr("receta", "web", "--si", "--valor", "imagen=sí"); codigo != 1 {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
	if !strings.Contains(p.sal.String()+p.err.String(), "[ERR] :: PASO_FALLO :: paso: imagen · reason: aquí no se lanza «docker»: el registro de imágenes sería el de aws de verdad, no el del emulador (NO_SE_LANZA") {
		t.Errorf("salida:\n%s%s", p.sal, p.err)
	}
	if slices.ContainsFunc(p.doble.Pedidas, func(l string) bool { return strings.HasPrefix(l, "docker") }) {
		t.Errorf("se lanzó docker: %q", p.doble.Pedidas)
	}
}

func TestEnElEmuladorNoSeEntraNiSeConecta(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	if codigo := p.correr("entrar", "EC2-Web"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if got, want := p.err.String(), "[ERR] :: NO_SE_LANZA :: contexto: emulador · reason: aquí no se lanza «ssh»: en el emulador no hay máquina en la que entrar, y su ip en internet es de otro\n"; got != want {
		t.Errorf("entrar: errores = %q", got)
	}
	if codigo := p.correr("conectar", "emulador"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if got, want := p.err.String(), "[ERR] :: NO_SE_CONECTA :: contexto: emulador · reason: un emulador no se conecta: se arranca con «nubeiro emulador arrancar»\n"; got != want {
		t.Errorf("conectar: errores = %q", got)
	}
}
