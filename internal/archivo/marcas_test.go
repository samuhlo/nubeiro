package archivo

import (
	"reflect"
	"testing"
)

func TestMarcas(t *testing.T) {
	ms, err := Marcas("aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc} --x {perfil.alumno}-{patron:subred:Publica}")
	if err != nil {
		t.Fatal(err)
	}
	want := []Marca{
		{Texto: "vpc_cidr", Nombre: "vpc_cidr"},
		{Texto: "etiquetas:vpc", Clase: "etiquetas", Nombre: "vpc"},
		{Texto: "perfil.alumno", Nombre: "perfil", Campo: "alumno"},
		{Texto: "patron:subred:Publica", Clase: "patron", Nombre: "subred", Papel: "Publica"},
	}
	if !reflect.DeepEqual(ms, want) {
		t.Errorf("marcas = %+v", ms)
	}
}

func TestMarcasConLlavesSueltas(t *testing.T) {
	for _, texto := range []string{"aws x {vpc", "aws x vpc}", "aws {a{b}}", "aws {}"} {
		if _, err := Marcas(texto); err == nil {
			t.Errorf("%q: esperaba error", texto)
		}
	}
}
