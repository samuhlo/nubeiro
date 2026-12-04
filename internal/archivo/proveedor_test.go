package archivo

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestLeerProveedoresLeeCadaCarpetaConSuProveedor(t *testing.T) {
	fsys := fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(`proveedor: aws
programa: aws
version_minima: "2.15"
version:
  orden: aws --version
  patron: 'aws-cli/([0-9.]+)'
quien_soy:
  orden: aws sts get-caller-identity
  cuenta: Account
  identidad: Arn
consola: "https://{region}.console.aws.amazon.com/"
`)},
		"aws/recetas/x/receta.yaml": {Data: []byte("receta: x\n")},
		"suelto.txt":                {Data: []byte("no es un proveedor")},
	}

	provs, err := LeerProveedores(fsys)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(provs) != 1 {
		t.Fatalf("esperaba 1 proveedor, hay %d", len(provs))
	}
	p := provs[0]
	if p.Proveedor != "aws" || p.Programa != "aws" || p.VersionMinima != "2.15" {
		t.Errorf("proveedor mal leído: %+v", p)
	}
	if p.Version.Orden != "aws --version" || p.Version.Patron != "aws-cli/([0-9.]+)" {
		t.Errorf("version mal leída: %+v", p.Version)
	}
	if p.QuienSoy.Cuenta != "Account" {
		t.Errorf("quien_soy mal leído: %+v", p.QuienSoy)
	}
}

func TestLeerProveedoresRechazaClavesDesconocidas(t *testing.T) {
	fsys := fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte("proveedor: aws\nprograma: aws\nversio_minima: \"2\"\n")},
	}
	if _, err := LeerProveedores(fsys); err == nil {
		t.Fatal("esperaba error por la clave «versio_minima»")
	}
}

func TestDecodificarExplicaLosErroresEnEspañol(t *testing.T) {
	var p Proveedor
	err := Decodificar([]byte("proveedor: aws\nprogramma: aws\n"), &p)
	if err == nil || err.Error() != "línea 2: clave desconocida «programma»" {
		t.Errorf("error = %v", err)
	}
	var n struct {
		N int `yaml:"n"`
	}
	err = Decodificar([]byte("n: tres\n"), &n)
	if err == nil || err.Error() != "línea 1: «tres» no vale aquí" {
		t.Errorf("error = %v", err)
	}
	err = Decodificar([]byte("a: [1\n"), &n)
	if err == nil || !strings.HasPrefix(err.Error(), "línea 1: ") {
		t.Errorf("error = %v", err)
	}
	if err := Decodificar([]byte(""), &n); err != nil {
		t.Errorf("un archivo vacío no es un error: %v", err)
	}
}
