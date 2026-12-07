package orden

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// provPrueba imita el proveedor.yaml de aws con lo justo para estas pruebas.
var provPrueba = archivo.Proveedor{
	Proveedor: "aws",
	Programa:  "aws",
	Anade: archivo.Anade{
		Perfil:  []string{"--profile", "{perfil}"},
		Region:  []string{"--region", "{region}"},
		Siempre: []string{"--output", "json", "--no-cli-pager"},
	},
	Errores: archivo.Errores{
		Forma:    `An error occurred \(([^)]+)\) when calling the ([A-Za-z0-9]+) operation: ?(.*)`,
		Textos:   []archivo.TextoError{{Contiene: "Unable to locate credentials", Codigo: "SinCredenciales"}},
		Caducada: []string{"ExpiredToken"},
		Claros: map[string]string{
			"UnauthorizedOperation": "no tienes permiso para esto en esta cuenta",
			"SinCredenciales":       "este perfil no tiene credenciales",
		},
	},
}

const sufijo = " --profile academy --region us-east-1 --output json --no-cli-pager"

func ejecutorPrueba(d *Doble) *Ejecutor {
	return &Ejecutor{Lanzador: d, Proveedor: provPrueba, Perfil: "academy", Region: "us-east-1"}
}

func TestLanzarAnadePerfilRegionYSalidaJSON(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws ec2 describe-vpcs" + sufijo: {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16"}]}`)},
	}}
	r, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws ec2 describe-vpcs"})
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	id, err := Extraer(r.JSON, "Vpcs[0].VpcId")
	if err != nil || Texto(id) != "vpc-1" {
		t.Errorf("Vpcs[0].VpcId = %v, %v", id, err)
	}
}

func TestLaRegionDelPasoGanaALaDelContexto(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws s3api list-buckets --profile academy --region us-west-2 --output json --no-cli-pager": {Salida: []byte(`{}`)},
	}}
	if _, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws s3api list-buckets", Region: "us-west-2"}); err != nil {
		t.Fatalf("error: %v (pedidas %q)", err, d.Pedidas)
	}
}

func TestSinPerfilNiRegionNoSeAnadenEsasOpciones(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws sts get-caller-identity --output json --no-cli-pager": {Salida: []byte(`{"Account":"123"}`)},
	}}
	e := &Ejecutor{Lanzador: d, Proveedor: provPrueba}
	if _, err := e.Lanzar(context.Background(), Orden{Linea: "aws sts get-caller-identity"}); err != nil {
		t.Fatalf("error: %v (pedidas %q)", err, d.Pedidas)
	}
}

func TestOtrosProgramasSeLanzanTalCual(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"curl -s -m 5 http://1.2.3.4": {Salida: []byte("hola samuel_l")},
	}}
	r, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "curl -s -m 5 http://1.2.3.4"})
	if err != nil || string(r.Salida) != "hola samuel_l" || r.JSON != nil {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
}

func TestErrorConCodigoSeTraduce(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws ec2 run-instances --instance-type t3.large" + sufijo: {
			Codigo: 254,
			Error:  []byte("\nAn error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized to perform this operation.\n"),
		},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws ec2 run-instances --instance-type t3.large"})
	var f *Fallo
	if !errors.As(err, &f) {
		t.Fatalf("esperaba *Fallo, es %v", err)
	}
	if f.Codigo != "UnauthorizedOperation" || f.Operacion != "RunInstances" || f.Claro != "no tienes permiso para esto en esta cuenta" {
		t.Errorf("fallo = %+v", f)
	}
	if f.Mensaje != "You are not authorized to perform this operation." || f.Salida != 254 || f.Caducada {
		t.Errorf("fallo = %+v", f)
	}
	if f.Orden != "aws ec2 run-instances --instance-type t3.large"+sufijo {
		t.Errorf("orden = %q", f.Orden)
	}
}

func TestErrorDeSesionCaducada(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws ec2 describe-vpcs" + sufijo: {Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the DescribeVpcs operation: The security token included in the request is expired\n")},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws ec2 describe-vpcs"})
	var f *Fallo
	if !errors.As(err, &f) || !f.Caducada {
		t.Fatalf("esperaba sesión caducada, es %+v", err)
	}
	if f.Claro != "The security token included in the request is expired" {
		t.Errorf("sin traducción, Claro es el mensaje de la nube: %q", f.Claro)
	}
}

func TestErrorSinCodigoSeReconocePorTexto(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws sts get-caller-identity" + sufijo: {Codigo: 253, Error: []byte("\nUnable to locate credentials. You can configure credentials by running \"aws configure\".\n")},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws sts get-caller-identity"})
	var f *Fallo
	if !errors.As(err, &f) || f.Codigo != "SinCredenciales" || f.Claro != "este perfil no tiene credenciales" {
		t.Fatalf("fallo = %+v", err)
	}
}

func TestErrorDesconocidoDaLaPrimeraLinea(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"curl -s http://x": {Codigo: 6, Error: []byte("curl: (6) Could not resolve host: x\nmás\n")},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "curl -s http://x"})
	var f *Fallo
	if !errors.As(err, &f) || f.Codigo != "" || f.Claro != "curl: (6) Could not resolve host: x" || f.Salida != 6 {
		t.Fatalf("fallo = %+v", err)
	}
}

func TestProgramaNoInstalado(t *testing.T) {
	_, err := ejecutorPrueba(&Doble{}).Lanzar(context.Background(), Orden{Linea: "docker push x"})
	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("esperaba ErrNoEncontrado, es %v", err)
	}
}

func TestMostrarCitaComoBashYOcultaSecretos(t *testing.T) {
	e := ejecutorPrueba(&Doble{})
	args, err := e.Preparar(Orden{
		Linea:    "aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=cloud samu}]'",
		Secretos: []string{"cloud samu"},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := Mostrar(args, []string{"cloud samu"})
	want := "aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=<oculto>}]'" + sufijo
	if got != want {
		t.Errorf("Mostrar =\n%s\nquiero\n%s", got, want)
	}
	if got := Mostrar([]string{"echo", "it's"}, nil); got != `echo 'it'\''s'` {
		t.Errorf("comilla simple: %s", got)
	}
	if got := Mostrar([]string{"echo", ""}, nil); got != "echo ''" {
		t.Errorf("vacío: %s", got)
	}
}

func TestLosSecretosNoSalenEnElFallo(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws x --clave S3CR3T" + sufijo: {Codigo: 255, Error: []byte("algo falló con S3CR3T\n")},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws x --clave S3CR3T", Secretos: []string{"S3CR3T"}})
	if strings.Contains(err.Error(), "S3CR3T") {
		t.Fatalf("el secreto sale en el error: %v", err)
	}
	var f *Fallo
	errors.As(err, &f)
	if strings.Contains(f.Orden+f.Mensaje+f.Claro, "S3CR3T") {
		t.Fatalf("el secreto sale en el fallo: %+v", f)
	}
}

func TestRegistroApuntaCadaOrdenSinSecretos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ordenes.sh")
	hora := time.Date(2026, 12, 4, 17, 50, 12, 0, time.Local)
	reg := &Registro{Ruta: ruta, Cabecera: "nubeiro · ejecución 0007 · red-publica-privada · academy", Ahora: func() time.Time { return hora }}
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws ec2 create-vpc --cidr-block 10.0.0.0/16" + sufijo: {Salida: []byte(`{"Vpc":{"VpcId":"vpc-1"}}`)},
		"aws ec2 run-instances --password S3CR3T" + sufijo:     {Codigo: 254, Error: []byte("An error occurred (UnauthorizedOperation) when calling the RunInstances operation: no\n")},
	}}
	e := ejecutorPrueba(d)
	e.Registro = reg
	ctx := context.Background()
	if _, err := e.Lanzar(ctx, Orden{Titulo: "vpc", Linea: "aws ec2 create-vpc --cidr-block 10.0.0.0/16"}); err != nil {
		t.Fatal(err)
	}
	e.Lanzar(ctx, Orden{Titulo: "máquina pública", Linea: "aws ec2 run-instances --password S3CR3T", Secretos: []string{"S3CR3T"}})

	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	want := "#!/usr/bin/env bash\n" +
		"# nubeiro · ejecución 0007 · red-publica-privada · academy\n" +
		"# las órdenes lanzadas, en orden; se pueden copiar a la terminal.\n" +
		"\n" +
		"# 17:50:12 · vpc\n" +
		"aws ec2 create-vpc --cidr-block 10.0.0.0/16" + sufijo + "\n" +
		"\n" +
		"# 17:50:12 · máquina pública\n" +
		"aws ec2 run-instances --password '<oculto>'" + sufijo + "\n" +
		"# ✗ salida 254 · UnauthorizedOperation\n"
	if string(datos) != want {
		t.Errorf("ordenes.sh:\n%s\nquiero:\n%s", datos, want)
	}
	if info, _ := os.Stat(ruta); info.Mode().Perm() != 0o600 {
		t.Errorf("permisos = %v", info.Mode().Perm())
	}
}

func TestTexto(t *testing.T) {
	casos := map[string]any{"vpc-1": "vpc-1", "8": float64(8), "0.023": 0.023, "true": true, "": nil}
	for want, v := range casos {
		if got := Texto(v); got != want {
			t.Errorf("Texto(%v) = %q, quiero %q", v, got, want)
		}
	}
}

func TestSesionCaducadaReconectaYRepiteLaMismaOrden(t *testing.T) {
	linea := "aws ec2 describe-vpcs" + sufijo
	d := &Doble{
		Secuencias: map[string][]Respuesta{linea: {
			{Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the DescribeVpcs operation: expired")},
			{Salida: []byte(`{"Vpcs":[]}`)},
		}},
	}
	e := ejecutorPrueba(d)
	reconexiones := 0
	e.Reconectar = func(_ context.Context, f *Fallo) bool {
		reconexiones++
		return f.Caducada
	}
	r, err := e.Lanzar(context.Background(), Orden{Linea: "aws ec2 describe-vpcs"})
	if err != nil || r.JSON == nil {
		t.Fatalf("r = %+v, err = %v", r, err)
	}
	if reconexiones != 1 || len(d.Pedidas) != 2 {
		t.Errorf("reconexiones = %d, pedidas = %q", reconexiones, d.Pedidas)
	}
}

func TestSiNoSeReconectaQuedaElFallo(t *testing.T) {
	linea := "aws ec2 describe-vpcs" + sufijo
	d := &Doble{Respuestas: map[string]Respuesta{
		linea: {Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the DescribeVpcs operation: expired")},
	}}
	e := ejecutorPrueba(d)
	llamadas := 0
	e.Reconectar = func(context.Context, *Fallo) bool { llamadas++; return llamadas == 1 }
	_, err := e.Lanzar(context.Background(), Orden{Linea: "aws ec2 describe-vpcs"})
	var f *Fallo
	if !errors.As(err, &f) || !f.Caducada {
		t.Fatalf("err = %v", err)
	}
	// GUARD -> tras reconectar se repite una vez; si vuelve a caducar, se pregunta otra vez.
	if llamadas != 2 || len(d.Pedidas) != 2 {
		t.Errorf("llamadas = %d, pedidas = %q", llamadas, d.Pedidas)
	}
}

func TestUnFalloQueNoEsDeSesionNoReconecta(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws ec2 run-instances" + sufijo: {Codigo: 254, Error: []byte("An error occurred (UnauthorizedOperation) when calling the RunInstances operation: no")},
	}}
	e := ejecutorPrueba(d)
	e.Reconectar = func(context.Context, *Fallo) bool { t.Error("no debería reconectar"); return false }
	if _, err := e.Lanzar(context.Background(), Orden{Linea: "aws ec2 run-instances"}); err == nil {
		t.Fatal("esperaba fallo")
	}
}

// GUARD -> Visto en el lab: aws da el porqué en la línea siguiente y nubeiro
// se quedaba con «Parameter validation failed:», que no dice qué falla.
func TestUnErrorQueSigueEnLaLineaDeAbajoSeLeeEntero(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws budgets create-budget" + sufijo: {
			Codigo: 252,
			Error: []byte("\naws: [ERROR]: An error occurred (ParamValidation) when calling the CreateBudget operation: Parameter validation failed:\n" +
				"Invalid length for parameter Subscribers[0].Address, value: 0, valid min length: 1\n"),
		},
	}}
	_, err := ejecutorPrueba(d).Lanzar(context.Background(), Orden{Linea: "aws budgets create-budget"})
	var f *Fallo
	if !errors.As(err, &f) {
		t.Fatalf("esperaba *Fallo, es %v", err)
	}
	want := "Parameter validation failed: Invalid length for parameter Subscribers[0].Address, value: 0, valid min length: 1"
	if f.Codigo != "ParamValidation" || f.Mensaje != want || f.Claro != want {
		t.Errorf("fallo = %+v", f)
	}
}
