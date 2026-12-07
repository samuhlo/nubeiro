package contexto

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

var sitiosAws = []archivo.QuitaPerfil{
	{Archivo: "~/.aws/credentials", Variable: "AWS_SHARED_CREDENTIALS_FILE", Seccion: "{perfil}"},
	{Archivo: "~/.aws/config", Variable: "AWS_CONFIG_FILE", Seccion: "profile {perfil}"},
	{Archivo: "~/.aws/config", Variable: "AWS_CONFIG_FILE", Seccion: "{perfil}", Solo: "default"},
}

const credenciales = `[default]
aws_access_key_id = AKIADEFAULT
aws_secret_access_key = secreto-default

# el lab de la ud4
[ud4]
aws_access_key_id = ASIAUD4
aws_secret_access_key = secreto-ud4
aws_session_token = ficha-ud4

[academy]
aws_access_key_id = ASIAACADEMY
`

const configuracion = `[default]
region = us-east-1
[profile ud4]
region = us-east-1
output = json
[profile ud44]
region = eu-west-1
[sso-session instituto]
sso_region = eu-south-2
`

func escribirAws(t *testing.T, home string) {
	t.Helper()
	dir := filepath.Join(home, ".aws")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for nombre, texto := range map[string]string{"credentials": credenciales, "config": configuracion} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func leerAws(t *testing.T, home, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, ".aws", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func sinEntorno(string) string { return "" }

func TestQuitarPerfilBorraSuSeccionYDejaLoDemasIgual(t *testing.T) {
	home := t.TempDir()
	escribirAws(t, home)
	tocados, err := QuitarPerfil(sitiosAws, "ud4", home, sinEntorno)
	if err != nil {
		t.Fatal(err)
	}
	if len(tocados) != 2 || tocados[0] != "~/.aws/credentials" || tocados[1] != "~/.aws/config" {
		t.Errorf("tocados = %q", tocados)
	}
	wantCred := `[default]
aws_access_key_id = AKIADEFAULT
aws_secret_access_key = secreto-default

# el lab de la ud4
[academy]
aws_access_key_id = ASIAACADEMY
`
	if got := leerAws(t, home, "credentials"); got != wantCred {
		t.Errorf("credentials:\n%s\nquiero:\n%s", got, wantCred)
	}
	wantConf := `[default]
region = us-east-1
[profile ud44]
region = eu-west-1
[sso-session instituto]
sso_region = eu-south-2
`
	if got := leerAws(t, home, "config"); got != wantConf {
		t.Errorf("config:\n%s\nquiero:\n%s", got, wantConf)
	}
	// GUARD -> las credenciales siguen siendo solo de su dueño.
	if info, _ := os.Stat(filepath.Join(home, ".aws", "credentials")); info.Mode().Perm() != 0o600 {
		t.Errorf("permisos = %v", info.Mode().Perm())
	}
}

func TestQuitarPerfilDefaultQuitaSuSeccionSinPrefijo(t *testing.T) {
	home := t.TempDir()
	escribirAws(t, home)
	if _, err := QuitarPerfil(sitiosAws, "default", home, sinEntorno); err != nil {
		t.Fatal(err)
	}
	if got := leerAws(t, home, "config"); got != configuracion[len("[default]\nregion = us-east-1\n"):] {
		t.Errorf("config:\n%s", got)
	}
}

func TestQuitarPerfilQueNoEstaNoTocaNada(t *testing.T) {
	home := t.TempDir()
	escribirAws(t, home)
	// «instituto» existe como sso-session, no como perfil: no se toca.
	tocados, err := QuitarPerfil(sitiosAws, "instituto", home, sinEntorno)
	if err != nil || len(tocados) != 0 {
		t.Errorf("tocados = %q, err = %v", tocados, err)
	}
	if leerAws(t, home, "config") != configuracion || leerAws(t, home, "credentials") != credenciales {
		t.Error("los archivos cambiaron")
	}
	// Sin archivos tampoco falla.
	if tocados, err := QuitarPerfil(sitiosAws, "ud4", t.TempDir(), sinEntorno); err != nil || len(tocados) != 0 {
		t.Errorf("sin archivos: %q, %v", tocados, err)
	}
}

func TestQuitarPerfilSigueALaVariableDelEntorno(t *testing.T) {
	home := t.TempDir()
	escribirAws(t, home)
	otro := filepath.Join(t.TempDir(), "claves")
	if err := os.WriteFile(otro, []byte("[ud4]\naws_access_key_id = ASIAOTRO\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	entorno := func(k string) string {
		if k == "AWS_SHARED_CREDENTIALS_FILE" {
			return otro
		}
		return ""
	}
	if _, err := QuitarPerfil(sitiosAws, "ud4", home, entorno); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(otro); string(b) != "" {
		t.Errorf("el archivo de la variable = %q", b)
	}
	if leerAws(t, home, "credentials") != credenciales {
		t.Error("se tocó ~/.aws/credentials, que no es el que usa el programa")
	}
}

func TestListarDiceCualesSonTemporales(t *testing.T) {
	prov := aws
	prov.Contextos.Clases = map[string]archivo.Clase{"learner lab": {Dura: 4 * time.Hour, Temporal: true}}
	si, no := archivo.SiNo(true), archivo.SiNo(false)
	arch := Archivo{Contextos: map[string]Guardado{
		"academy": {Proveedor: "aws", Perfil: "academy", Clase: "learner lab"},
		"ud4":     {Proveedor: "aws", Perfil: "ud4"},
		"default": {Proveedor: "aws", Perfil: "default", Temporal: &si},
		"fijado":  {Proveedor: "aws", Perfil: "academy", Clase: "learner lab", Temporal: &no},
	}}
	cs, err := Listar(context.Background(), cuentaAws(), []archivo.Proveedor{prov}, arch, "us-east-1")
	if err != nil {
		t.Fatal(err)
	}
	for nombre, quiero := range map[string]bool{"academy": true, "ud4": false, "default": true, "fijado": false} {
		if c := porNombre(t, cs, nombre); c.EsTemporal != quiero {
			t.Errorf("%s: temporal = %v, quiero %v", nombre, c.EsTemporal, quiero)
		}
	}
}

func TestArchivoQuitar(t *testing.T) {
	a := Archivo{Actual: "ud4", Contextos: map[string]Guardado{"ud4": {Perfil: "ud4"}, "otro": {Perfil: "otro"}}}
	a.Quitar("ud4")
	if _, sigue := a.Contextos["ud4"]; sigue || a.Actual != "" || len(a.Contextos) != 1 {
		t.Errorf("archivo = %+v", a)
	}
	a.Quitar("nada")
	if len(a.Contextos) != 1 {
		t.Errorf("archivo = %+v", a)
	}
}

func TestQuitarPerfilEscribeElArchivoDeVerdadSiEsUnEnlace(t *testing.T) {
	home := t.TempDir()
	escribirAws(t, home)
	// ~/.aws/config es un enlace a otro sitio, como con unos dotfiles.
	deVerdad := filepath.Join(t.TempDir(), "config")
	if err := os.Rename(filepath.Join(home, ".aws", "config"), deVerdad); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(deVerdad, filepath.Join(home, ".aws", "config")); err != nil {
		t.Fatal(err)
	}
	if _, err := QuitarPerfil(sitiosAws, "ud4", home, sinEntorno); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(filepath.Join(home, ".aws", "config")); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("el enlace ya no es un enlace: %v, %v", info, err)
	}
	if b, _ := os.ReadFile(deVerdad); strings.Contains(string(b), "[profile ud4]") || !strings.Contains(string(b), "[profile ud44]") {
		t.Errorf("el archivo de verdad:\n%s", b)
	}
}
