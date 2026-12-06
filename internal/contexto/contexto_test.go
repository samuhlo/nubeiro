package contexto

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

var aws = archivo.Proveedor{
	Proveedor: "aws",
	Programa:  "aws",
	QuienSoy:  archivo.QuienSoyOrden{Orden: "aws sts get-caller-identity", Cuenta: "Account", Identidad: "Arn"},
	Anade: archivo.Anade{
		Perfil:  []string{"--profile", "{perfil}"},
		Region:  []string{"--region", "{region}"},
		Siempre: []string{"--output", "json"},
	},
	Errores: archivo.Errores{
		Forma:       `An error occurred \(([^)]+)\)(?: when calling the ([A-Za-z0-9]+) operation)?: ?(.*)`,
		Textos:      []archivo.TextoError{{Contiene: "Unable to locate credentials", Codigo: "NoCredentials"}},
		Caducada:    []string{"ExpiredToken"},
		SinConectar: []string{"NoCredentials"},
	},
	Contextos: archivo.Contextos{
		Donde:    "~/.aws",
		Perfiles: "aws configure list-profiles",
		Region:   "aws configure get region --profile {perfil}",
		SSO:      []string{"aws configure get sso_session --profile {perfil}", "aws configure get sso_start_url --profile {perfil}"},
		Clases:   map[string]archivo.Clase{"learner lab": {Dura: 4 * time.Hour}},
	},
}

// cuentaAws imita ~/.aws con tres perfiles: academy (lab), ud4 (sso) y default.
func cuentaAws() *orden.Doble {
	r := map[string]orden.Respuesta{
		"aws configure list-profiles":                       {Salida: []byte("academy\nud4\ndefault\n")},
		"aws configure get region --profile academy":        {Salida: []byte("us-east-1\n")},
		"aws configure get region --profile ud4":            {Salida: []byte("eu-north-1\n")},
		"aws configure get region --profile default":        {Codigo: 1},
		"aws configure get sso_session --profile ud4":       {Salida: []byte("instituto\n")},
		"aws configure get sso_session --profile academy":   {Codigo: 1},
		"aws configure get sso_session --profile default":   {Codigo: 1},
		"aws configure get sso_start_url --profile academy": {Codigo: 1},
		"aws configure get sso_start_url --profile default": {Codigo: 1},
		"aws configure get sso_start_url --profile ud4":     {Codigo: 1},
	}
	return &orden.Doble{Respuestas: r}
}

func porNombre(t *testing.T, cs []Contexto, nombre string) Contexto {
	t.Helper()
	for _, c := range cs {
		if c.Nombre == nombre {
			return c
		}
	}
	t.Fatalf("no hay contexto %q en %+v", nombre, cs)
	return Contexto{}
}

func TestListarJuntaPerfilesDeLaNubeYContextosGuardados(t *testing.T) {
	arch := Archivo{Contextos: map[string]Guardado{
		"academy":  {Proveedor: "aws", Perfil: "academy", Clase: "learner lab"},
		"personal": {Proveedor: "aws", Perfil: "default", Region: "eu-west-1", Real: true},
	}}
	cs, err := Listar(context.Background(), cuentaAws(), []archivo.Proveedor{aws}, arch, "us-east-1")
	if err != nil {
		t.Fatal(err)
	}
	nombres := []string{}
	for _, c := range cs {
		nombres = append(nombres, c.Nombre)
	}
	if strings.Join(nombres, ",") != "academy,personal,ud4" {
		t.Fatalf("contextos = %v; «default» lo usa «personal» y no sale suelto", nombres)
	}
	if c := porNombre(t, cs, "academy"); c.Clase != "learner lab" || c.Region != "us-east-1" || c.RegionOrigen != "~/.aws" || c.Origen != "~/.aws" || bool(c.Real) {
		t.Errorf("academy = %+v", c)
	}
	if c := porNombre(t, cs, "personal"); c.Clase != "perfil" || c.Region != "eu-west-1" || c.RegionOrigen != "contextos" || !bool(c.Real) || c.Perfil != "default" {
		t.Errorf("personal = %+v", c)
	}
	if c := porNombre(t, cs, "ud4"); c.Clase != "sso" || c.Region != "eu-north-1" || c.Proveedor != "aws" {
		t.Errorf("ud4 = %+v", c)
	}
}

func TestListarUsaLaRegionDelPerfilDeNubeiroSiNoHayOtra(t *testing.T) {
	cs, err := Listar(context.Background(), cuentaAws(), []archivo.Proveedor{aws}, Archivo{}, "eu-south-2")
	if err != nil {
		t.Fatal(err)
	}
	if c := porNombre(t, cs, "default"); c.Region != "eu-south-2" || c.RegionOrigen != "perfil" {
		t.Errorf("default = %+v", c)
	}
}

func TestListarAvisaDeUnContextoGuardadoSinPerfil(t *testing.T) {
	arch := Archivo{Contextos: map[string]Guardado{"viejo": {Proveedor: "aws", Perfil: "borrado"}}}
	cs, _ := Listar(context.Background(), cuentaAws(), []archivo.Proveedor{aws}, arch, "us-east-1")
	if c := porNombre(t, cs, "viejo"); c.Origen != "contextos" || c.SinPerfil != true {
		t.Errorf("viejo = %+v", c)
	}
}

func TestArchivoIdaYVuelta(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "contextos.yaml")
	a, err := LeerArchivo(ruta)
	if err != nil || len(a.Contextos) != 0 {
		t.Fatalf("un archivo que no existe es una lista vacía: %+v, %v", a, err)
	}
	hora := time.Date(2026, 12, 4, 17, 40, 0, 0, time.UTC)
	a.Actual = "academy"
	a.Contextos = map[string]Guardado{"academy": {Proveedor: "aws", Perfil: "academy", Clase: "learner lab", Conectado: hora, Cuenta: "471200008830"}}
	if err := a.Escribir(ruta); err != nil {
		t.Fatal(err)
	}
	b, err := LeerArchivo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	g := b.Contextos["academy"]
	if b.Actual != "academy" || g.Clase != "learner lab" || !g.Conectado.Equal(hora) || g.Cuenta != "471200008830" || bool(g.Real) {
		t.Errorf("leído = %+v", b)
	}
	texto, _ := os.ReadFile(ruta)
	if !strings.Contains(string(texto), "real: no") {
		t.Errorf("contextos.yaml:\n%s", texto)
	}
}

func TestElegirYMarcarReal(t *testing.T) {
	cs := []Contexto{
		{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy"}},
		{Nombre: "ud4", Guardado: Guardado{Proveedor: "aws", Perfil: "ud4", Region: "eu-north-1", Clase: "sso"}},
	}
	var a Archivo
	if err := a.Elegir(cs, "ud4"); err != nil || a.Actual != "ud4" {
		t.Fatalf("elegir: %v, %+v", err, a)
	}
	if err := a.Elegir(cs, "nada"); err == nil || err.Error() != "no hay ningún contexto «nada»" {
		t.Errorf("elegir nada: %v", err)
	}
	if err := a.Cambiar(cs, "ud4", func(g *Guardado) { g.Real = true }); err != nil {
		t.Fatal(err)
	}
	if g := a.Contextos["ud4"]; !bool(g.Real) || g.Perfil != "ud4" || g.Proveedor != "aws" || g.Clase != "sso" {
		t.Errorf("guardado = %+v", g)
	}
}

func TestActualPorDefectoEsElPrimero(t *testing.T) {
	cs := []Contexto{{Nombre: "academy"}, {Nombre: "ud4"}}
	if c, ok := (Archivo{}).ElActual(cs, ""); !ok || c.Nombre != "academy" {
		t.Errorf("actual = %+v", c)
	}
	if c, ok := (Archivo{Actual: "ud4"}).ElActual(cs, ""); !ok || c.Nombre != "ud4" {
		t.Errorf("actual = %+v", c)
	}
	if c, ok := (Archivo{Actual: "ud4"}).ElActual(cs, "academy"); !ok || c.Nombre != "academy" {
		t.Errorf("--contexto gana: %+v", c)
	}
	if _, ok := (Archivo{}).ElActual(cs, "nada"); ok {
		t.Error("un --contexto que no existe no vale")
	}
}

func TestSesion(t *testing.T) {
	ahora := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	lab := Contexto{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy", Region: "us-east-1", Clase: "learner lab", Conectado: ahora.Add(-48 * time.Minute)}}
	identidad := "aws sts get-caller-identity --profile academy --region us-east-1 --output json"

	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		identidad: {Salida: []byte(`{"Account":"471200008830","Arn":"arn:aws:sts::471200008830:assumed-role/voclabs/user3141592"}`)},
	}}
	s := MirarSesion(context.Background(), d, aws, lab, ahora)
	if s.Estado != Conectado || s.Cuenta != "471200008830" || s.Identidad != "arn:aws:sts::471200008830:assumed-role/voclabs/user3141592" || s.Queda != 3*time.Hour+12*time.Minute {
		t.Errorf("sesión = %+v", s)
	}
	if s.Texto() != "conectado · 3 h 12 min" {
		t.Errorf("texto = %q", s.Texto())
	}

	d.Respuestas[identidad] = orden.Respuesta{Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the GetCallerIdentity operation: expired")}
	if s := MirarSesion(context.Background(), d, aws, lab, ahora); s.Estado != Caducada || s.Texto() != "sesión caducada" {
		t.Errorf("sesión = %+v", s)
	}
	d.Respuestas[identidad] = orden.Respuesta{Codigo: 253, Error: []byte("Unable to locate credentials.")}
	if s := MirarSesion(context.Background(), d, aws, lab, ahora); s.Estado != SinConectar || s.Texto() != "sin conectar" {
		t.Errorf("sesión = %+v", s)
	}
	d.Respuestas[identidad] = orden.Respuesta{Codigo: 255, Error: []byte("Could not connect to the endpoint URL")}
	if s := MirarSesion(context.Background(), d, aws, lab, ahora); s.Estado != Desconocida || s.Texto() != "desconocido · Could not connect to the endpoint URL" {
		t.Errorf("sesión = %+v", s)
	}
}

func TestSesionDeUnPerfilSinClaseNoCuentaTiempo(t *testing.T) {
	c := Contexto{Nombre: "ud4", Guardado: Guardado{Proveedor: "aws", Perfil: "ud4", Region: "eu-north-1", Clase: "sso"}}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws sts get-caller-identity --profile ud4 --region eu-north-1 --output json": {Salida: []byte(`{"Account":"1","Arn":"x"}`)},
	}}
	if s := MirarSesion(context.Background(), d, aws, c, time.Now()); s.Texto() != "conectado" {
		t.Errorf("texto = %q", s.Texto())
	}
}

func TestLinea(t *testing.T) {
	c := Contexto{Nombre: "academy", Guardado: Guardado{Region: "us-east-1"}}
	s := Sesion{Estado: Conectado, Cuenta: "471200008830", Queda: 3*time.Hour + 12*time.Minute}
	if got := Linea(c, s); got != "academy · us-east-1 · 4712…8830 · 3 h 12 min" {
		t.Errorf("línea = %q", got)
	}
	if got := Linea(c, Sesion{Estado: SinConectar}); got != "academy · us-east-1 · sin conectar" {
		t.Errorf("línea = %q", got)
	}
	if got := Duracion(45 * time.Minute); got != "45 min" {
		t.Errorf("duración = %q", got)
	}
	if got := Duracion(2 * time.Hour); got != "2 h" {
		t.Errorf("duración = %q", got)
	}
}
