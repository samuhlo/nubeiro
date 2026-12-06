package main

import (
	"context"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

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
	if got, want := p.err.String(), "[ERR] :: EMULADOR_SIN_PERFIL :: contexto: emulador · reason: perfil de otro arranque · ponlo al día con «nubeiro emulador arrancar»\n"; got != want {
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

// -----------------------------------------------------------------------------
// nubeiro emulador
// -----------------------------------------------------------------------------

const (
	dockerCorre  = "docker ps -q --filter name=^nubeiro-emulador$"
	dockerHay    = "docker image inspect nubeiro-aws-emulator"
	dockerHace   = "docker build -t nubeiro-aws-emulator -"
	dockerPara   = "docker stop nubeiro-emulador"
	dockerQueda  = "docker ps -aq --filter name=^nubeiro-emulador$"
	dockerVer    = "docker run --rm nubeiro-aws-emulator -v"
	siembraRol   = `aws iam create-role --role-name LabRole --assume-role-policy-document {"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":["ec2.amazonaws.com","ecs-tasks.amazonaws.com","batch.amazonaws.com","scheduler.amazonaws.com"]},"Action":"sts:AssumeRole"}]}` + awsEmulador
	siembraClave = "aws ec2 create-key-pair --key-name vockey" + awsEmulador
)

// equipoConDocker prepara un equipo linux de 64 bits con docker y el emulador
// sin arrancar ni construir. Devuelve la orden que lo arranca y la de salud.
func equipoConDocker(t *testing.T, p *prueba) (arranca, salud string) {
	t.Helper()
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.so, p.arq, p.uid, p.gid = "linux", "amd64", 1000, 1000
	p.dormir = func(context.Context, time.Duration) error { return nil }
	carpeta := p.home + "/.aws/emulator"
	arranca = "docker run -d --rm --name nubeiro-emulador --memory=2g --memory-swap=2g --user 1000:1000" +
		" -p 127.0.0.1:9297:9297 -e HOME=" + p.home + " -v " + carpeta + ":" + carpeta +
		" nubeiro-aws-emulator -p 9297 --telemetry off --idle-timeout 3600"
	salud = "curl -s -m 2 --cacert " + carpeta + "/9297/ca.pem https://127.0.0.1:9297/__admin/health"
	p.responde(dockerCorre, "")
	p.falla(dockerHay, 1, "Error response from daemon: No such image: nubeiro-aws-emulator")
	p.responde(dockerHace, "")
	p.responde(dockerVer, "Version: 1.0.1046\nRelease date: 2026.12.04\n")
	p.responde(arranca, "d6f1a7f6a303\n")
	p.responde("mkdir -p "+carpeta, "")
	p.responde("docker logs --tail 5 nubeiro-emulador", "")
	p.responde(dockerPara, "nubeiro-emulador\n")
	p.responde(dockerQueda, "")
	p.doble.Secuencias = map[string][]orden.Respuesta{salud: {{Codigo: 7}, {Codigo: 7}}}
	p.responde(salud, "ok")
	for _, o := range []string{
		"aws configure set endpoint_url https://127.0.0.1:9297 --profile emulador",
		"aws configure set ca_bundle " + carpeta + "/9297/ca.pem --profile emulador",
		"aws configure set region us-east-1 --profile emulador",
		"aws configure set s3.signature_version s3v4 --profile emulador",
		"aws configure set aws_access_key_id EMULATORAAAABBBBCCCC --profile emulador",
		"aws configure set aws_secret_access_key C56AD318secreto --profile emulador",
		siembraRol,
		"aws iam create-instance-profile --instance-profile-name LabInstanceProfile" + awsEmulador,
		"aws iam add-role-to-instance-profile --instance-profile-name LabInstanceProfile --role-name LabRole" + awsEmulador,
		siembraClave,
	} {
		p.responde(o, "")
	}
	p.responde(endpointEmulador, "https://127.0.0.1:9297\n")
	p.responde(quienSoyEmulador, `{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:user/emulator"}`)
	// Lo que el emulador deja al arrancar.
	if err := os.MkdirAll(carpeta+"/9297", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(carpeta+"/9297/emulator_credentials", []byte("[default]\naws_access_key_id = EMULATORAAAABBBBCCCC\naws_secret_access_key = C56AD318secreto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.zocalos = p.home
	p.lanzador = p.conGuardia(alla{p.doble})
	return arranca, salud
}

// alla hace de ssh para el doble: una orden que va a otro equipo como guion
// por la entrada de «sh -s» se busca como «<equipo>$ <orden>», sin la línea
// del PATH; lo que lleve por su entrada (un dockerfile) queda apuntado.
type alla struct{ d *orden.Doble }

func (a alla) Lanzar(ctx context.Context, p orden.Peticion) (orden.Respuesta, error) {
	n := len(p.Args)
	if n < 4 || p.Args[0] != "ssh" || p.Args[n-2] != "sh" || p.Args[n-1] != "-s" {
		return a.d.Lanzar(ctx, p)
	}
	guion := string(p.Entrada)
	if camino, resto, ok := strings.Cut(guion, "\n"); ok && strings.HasPrefix(camino, "export PATH=") {
		guion = resto
	}
	linea, entrada, _ := strings.Cut(guion, "\n")
	return a.d.Lanzar(ctx, orden.Peticion{Args: []string{p.Args[n-3] + "$", linea}, Entrada: []byte(entrada)})
}

func (p *prueba) pedida(linea string) bool { return slices.Contains(p.doble.Pedidas, linea) }

func TestEmuladorArrancarDesdeCero(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, _ := equipoConDocker(t, p)
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, linea := range []string{
		"nubeiro · emulador · arrancar\n",
		"[..]   imagen   construyendo nubeiro-aws-emulator: baja el paquete y tarda un minuto\n",
		"[ok]   imagen                          nubeiro-aws-emulator · construida",
		"[ok]   emulador                        en marcha · AWS Emulator 1.0.1046",
		"[ok]   salud                           ok · https://127.0.0.1:9297",
		"[ok]   perfil                          claves y certificado de este arranque en «emulador»",
		"[ok]   LabRole                         creado",
		"[ok]   vockey                          creado",
		"[ok]   contexto                        emulador · us-east-1 · 0000…0000",
		"\ntrabaja ahí con «nubeiro contexto emulador», o añade «--contexto emulador» a una orden\n",
	} {
		if !strings.Contains(p.sal.String(), linea) {
			t.Errorf("falta %q en:\n%s", linea, p.sal)
		}
	}
	// La imagen se construye con el paquete de la arquitectura del equipo.
	if df := p.doble.Entradas[dockerHace]; !strings.Contains(df, "ADD https://downloads.aws.com/aws-emulator/packages/aws-emulator/LTS/latest/aws-emulator-x86_64.rpm /tmp/aws-emulator.rpm") {
		t.Errorf("dockerfile:\n%s", df)
	}
	if !p.pedida(arranca) || !p.pedida(siembraClave) {
		t.Errorf("pedidas: %q", p.doble.Pedidas)
	}
	// BLINDAJE -> La carpeta se crea antes: si la crea docker, es de root y
	// el emulador no puede dejar ahí sus claves.
	if carpeta := slices.Index(p.doble.Pedidas, "mkdir -p "+p.home+"/.aws/emulator"); carpeta < 0 || carpeta > slices.Index(p.doble.Pedidas, arranca) {
		t.Errorf("la carpeta no se crea antes de arrancar: %q", p.doble.Pedidas)
	}
	// Crea el contexto y no cambia el elegido.
	escrito := p.leer(t, "contextos.yaml")
	for _, trozo := range []string{"  emulador:\n", "    perfil: emulador", "    clase: emulador", "    real: no", "    region: us-east-1", "    cuenta: \"000000000000\""} {
		if !strings.Contains(escrito, trozo) {
			t.Errorf("contextos.yaml sin %q:\n%s", trozo, escrito)
		}
	}
	if strings.Contains(escrito, "actual: emulador") {
		t.Errorf("arrancar no elige el contexto:\n%s", escrito)
	}
	// Las claves no salen ni pidiendo las órdenes.
	p.responde(dockerCorre, "d6f1a7f6a303\n")
	p.correr("emulador", "arrancar", "--en", "aqui", "--ordenes")
	if strings.Contains(p.sal.String(), "C56AD318secreto") || strings.Contains(p.sal.String(), "EMULATORAAAABBBBCCCC") {
		t.Errorf("las claves salen en pantalla:\n%s", p.sal)
	}
	if !strings.Contains(p.sal.String(), "       $ aws configure set aws_secret_access_key '<oculto>' --profile emulador") {
		t.Errorf("órdenes:\n%s", p.sal)
	}
}

func TestEmuladorArrancarSobreUnoEnMarchaSoloReponeElPerfil(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, _ := equipoConDocker(t, p)
	p.responde(dockerCorre, "d6f1a7f6a303\n")
	p.doble.Secuencias = nil
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   emulador   ya estaba en marcha · AWS Emulator 1.0.1046") ||
		!strings.Contains(p.sal.String(), "[ok]   perfil     claves y certificado de este arranque en «emulador»") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if p.pedida(arranca) || p.pedida(dockerHace) || p.pedida(siembraClave) {
		t.Errorf("no tenía que construir, arrancar ni sembrar: %q", p.doble.Pedidas)
	}
}

func TestEmuladorPararYVaciar(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, _ := equipoConDocker(t, p)
	if codigo := p.correr("emulador", "parar", "--en", "aqui"); codigo != 0 || !strings.Contains(p.sal.String(), "[--]   emulador   ya estaba parado") || p.pedida(dockerPara) {
		t.Errorf("parado: código %d\n%s%q", codigo, p.sal, p.doble.Pedidas)
	}
	p.responde(dockerCorre, "d6f1a7f6a303\n")
	if codigo := p.correr("emulador", "parar", "--en", "aqui"); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   emulador   parado · lo que había creado ya no está") || !p.pedida(dockerPara) {
		t.Errorf("en marcha: código %d\n%s%q", codigo, p.sal, p.doble.Pedidas)
	}

	// Vaciar es parar y arrancar: nace vacío y se siembra otra vez.
	p.doble.Pedidas = nil
	// BLINDAJE -> docker tarda un momento en quitar el contenedor parado: hasta
	// entonces su nombre sigue cogido y no se puede arrancar otro.
	p.doble.Secuencias = map[string][]orden.Respuesta{
		dockerCorre: {{Salida: []byte("d6f1\n")}, {}},
		dockerQueda: {{Salida: []byte("d6f1\n")}, {Salida: []byte("d6f1\n")}},
	}
	p.responde(dockerHay, "[{}]")
	if codigo := p.correr("emulador", "vaciar", "--en", "aqui"); codigo != 0 {
		t.Fatalf("vaciar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	para, arr, siembra := slices.Index(p.doble.Pedidas, dockerPara), slices.Index(p.doble.Pedidas, arranca), slices.Index(p.doble.Pedidas, siembraClave)
	if para < 0 || arr < para || siembra < arr || p.pedida(dockerHace) {
		t.Errorf("pedidas: %q", p.doble.Pedidas)
	}
	quedaba := 0
	for i, l := range p.doble.Pedidas {
		if l == dockerQueda && i < arr {
			quedaba++
		}
	}
	if quedaba != 3 {
		t.Errorf("antes de arrancar tenía que esperar a que no quedara contenedor (3 miradas): %d", quedaba)
	}
}

func TestEmuladorEstado(t *testing.T) {
	p := nuevaPrueba(t)
	equipoConDocker(t, p)
	p.falla(quienSoyEmulador, 255, noConecta)
	if codigo := p.correr("emulador", "--en", "aqui"); codigo != 0 || p.sal.String() != "nubeiro · emulador\n[--]   emulador   parado · arráncalo con «nubeiro emulador arrancar»   [docker]\n" {
		t.Errorf("parado: código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.responde(dockerCorre, "d6f1a7f6a303\n")
	p.responde(quienSoyEmulador, `{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:user/emulator"}`)
	p.doble.Secuencias = nil
	p.correr("emulador", "arrancar", "--en", "aqui")
	if codigo := p.correr("emulador", "estado", "--en", "aqui"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if got := p.sal.String(); !strings.Contains(got, "[ok]   emulador   en marcha · AWS Emulator 1.0.1046") || !strings.Contains(got, "[ok]   contexto   emulador · us-east-1 · 0000…0000") || !strings.Contains(got, "[ok]   salud      ok · https://127.0.0.1:9297") {
		t.Errorf("salida:\n%s", got)
	}
}

func TestEmuladorDiceLoQueFalta(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, salud := equipoConDocker(t, p)

	p.hay = func(programa string) bool { return programa != "docker" }
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: FALTA_PROGRAMA :: programa: docker · reason: «docker» no está instalado y el emulador lo necesita\n") {
		t.Errorf("sin docker: código %d · %q", codigo, p.err)
	}
	p.hay = func(string) bool { return true }

	p.falla(arranca, 125, "docker: Error response from daemon: driver failed programming external connectivity: Bind for 127.0.0.1:9297 failed: port is already allocated.")
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: EMULADOR_NO_ARRANCA :: paso: emulador · reason: docker: Error response from daemon: driver failed programming external connectivity: Bind for 127.0.0.1:9297 failed: port is already allocated.\n") {
		t.Errorf("puerto ocupado: código %d · %q", codigo, p.err)
	}
	p.responde(arranca, "d6f1\n")

	// No contesta nunca: se dice, y no se queda un contenedor a medias.
	p.doble.Secuencias = nil
	p.falla(salud, 7, "")
	p.responde("docker logs --tail 5 nubeiro-emulador", "arrancando\nError: Permission denied (os error 13)\n\n")
	p.doble.Pedidas = nil
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: EMULADOR_NO_CONTESTA :: paso: salud · reason: no contestó en 30 s: Error: Permission denied (os error 13); se ha parado\n") || !p.pedida(dockerPara) {
		t.Errorf("no contesta: código %d · %q · %q", codigo, p.err, p.doble.Pedidas)
	}
}

func TestEmuladorEnSecoNoLanzaNada(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, _ := equipoConDocker(t, p)
	p.doble.Pedidas = nil
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if len(p.doble.Pedidas) > 0 {
		t.Errorf("en seco lanzó: %q", p.doble.Pedidas)
	}
	for _, linea := range []string{"en seco · no se lanza nada", "$ " + dockerHace, "$ " + arranca, "$ aws configure set aws_secret_access_key '<la de este arranque>' --profile emulador", "$ aws ec2 create-key-pair --key-name vockey --profile emulador --region us-east-1 --output json --no-cli-pager"} {
		if !strings.Contains(p.sal.String(), linea) {
			t.Errorf("falta %q en:\n%s", linea, p.sal)
		}
	}
}

func TestEmuladorOrdenQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	equipoConDocker(t, p)
	if codigo := p.correr("emulador", "reiniciar"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: ORDEN_NO_VALE ::") {
		t.Errorf("código %d · %q", codigo, p.err)
	}
}

// -----------------------------------------------------------------------------
// la pantalla y doctor
// -----------------------------------------------------------------------------

func TestLaPantallaEnsenaElEmuladorAunqueNoSeHayaArrancadoNunca(t *testing.T) {
	p := nuevaPrueba(t)
	equipoConDocker(t, p)
	if codigo := p.correr("-once", "-vista", "contexto"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !regexp.MustCompile(`(?m)^    emulador +emulador · us-east-1 +sin arrancar +\[catálogo\]$`).MatchString(p.sal.String()) {
		t.Errorf("pantalla:\n%s", p.sal)
	}

	// Arrancado desde la pantalla, queda como un contexto más, con su estado.
	// Desde la pantalla tampoco se arranca sin saber dónde.
	f := &fuente{a: p.app}
	if _, err := f.Emulador("emulador", "arrancar"); err == nil || !strings.Contains(err.Error(), "di en qué equipo corre el emulador") || len(p.localPedido()) > 0 {
		t.Fatalf("sin saber dónde: %v · %q", err, p.localPedido())
	}
	p.correr("emulador", "arrancar", "--en", "aqui")
	p.correr("emulador", "parar")
	p.doble.Secuencias = nil
	pasos, err := f.Emulador("emulador", "arrancar")
	if err != nil || len(pasos) == 0 || pasos[len(pasos)-1].Clave != "contexto" {
		t.Fatalf("arrancar: %v · %+v", err, pasos)
	}
	p.responde(dockerCorre, "d6f1\n")
	p.responde("aws configure list-profiles", "academy\nud4\nemulador\n")
	p.responde("aws configure get region --profile emulador", "us-east-1\n")
	p.correr("-once", "-vista", "contexto")
	if !regexp.MustCompile(`(?m)^    emulador +emulador · us-east-1 +en marcha +\[~/.aws\]$`).MatchString(p.sal.String()) || strings.Contains(p.sal.String(), "[catálogo]") {
		t.Errorf("tras arrancar:\n%s", p.sal)
	}
	if _, err := f.Emulador("emulador", "parar"); err != nil || !p.pedida(dockerPara) {
		t.Errorf("parar: %v", err)
	}
	// Un fallo llega con su razón, no con su código.
	p.hay = func(programa string) bool { return programa != "docker" }
	if _, err := f.Emulador("emulador", "arrancar"); err == nil || err.Error() != "«docker» no está instalado y el emulador lo necesita" {
		t.Errorf("sin docker: %v", err)
	}
}

func TestDoctorMiraElEmuladorSoloSiHayContextoDeEmulador(t *testing.T) {
	p := nuevaPrueba(t)
	equipoConDocker(t, p)
	p.responde("aws --version", "aws-cli/2.37.9 Python/3.14.8 Linux/7.2 source/x86_64\n")
	p.correr("doctor")
	if strings.Contains(p.sal.String(), "emulador") || p.pedida(dockerHay) {
		t.Errorf("sin contexto de emulador, doctor no lo mira:\n%s", p.sal)
	}

	p.correr("emulador", "arrancar", "--en", "aqui")
	p.responde(dockerHay, "[{}]")
	p.correr("doctor")
	if !regexp.MustCompile(`(?m)^\[ok\]   emulador +AWS Emulator 1\.0\.1046 · imagen nubeiro-aws-emulator +\[docker\]$`).MatchString(p.sal.String()) {
		t.Errorf("con contexto de emulador:\n%s%s", p.sal, p.err)
	}

	p.hay = func(programa string) bool { return programa != "docker" }
	if codigo := p.correr("doctor"); codigo != 1 || !strings.Contains(p.err.String()+p.sal.String(), "[ERR] :: FALTA_PROGRAMA :: comprobación: emulador · reason: «docker» no está instalado y el emulador lo necesita") {
		t.Errorf("sin docker: código %d\n%s%s", codigo, p.sal, p.err)
	}
}

// BLINDAJE -> Un perfil «emulador» que ya existía y no apunta a este equipo
// es de otra cosa, quizá con claves de verdad: arrancar no lo pisa.
func TestEmuladorArrancarNoPisaUnPerfilAjeno(t *testing.T) {
	p := nuevaPrueba(t)
	arranca, _ := equipoConDocker(t, p)
	p.responde("aws configure list-profiles", "academy\nud4\nemulador\n")
	p.responde("aws configure get region --profile emulador", "eu-west-1\n")
	p.falla(endpointEmulador, 1, "")
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 1 {
		t.Errorf("código %d\n%s", codigo, p.sal)
	}
	if got, want := p.err.String(), "[ERR] :: EMULADOR_SIN_PERFIL :: paso: perfil · reason: ya hay un perfil «emulador» que no es de un emulador y nubeiro no lo pisa; bórralo o renómbralo en ~/.aws\n"; got != want {
		t.Errorf("errores = %q", got)
	}
	if p.pedida(arranca) || slices.ContainsFunc(p.doble.Pedidas, func(l string) bool { return strings.HasPrefix(l, "aws configure set") }) {
		t.Errorf("no tenía que arrancar ni escribir: %q", p.doble.Pedidas)
	}

	// El suyo, aunque haya perdido el endpoint, sí lo rehace: es el arreglo
	// que nubeiro aconseja.
	escribirPropia(t, p, "contextos.yaml", "contextos:\n  emulador:\n    proveedor: aws\n    perfil: emulador\n    region: us-east-1\n    clase: emulador\n    real: no\n")
	p.responde(endpointEmulador, "https://127.0.0.1:9297\n")
	if codigo := p.correr("emulador", "arrancar", "--en", "aqui"); codigo != 0 || !p.pedida(arranca) {
		t.Errorf("el suyo sí: código %d\n%s%s", codigo, p.sal, p.err)
	}
}

// -----------------------------------------------------------------------------
// en otro equipo
// -----------------------------------------------------------------------------

const (
	ssh         = "ssh -o BatchMode=yes -o ConnectTimeout=10 macmini sh -s"
	allaEquipo  = `macmini$ echo "$HOME"; uname -s; uname -m; id -u; id -g`
	allaCorre   = "macmini$ docker ps -q --filter 'name=^nubeiro-emulador$'"
	allaQueda   = "macmini$ docker ps -aq --filter 'name=^nubeiro-emulador$'"
	allaHay     = "macmini$ docker image inspect nubeiro-aws-emulator"
	allaHace    = "macmini$ docker build -t nubeiro-aws-emulator - <<'NUBEIRO'"
	allaVer     = "macmini$ docker run --rm nubeiro-aws-emulator -v"
	allaPara    = "macmini$ docker stop nubeiro-emulador"
	allaFaltan  = "macmini$ for p in docker mkdir cat; do command -v \"$p\" >/dev/null || echo \"$p\"; done"
	allaArranca = "macmini$ docker run -d --rm --name nubeiro-emulador --memory=1g --memory-swap=1g" +
		" -p 127.0.0.1:9297:9297 -e HOME=/Users/samu -v /Users/samu/.aws/emulator:/Users/samu/.aws/emulator" +
		" nubeiro-aws-emulator -p 9297 --telemetry off --idle-timeout 3600"
	allaClaves = "macmini$ cat /Users/samu/.aws/emulator/9297/emulator_credentials"
	allaCert   = "macmini$ cat /Users/samu/.aws/emulator/9297/ca.pem"
)

// conMacmini prepara un equipo «macmini» (macos, arm64) con docker y sin
// emulador, y este equipo sin nada dicho de dónde corre. Devuelve las órdenes
// del túnel: abrir, mirar y cerrar.
func conMacmini(t *testing.T, p *prueba) (abre, esta, cierra string) {
	t.Helper()
	equipoConDocker(t, p)
	os.RemoveAll(p.home + "/.aws")
	zocalo := p.home + "/nubeiro-emulador-9297.sock"
	abre = "ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -M -S " + zocalo + " -f -N -L 127.0.0.1:9297:127.0.0.1:9297 macmini"
	esta = "ssh -S " + zocalo + " -O check macmini"
	cierra = "ssh -S " + zocalo + " -O exit macmini"
	p.responde(allaEquipo, "/Users/samu\nDarwin\narm64\n501\n20\n")
	p.responde(allaFaltan, "")
	p.responde(allaCorre, "")
	p.responde(allaQueda, "")
	p.falla(allaHay, 1, "Error response from daemon: No such image: nubeiro-aws-emulator")
	p.responde(allaHace, "")
	p.responde(allaVer, "Version: 1.0.1046\n")
	p.responde("macmini$ mkdir -p /Users/samu/.aws/emulator", "")
	p.responde(allaArranca, "b78e682705df\n")
	p.responde(allaPara, "nubeiro-emulador\n")
	p.responde("macmini$ docker logs --tail 5 nubeiro-emulador", "")
	p.falla(esta, 255, "Control socket connect: No such file or directory")
	p.responde(abre, "")
	p.responde(cierra, "Exit request sent.\n")
	p.responde(allaClaves, "[default]\naws_access_key_id = EMULATORAAAABBBBCCCC\naws_secret_access_key = C56AD318secreto\n")
	p.responde(allaCert, "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n")
	return abre, esta, cierra
}

// localPedido dice qué órdenes de docker o mkdir salieron en este equipo.
func (p *prueba) localPedido() []string {
	var out []string
	for _, l := range p.doble.Pedidas {
		if strings.HasPrefix(l, "docker ") || strings.HasPrefix(l, "mkdir ") {
			out = append(out, l)
		}
	}
	return out
}

// Lo que Samu pidió: el emulador va en el homelab. Sin que se diga dónde,
// arrancar no lo levanta en este equipo.
func TestEmuladorSinSaberDondeNoArrancaEnEsteEquipo(t *testing.T) {
	p := nuevaPrueba(t)
	conMacmini(t, p)
	p.doble.Pedidas = nil
	for _, que := range []string{"arrancar", "vaciar", "parar"} {
		if codigo := p.correr("emulador", que); codigo != 2 {
			t.Errorf("%s: código %d\n%s", que, codigo, p.sal)
		}
		if got, want := p.err.String(), "[ERR] :: FALTA_EQUIPO :: reason: di en qué equipo corre el emulador: «nubeiro emulador arrancar --en <equipo>», con el nombre con el que entras por ssh; «--en aqui» es este equipo\n"; got != want {
			t.Errorf("%s: errores = %q", que, got)
		}
	}
	if codigo := p.correr("emulador"); codigo != 0 || !strings.Contains(p.sal.String(), "[--]   emulador   sin arrancar · di dónde con «nubeiro emulador arrancar --en <equipo>»") {
		t.Errorf("estado: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if len(p.doble.Pedidas) > 0 {
		t.Errorf("no tenía que lanzar nada: %q", p.doble.Pedidas)
	}
}

func TestEmuladorArrancarEnOtroEquipo(t *testing.T) {
	p := nuevaPrueba(t)
	abre, _, cierra := conMacmini(t, p)
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, linea := range []string{
		"nubeiro · emulador · arrancar · macmini\n",
		"nubeiro-aws-emulator · construida",
		"en marcha · AWS Emulator 1.0.1046 · en macmini",
		"[ok]   túnel                           abierto · 127.0.0.1:9297 → macmini",
		"[ok]   salud                           ok · https://127.0.0.1:9297",
		"[ok]   perfil                          claves y certificado de este arranque en «emulador»",
		"[ok]   vockey                          creado",
		"[ok]   contexto                        emulador · us-east-1 · 0000…0000",
	} {
		if !strings.Contains(p.sal.String(), linea) {
			t.Errorf("falta %q en:\n%s", linea, p.sal)
		}
	}
	// En este equipo no corre ni docker ni se crea su carpeta: todo eso va allí.
	if local := p.localPedido(); len(local) > 0 {
		t.Errorf("salió en este equipo: %q", local)
	}
	// Allí: el paquete de su arquitectura, sin --user (es macos) y con su tope.
	if df := p.doble.Entradas[allaHace]; !strings.Contains(df, "aws-emulator-aarch64.rpm") || !strings.Contains(df, "\nNUBEIRO") {
		t.Errorf("dockerfile de allí:\n%s", df)
	}
	for _, o := range []string{allaArranca, abre, allaClaves, allaCert, siembraClave} {
		if !p.pedida(o) {
			t.Errorf("no se pidió %q", o)
		}
	}
	// Las claves y el certificado quedan aquí, donde el perfil los busca.
	for fichero, trozo := range map[string]string{"emulator_credentials": "EMULATORAAAABBBBCCCC", "ca.pem": "BEGIN CERTIFICATE"} {
		ruta := p.home + "/.aws/emulator/9297/" + fichero
		b, err := os.ReadFile(ruta)
		if err != nil || !strings.Contains(string(b), trozo) {
			t.Errorf("%s: %v · %q", fichero, err, b)
		}
		if info, err := os.Stat(ruta); err == nil && info.Mode().Perm() != 0o600 {
			t.Errorf("%s: permisos %v", fichero, info.Mode().Perm())
		}
	}
	// Queda dicho dónde corre: las siguientes órdenes no lo preguntan.
	if escrito := p.leer(t, "contextos.yaml"); !strings.Contains(escrito, "    en: macmini") || !strings.Contains(escrito, "    clase: emulador") {
		t.Errorf("contextos.yaml:\n%s", escrito)
	}

	p.responde(allaCorre, "b78e682705df\n")
	p.responde("ssh -S "+p.home+"/nubeiro-emulador-9297.sock -O check macmini", "Master running (pid=1)\n")
	p.doble.Secuencias = nil
	if codigo := p.correr("emulador"); codigo != 0 || !strings.Contains(p.sal.String(), "en marcha · AWS Emulator 1.0.1046 · en macmini") || !strings.Contains(p.sal.String(), "[ok]   túnel      abierto · 127.0.0.1:9297 → macmini") {
		t.Errorf("estado: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("emulador", "parar"); codigo != 0 {
		t.Fatalf("parar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !p.pedida(allaPara) || !p.pedida(cierra) || !strings.Contains(p.sal.String(), "[ok]   túnel      cerrado") {
		t.Errorf("parar:\n%s%q", p.sal, p.doble.Pedidas)
	}
	// BLINDAJE -> Las claves traídas son de un arranque que ya no existe.
	if _, err := os.Stat(p.home + "/.aws/emulator/9297/emulator_credentials"); err == nil {
		t.Error("las claves traídas siguen aquí tras parar")
	}
	if local := p.localPedido(); len(local) > 0 {
		t.Errorf("salió en este equipo: %q", local)
	}
}

func TestEmuladorEnOtroEquipoYaEnMarchaReponeElTunelYLasClaves(t *testing.T) {
	p := nuevaPrueba(t)
	abre, _, _ := conMacmini(t, p)
	p.responde(allaCorre, "b78e682705df\n")
	p.doble.Secuencias = nil
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "ya estaba en marcha · AWS Emulator 1.0.1046 · en macmini") || !p.pedida(abre) || !p.pedida(allaClaves) {
		t.Errorf("salida:\n%s", p.sal)
	}
	if p.pedida(allaArranca) || p.pedida(allaHace) || p.pedida(siembraClave) {
		t.Errorf("no tenía que construir, arrancar ni sembrar")
	}
}

func TestEmuladorEnOtroEquipoDicePorQueNoPuede(t *testing.T) {
	p := nuevaPrueba(t)
	abre, _, _ := conMacmini(t, p)

	p.falla(allaEquipo, 255, "ssh: connect to host macmini port 22: Connection refused")
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 1 || p.err.String() != "[ERR] :: EQUIPO_NO_CONTESTA :: equipo: macmini · reason: ssh: connect to host macmini port 22: Connection refused\n" {
		t.Errorf("sin ssh: código %d · %q", codigo, p.err)
	}
	p.responde(allaEquipo, "/Users/samu\nDarwin\narm64\n501\n20\n")

	p.responde(allaFaltan, "docker\n")
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 1 || p.err.String() != "[ERR] :: FALTA_PROGRAMA :: programa: docker · reason: «docker» no está instalado en macmini y el emulador lo necesita\n" {
		t.Errorf("sin docker allí: código %d · %q", codigo, p.err)
	}
	p.responde(allaFaltan, "")

	p.falla(allaArranca, 125, "docker: Error response from daemon: Bind for 127.0.0.1:9297 failed: port is already allocated.")
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: EMULADOR_NO_ARRANCA :: paso: emulador · reason: docker: Error response from daemon: Bind for 127.0.0.1:9297 failed: port is already allocated.") {
		t.Errorf("puerto ocupado allí: código %d · %q", codigo, p.err)
	}
	p.responde(allaArranca, "b78e\n")

	// El puerto de aquí está cogido: el túnel no abre, y lo arrancado se para.
	p.falla(abre, 255, "bind [127.0.0.1]:9297: Address already in use\nchannel_setup_fwd_listener_tcpip: cannot listen to port: 9297\nCould not request local forwarding.")
	p.doble.Pedidas = nil
	if codigo := p.correr("emulador", "arrancar", "--en", "macmini"); codigo != 1 || p.err.String() != "[ERR] :: TUNEL_NO_ABRE :: paso: túnel · reason: bind [127.0.0.1]:9297: Address already in use; el emulador se ha parado\n" || !p.pedida(allaPara) {
		t.Errorf("túnel: código %d · %q", codigo, p.err)
	}
}

// Parado en otro equipo, el túnel sigue abierto aquí y aws no dice «no
// conecto» sino que le cerraron la conexión: es el mismo parado.
func TestEmuladorParadoAlOtroLadoDelTunel(t *testing.T) {
	p := nuevaPrueba(t)
	conEmulador(t, p)
	p.falla(quienSoyEmulador, 255, `aws: [ERROR]: Connection was closed before we received a valid response from endpoint URL: "https://127.0.0.1:9297/".`)
	if codigo := p.correr("receta", "web", "--si"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if got, want := p.err.String(), "[ERR] :: EMULADOR_PARADO :: contexto: emulador · reason: parado · arráncalo con «nubeiro emulador arrancar»\n"; got != want {
		t.Errorf("errores = %q", got)
	}
}

// BLINDAJE -> «--en» acaba como argumento de ssh: solo vale un nombre de
// equipo, nunca algo que ssh lea como una opción.
func TestElEquipoDelEmuladorEsUnNombreNoUnaOpcion(t *testing.T) {
	p := nuevaPrueba(t)
	conMacmini(t, p)
	p.doble.Pedidas = nil
	for _, en := range []string{"-oProxyCommand=curl mal.example", "mac mini", "macmini;rm", ""} {
		if codigo := p.correr("emulador", "arrancar", "--en="+en); codigo != 2 || (en != "" && !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE :: opción: --en · reason: «"+en+"» no es un nombre de equipo")) {
			t.Errorf("%q: código %d · %q", en, codigo, p.err)
		}
	}
	if len(p.doble.Pedidas) > 0 {
		t.Errorf("no tenía que lanzar nada: %q", p.doble.Pedidas)
	}
	// Los nombres de siempre valen: el de ~/.ssh/config, con usuario o con dominio.
	for _, en := range []string{"macmini", "samu@macmini.local", "homelab-01"} {
		p.correr("emulador", "arrancar", "--en", en, "--en-seco")
		if !strings.Contains(p.sal.String(), "# en "+en) {
			t.Errorf("%q no vale:\n%s%s", en, p.sal, p.err)
		}
	}
}
