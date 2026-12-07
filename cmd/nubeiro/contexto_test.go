package main

import (
	"os"
	"path/filepath"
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
		"fijos\n" +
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

// conLab deja además un contexto de lab guardado, «lab», con su perfil en
// ~/.aws, y lo pone de actual.
func conLab(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	p.responde("aws configure list-profiles", "academy\nlab\nud4\n")
	p.responde("aws configure get region --profile lab", "us-east-1\n")
	p.falla("aws configure get sso_session --profile lab", 1, "")
	p.falla("aws configure get sso_start_url --profile lab", 1, "")
	p.falla("aws sts get-caller-identity --profile lab --region us-east-1"+awsFin, 254,
		"\nAn error occurred (ExpiredToken) when calling the GetCallerIdentity operation: The security token included in the request is expired\n")
	escribir(t, filepath.Join(p.rutas.Config, "contextos.yaml"), `actual: lab
contextos:
  lab:
    proveedor: aws
    perfil: lab
    region: us-east-1
    clase: learner lab
    real: no
`)
	escribir(t, filepath.Join(p.home, ".aws", "credentials"), "[academy]\naws_access_key_id = AKIAFIJA\n[lab]\naws_access_key_id = ASIALAB\naws_session_token = ficha\n")
	escribir(t, filepath.Join(p.home, ".aws", "config"), "[profile academy]\nregion = us-east-1\n[profile lab]\nregion = us-east-1\n[profile ud4]\nsso_session = instituto\n")
}

func escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func leerDe(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestContextoListaSeparaFijosYTemporales(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	if codigo := p.correr("contexto"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · contexto\n" +
		"fijos\n" +
		"  academy   perfil · us-east-1        conectado         [~/.aws]\n" +
		"  ud4       sso · eu-north-1          sesión caducada   [~/.aws]\n" +
		"temporales\n" +
		"▸ lab       learner lab · us-east-1   sesión caducada   [~/.aws]\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
}

func TestContextoQuitarUnoTemporalBorraSuPerfil(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	if codigo := p.correr("contexto", "quitar", "lab"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · contexto · quitar\n" +
		"[ok]   perfil     lab · borrado   [~/.aws/credentials, ~/.aws/config]\n" +
		"[ok]   contexto   lab · quitado   [contextos]\n" +
		"[--]   ahora      academy · us-east-1: elige otro con nubeiro contexto <nombre>\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if got := leerDe(t, filepath.Join(p.home, ".aws", "credentials")); got != "[academy]\naws_access_key_id = AKIAFIJA\n" {
		t.Errorf("credentials:\n%s", got)
	}
	if got := leerDe(t, filepath.Join(p.home, ".aws", "config")); got != "[profile academy]\nregion = us-east-1\n[profile ud4]\nsso_session = instituto\n" {
		t.Errorf("config:\n%s", got)
	}
	if escrito := p.leer(t, "contextos.yaml"); strings.Contains(escrito, "lab") {
		t.Errorf("contextos.yaml todavía lo nombra:\n%s", escrito)
	}
}

func TestContextoQuitarUnoFijoNoSePuede(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	if codigo := p.correr("contexto", "quitar", "ud4"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "[ERR] :: CONTEXTO_FIJO :: contexto: ud4 · reason: es fijo (sso) y no se quita; si es de usar y tirar, dilo antes: nubeiro contexto ud4 --temporal sí\n"
	if p.err.String() != want {
		t.Errorf("errores = %q", p.err)
	}
	if got := leerDe(t, filepath.Join(p.home, ".aws", "config")); !strings.Contains(got, "[profile ud4]") {
		t.Errorf("se tocó el perfil de un contexto fijo:\n%s", got)
	}
	for _, args := range [][]string{{"contexto", "quitar"}, {"contexto", "quitar", "nada"}} {
		if codigo := p.correr(args...); codigo == 0 || !strings.Contains(p.err.String(), "[ERR] :: ") {
			t.Errorf("%v: código %d, %s", args, codigo, p.err)
		}
	}
}

func TestContextoTemporalAMano(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	if codigo := p.correr("contexto", "academy", "--temporal", "sí"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "nubeiro · contexto · academy · us-east-1 · temporal\n" {
		t.Errorf("salida = %q", p.sal)
	}
	if !strings.Contains(p.leer(t, "contextos.yaml"), "    temporal: sí") {
		t.Errorf("contextos.yaml:\n%s", p.leer(t, "contextos.yaml"))
	}
	p.correr("contexto")
	if !strings.Contains(p.sal.String(), "temporales\n▸ academy ") {
		t.Errorf("lista:\n%s", p.sal)
	}
	if codigo := p.correr("contexto", "quitar", "academy"); codigo != 0 {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// Y al revés: un lab que se quiere conservar deja de poder quitarse.
	if codigo := p.correr("contexto", "lab", "--temporal", "no"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("contexto", "quitar", "lab"); codigo != 1 || !strings.Contains(p.err.String(), "CONTEXTO_FIJO") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestContextoQuitarAvisaDeLoQueSigueMontado(t *testing.T) {
	p := nuevaPrueba(t)
	conLab(t, p)
	dir := filepath.Join(p.rutas.Ejecuciones, "0007")
	escribir(t, filepath.Join(dir, "ejecucion.json"), `{"numero":"0007","receta":"servidor-web","titulo":"servidor web","estado":"hecha","contexto":"lab","region":"us-east-1"}`)
	if codigo := p.correr("contexto", "quitar", "lab"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[--]   sin limpiar   0007: lo que crearon sigue en la cuenta") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
