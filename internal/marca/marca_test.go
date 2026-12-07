package marca

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// La apertura la dibujan dos: la página de la propuesta (docs/design/marca)
// y este paquete. testdata/chuvia.txt sale de la primera; aquí tiene que
// salir igual, fotograma a fotograma.
func TestElLogoEsElDeLaPropuesta(t *testing.T) {
	datos, err := os.ReadFile("testdata/chuvia.txt")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, s := range []float64{0.3, 0.7, 1.0, 1.3, 1.6, 1.9, 2.1, 2.3, 2.4} {
		fmt.Fprintf(&b, "t=%v\n%s\n", s, strings.Join(Pintor{}.Lineas(Logo(s)), "\n"))
	}
	if b.String() != string(datos) {
		t.Errorf("el logo no coincide con la propuesta:\n%s", b.String())
	}
}

func TestElLogoQuietoEsElNombreConElPuntoAmarillo(t *testing.T) {
	quieto := Pintor{}.Lineas(Logo(Segundos))
	quiere := []string{
		"",
		"",
		"              █              ▀",
		"█▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄",
		"█   █  █   █  █   █  █▀▀▀▀   █   █      █   █",
		"▀   ▀   ▀▀▀▀  ▀▀▀▀    ▀▀▀   ▀▀▀  ▀       ▀▀▀",
	}
	if strings.Join(quieto, "\n") != strings.Join(quiere, "\n") {
		t.Errorf("logo quieto:\n%s", strings.Join(quieto, "\n"))
	}
	if len(quieto) != Alto || Ancho != 45 {
		t.Errorf("mide %d × %d", Ancho, len(quieto))
	}
	// Quieto ya no cambia, y el único amarillo es el punto de la i.
	if a, b := strings.Join(Pintor{Color: true}.Lineas(Logo(Segundos)), "\n"), strings.Join(Pintor{Color: true}.Lineas(Logo(60)), "\n"); a != b {
		t.Error("el logo sigue cambiando después de la apertura")
	}
	amarillos := 0
	l := Logo(Segundos)
	for _, fila := range l.px {
		for _, c := range fila {
			if c == Yellow {
				amarillos++
			}
		}
	}
	if amarillos != 1 {
		t.Errorf("%d píxeles amarillos, tenía que ser solo el punto de la i", amarillos)
	}
}

func TestSinColorNoHaySecuencias(t *testing.T) {
	p := Pintor{}
	todo := p.Titulo(0, "INSTALAR") + p.Indicador(0.3) + p.Tinta(Yellow, "x") + p.Fuerte("y") + strings.Join(p.Lineas(Logo(1)), "")
	if strings.Contains(todo, "\x1b") {
		t.Errorf("sin color hay secuencias de escape: %q", todo)
	}
	if p.Titulo(0, "INSTALAR") != "// 000  INSTALAR" {
		t.Errorf("título: %q", p.Titulo(0, "INSTALAR"))
	}
	if con := (Pintor{Color: true}).Titulo(0, "INSTALAR"); !strings.Contains(con, "\x1b[38;2;255;202;64m//") {
		t.Errorf("título con color: %q", con)
	}
}
