package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const enunciadoRed = `ENCARGO
01 Crea una red llamada red-examen con el rango 10.9.0.0/16.
02 Ponle un nat gateway llamado nat-examen.
03 Entra en la máquina y deja un fichero hola.txt.
`

func conEnunciado(t *testing.T, p *prueba, respuestas ...string) string {
	t.Helper()
	conReceta(t, p)
	conAgente(t, p)
	for _, r := range respuestas {
		p.doble.Secuencias = map[string][]orden.Respuesta{lineaAgente: append(p.doble.Secuencias[lineaAgente], orden.Respuesta{Salida: []byte(r)})}
	}
	ruta := filepath.Join(t.TempDir(), "examen.txt")
	os.WriteFile(ruta, []byte(enunciadoRed), 0o600)
	return ruta
}

const eligeRed = `RECETA: red
VARIANTE: ninguna
REQUISITOS:
- 01 red red-examen => receta
- 02 nat gateway => receta
- 03 fichero dentro de la máquina => dentro de la máquina
`

func TestEnunciadoEligeRecetaYEscribeLaHoja(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, eligeRed, "Aquí va:\n```yaml\nvpc_nombre: red-examen\nvpc_cidr: 10.9.0.0/16\nnat: sí\nnat_nombre: nat-examen\n```\n")
	hoja := filepath.Join(t.TempDir(), "examen.hoja.yaml")
	if codigo := p.correr("enunciado", ruta, "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · enunciado · examen.txt\n" +
		"[ok]   receta   red · red de prueba\n" +
		"requisitos\n" +
		"  01 red red-examen                  receta\n" +
		"  02 nat gateway                     receta\n" +
		"  03 fichero dentro de la máquina    dentro de la máquina\n" +
		"[ok]   hoja     " + hoja + " · 4 valores del enunciado\n" +
		"mírala y cámbiala; después, en seco: nubeiro receta red --hoja " + hoja + " --en-seco\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	// La hoja vale tal cual para la receta.
	if codigo := p.correr("receta", "red", "--hoja", hoja, "--en-seco"); codigo != 0 {
		t.Fatalf("la hoja no vale: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "Values=red-examen") || !strings.Contains(p.sal.String(), "--cidr-block 10.9.0.0/16") {
		t.Errorf("en seco:\n%s", p.sal)
	}
	// Nada se ha lanzado en la nube.
	if cuantasPedidas(p.doble, "create-vpc") != 0 {
		t.Error("enunciado no lanza nada")
	}
}

func TestEnunciadoLeMandaAlAgenteElEnunciadoYLaHoja(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, eligeRed, "```yaml\nvpc_nombre: red-examen\n```")
	p.correr("enunciado", ruta, "-o", filepath.Join(t.TempDir(), "h.yaml"))
	// La segunda petición (la última) lleva el enunciado y la hoja de la
	// receta elegida, con qué es cada valor.
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{"Ponle un nat gateway llamado nat-examen", "nat: no # nat gateway [receta]", "nat_nombre: ng-samu # nat · nombre [receta] · solo si nat"} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente:\n%s", trozo, pedido)
		}
	}
}

func TestEnunciadoCorrigeUnaVezLoQueNoVale(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, eligeRed,
		"```yaml\nvpc_nombre: red-examen\nvpc_cidr: 10.9.0.5/16\nno_existe: x\n```",
		"```yaml\nvpc_nombre: red-examen\nvpc_cidr: 10.9.0.0/16\n```")
	hoja := filepath.Join(t.TempDir(), "h.yaml")
	if codigo := p.correr("enunciado", ruta, "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "· 2 valores del enunciado\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	// Al corregir se le dice qué no valía.
	if pedido := p.doble.Entradas[lineaAgente]; !strings.Contains(pedido, "no_existe") || !strings.Contains(pedido, "10.9.0.5/16") {
		t.Errorf("la corrección no dice qué falló:\n%s", pedido)
	}
}

func TestEnunciadoSiSigueSinValerLoDejaFueraYLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	mala := "```yaml\nvpc_nombre: red-examen\nvpc_cidr: nada\n```"
	ruta := conEnunciado(t, p, eligeRed, mala, mala)
	hoja := filepath.Join(t.TempDir(), "h.yaml")
	if codigo := p.correr("enunciado", ruta, "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[--]   vpc_cidr   nada · no vale y se queda fuera:") || !strings.Contains(p.sal.String(), "· 1 valor del enunciado\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	b, _ := os.ReadFile(hoja)
	if strings.Contains(string(b), "vpc_cidr") || !strings.Contains(string(b), "vpc_nombre: red-examen") {
		t.Errorf("hoja:\n%s", b)
	}
}

func TestEnunciadoSinRecetaQueSirva(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, "RECETA: ninguna\nVARIANTE: ninguna\nREQUISITOS:\n- 01 base de datos rds => orden libre\n")
	if codigo := p.correr("enunciado", ruta); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{"[--]   receta   ninguna cubre este enunciado: se hace con piezas y órdenes libres\n", "  01 base de datos rds    orden libre\n"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestEnunciadoConLaRecetaDichaSoloPideLaHoja(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, "```yaml\nvpc_nombre: red-examen\n```")
	hoja := filepath.Join(t.TempDir(), "h.yaml")
	if codigo := p.correr("enunciado", ruta, "--receta", "red", "--variante", "lab", "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if n := cuantasPedidas(p.doble, "mi-agente"); n != 1 {
		t.Errorf("peticiones al agente: %d", n)
	}
	if !strings.Contains(p.sal.String(), "nubeiro receta red --variante lab --hoja "+hoja+" --en-seco") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestEnunciadoQueNoSeLee(t *testing.T) {
	p := nuevaPrueba(t)
	conEnunciado(t, p)
	if codigo := p.correr("enunciado", "/no/hay.txt"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: ENUNCIADO_NO_SE_LEE") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("enunciado"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: FALTA_ENUNCIADO") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

// GUARD -> Visto en el lab: el reparto se hacía antes de ver la hoja y mandaba
// a «pieza vpc-crear» lo que la receta montaba con «vpc_nueva: sí».
func TestEnunciadoRehaceElRepartoConLaHojaDelante(t *testing.T) {
	p := nuevaPrueba(t)
	antes := "RECETA: red\nVARIANTE: ninguna\nREQUISITOS:\n- 01 red red-examen => receta\n- 02 nat gateway => pieza nat-crear\n- 03 fichero dentro de la máquina => dentro de la máquina\n"
	despues := "```yaml\nvpc_nombre: red-examen\nnat: sí\nnat_nombre: nat-examen\n```\nREQUISITOS:\n- 01 red red-examen => receta\n- 02 nat gateway => receta\n- 03 fichero dentro de la máquina => dentro de la máquina\n"
	ruta := conEnunciado(t, p, antes, despues)
	hoja := filepath.Join(t.TempDir(), "examen.hoja.yaml")
	if codigo := p.correr("enunciado", ruta, "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "  02 nat gateway                     receta\n") || strings.Contains(p.sal.String(), "nat-crear") {
		t.Errorf("el reparto no se rehízo:\n%s", p.sal)
	}
	if !strings.Contains(p.sal.String(), "3 valores del enunciado") {
		t.Errorf("la hoja no salió del bloque:\n%s", p.sal)
	}
	// A la segunda petición le llega el primer reparto, para corregirlo.
	if pedido := p.doble.Entradas[lineaAgente]; !strings.Contains(pedido, "- 02 nat gateway => pieza nat-crear") || !strings.Contains(pedido, "REQUISITOS:") {
		t.Errorf("la segunda petición no lleva el reparto:\n%s", pedido)
	}
}

// Sin bloque de código, lo de después de «REQUISITOS:» no es de la hoja.
func TestEnunciadoRepartoTrasUnaHojaSinBloque(t *testing.T) {
	p := nuevaPrueba(t)
	ruta := conEnunciado(t, p, eligeRed, "vpc_nombre: red-examen\nREQUISITOS:\n- 01 red red-examen => receta\n- 02 nat gateway => a mano\n- 03 fichero dentro de la máquina => dentro de la máquina\n")
	hoja := filepath.Join(t.TempDir(), "examen.hoja.yaml")
	if codigo := p.correr("enunciado", ruta, "-o", hoja); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "1 valor del enunciado") || !strings.Contains(p.sal.String(), "  02 nat gateway                     a mano\n") || strings.Contains(p.sal.String(), "no vale") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
