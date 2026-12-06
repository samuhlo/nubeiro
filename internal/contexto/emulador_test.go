package contexto

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// conEmulador es el proveedor de las pruebas con la clase «emulador».
func conEmulador() archivo.Proveedor {
	p := aws
	p.Errores.SinConectar = []string{"NoCredentials", "InvalidClientTokenId"}
	p.Contextos.Clases = map[string]archivo.Clase{
		"learner lab": {Dura: 4 * time.Hour},
		"emulador": {
			Emulador: true,
			Endpoint: "aws configure get endpoint_url --profile {perfil}",
			Parado:   []string{"Could not connect to the endpoint URL"},
			DeOtro:   []string{"SSL validation failed"},
		},
	}
	return p
}

var elEmulador = Contexto{Nombre: "emulador", Guardado: Guardado{Proveedor: "aws", Perfil: "emulador", Region: "us-east-1", Clase: "emulador"}}

const (
	quienSoyEmulador = "aws sts get-caller-identity --profile emulador --region us-east-1 --output json"
	endpointEmulador = "aws configure get endpoint_url --profile emulador"
)

func TestSesionDeUnEmulador(t *testing.T) {
	p := conEmulador()
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		quienSoyEmulador: {Salida: []byte(`{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:user/emulator"}`)},
	}}
	s := MirarSesion(context.Background(), d, p, elEmulador, time.Now())
	if s.Estado != Conectado || s.Cuenta != "000000000000" || s.Texto() != "en marcha" {
		t.Errorf("en marcha: sesión = %+v, texto = %q", s, s.Texto())
	}

	d.Respuestas[quienSoyEmulador] = orden.Respuesta{Codigo: 255, Error: []byte(`aws: [ERROR]: Could not connect to the endpoint URL: "https://127.0.0.1:9297/"`)}
	if s := MirarSesion(context.Background(), d, p, elEmulador, time.Now()); s.Estado != Parado || s.Texto() != "parado" {
		t.Errorf("parado: sesión = %+v, texto = %q", s, s.Texto())
	}
	parada := MirarSesion(context.Background(), d, p, elEmulador, time.Now())
	if l := Linea(elEmulador, parada); l != "emulador · us-east-1 · parado" {
		t.Errorf("línea = %q", l)
	}

	d.Respuestas[quienSoyEmulador] = orden.Respuesta{Codigo: 254, Error: []byte("aws: [ERROR]: An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: The security token included in the request is invalid.")}
	if s := MirarSesion(context.Background(), d, p, elEmulador, time.Now()); s.Estado != SinConectar || s.Texto() != "perfil de otro arranque" {
		t.Errorf("claves viejas: sesión = %+v, texto = %q", s, s.Texto())
	}
	// Corre un emulador que no es el del perfil: el certificado no es el suyo.
	d.Respuestas[quienSoyEmulador] = orden.Respuesta{Codigo: 255, Error: []byte("aws: [ERROR]: SSL validation failed for https://127.0.0.1:9297/ [Errno 2] No such file or directory")}
	if s := MirarSesion(context.Background(), d, p, elEmulador, time.Now()); s.Estado != SinConectar || s.Texto() != "perfil de otro arranque" {
		t.Errorf("certificado de otro: sesión = %+v, texto = %q", s, s.Texto())
	}
}

// Lo mismo en un contexto que no es de emulador sigue como estaba.
func TestSinRedUnContextoDeVerdadSigueDesconocido(t *testing.T) {
	p := conEmulador()
	lab := Contexto{Nombre: "academy", Guardado: Guardado{Proveedor: "aws", Perfil: "academy", Region: "us-east-1", Clase: "learner lab"}}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws sts get-caller-identity --profile academy --region us-east-1 --output json": {Codigo: 255, Error: []byte("Could not connect to the endpoint URL")},
	}}
	if s := MirarSesion(context.Background(), d, p, lab, time.Now()); s.Estado != Desconocida || s.Texto() != "desconocido · Could not connect to the endpoint URL" {
		t.Errorf("sesión = %+v, texto = %q", s, s.Texto())
	}
	d.Respuestas["aws sts get-caller-identity --profile academy --region us-east-1 --output json"] = orden.Respuesta{Codigo: 254, Error: []byte("An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: no")}
	if s := MirarSesion(context.Background(), d, p, lab, time.Now()); s.Texto() != "sin conectar" {
		t.Errorf("texto = %q", s.Texto())
	}
}

// guardiaDePrueba vigila un contextos.yaml con el emulador y el lab.
func guardiaDePrueba(d *orden.Doble) *Guardia {
	arch := Archivo{Contextos: map[string]Guardado{
		"emulador": elEmulador.Guardado,
		"academy":  {Proveedor: "aws", Perfil: "academy", Clase: "learner lab"},
	}}
	return &Guardia{
		Lanzador:    d,
		Proveedores: []archivo.Proveedor{conEmulador()},
		Contextos:   func() (Archivo, error) { return arch, nil },
		Ahora:       time.Now,
	}
}

const vpcsEmulador = "aws ec2 describe-vpcs --profile emulador --region us-east-1 --output json"

func TestElGuardiaNoLanzaSiElPerfilNoApuntaAEsteEquipo(t *testing.T) {
	casos := []struct {
		nombre   string
		endpoint orden.Respuesta
		pasa     bool
	}{
		{"sin endpoint", orden.Respuesta{Codigo: 1}, false},
		{"endpoint de la nube de verdad", orden.Respuesta{Salida: []byte("https://ec2.us-east-1.amazonaws.com\n")}, false},
		{"otro equipo de la red", orden.Respuesta{Salida: []byte("https://192.168.1.20:9297\n")}, false},
		{"algo que no es una dirección", orden.Respuesta{Salida: []byte("127.0.0.1.example.com\n")}, false},
		{"este equipo por ip", orden.Respuesta{Salida: []byte("https://127.0.0.1:9297\n")}, true},
		{"este equipo por nombre", orden.Respuesta{Salida: []byte("https://localhost:9297\n")}, true},
		{"este equipo por ipv6", orden.Respuesta{Salida: []byte("https://[::1]:9297\n")}, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
				endpointEmulador: c.endpoint,
				vpcsEmulador:     {Salida: []byte(`{"Vpcs":[]}`)},
			}}
			_, err := guardiaDePrueba(d).Lanzar(context.Background(), orden.Peticion{Args: strings.Fields(vpcsEmulador)})
			var sin *ErrSinEndpoint
			lanzada := slices.Contains(d.Pedidas, vpcsEmulador)
			if c.pasa && (err != nil || !lanzada) {
				t.Errorf("tenía que lanzarse: err = %v, pedidas = %q", err, d.Pedidas)
			}
			if !c.pasa && (!errors.As(err, &sin) || lanzada) {
				t.Errorf("no tenía que lanzarse: err = %v, pedidas = %q", err, d.Pedidas)
			}
		})
	}
}

func TestElGuardiaNoTocaLoQueNoEsDeUnEmulador(t *testing.T) {
	lab := "aws ec2 describe-vpcs --profile academy --region us-east-1 --output json"
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		lab:                           {Salida: []byte(`{"Vpcs":[]}`)},
		"aws configure list-profiles": {Salida: []byte("academy\n")},
		"curl -s https://example.com": {Salida: []byte("ok")},
	}}
	g := guardiaDePrueba(d)
	for _, linea := range []string{lab, "aws configure list-profiles", "curl -s https://example.com"} {
		if _, err := g.Lanzar(context.Background(), orden.Peticion{Args: strings.Fields(linea)}); err != nil {
			t.Errorf("%s: %v", linea, err)
		}
	}
	// Ni una orden de más: las de un contexto de verdad salen tal cual.
	if want := []string{lab, "aws configure list-profiles", "curl -s https://example.com"}; !slices.Equal(d.Pedidas, want) {
		t.Errorf("pedidas = %q", d.Pedidas)
	}
}

func TestElGuardiaVuelveAMirarPasadoUnRato(t *testing.T) {
	ahora := time.Date(2026, 12, 6, 18, 0, 0, 0, time.UTC)
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		endpointEmulador: {Salida: []byte("https://127.0.0.1:9297\n")},
		vpcsEmulador:     {Salida: []byte(`{"Vpcs":[]}`)},
	}}
	g := guardiaDePrueba(d)
	g.Ahora = func() time.Time { return ahora }
	lanzar := func() error {
		_, err := g.Lanzar(context.Background(), orden.Peticion{Args: strings.Fields(vpcsEmulador)})
		return err
	}
	if err := lanzar(); err != nil {
		t.Fatal(err)
	}
	// Alguien le quita el endpoint al perfil: enseguida aún vale lo mirado…
	d.Respuestas[endpointEmulador] = orden.Respuesta{Codigo: 1}
	ahora = ahora.Add(2 * time.Second)
	if err := lanzar(); err != nil {
		t.Errorf("a los 2 s no vuelve a preguntar: %v", err)
	}
	// …pero no para siempre.
	ahora = ahora.Add(time.Minute)
	var sin *ErrSinEndpoint
	if err := lanzar(); !errors.As(err, &sin) {
		t.Errorf("al minuto tenía que volver a mirar y negarse: %v", err)
	}
}

// La sesión de un emulador sin endpoint lo dice y no pregunta quién soy.
func TestSesionDeUnEmuladorSinEndpoint(t *testing.T) {
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		endpointEmulador: {Codigo: 1},
		quienSoyEmulador: {Salida: []byte(`{"Account":"471200008830","Arn":"x"}`)},
	}}
	s := MirarSesion(context.Background(), guardiaDePrueba(d), conEmulador(), elEmulador, time.Now())
	if s.Estado != SinEndpoint || s.Texto() != "sin endpoint" || slices.Contains(d.Pedidas, quienSoyEmulador) {
		t.Errorf("sesión = %+v, pedidas = %q", s, d.Pedidas)
	}
}

// Una orden libre puede escribir el perfil con un igual: es el mismo perfil.
func TestElGuardiaTambienVeElPerfilEscritoConIgual(t *testing.T) {
	linea := "aws s3 ls --profile=emulador"
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		endpointEmulador: {Codigo: 1},
		linea:            {Salida: []byte("")},
	}}
	_, err := guardiaDePrueba(d).Lanzar(context.Background(), orden.Peticion{Args: strings.Fields(linea)})
	var sin *ErrSinEndpoint
	if !errors.As(err, &sin) || slices.Contains(d.Pedidas, linea) {
		t.Errorf("err = %v, pedidas = %q", err, d.Pedidas)
	}
}

// Si no se sabe qué contextos hay, no se sabe cuál es de emulador: no sale
// ninguna orden que nombre un perfil.
func TestElGuardiaSeNiegaSiNoPuedeLeerLosContextos(t *testing.T) {
	lab := "aws ec2 describe-vpcs --profile academy --region us-east-1 --output json"
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		lab:                           {Salida: []byte(`{"Vpcs":[]}`)},
		"aws configure list-profiles": {Salida: []byte("academy\n")},
	}}
	g := guardiaDePrueba(d)
	g.Contextos = func() (Archivo, error) {
		return Archivo{}, errors.New("contextos.yaml: línea 1: el yaml no se entiende")
	}
	if _, err := g.Lanzar(context.Background(), orden.Peticion{Args: strings.Fields(lab)}); err == nil || !strings.Contains(err.Error(), "no se lanza nada") || slices.Contains(d.Pedidas, lab) {
		t.Errorf("err = %v, pedidas = %q", err, d.Pedidas)
	}
	// Lo que no nombra ningún perfil sigue saliendo.
	if _, err := g.Lanzar(context.Background(), orden.Peticion{Args: []string{"aws", "configure", "list-profiles"}}); err != nil {
		t.Errorf("sin perfil: %v", err)
	}
}
