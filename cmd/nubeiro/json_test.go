package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// lineasJSON lee la salida como una línea JSON por cosa; falla si alguna
// línea no lo es (con --json no sale nada más).
func lineasJSON(t *testing.T, salida string) []map[string]any {
	t.Helper()
	var ls []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(salida), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("línea que no es json: %q", l)
		}
		ls = append(ls, m)
	}
	return ls
}

// laDe busca la línea de un tipo con ese dato en una clave.
func laDe(t *testing.T, ls []map[string]any, tipo, clave, dato string) map[string]any {
	t.Helper()
	for _, l := range ls {
		if l["tipo"] == tipo && l[clave] == dato {
			return l
		}
	}
	t.Fatalf("no hay ninguna línea %s con %s=%s en %v", tipo, clave, dato, ls)
	return nil
}

func TestRecetasEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("recetas", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	r := laDe(t, lineasJSON(t, p.sal.String()), "receta", "nombre", "red")
	want := map[string]any{
		"tipo": "receta", "nombre": "red", "titulo": "red de prueba", "grupo": "redes", "modulo": "MP5163",
		"origen": "MP5163 · prueba", "fuente": "propia", "servicios": []any{},
		"variantes": []any{map[string]any{"nombre": "lab", "describe": "el lab"}},
	}
	if !reflect.DeepEqual(r, want) {
		t.Errorf("receta:\n%v\nquiero:\n%v", r, want)
	}
	// Las de serie traen sus servicios y qué montan.
	s := laDe(t, lineasJSON(t, p.sal.String()), "receta", "nombre", "servidor-web")
	if !reflect.DeepEqual(s["servicios"], []any{"EC2"}) || !strings.Contains(s["describe"].(string), "Apache") {
		t.Errorf("servidor-web: %v", s)
	}
}

func TestPiezasEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("piezas", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	pz := laDe(t, lineasJSON(t, p.sal.String()), "pieza", "nombre", "volumen-ampliar")
	if pz["sobre"] != "volumen" || pz["fuente"] != "serie" || pz["titulo"] == "" || !reflect.DeepEqual(pz["servicios"], []any{"EC2"}) {
		t.Errorf("pieza: %v", pz)
	}
}

func TestVerEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conExplorar(t, p)
	if codigo := p.correr("ver", "vpc", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ls := lineasJSON(t, p.sal.String())
	want := map[string]any{"tipo": "recurso", "recurso": "vpc", "id": "vpc-1", "nombre": "cloud-samu",
		"columnas": map[string]any{"cidr": "10.0.0.0/16", "por defecto": "false"}}
	if len(ls) != 2 || !reflect.DeepEqual(ls[0], want) {
		t.Errorf("lista:\n%v\nquiero primero:\n%v", ls, want)
	}

	if codigo := p.correr("ver", "vpc", "vpc-1", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ls = lineasJSON(t, p.sal.String())
	if len(ls) != 1 {
		t.Fatalf("un recurso es una línea: %v", ls)
	}
	d := ls[0]
	if d["tipo"] != "recurso" || d["id"] != "vpc-1" || d["nombre"] != "cloud-samu" ||
		d["consola"] != "https://us-east-1.console.aws.amazon.com/vpcconsole/home?region=us-east-1#VpcDetails:VpcId=vpc-1" {
		t.Errorf("recurso: %v", d)
	}
	if !reflect.DeepEqual(d["campos"].([]any)[0], map[string]any{"titulo": "cidr", "valor": "10.0.0.0/16"}) {
		t.Errorf("campos: %v", d["campos"])
	}
	wantRel := map[string]any{"titulo": "subredes", "recurso": "subred",
		"elementos": []any{map[string]any{"id": "subnet-1", "nombre": "cloud-publica"}}}
	if !reflect.DeepEqual(d["relacionados"].([]any)[0], wantRel) {
		t.Errorf("relacionados: %v", d["relacionados"])
	}
}

func TestEjecucionesEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si")
	if codigo := p.correr("ejecuciones", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := map[string]any{"tipo": "ejecucion", "numero": "0001", "receta": "red", "titulo": "red de prueba",
		"estado": "hecha", "hechos": float64(2), "pasos": float64(2), "contexto": "academy", "region": "us-east-1",
		"inicio": "2026-12-04T18:00:00Z"}
	if ls := lineasJSON(t, p.sal.String()); len(ls) != 1 || !reflect.DeepEqual(ls[0], want) {
		t.Errorf("ejecuciones:\n%v\nquiero:\n%v", ls, want)
	}
}

func TestComprobarEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaComprobar(t, p)
	if codigo := p.correr("comprobar", "web", "--json"); codigo != 1 {
		t.Errorf("hay una que no cumple: código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := []map[string]any{
		{"tipo": "comprobacion", "estado": "bien", "titulo": "vpc", "detalle": "vpc-0a1b2c3d", "id": "vpc-0a1b2c3d", "paso": "vpc"},
		{"tipo": "comprobacion", "estado": "bien", "titulo": "la vpc tiene su cidr", "detalle": "10.0.0.0/16"},
		{"tipo": "comprobacion", "estado": "mal", "titulo": "la web responde", "detalle": "no contiene «hola»"},
		{"tipo": "comprobacion", "estado": "a mano", "titulo": "ssh", "detalle": "entra por ssh"},
		{"tipo": "fin", "bien": float64(2), "mal": float64(1), "a_mano": float64(1), "no_se_puede": float64(0)},
	}
	if ls := lineasJSON(t, p.sal.String()); !reflect.DeepEqual(ls, want) {
		t.Errorf("comprobar:\n%v\nquiero:\n%v", ls, want)
	}
}

func TestEnSecoEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "red", "--variante", "lab", "--en-seco", "--json"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := []map[string]any{
		{"tipo": "plan", "numero": float64(1), "paso": "vpc", "titulo": "vpc", "hace": true,
			"explica": "Una VPC es tu red privada dentro de AWS.",
			"ordenes": []any{
				"aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu" + awsAcademy,
				"aws ec2 create-vpc --cidr-block 10.0.0.0/16" + awsAcademy,
			}},
		{"tipo": "plan", "numero": float64(2), "paso": "maquina", "titulo": "máquina", "hace": true,
			"ordenes": []any{"aws ec2 run-instances --instance-type t3.micro --subnet '<vpc_id>'" + awsAcademy}},
		{"tipo": "fin", "estado": "en seco", "receta": "red", "contexto": "academy", "region": "us-east-1", "pasos": float64(2)},
	}
	if ls := lineasJSON(t, p.sal.String()); !reflect.DeepEqual(ls, want) {
		t.Errorf("en seco:\n%v\nquiero:\n%v", ls, want)
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Ejecuciones, "0001")); !os.IsNotExist(err) {
		t.Error("en seco no hay ejecución")
	}
}

// --json es de lo que lee o ejecuta; borrar cosas no lo admite.
func TestLimpiarNoAdmiteJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("limpiar", "1", "--json"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestPiezasYEjecucionesConUnaOpcionQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	for _, orden := range []string{"piezas", "ejecuciones"} {
		if codigo := p.correr(orden, "--nada"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE") {
			t.Errorf("%s: código %d, %s", orden, codigo, p.err)
		}
	}
}
