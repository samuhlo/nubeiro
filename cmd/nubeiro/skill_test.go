package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestSkillSaleConSuFichaValida(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("skill"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	partes := strings.SplitN(p.sal.String(), "---\n", 3)
	if len(partes) != 3 || partes[0] != "" {
		t.Fatalf("la skill empieza por su ficha entre «---»:\n%.200s", p.sal)
	}
	var ficha map[string]string
	if err := yaml.Unmarshal([]byte(partes[1]), &ficha); err != nil {
		t.Fatalf("la ficha no es yaml: %v", err)
	}
	if ficha["name"] != "nubeiro" || !strings.Contains(ficha["description"], "enunciado") || len(ficha) != 2 {
		t.Errorf("ficha: %v", ficha)
	}
}

func TestSkillEnUnaCarpeta(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("skill")
	texto := p.sal.String()
	dir := t.TempDir()
	if codigo := p.correr("skill", "--en", dir); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ruta := filepath.Join(dir, "nubeiro", "SKILL.md")
	if p.sal.String() != "skill: "+ruta+"\n" {
		t.Errorf("salida: %q", p.sal)
	}
	if b, err := os.ReadFile(ruta); err != nil || string(b) != texto {
		t.Errorf("no es la misma skill: %v", err)
	}
	if codigo := p.correr("skill", "--nada"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

// GUARD -> La skill es lo que un agente sabe de nubeiro: una orden o una
// opción que ya no existe lo manda a un fallo. Cada «`nubeiro <orden>» que
// nombra se reparte, y cada «--opción» sale en la ayuda.
func TestLaSkillSoloNombraOrdenesYOpcionesQueExisten(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("skill")
	skill := p.sal.String()
	p.correr("ayuda")
	ayuda := p.sal.String()

	ordenes := map[string]bool{}
	for _, m := range regexp.MustCompile("`nubeiro ([a-z]+)").FindAllStringSubmatch(skill, -1) {
		ordenes[m[1]] = true
	}
	if len(ordenes) < 8 {
		t.Fatalf("la skill nombra pocas órdenes: %v", ordenes)
	}
	for o := range ordenes {
		if !regexp.MustCompile(`(?m)^  nubeiro ` + o + `\b`).MatchString(ayuda) {
			t.Errorf("la skill nombra «nubeiro %s», que no está en la ayuda", o)
		}
		p.correr(o, "--opcion-que-no-existe")
		// Una suborden que no existe («encargo --x») también es una orden
		// desconocida, pero dice cuál: aquí solo cuenta la de arriba.
		if strings.Contains(p.err.String(), "ORDEN_DESCONOCIDA :: orden: "+o+" ·") {
			t.Errorf("la skill nombra «nubeiro %s», que no se reparte", o)
		}
	}
	for _, m := range regexp.MustCompile("--[a-z][a-z-]+").FindAllString(skill, -1) {
		if !strings.Contains(ayuda, m) {
			t.Errorf("la skill nombra «%s», que no está en la ayuda", m)
		}
	}
	for _, sub := range regexp.MustCompile("nubeiro receta (leer|hoja|guion|editar|nueva|comprobar)").FindAllString(skill, -1) {
		if !strings.Contains(ayuda, sub) {
			t.Errorf("la skill nombra «%s», que no está en la ayuda", sub)
		}
	}
}

// Con --json, el arreglo de un fallo va en la línea de fin: un agente lo lee
// de ahí para seguir.
func TestElArregloDeUnFalloSaleEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.falla("aws ec2 run-instances --instance-type t3.large --subnet vpc-0a1b2c3d"+awsAcademy, 254,
		"An error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--valor", "tipo=t3.large", "--si", "--json"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ls := lineasJSON(t, p.sal.String())
	fin := ls[len(ls)-1]
	want := map[string]any{"cambia": "tipo", "dice": "este lab no deja usar ese tipo", "sigue": "nubeiro seguir 0001 --valor tipo=…"}
	if fin["tipo"] != "fin" || fin["estado"] != "a medias" || fin["paso"] != "maquina" || !reflect.DeepEqual(fin["arreglo"], want) {
		t.Errorf("fin: %v", fin)
	}
}
