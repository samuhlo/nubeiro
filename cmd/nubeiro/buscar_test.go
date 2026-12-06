package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestBuscarConLasPalabrasDeAWS(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("buscar", "target", "group"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, re := range []string{
		`nubeiro · buscar · target group\n`,
		`(?m)^  recetas\n(  .+\n)*  web-balanceada +web balanceada +nubeiro receta web-balanceada$`,
		`(?m)^  acciones\n(  .+\n)*  grupo-destino-crear +.+ +nubeiro pieza grupo-destino-crear$`,
		`(?m)^  tipos de recurso\n(  .+\n)*  grupo-destino +grupo de destino +nubeiro ver grupo-destino$`,
	} {
		if !coincideRE(re, p.sal.String()) {
			t.Errorf("falta %s en:\n%s", re, p.sal)
		}
	}
	// Lo que no tiene que ver no sale.
	if strings.Contains(p.sal.String(), "bucket-crear") {
		t.Errorf("sobra bucket-crear:\n%s", p.sal)
	}
}

func TestBuscarSinTildesYEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	for busqueda, pieza := range map[string]string{
		"launch template": "plantilla-crear",
		"maquina":         "maquina-crear", // el catálogo dice «máquina»
		"MÁQUINA":         "maquina-crear",
		"key pair":        "par-claves-crear",
		"disco":           "disco-montar",
	} {
		if codigo := p.correr("buscar", busqueda, "--json"); codigo != 0 {
			t.Fatalf("%s: código %d\n%s%s", busqueda, codigo, p.sal, p.err)
		}
		l := laDe(t, lineasJSON(t, p.sal.String()), "pieza", "nombre", pieza)
		if l["lanzar"] != "nubeiro pieza "+pieza || l["titulo"] == "" {
			t.Errorf("%s: %v", busqueda, l)
		}
	}
}

func TestBuscarLoQueNoHay(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("buscar", "zzzz"); codigo != 0 || p.sal.String() != "nubeiro · buscar · zzzz\n  nada: ni recetas, ni acciones, ni tipos de recurso; para una orden suelta, «nubeiro orden -- aws …»\n" {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("buscar"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: FALTA_TEXTO") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func coincideRE(patron, texto string) bool { return regexp.MustCompile(patron).MatchString(texto) }
