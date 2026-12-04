package main

import (
	"strings"
	"testing"
)

const awsFin = " --output json --no-cli-pager"

// conPerfiles prepara un ~/.aws con academy (us-east-1) y ud4 (sso,
// eu-north-1). academy contesta quién soy; ud4 tiene la sesión caducada.
func conPerfiles(p *prueba) {
	p.responde("aws configure list-profiles", "academy\nud4\n")
	p.responde("aws configure get region --profile academy", "us-east-1\n")
	p.responde("aws configure get region --profile ud4", "eu-north-1\n")
	p.falla("aws configure get sso_session --profile academy", 1, "")
	p.falla("aws configure get sso_start_url --profile academy", 1, "")
	p.responde("aws configure get sso_session --profile ud4", "instituto\n")
	p.responde("aws sts get-caller-identity --profile academy --region us-east-1"+awsFin,
		`{"Account":"471200008830","Arn":"arn:aws:sts::471200008830:assumed-role/voclabs/user3141592"}`)
	p.falla("aws sts get-caller-identity --profile ud4 --region eu-north-1"+awsFin, 255,
		"\nError when retrieving token from sso: Token has expired and refresh failed\n")
}

func TestContextoLista(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("contexto"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · contexto\n" +
		"▸ academy   perfil · us-east-1   conectado         [~/.aws]\n" +
		"  ud4       sso · eu-north-1     sesión caducada   [~/.aws]\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
}

func TestContextoCambiaYMarcaReal(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("contexto", "ud4", "--real", "sí", "--region", "eu-west-1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "nubeiro · contexto · ud4 · eu-west-1 · real\n" {
		t.Errorf("salida = %q", p.sal)
	}
	escrito := p.leer(t, "contextos.yaml")
	for _, trozo := range []string{"actual: ud4", "    perfil: ud4", "    real: sí", "    region: eu-west-1", "    clase: sso"} {
		if !strings.Contains(escrito, trozo) {
			t.Errorf("contextos.yaml sin %q:\n%s", trozo, escrito)
		}
	}

	// GUARD -> la región guardada gana a la del perfil al listar.
	p.falla("aws sts get-caller-identity --profile ud4 --region eu-west-1"+awsFin, 255, "Token has expired and refresh failed")
	p.correr("contexto")
	if !strings.Contains(p.sal.String(), "▸ ud4       sso · eu-west-1 · real") {
		t.Errorf("lista:\n%s", p.sal)
	}

	p.correr("contexto", "ud4", "--real", "no")
	if !strings.Contains(p.leer(t, "contextos.yaml"), "    real: no") {
		t.Errorf("no se desmarcó:\n%s", p.leer(t, "contextos.yaml"))
	}
}

func TestContextoQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("contexto", "nada"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	want := "[ERR] :: CONTEXTO_NO_EXISTE :: contexto: nada · reason: no hay ningún contexto «nada»; mira «nubeiro contexto»\n"
	if p.err.String() != want {
		t.Errorf("errores = %q", p.err)
	}
}

func TestContextoRealMalEscrito(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("contexto", "ud4", "--real", "quizá"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE :: opción: --real") {
		t.Errorf("errores = %q", p.err)
	}
}

func TestContextoOpcionSinNombre(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("contexto", "--real", "sí"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "OPCION_NO_VALE") {
		t.Errorf("errores = %q", p.err)
	}
}
