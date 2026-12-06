package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const recetaPrueba = `receta: red
titulo: red de prueba
grupo: redes
origen: MP5163 · prueba
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: "{patron:vpc}" }
  vpc_cidr:   { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  nat:        { titulo: nat gateway, tipo: si_no, defecto: no }
  nat_nombre: { titulo: nat · nombre, cuando: nat, defecto: ng-samu }
  tipo:       { titulo: tipo, defecto: t3.micro, avanzado: sí }
variantes:
  lab:
    describe: el lab
    vpc_nombre: cloud-samu
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada dentro de AWS.
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr}
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
    consola: vpc
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances --instance-type {tipo} --subnet {vpc_id}
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
    si_falla:
      UnauthorizedOperation: { cambia: tipo, dice: este lab no deja usar ese tipo }
`

const awsAcademy = " --profile academy --region us-east-1 --output json --no-cli-pager"

// conReceta prepara una receta propia y un lab conectado en academy.
func conReceta(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	escribirPropia(t, p, "aws/recetas/red/receta.yaml", recetaPrueba)
	escribirPropia(t, p, "aws/recursos/vpc.yaml", "recurso: vpc\ntitulo: vpc\nconsola: \"vpcconsole/home?region={region}#VpcDetails:VpcId={id}\"\n")
	p.hay = func(string) bool { return true }
}

func (p *prueba) cuentaVacia(vpc string) {
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values="+vpc+awsAcademy, `{"Vpcs":[]}`)
	p.responde("aws ec2 create-vpc --cidr-block 10.0.0.0/16"+awsAcademy, `{"Vpc":{"VpcId":"vpc-0a1b2c3d"}}`)
	p.responde("aws ec2 run-instances --instance-type t3.micro --subnet vpc-0a1b2c3d"+awsAcademy, `{"Instances":[{"InstanceId":"i-0ab1"}]}`)
}

func TestRecetasLista(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("recetas"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// MOTIVO -> Los anchos y el resto de la lista salen del catálogo de serie,
	// que crece: se mira cada fila, no la tabla entera.
	for _, patron := range []string{`nubeiro · recetas\n  redes\n`, `(?m)^  red +red de prueba +1 variante +MP5163 · prueba +\[propia\]$`,
		`(?m)^  red-publica-privada +red pública y privada +VPC · EC2 +2 variantes +MP5163 `} {
		if !regexp.MustCompile(patron).MatchString(p.sal.String()) {
			t.Errorf("falta %q en:\n%s", patron, p.sal)
		}
	}
}

func TestRecetaConSiCreaYDiceLoHecho(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001\n" +
		"[ok]   vpc       vpc-0a1b2c3d\n" +
		"[ok]   máquina   i-0ab1\n" +
		"hecha · 2 de 2 · ejecución 0001\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Ejecuciones, "0001", "ejecucion.json")); err != nil {
		t.Error(err)
	}
}

func TestRecetaConOrdenesYExplica(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si", "--ordenes", "--explica")
	for _, trozo := range []string{
		"[ok]   vpc       vpc-0a1b2c3d\n" +
			"       una vpc es tu red privada dentro de aws.\n" +
			"       $ aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu" + awsAcademy + "\n" +
			"       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16" + awsAcademy + "\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta:\n%s\nen:\n%s", trozo, p.sal)
		}
	}
}

func TestRecetaPreguntaLosValores(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("mi-vpc")
	p.responde("aws ec2 create-vpc --cidr-block 10.9.0.0/16"+awsAcademy, `{"Vpc":{"VpcId":"vpc-0a1b2c3d"}}`)
	// vpc · nombre, vpc · cidr (mal y luego bien), nat (por defecto), confirmar.
	p.ent = strings.NewReader("mi-vpc\n10.9.0.5/16\n10.9.0.0/16\n\ns\n")
	if codigo := p.correr("receta", "red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"vpc · nombre [VPC-samuh]: ",
		"vpc · cidr [10.0.0.0/16]: ",
		"[ERR] :: VALOR_NO_VALE :: valor: vpc_cidr · reason: vpc · cidr: «10.9.0.5/16» no empieza la red; sería 10.9.0.0/16\n",
		"nat gateway [no]: ",
		"va a crear en academy · cuenta 4712…8830 · 2 pasos\n",
		"    1  vpc\n    2  máquina\n",
		"¿crear? [s/N]: ",
		"[ok]   vpc       vpc-0a1b2c3d\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "nat · nombre") || strings.Contains(p.sal.String(), "tipo [") {
		t.Errorf("no pregunta lo que no se ve ni lo avanzado:\n%s", p.sal)
	}
}

func TestRecetaSinConfirmarNoCreaNada(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("VPC-samuh")
	p.ent = strings.NewReader("\n\n\nn\n")
	if codigo := p.correr("receta", "red"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	for _, pedida := range p.doble.Pedidas {
		if strings.Contains(pedida, "create-vpc") {
			t.Errorf("no se ha confirmado: %s", pedida)
		}
	}
	if !strings.Contains(p.sal.String(), "no se crea nada") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestRecetaValorYEnSeco(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "red", "--valor", "vpc_cidr=10.5.0.0/16", "--valor", "vpc_nombre=x", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"en seco · no se lanza nada\n",
		"    1  vpc\n       $ aws ec2 describe-vpcs --filters Name=tag:Name,Values=x" + awsAcademy + "\n       $ aws ec2 create-vpc --cidr-block 10.5.0.0/16" + awsAcademy + "\n",
		"    2  máquina\n       $ aws ec2 run-instances --instance-type t3.micro --subnet '<vpc_id>'" + awsAcademy + "\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	for _, pedida := range p.doble.Pedidas {
		if strings.Contains(pedida, "ec2") {
			t.Errorf("en seco no se lanza nada: %s", pedida)
		}
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Ejecuciones, "0001")); !os.IsNotExist(err) {
		t.Error("en seco no hay ejecución")
	}
}

func TestRecetaConUnValorQueNoVale(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "red", "--valor", "vpc_cidr=nada", "--si"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: VALOR_NO_VALE :: valor: vpc_cidr · reason: vpc · cidr: «nada» no es un cidr") {
		t.Errorf("errores = %q", p.err)
	}
}

func TestRecetaQueFallaYSeSigue(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.falla("aws ec2 run-instances --instance-type t3.large --subnet vpc-0a1b2c3d"+awsAcademy, 254,
		"An error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--valor", "tipo=t3.large", "--si"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"[ok]   vpc       vpc-0a1b2c3d\n",
		"[ERR] :: PASO_FALLO :: paso: máquina · reason: no tienes permiso para esto en esta cuenta (UnauthorizedOperation · aws ec2 run-instances)\n",
		"arreglo: este lab no deja usar ese tipo · cambia «tipo»: nubeiro seguir 0001 --valor tipo=…\n",
		"lo creado se queda como está · sigue con: nubeiro seguir 0001\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}

	if codigo := p.correr("seguir", "1", "--valor", "tipo=t3.micro", "--si"); codigo != 0 {
		t.Fatalf("seguir: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   máquina   i-0ab1\nhecha · 2 de 2 · ejecución 0001\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if n := cuantasPedidas(p.doble, "create-vpc"); n != 1 {
		t.Errorf("la vpc se creó %d veces", n)
	}
}

func cuantasPedidas(d *orden.Doble, trozo string) int {
	n := 0
	for _, x := range d.Pedidas {
		if strings.Contains(x, trozo) {
			n++
		}
	}
	return n
}

func TestEjecucionesYLimpiar(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si")

	p.correr("ejecuciones")
	if !strings.Contains(p.sal.String(), "  0001   red de prueba   hoy 18:00   hecha · 2 de 2   academy\n") {
		t.Errorf("ejecuciones:\n%s", p.sal)
	}

	p.responde("aws ec2 terminate-instances --instance-ids i-0ab1"+awsAcademy, "{}")
	p.responde("aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"+awsAcademy, "")
	p.ent = strings.NewReader("0002\n")
	if codigo := p.correr("limpiar", "1"); codigo != 1 {
		t.Errorf("con el número mal no se borra: %d", codigo)
	}
	if cuantasPedidas(p.doble, "terminate") != 0 {
		t.Error("no se ha confirmado")
	}
	p.ent = strings.NewReader("0001\n")
	if codigo := p.correr("limpiar", "1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"se borra, en este orden\n    1  máquina   aws ec2 terminate-instances --instance-ids i-0ab1\n    2  vpc       aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d\n",
		"escribe 0001 para borrar: ",
		"[ok]   limpiada · ejecución 0001\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	// Cada recurso dice que se está borrando y, al acabar, que está borrado.
	for _, re := range []string{`\[\.\.\]   máquina +borrando\n`, `(?m)^\[ok\]   máquina +borrado$`, `(?m)^\[ok\]   vpc +borrado$`} {
		if !regexp.MustCompile(re).MatchString(p.sal.String()) {
			t.Errorf("falta %s en:\n%s", re, p.sal)
		}
	}
}

func TestLimpiarConConfirmar(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si")
	p.responde("aws ec2 terminate-instances --instance-ids i-0ab1"+awsAcademy, "{}")
	p.responde("aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"+awsAcademy, "")
	if codigo := p.correr("limpiar", "0001", "--confirmar", "0001"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
}

func TestRecetaEnUnaCuentaRealPideElNombre(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("contexto", "academy", "--real", "sí")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si"); codigo != 1 {
		t.Errorf("sin confirmar la cuenta real no se crea: %d\n%s", codigo, p.sal)
	}
	if !strings.Contains(p.sal.String(), "academy es una cuenta real · escribe academy para crear: ") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--confirmar", "academy"); codigo != 0 {
		t.Errorf("con --confirmar sí: %d\n%s%s", codigo, p.sal, p.err)
	}
}

func TestRecetaEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s", codigo, p.sal)
	}
	lineas := strings.Split(strings.TrimSpace(p.sal.String()), "\n")
	var ultimo map[string]any
	if err := json.Unmarshal([]byte(lineas[len(lineas)-1]), &ultimo); err != nil {
		t.Fatalf("no es json: %q", lineas[len(lineas)-1])
	}
	if ultimo["tipo"] != "fin" || ultimo["estado"] != "hecha" || ultimo["ejecucion"] != "0001" {
		t.Errorf("último = %v", ultimo)
	}
	for _, l := range lineas {
		if !json.Valid([]byte(l)) {
			t.Errorf("línea que no es json: %q", l)
		}
	}
}

func TestRecetaSinConectar(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.falla("aws sts get-caller-identity --profile academy --region us-east-1"+awsFin, 255, "An error occurred (ExpiredToken) when calling the GetCallerIdentity operation: expired")
	if codigo := p.correr("receta", "red", "--si"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: SIN_SESION :: contexto: academy · reason: sesión caducada · conéctate con «nubeiro conectar academy»") {
		t.Errorf("errores = %q", p.err)
	}
}

func TestEnSecoNoNecesitaSesion(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.falla("aws sts get-caller-identity --profile academy --region us-east-1"+awsFin, 253, "Unable to locate credentials.")
	if codigo := p.correr("receta", "red", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.HasPrefix(p.sal.String(), "nubeiro · academy · us-east-1 · sin conectar · red\nen seco · no se lanza nada\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestVerOrdenesSiemprePorPreferencia(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	escribirPropia(t, p, "preferencias.yaml", "ver_ordenes: siempre\n")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16"+awsAcademy) {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestCosteDeS3EnModoPlano(t *testing.T) {
	p := nuevaPrueba(t)
	// Sin perfiles de aws ni sesión: un cálculo no los necesita.
	p.falla("aws configure list-profiles", 255, "")
	if codigo := p.correr("receta", "coste-s3", "--variante", "ud2-costes", "--si", "--informe"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"[ok]   coste al mes   2 grupos · 2 escenarios\n",
		"coste de s3 · al mes · tarifas del 2026-12-04\n",
		"                                     standard     standard-ia\n",
		"nubeiro · calculadora · coste de s3\n",
		"bucket 2 · us-west-2\n",
		"  total                            1.039,36 $        985,60 $\n",
		"los 100 gb gratis de salida son de la cuenta: se gastaron en bucket 1\n",
		"informe: ~/.local/state/nubeiro/calculos/coste-s3.md\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "¿crear?") {
		t.Error("un cálculo no pide confirmación")
	}
	informe, err := os.ReadFile(filepath.Join(p.rutas.Estado, "calculos", "coste-s3.md"))
	if err != nil || !strings.Contains(string(informe), "| **total** | | **1.039,36 $** | **985,60 $** |") {
		t.Errorf("informe:\n%s (%v)", informe, err)
	}
	if len(p.doble.Pedidas) > 1 {
		t.Errorf("no llama a aws más que para mirar perfiles: %q", p.doble.Pedidas)
	}

	if codigo := p.correr("receta", "coste-s3", "--variante", "ud2-costes", "--si", "--ordenes"); codigo != 0 {
		t.Fatal(codigo)
	}
	if !strings.Contains(p.sal.String(), "      standard: 10 TB = 10.240 GB · 10.240 × 0,09 = 921,60\n") {
		t.Errorf("--ordenes enseña las cuentas:\n%s", p.sal)
	}
}

func TestRecetaGuion(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	ruta := filepath.Join(t.TempDir(), "red.sh")
	if codigo := p.correr("receta", "guion", "red", "--variante", "lab", "-o", ruta); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	g, err := os.ReadFile(ruta)
	if err != nil || !strings.Contains(string(g), "VPC_NOMBRE='cloud-samu'") || !strings.Contains(string(g), "PERFIL='academy'") {
		t.Errorf("guion:\n%s (%v)", g, err)
	}
	if info, _ := os.Stat(ruta); info.Mode().Perm()&0o100 == 0 {
		t.Error("el guion se puede ejecutar")
	}
	if out, err := exec.Command("bash", "-n", ruta).CombinedOutput(); err != nil {
		t.Errorf("bash -n: %v %s", err, out)
	}
}

func TestRecetasPorModuloYPorServicio(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("recetas", "--por", "modulo"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, patron := range []string{
		`(?m)^  MP5161\n  servidor-web `,
		`(?m)^  MP5163\n(  .*\n)*  red-publica-privada +red pública y privada +VPC · EC2 `,
		`(?m)^  AWS Academy\n`,
	} {
		if !regexp.MustCompile(patron).MatchString(p.sal.String()) {
			t.Errorf("por módulo: falta %q en:\n%s", patron, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "\n  redes\n") {
		t.Errorf("por módulo siguen los temas:\n%s", p.sal)
	}
	if codigo := p.correr("recetas", "--por", "servicio"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, patron := range []string{`(?m)^  VPC\n  red-publica-privada `, `(?m)^  S3\n(  .*\n)*  bucket `, `(?m)^  ECS · Fargate\n  fargate `} {
		if !regexp.MustCompile(patron).MatchString(p.sal.String()) {
			t.Errorf("por servicio: falta %q en:\n%s", patron, p.sal)
		}
	}
	// Cada receta sale una vez, bajo el primero de sus servicios.
	if n := strings.Count(p.sal.String(), "\n  red-publica-privada "); n != 1 {
		t.Errorf("red-publica-privada sale %d veces", n)
	}
	if codigo := p.correr("recetas", "--por", "color"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE :: ") {
		t.Errorf("--por color: código %d, %s", codigo, p.err)
	}
}

// El informe de una receta que monta algo dice qué es y lleva su esquema.
func TestInformeConElEsquema(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	escribirPropia(t, p, "aws/recetas/red/receta.yaml", strings.Replace(recetaPrueba, "grupo: redes\n",
		"grupo: redes\ndescribe: Una VPC y una máquina.\nesquema: |2\n   internet ── vpc\n              └ ec2\n", 1))
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--informe"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	informe, err := os.ReadFile(filepath.Join(p.rutas.Ejecuciones, "0001", "informe.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "# red de prueba\n\nUna VPC y una máquina.\n\n```\n internet ── vpc\n            └ ec2\n```\n\nEjecución 0001: hecha.\n"
	if string(informe) != want {
		t.Errorf("informe:\n%s\nquiero:\n%s", informe, want)
	}
}

// La calculadora es una orden propia: no sale entre las recetas ni deja
// ejecuciones.
func TestCalculadora(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	if codigo := p.correr("coste"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !regexp.MustCompile(`(?m)^nubeiro · calculadora\n  s3 +coste de s3 +S3 +3 variantes +\[serie\]$`).MatchString(p.sal.String()) {
		t.Errorf("lista de cálculos:\n%s", p.sal)
	}
	if codigo := p.correr("coste", "s3", "--variante", "ud2-costes", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{"nubeiro · calculadora · coste de s3\n", "  total                            1.039,36 $        985,60 $\n"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "ejecución") || p.err.Len() != 0 {
		t.Errorf("un cálculo habla de ejecuciones o escribe errores:\n%s%s", p.sal, p.err)
	}
	// El nombre entero también vale, y no queda ninguna ejecución ni informe sin pedir.
	if codigo := p.correr("coste", "coste-s3", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("ejecuciones")
	if !strings.Contains(p.sal.String(), "ninguna") {
		t.Errorf("la calculadora ha dejado ejecuciones:\n%s", p.sal)
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Estado, "calculos", "coste-s3.md")); err == nil {
		t.Error("ha escrito un informe sin pedirlo")
	}
	// No está entre las recetas.
	p.correr("recetas")
	if strings.Contains(p.sal.String(), "coste-s3") || strings.Contains(p.sal.String(), "\n  costes\n") {
		t.Errorf("coste-s3 sigue entre las recetas:\n%s", p.sal)
	}
	// La orden de antes sigue valiendo, y dice cuál es la nueva.
	if codigo := p.correr("receta", "coste-s3", "--variante", "ud2-costes", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "1.039,36 $") || !strings.Contains(p.err.String(), "aviso: «nubeiro receta coste-s3» ahora es «nubeiro coste s3»") {
		t.Errorf("la orden de antes:\n%s%s", p.sal, p.err)
	}
	// Lo que no es un cálculo no se calcula.
	if codigo := p.correr("coste", "red-publica-privada"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE :: cálculo: red-publica-privada · reason: ") {
		t.Errorf("coste de una receta: código %d, %s", codigo, p.err)
	}
}
