package orden

import (
	"context"
	"errors"
	"testing"
)

func TestSistemaRecogeSalidaErrorYCodigo(t *testing.T) {
	r, err := Sistema{}.Lanzar(context.Background(), Peticion{
		Args: []string{"sh", "-c", "echo hola; echo mal >&2; exit 3"},
	})
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if string(r.Salida) != "hola\n" || string(r.Error) != "mal\n" || r.Codigo != 3 {
		t.Errorf("respuesta = %+v", r)
	}
}

func TestSistemaProgramaQueNoExiste(t *testing.T) {
	_, err := Sistema{}.Lanzar(context.Background(), Peticion{Args: []string{"no-existe-nubeiro-xyz"}})
	if !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("esperaba ErrNoEncontrado, es %v", err)
	}
}

func TestDobleRespondeLoGrabadoYApuntaLoPedido(t *testing.T) {
	d := &Doble{Respuestas: map[string]Respuesta{
		"aws --version": {Salida: []byte("aws-cli/2.37.9 Python/3.14")},
	}}
	r, err := d.Lanzar(context.Background(), Peticion{Args: []string{"aws", "--version"}})
	if err != nil || string(r.Salida) != "aws-cli/2.37.9 Python/3.14" {
		t.Fatalf("respuesta = %+v, err = %v", r, err)
	}
	if _, err := d.Lanzar(context.Background(), Peticion{Args: []string{"gcloud", "version"}}); !errors.Is(err, ErrNoEncontrado) {
		t.Errorf("lo no grabado debería ser ErrNoEncontrado, es %v", err)
	}
	if len(d.Pedidas) != 2 || d.Pedidas[1] != "gcloud version" {
		t.Errorf("pedidas = %q", d.Pedidas)
	}
}

func TestConEntornoAñadeVariablesSoloAlProgramaDelProveedor(t *testing.T) {
	var vistas []Peticion
	base := lanzadorFunc(func(p Peticion) { vistas = append(vistas, p) })
	l := ConEntorno{Lanzador: base, Programa: "aws", Entorno: map[string]string{"AWS_EC2_METADATA_DISABLED": "true"}}
	l.Lanzar(context.Background(), Peticion{Args: []string{"aws", "sts", "get-caller-identity"}})
	l.Lanzar(context.Background(), Peticion{Args: []string{"curl", "-s", "x"}})
	if len(vistas[0].Entorno) != 1 || vistas[0].Entorno[0] != "AWS_EC2_METADATA_DISABLED=true" {
		t.Errorf("aws: %+v", vistas[0].Entorno)
	}
	if len(vistas[1].Entorno) != 0 {
		t.Errorf("curl: %+v", vistas[1].Entorno)
	}
}

func TestSistemaPasaElEntorno(t *testing.T) {
	r, err := Sistema{}.Lanzar(context.Background(), Peticion{Args: []string{"sh", "-c", "echo $NUBEIRO_PRUEBA"}, Entorno: []string{"NUBEIRO_PRUEBA=sí"}})
	if err != nil || string(r.Salida) != "sí\n" {
		t.Errorf("salida %q, err %v", r.Salida, err)
	}
}

type lanzadorFunc func(Peticion)

func (f lanzadorFunc) Lanzar(_ context.Context, p Peticion) (Respuesta, error) {
	f(p)
	return Respuesta{}, nil
}
