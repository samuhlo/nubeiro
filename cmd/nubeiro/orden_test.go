package main

import (
	"strings"
	"testing"
)

const crearBD = `aws rds create-db-instance --db-instance-identifier bd --tags [{"Key":"a","Value":"b c"}]`

func TestOrdenLibreSeLanzaSeApuntaYSeLimpia(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde(crearBD+awsAcademy, `{"DBInstance":{"DBInstanceIdentifier":"bd"}}`)
	p.responde("aws rds delete-db-instance --db-instance-identifier bd --skip-final-snapshot"+awsAcademy, "{}")
	args := []string{"orden", "--deshace", "aws rds delete-db-instance --db-instance-identifier bd --skip-final-snapshot", "--si", "--",
		"aws", "rds", "create-db-instance", "--db-instance-identifier", "bd", "--tags", `[{"Key":"a","Value":"b c"}]`}
	if codigo := p.correr(args...); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001\n" +
		"[ok]   aws rds create-db-instance   {\"DBInstance\":{\"DBInstanceIdentifier\":\"bd\"}}\n" +
		"hecha · 1 de 1 · ejecución 0001\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	p.correr("ejecuciones")
	if !strings.Contains(p.sal.String(), "  0001   orden libre   hoy 18:00   hecha · 1 de 1   academy\n") {
		t.Errorf("ejecuciones:\n%s", p.sal)
	}
	if codigo := p.correr("limpiar", "1", "--confirmar", "0001"); codigo != 0 {
		t.Fatalf("limpiar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "delete-db-instance --db-instance-identifier bd --skip-final-snapshot") != 1 {
		t.Errorf("no se deshizo: %v", p.doble.Pedidas)
	}
}

func TestOrdenLibreEnSecoYSinDeshace(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("orden", "--en-seco", "--", "aws", "rds", "describe-db-instances"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "    1  aws rds describe-db-instances\n       $ aws rds describe-db-instances"+awsAcademy+"\n") {
		t.Errorf("en seco:\n%s", p.sal)
	}
	if cuantasPedidas(p.doble, "rds") != 0 {
		t.Error("en seco no se lanza")
	}
}

func TestOrdenLibreDentroDeUnEncargo(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde("aws rds describe-db-instances"+awsAcademy, `{"DBInstances":[]}`)
	p.correr("encargo", "abrir", "bd")
	if codigo := p.correr("orden", "--si", "--", "aws", "rds", "describe-db-instances"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("encargo", "ver")
	if !strings.Contains(p.sal.String(), "  0001   orden libre   ") {
		t.Errorf("ver:\n%s", p.sal)
	}
	// Una orden libre no trae comprobaciones: el encargo lo dice y no falla.
	if codigo := p.correr("encargo", "comprobar"); codigo != 0 || !strings.Contains(p.sal.String(), "[--]   ejecución 0001   orden libre · no trae comprobaciones") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// Con --json no sale nada que no sea json, y cada ejecución dice cuál es.
	if codigo := p.correr("encargo", "comprobar", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if l := laDe(t, lineasJSON(t, p.sal.String()), "ejecucion", "numero", "0001"); l["comprobaciones"] != false || l["titulo"] != "orden libre" {
		t.Errorf("encargo comprobar --json: %v", l)
	}
	p.correr("encargo", "guion")
	if !strings.Contains(p.sal.String(), "aws rds describe-db-instances"+awsAcademy) {
		t.Errorf("guion:\n%s", p.sal)
	}
}

func TestOrdenLibreSoloLanzaElProgramaDeLaNube(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	casos := []struct {
		args []string
		want string
	}{
		{[]string{"orden", "--si", "--", "rm", "-rf", "/"}, "[ERR] :: ORDEN_NO_VALE :: programa: rm · reason: aquí solo se lanzan órdenes de aws"},
		{[]string{"orden", "--si"}, "[ERR] :: FALTA_ORDEN :: reason: di qué orden, tras «--»: nubeiro orden [--deshace \"aws …\"] -- aws <servicio> <operación> …"},
		{[]string{"orden", "--deshace", "rm x", "--", "aws", "s3", "ls"}, "[ERR] :: ORDEN_NO_VALE :: programa: rm · reason: aquí solo se lanzan órdenes de aws"},
	}
	for _, c := range casos {
		if codigo := p.correr(c.args...); codigo != 2 || strings.TrimSpace(p.err.String()) != c.want {
			t.Errorf("%v: código %d\n%s\nquiero:\n%s", c.args, codigo, p.err, c.want)
		}
	}
	if len(p.doble.Pedidas) != 0 && cuantasPedidas(p.doble, "rm") != 0 {
		t.Errorf("se lanzó algo: %v", p.doble.Pedidas)
	}
}
