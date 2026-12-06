package pantalla

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func instalada(n Novedad) *falsa {
	return &falsa{instalado: true, anterior: "0.1.0-alpha.2", novedad: n}
}

func TestSistemaDiceSiHayVersionNuevaYActualizaDesdeDentro(t *testing.T) {
	f := instalada(Novedad{Sabe: true, Hay: true, Version: "0.1.0-alpha.4", Canal: "preview", Texto: "0.1.0-alpha.4 disponible"})
	a := abrir(t, f, "sistema")
	contiene(t, pantalla(a),
		"  ✓ nubeiro           0.1.0-alpha.3 · canal preview · anterior 0.1.0-alpha.2   [~/.local/share/nubeiro]\n",
		"  · actualizaciones   0.1.0-alpha.4 disponible · u para actualizar             [canal preview]\n",
		"  r repetir · u actualizar a 0.1.0-alpha.4 · a volver a 0.1.0-alpha.2 · esc inicio · q salir\n")
	// Al abrir se mira si hace falta; r mira ahora.
	if len(f.miradas) != 2 || f.miradas[0] != LoSabido || f.miradas[1] != SiHaceFalta {
		t.Errorf("miradas: %v", f.miradas)
	}
	tecla(a, "r")
	if f.miradas[len(f.miradas)-1] != Ahora {
		t.Errorf("r no mira ahora: %v", f.miradas)
	}
	tecla(a, "u")
	tecla(a, "a")
	if strings.Join(f.sistema, ",") != "actualizar,volver" {
		t.Errorf("órdenes: %v", f.sistema)
	}
	// Al volver de la terminal, si la versión en uso es otra, nubeiro se
	// vuelve a abrir en ella; si no, sigue donde estaba.
	_, cmd := a.Update(sistemaHecho{})
	if a.Reabrir || cmd == nil {
		t.Errorf("sin cambio de versión no se reabre")
	}
	f.reabrir = true
	_, cmd = a.Update(sistemaHecho{})
	if !a.Reabrir || cmd == nil {
		t.Fatalf("con otra versión en uso tiene que reabrirse")
	}
	if _, sale := cmd().(tea.QuitMsg); !sale {
		t.Errorf("para reabrirse tiene que salir")
	}
}

func TestSistemaAlDiaSinRedYSinInstalador(t *testing.T) {
	a := abrir(t, instalada(Novedad{Sabe: true, Version: "0.1.0-alpha.3", Canal: "preview", Texto: "al día · mirado hoy 10:42"}), "sistema")
	contiene(t, pantalla(a),
		"  ✓ actualizaciones   al día · mirado hoy 10:42",
		"  r repetir · u actualizar nubeiro · a volver a 0.1.0-alpha.2 · esc inicio · q salir\n")
	a = abrir(t, instalada(Novedad{Sabe: true, Canal: "preview", Texto: "no se pudo mirar · sin red"}), "sistema")
	contiene(t, pantalla(a), "  · actualizaciones   no se pudo mirar · sin red", "todo listo")
	// Sin anterior no hay a dónde volver.
	f := instalada(Novedad{})
	f.anterior = ""
	a = abrir(t, f, "sistema")
	contiene(t, pantalla(a), "  · actualizaciones   sin mirar todavía", "  r repetir · u actualizar nubeiro · esc inicio · q salir\n")
	tecla(a, "a")
	if len(f.sistema) != 0 || !strings.Contains(pantalla(a), "no hay ninguna versión anterior guardada") {
		t.Errorf("a sin anterior: %v\n%s", f.sistema, pantalla(a))
	}
	// Un nubeiro que no viene del instalador no tiene nada de esto.
	g := &falsa{}
	a = abrir(t, g, "sistema")
	if p := pantalla(a); strings.Contains(p, "actualizaciones") || strings.Contains(p, "u actualizar") {
		t.Errorf("sin instalador:\n%s", p)
	}
	tecla(a, "u")
	contiene(t, pantalla(a), "este nubeiro no viene del instalador: no se actualiza solo")
}

func TestElInicioAvisaDeLaVersionNueva(t *testing.T) {
	f := instalada(Novedad{Sabe: true, Hay: true, Version: "0.1.0-alpha.4", Canal: "preview", Texto: "0.1.0-alpha.4 disponible"})
	a := abrir(t, f, "inicio")
	contiene(t, pantalla(a), "nubeiro 0.1.0-alpha.4 disponible · s para actualizar", "    s  Sistema       hay 0.1.0-alpha.4")
	// Lo que falta para trabajar va antes que una versión nueva.
	f.falta = "aws"
	a = abrir(t, f, "inicio")
	if p := pantalla(a); !strings.Contains(p, "falta aws cli · s para instalarlo") || strings.Contains(p, "disponible · s para actualizar") {
		t.Errorf("con aws sin instalar:\n%s", p)
	}
	// Al día o sin saber, el inicio no dice nada.
	a = abrir(t, instalada(Novedad{Sabe: true, Version: "0.1.0-alpha.3", Texto: "al día"}), "inicio")
	if p := pantalla(a); strings.Contains(p, "disponible") || !strings.Contains(p, "    s  Sistema       listo") {
		t.Errorf("al día:\n%s", p)
	}
}
