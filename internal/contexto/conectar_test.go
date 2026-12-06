package contexto

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

const bloque = `[default]
aws_access_key_id=ASIAEJEMPLO12345
aws_secret_access_key=SECRETOsecretoSECRETO
aws_session_token=TOKENtokenTOKENtoken
`

func provLab() archivo.Proveedor {
	p := aws
	p.QuienSoy.Corta = `:(?:assumed-role|user)/(.+)$`
	p.QuienSoy.Origen = "STS"
	p.Contextos.Conectar = archivo.Conectar{
		Donde: "~/.aws/credentials",
		Claves: []archivo.ClaveCredencial{
			{Nombre: "aws_access_key_id", Muestra: 4},
			{Nombre: "aws_secret_access_key"},
			{Nombre: "aws_session_token"},
		},
		Escribe: []string{
			"aws configure set aws_access_key_id {aws_access_key_id} --profile {perfil}",
			"aws configure set aws_secret_access_key {aws_secret_access_key} --profile {perfil}",
			"aws configure set aws_session_token {aws_session_token} --profile {perfil}",
			"aws configure set region {region} --profile {perfil}",
		},
	}
	p.Contextos.Clases = map[string]archivo.Clase{
		"learner lab": {
			Dura: 4 * time.Hour,
			Pega: true,
			Comprueba: []archivo.ComprobacionClase{
				{Titulo: "LabRole", Orden: "aws iam get-role --role-name LabRole", Origen: "IAM"},
				{Titulo: "vockey", Orden: "aws ec2 describe-key-pairs --key-names vockey", Origen: "EC2"},
			},
		},
	}
	return p
}

func TestLeerPegado(t *testing.T) {
	p, err := LeerPegado(bloque, provLab().Contextos.Conectar.Claves)
	if err != nil {
		t.Fatal(err)
	}
	if p["aws_access_key_id"] != "ASIAEJEMPLO12345" || p["aws_session_token"] != "TOKENtokenTOKENtoken" {
		t.Errorf("pegado = %v", p)
	}
	_, err = LeerPegado("aws_access_key_id = A\naws_secret_access_key=B\n", provLab().Contextos.Conectar.Claves)
	if err == nil || err.Error() != "falta «aws_session_token» en lo pegado" {
		t.Errorf("error = %v", err)
	}
}

func TestEnmascararDejaVerSoloLoJusto(t *testing.T) {
	claves := provLab().Contextos.Conectar.Claves
	casos := map[string]string{
		"aws_access_key_id=ASIAEJEMPLO12345": "aws_access_key_id=ASIA············",
		"aws_secret_access_key=SECRETO":      "aws_secret_access_key=············",
		"aws_session_token = TOKEN":          "aws_session_token=············",
		"[default]":                          "[default]",
		"otra_cosa=que se ve":                "otra_cosa=············",
	}
	for linea, want := range casos {
		if got := Enmascarar(linea, claves); got != want {
			t.Errorf("Enmascarar(%q) = %q, quiero %q", linea, got, want)
		}
	}
}

func dobleLab(region string) *orden.Doble {
	fin := " --profile academy --region " + region + " --output json"
	return &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws configure set aws_access_key_id ASIAEJEMPLO12345 --profile academy":          {},
		"aws configure set aws_secret_access_key SECRETOsecretoSECRETO --profile academy": {},
		"aws configure set aws_session_token TOKENtokenTOKENtoken --profile academy":      {},
		"aws configure set region " + region + " --profile academy":                       {},
		"aws sts get-caller-identity" + fin:                                               {Salida: []byte(`{"Account":"471200008830","Arn":"arn:aws:sts::471200008830:assumed-role/voclabs/user3141592"}`)},
		"aws iam get-role --role-name LabRole" + fin:                                      {Salida: []byte(`{"Role":{"RoleName":"LabRole"}}`)},
		"aws ec2 describe-key-pairs --key-names vockey" + fin:                             {Salida: []byte(`{"KeyPairs":[{"KeyName":"vockey"}]}`)},
	}}
}

func TestConectarAlLab(t *testing.T) {
	ahora := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	pegado, _ := LeerPegado(bloque, provLab().Contextos.Conectar.Claves)
	c := Contexto{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy", Region: "us-east-1"}}
	d := dobleLab("us-east-1")

	pasos, g := Conectar(context.Background(), d, provLab(), c, "learner lab", pegado, "perfil", ahora)

	want := []struct {
		estado               EstadoPaso
		clave, valor, origen string
	}{
		{PasoBien, "credenciales", "guardadas en el perfil «academy»", "~/.aws/credentials"},
		{PasoBien, "identidad", "voclabs/user3141592", "STS"},
		{PasoBien, "cuenta", "4712 0000 8830", "STS"},
		{PasoBien, "región", "us-east-1", "perfil"},
		{PasoBien, "LabRole", "existe", "IAM"},
		{PasoBien, "vockey", "existe", "EC2"},
		{PasoNota, "caduca", "en unas 4 h, contadas desde ahora", ""},
	}
	if len(pasos) != len(want) {
		t.Fatalf("pasos = %+v", pasos)
	}
	for i, w := range want {
		p := pasos[i]
		if p.Estado != w.estado || p.Clave != w.clave || p.Valor != w.valor || p.Origen != w.origen {
			t.Errorf("paso %d = %+v, quiero %+v", i, p, w)
		}
	}
	if g.Clase != "learner lab" || !g.Conectado.Equal(ahora) || g.Cuenta != "471200008830" || g.Region != "us-east-1" {
		t.Errorf("guardado = %+v", g)
	}
	if pasos[1].Orden != "aws sts get-caller-identity --profile academy --region us-east-1 --output json" {
		t.Errorf("orden de identidad = %q", pasos[1].Orden)
	}
	for _, p := range pasos {
		for _, secreto := range []string{"SECRETOsecretoSECRETO", "TOKENtokenTOKENtoken", "ASIAEJEMPLO12345"} {
			if strings.Contains(p.Valor+p.Orden+p.Razon, secreto) {
				t.Errorf("el secreto sale en el paso %+v", p)
			}
		}
	}
	if !strings.Contains(pasos[0].Orden, "aws configure set aws_secret_access_key '<oculto>' --profile academy") {
		t.Errorf("orden de credenciales = %q", pasos[0].Orden)
	}
}

func TestConectarConCredencialesQueNoValen(t *testing.T) {
	pegado, _ := LeerPegado(bloque, provLab().Contextos.Conectar.Claves)
	c := Contexto{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy", Region: "us-east-1"}}
	d := dobleLab("us-east-1")
	d.Respuestas["aws sts get-caller-identity --profile academy --region us-east-1 --output json"] = orden.Respuesta{
		Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the GetCallerIdentity operation: expired"),
	}
	pasos, g := Conectar(context.Background(), d, provLab(), c, "learner lab", pegado, "perfil", time.Now())
	ultimo := pasos[len(pasos)-1]
	if ultimo.Estado != PasoMal || ultimo.Clave != "identidad" || ultimo.Codigo != "CREDENCIALES_NO_VALEN" || ultimo.Razon != "expired" {
		t.Errorf("último paso = %+v", ultimo)
	}
	if !g.Conectado.IsZero() {
		t.Error("no debería apuntarse como conectado")
	}
}

func TestConectarSinLabRole(t *testing.T) {
	pegado, _ := LeerPegado(bloque, provLab().Contextos.Conectar.Claves)
	c := Contexto{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy", Region: "us-east-1"}}
	d := dobleLab("us-east-1")
	d.Respuestas["aws iam get-role --role-name LabRole --profile academy --region us-east-1 --output json"] = orden.Respuesta{
		Codigo: 254, Error: []byte("An error occurred (NoSuchEntity) when calling the GetRole operation: The role with name LabRole cannot be found."),
	}
	pasos, g := Conectar(context.Background(), d, provLab(), c, "learner lab", pegado, "perfil", time.Now())
	var labrole Paso
	for _, p := range pasos {
		if p.Clave == "LabRole" {
			labrole = p
		}
	}
	if labrole.Estado != PasoMal || labrole.Valor != "no está" || labrole.Razon != "The role with name LabRole cannot be found." {
		t.Errorf("LabRole = %+v", labrole)
	}
	if g.Conectado.IsZero() {
		t.Error("las credenciales valen aunque falte LabRole: queda conectado")
	}
}

func provSSO() archivo.Proveedor {
	p := provLab()
	p.Contextos.Clases = map[string]archivo.Clase{
		"sso": {Inicia: "aws sso login --profile {perfil}"},
	}
	return p
}

func TestIniciarSesionSSO(t *testing.T) {
	ahora := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	c := Contexto{Nombre: "instituto", Guardado: Guardado{Proveedor: "aws", Perfil: "ud4", Region: "eu-north-1", Clase: "sso"}}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws sso login --profile ud4": {},
		"aws sts get-caller-identity --profile ud4 --region eu-north-1 --output json": {Salida: []byte(`{"Account":"999988887777","Arn":"arn:aws:sts::999988887777:assumed-role/AWSReservedSSO_Alumno_x/samuel"}`)},
	}}
	pasos, g := IniciarSesion(context.Background(), d, provSSO(), c, "sso", "contextos", ahora)
	if d.Pedidas[0] != "aws sso login --profile ud4" {
		t.Errorf("pedidas = %q", d.Pedidas)
	}
	if pasos[0].Clave != "sesión" || pasos[0].Valor != "iniciada con «aws sso login --profile ud4»" || pasos[0].Estado != PasoBien {
		t.Errorf("paso 0 = %+v", pasos[0])
	}
	if pasos[1].Clave != "identidad" || pasos[1].Valor != "AWSReservedSSO_Alumno_x/samuel" {
		t.Errorf("paso 1 = %+v", pasos[1])
	}
	if g.Cuenta != "999988887777" || !g.Conectado.Equal(ahora) || g.Clase != "sso" {
		t.Errorf("guardado = %+v", g)
	}
}

func TestIniciarSesionQueFalla(t *testing.T) {
	c := Contexto{Nombre: "instituto", Guardado: Guardado{Proveedor: "aws", Perfil: "ud4", Region: "eu-north-1", Clase: "sso"}}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws sso login --profile ud4": {Codigo: 255},
	}}
	pasos, g := IniciarSesion(context.Background(), d, provSSO(), c, "sso", "contextos", time.Now())
	if len(pasos) != 1 || pasos[0].Estado != PasoMal || pasos[0].Codigo != "SESION_NO_INICIADA" {
		t.Errorf("pasos = %+v", pasos)
	}
	if !g.Conectado.IsZero() {
		t.Error("no debería quedar conectado")
	}
}
