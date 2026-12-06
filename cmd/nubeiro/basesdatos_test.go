package main

import (
	"strings"
	"testing"
)

func TestPiezasDeBasesDeDatosEnSeco(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.correr("pieza", "rds-crear", "--valor", "bd_nombre=bd-examen", "--valor", "motor=postgres", "--en-seco")
	for _, trozo := range []string{
		"aws rds create-db-instance --db-instance-identifier bd-examen --engine postgres --db-instance-class db.t3.micro --allocated-storage 20 --master-username admin --manage-master-user-password --no-multi-az --backup-retention-period 0 --no-publicly-accessible" + awsAcademy,
		"aws rds wait db-instance-available --db-instance-identifier",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("rds-crear: falta %q en:\n%s%s", trozo, p.sal, p.err)
		}
	}
	// BLINDAJE -> Ninguna contraseña pasa por las órdenes de nubeiro.
	if strings.Contains(p.sal.String(), "--master-user-password ") {
		t.Errorf("la contraseña no va en la orden:\n%s", p.sal)
	}

	p.correr("pieza", "dynamodb-tabla", "--valor", "tabla_nombre=pedidos", "--valor", "con_orden=sí", "--en-seco")
	if !strings.Contains(p.sal.String(), "--attribute-definitions AttributeName=id,AttributeType=S AttributeName=fecha,AttributeType=S --key-schema AttributeName=id,KeyType=HASH AttributeName=fecha,KeyType=RANGE") {
		t.Errorf("dynamodb-tabla:\n%s%s", p.sal, p.err)
	}
	// Un json con llaves y espacios llega entero, como un solo argumento.
	p.correr("pieza", "dynamodb-poner", "--valor", "tabla_nombre=pedidos", "--valor", `dato_json={"id": {"S": "1"}}`, "--en-seco")
	if !strings.Contains(p.sal.String(), `aws dynamodb put-item --table-name pedidos --item '{"id": {"S": "1"}}'`) {
		t.Errorf("dynamodb-poner:\n%s%s", p.sal, p.err)
	}
}

func TestVerTablasYUsuarios(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.responde("aws dynamodb list-tables"+awsAcademy, `{"TableNames":["pedidos","clientes"]}`)
	if codigo := p.correr("ver", "tabla-dynamodb"); codigo != 0 || !strings.Contains(p.sal.String(), "  pedidos    pedidos\n") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// IAM no es de una región, pero la orden lleva la del contexto igual.
	p.responde("aws iam list-users"+awsAcademy, `{"Users":[{"UserName":"mediacouser","CreateDate":"2026-11-01T10:00:00Z"}]}`)
	if codigo := p.correr("ver", "usuario-iam"); codigo != 0 || !strings.Contains(p.sal.String(), "mediacouser") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
}

func TestBuscarUnaBaseDeDatos(t *testing.T) {
	p := nuevaPrueba(t)
	for _, busqueda := range []string{"database", "base de datos", "rds"} {
		p.correr("buscar", busqueda)
		if !strings.Contains(p.sal.String(), "nubeiro pieza rds-crear") {
			t.Errorf("%s:\n%s", busqueda, p.sal)
		}
	}
}
