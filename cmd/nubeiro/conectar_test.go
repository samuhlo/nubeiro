package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const pegadoLab = `[default]
aws_access_key_id=ASIAEJEMPLO12345
aws_secret_access_key=SECRETOsecretoSECRETO
aws_session_token=TOKENtokenTOKENtoken

`

// labListo deja el doble contestando como un learner lab recién arrancado
// para el perfil academy en us-east-1.
func labListo(p *prueba) {
	conPerfiles(p)
	fin := " --profile academy --region us-east-1" + awsFin
	p.responde("aws configure set aws_access_key_id ASIAEJEMPLO12345 --profile academy", "")
	p.responde("aws configure set aws_secret_access_key SECRETOsecretoSECRETO --profile academy", "")
	p.responde("aws configure set aws_session_token TOKENtokenTOKENtoken --profile academy", "")
	p.responde("aws configure set region us-east-1 --profile academy", "")
	p.responde("aws iam get-role --role-name LabRole"+fin, `{"Role":{}}`)
	p.responde("aws ec2 describe-key-pairs --key-names vockey"+fin, `{"KeyPairs":[{}]}`)
}

func TestConectarPegandoElBloqueDelLab(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	p.ent = strings.NewReader(pegadoLab)

	if codigo := p.correr("conectar", "academy"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · conectar · academy · learner lab\n" +
		"pega el bloque de «AWS Details › AWS CLI › Show» y pulsa enter dos veces\n" +
		"[ok]   credenciales   guardadas en el perfil «academy»   [~/.aws/credentials]\n" +
		"[ok]   identidad      voclabs/user3141592                [STS]\n" +
		"[ok]   cuenta         4712 0000 8830                     [STS]\n" +
		"[ok]   región         us-east-1                          [~/.aws]\n" +
		"[ok]   LabRole        existe                             [IAM]\n" +
		"[ok]   vockey         existe                             [EC2]\n" +
		"[ok]   caduca         en unas 4 h, contadas desde ahora\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	escrito := p.leer(t, "contextos.yaml")
	for _, trozo := range []string{"actual: academy", "    clase: learner lab", "    conectado: 2026-12-04T18:00:00Z", `    cuenta: "471200008830"`} {
		if !strings.Contains(escrito, trozo) {
			t.Errorf("contextos.yaml sin %q:\n%s", trozo, escrito)
		}
	}
	for _, secreto := range []string{"SECRETOsecretoSECRETO", "TOKENtokenTOKENtoken", "ASIAEJEMPLO12345"} {
		if strings.Contains(p.sal.String()+p.err.String()+escrito, secreto) {
			t.Errorf("el secreto %q sale en pantalla o en contextos.yaml", secreto)
		}
	}

	// GUARD -> una vez conectado, la lista lo enseña con el tiempo que queda.
	p.correr("contexto")
	if !strings.Contains(p.sal.String(), "▸ academy   learner lab · us-east-1   conectado · 4 h") {
		t.Errorf("lista:\n%s", p.sal)
	}
}

func TestConectarConOrdenesNoEnseñaSecretos(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	p.ent = strings.NewReader(pegadoLab)
	if codigo := p.correr("conectar", "academy", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"       $ aws configure set aws_secret_access_key '<oculto>' --profile academy\n",
		"       $ aws sts get-caller-identity --profile academy --region us-east-1 --output json --no-cli-pager\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "SECRETOsecretoSECRETO") {
		t.Error("el secreto sale con --ordenes")
	}
}

func TestConectarConElBloqueIncompleto(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	p.ent = strings.NewReader("aws_access_key_id=ASIA\n")
	if codigo := p.correr("conectar", "academy"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: PEGADO_INCOMPLETO :: reason: falta «aws_secret_access_key» en lo pegado") {
		t.Errorf("errores = %q", p.err)
	}
	for _, pedida := range p.doble.Pedidas {
		if strings.HasPrefix(pedida, "aws configure set") {
			t.Errorf("no debería escribir nada: %s", pedida)
		}
	}
}

func TestConectarUnContextoNuevoUsaElPerfilConEseNombre(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	fin := " --profile lab2 --region us-east-1" + awsFin
	for _, k := range []string{"aws_access_key_id ASIAEJEMPLO12345", "aws_secret_access_key SECRETOsecretoSECRETO", "aws_session_token TOKENtokenTOKENtoken", "region us-east-1"} {
		p.responde("aws configure set "+k+" --profile lab2", "")
	}
	p.responde("aws sts get-caller-identity"+fin, `{"Account":"111122223333","Arn":"arn:aws:sts::111122223333:assumed-role/voclabs/user1"}`)
	p.responde("aws iam get-role --role-name LabRole"+fin, `{}`)
	p.responde("aws ec2 describe-key-pairs --key-names vockey"+fin, `{}`)
	p.ent = strings.NewReader(pegadoLab)

	if codigo := p.correr("conectar", "lab2"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   región         us-east-1                       [perfil]") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if !strings.Contains(p.leer(t, "contextos.yaml"), "  lab2:\n    proveedor: aws\n    perfil: lab2") {
		t.Errorf("contextos.yaml:\n%s", p.leer(t, "contextos.yaml"))
	}
}

func TestConectarSinLabRoleQuedaConectadoPeroAvisa(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	p.falla("aws iam get-role --role-name LabRole --profile academy --region us-east-1"+awsFin, 254,
		"An error occurred (NoSuchEntity) when calling the GetRole operation: The role with name LabRole cannot be found.")
	p.ent = strings.NewReader(pegadoLab)
	if codigo := p.correr("conectar", "academy"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.sal.String(), "[ERR] :: NoSuchEntity :: comprobación: LabRole · reason: The role with name LabRole cannot be found.") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if !strings.Contains(p.leer(t, "contextos.yaml"), "conectado:") {
		t.Error("las credenciales valen: debería quedar conectado")
	}
}

func TestConectarEnTerminalEnseñaLoPegadoEnmascarado(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	lineas := strings.Split(pegadoLab, "\n")
	p.leerOculto = func() (string, error) {
		l := lineas[0]
		lineas = lineas[1:]
		return l, nil
	}
	if codigo := p.correr("conectar", "academy"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"│ [default]\n",
		"│ aws_access_key_id=ASIA············\n",
		"│ aws_secret_access_key=············\n",
		"│ aws_session_token=············\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if strings.Contains(p.sal.String(), "SECRETOsecretoSECRETO") || strings.Contains(p.sal.String(), "ASIAEJEMPLO") {
		t.Error("el secreto sale en el eco")
	}
}

// conSSO prepara un contexto «instituto» guardado sobre el perfil ud4 (sso).
func conSSO(p *prueba) {
	conPerfiles(p)
	p.responde("aws sso login --profile ud4", "")
	escribirConfig(p, "contextos.yaml", "contextos:\n  instituto:\n    proveedor: aws\n    perfil: ud4\n    clase: sso\n    real: no\n")
}

func TestConectarSSOIniciaSesion(t *testing.T) {
	p := nuevaPrueba(t)
	conSSO(p)
	p.doble.Secuencias = map[string][]orden.Respuesta{
		"aws sts get-caller-identity --profile ud4 --region eu-north-1" + awsFin: {
			{Salida: []byte(`{"Account":"999988887777","Arn":"arn:aws:sts::999988887777:assumed-role/AWSReservedSSO_Alumno_x/samuel"}`)},
		},
	}
	if codigo := p.correr("conectar", "instituto"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · conectar · instituto · sso\n" +
		"[ok]   sesión      iniciada con «aws sso login --profile ud4»\n" +
		"[ok]   identidad   AWSReservedSSO_Alumno_x/samuel   [STS]\n" +
		"[ok]   cuenta      9999 8888 7777                   [STS]\n" +
		"[ok]   región      eu-north-1                       [~/.aws]\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if !strings.Contains(p.leer(t, "contextos.yaml"), "actual: instituto") {
		t.Errorf("contextos.yaml:\n%s", p.leer(t, "contextos.yaml"))
	}
}

func TestReconectarUnLabCaducadoPegandoOtraVez(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	lineas := strings.Split(pegadoLab, "\n")
	p.leerOculto = func() (string, error) {
		l := lineas[0]
		lineas = lineas[1:]
		return l, nil
	}
	reconectar, err := p.reconectador("academy")
	if err != nil {
		t.Fatal(err)
	}
	if !reconectar(context.Background(), &orden.Fallo{Caducada: true, Claro: "la sesión ha caducado"}) {
		t.Fatalf("debería reconectar\n%s%s", p.sal, p.err)
	}
	if !strings.HasPrefix(p.sal.String(), "[..]   sesión   la sesión ha caducado en «academy» · pega las credenciales otra vez\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if !strings.Contains(p.leer(t, "contextos.yaml"), "conectado:") {
		t.Error("debería quedar apuntado como conectado")
	}
}

func TestReconectarSinTerminalNoPuedePegar(t *testing.T) {
	p := nuevaPrueba(t)
	labListo(p)
	reconectar, _ := p.reconectador("academy")
	if reconectar(context.Background(), &orden.Fallo{Caducada: true, Claro: "la sesión ha caducado"}) {
		t.Fatal("sin terminal no se puede pegar")
	}
	if !strings.Contains(p.sal.String(), "conéctate con «nubeiro conectar academy» y sigue") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestReconectarSSO(t *testing.T) {
	p := nuevaPrueba(t)
	conSSO(p)
	p.doble.Secuencias = map[string][]orden.Respuesta{
		"aws sts get-caller-identity --profile ud4 --region eu-north-1" + awsFin: {{Salida: []byte(`{"Account":"999988887777","Arn":"x"}`)}},
	}
	reconectar, _ := p.reconectador("instituto")
	if !reconectar(context.Background(), &orden.Fallo{Caducada: true, Claro: "la sesión de sso ha caducado"}) {
		t.Fatalf("debería reconectar\n%s%s", p.sal, p.err)
	}
	if p.doble.Pedidas[len(p.doble.Pedidas)-2] != "aws sso login --profile ud4" {
		t.Errorf("pedidas = %q", p.doble.Pedidas)
	}
}

func escribirConfig(p *prueba, nombre, texto string) {
	os.MkdirAll(p.rutas.Config, 0o700)
	os.WriteFile(filepath.Join(p.rutas.Config, nombre), []byte(texto), 0o600)
}
