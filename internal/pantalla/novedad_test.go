package pantalla

import (
	"slices"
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
		"  r repetir · u actualizar a 0.1.0-alpha.4 · n novedades · a volver a 0.1.0-alpha.2 · esc inicio · q salir\n")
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
	contiene(t, pantalla(a), "▲ nueva versión 0.1.0-alpha.4 · u actualizar · n novedades\n", "    s  Sistema       hay 0.1.0-alpha.4")
	// Se atiende desde el inicio: n enseña las notas y u actualiza.
	tecla(a, "n")
	tecla(a, "u")
	if !slices.Equal(f.sistema, []string{"novedades", "actualizar"}) {
		t.Errorf("lanzado desde el inicio: %v", f.sistema)
	}
	// Si al volver la versión en uso es otra, se sale para abrir la nueva.
	f.reabrir = true
	if _, cmd := a.Update(sistemaHecho{}); cmd == nil || !a.Reabrir {
		t.Error("tras actualizar desde el inicio no se reabre")
	}
	// Lo que falta para trabajar y la versión nueva son dos avisos: salen los dos.
	f.falta = "aws"
	a = abrir(t, f, "inicio")
	contiene(t, pantalla(a), "falta aws cli · s para instalarlo", "▲ nueva versión 0.1.0-alpha.4 · u actualizar · n novedades")
	// En una terminal alta, con logo, el aviso va centrado bajo el contexto.
	f.falta = ""
	a = abrir(t, f, "inicio")
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
	contiene(t, pantalla(a), "el que lleva las nubes", "\n           ▲ nueva versión 0.1.0-alpha.4 · u actualizar · n novedades\n")
	// Al día o sin saber, el inicio no dice nada, y u y n no lanzan nada.
	g := instalada(Novedad{Sabe: true, Version: "0.1.0-alpha.3", Texto: "al día"})
	a = abrir(t, g, "inicio")
	if p := pantalla(a); strings.Contains(p, "nueva versión") || !strings.Contains(p, "    s  Sistema       listo") {
		t.Errorf("al día:\n%s", p)
	}
	tecla(a, "u")
	tecla(a, "n")
	if len(g.sistema) != 0 {
		t.Errorf("al día se lanzó %v", g.sistema)
	}
}

func TestElAvisoDeVersionParpadeaDosVecesYSeQueda(t *testing.T) {
	f := instalada(Novedad{Sabe: true, Hay: true, Version: "0.1.0-alpha.4", Canal: "preview", Texto: "0.1.0-alpha.4 disponible"})
	a, err := Nueva(f, "inicio")
	if err != nil {
		t.Fatal(err)
	}
	a.Tic = ticYa
	_, cmd := a.Update(a.Init()())
	_, cmd = a.Update(cmd())
	lineas := strings.Count(pantalla(a), "\n")
	for i, quiere := range []bool{true, false, true, false, true} {
		p := pantalla(a)
		if visto := strings.Contains(p, "▲ nueva versión"); visto != quiere {
			t.Errorf("tic %d: visto %v, quiere %v", i, visto, quiere)
		}
		// Apagado deja su hueco: el menú no se mueve.
		if n := strings.Count(p, "\n"); n != lineas {
			t.Errorf("tic %d: %d líneas, antes %d", i, n, lineas)
		}
		if i < 4 {
			if cmd == nil {
				t.Fatalf("tic %d: el parpadeo se paró antes de tiempo", i)
			}
			_, cmd = a.Update(cmd())
		}
	}
	if cmd != nil {
		t.Error("el aviso sigue parpadeando: tenía que quedarse")
	}
	// Parpadea una vez por sesión: al volver al inicio está ya quieto.
	a.Update(teclaDe("s"))
	_, cmd = a.Update(teclaDe("esc"))
	_, cmd = a.Update(cmd())
	if _, cmd = a.Update(cmd()); cmd != nil {
		t.Error("al volver al inicio el aviso parpadea otra vez")
	}
	contiene(t, pantalla(a), "▲ nueva versión 0.1.0-alpha.4")
}

func TestSistemaEnsenaLasNovedades(t *testing.T) {
	f := instalada(Novedad{Sabe: true, Hay: true, Version: "0.1.0-alpha.4", Canal: "preview", Texto: "0.1.0-alpha.4 disponible"})
	a := abrir(t, f, "sistema")
	contiene(t, pantalla(a), "u actualizar a 0.1.0-alpha.4 · n novedades")
	tecla(a, "n")
	if !slices.Equal(f.sistema, []string{"novedades"}) {
		t.Errorf("n en sistema: %v", f.sistema)
	}
	g := instalada(Novedad{Sabe: true, Version: "0.1.0-alpha.3", Texto: "al día"})
	a = abrir(t, g, "sistema")
	tecla(a, "n")
	if len(g.sistema) != 0 || !strings.Contains(pantalla(a), "no hay ninguna versión nueva") {
		t.Errorf("n al día: %v\n%s", g.sistema, pantalla(a))
	}
}
