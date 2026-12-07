package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/samuhlo/nubeiro/internal/marca"
)

// =============================================================================
// [UI] INSTALAR, PASO A PASO
// Con terminal, instalar y actualizar cuentan lo que hacen como el instalador
// de n_ein: el logo, «// 000  INSTALAR» y un paso por línea, con el indicador
// vivo mientras dura y su ✓ al acabar. Se escribe solo hacia delante: el paso
// en curso vive en su línea y se reescribe con \r; el cursor solo sube
// durante la apertura del logo. Sin terminal no hay superficie: salen las
// filas planas, que son contrato.
// =============================================================================

type superficie struct {
	sal io.Writer
	p   marca.Pintor
	// total y hechos llevan la cuenta «2/4» de los pasos.
	total, hechos int
	// plan: nada se hace; cada paso sale con «·» en vez de «✓».
	plan bool
}

// abrir pinta el logo. Con color hace su apertura, una sola vez; mientras
// dura se puede ir haciendo otra cosa (mirar el canal).
func (s *superficie) abrir() {
	fmt.Fprintln(s.sal)
	cuadro := func(t float64) {
		for _, l := range s.p.Lineas(marca.Logo(t)) {
			fmt.Fprintf(s.sal, "\x1b[2K%s\n", strings.TrimRight("  "+l, " "))
		}
	}
	if !s.p.Color {
		for _, l := range s.p.Lineas(marca.Logo(marca.Segundos)) {
			fmt.Fprintln(s.sal, strings.TrimRight("  "+l, " "))
		}
		return
	}
	empieza := time.Now()
	for t := 0.0; t < marca.Segundos; t = time.Since(empieza).Seconds() {
		cuadro(t)
		fmt.Fprintf(s.sal, "\x1b[%dA", marca.Alto)
		time.Sleep(40 * time.Millisecond)
	}
	cuadro(marca.Segundos)
}

// linea escribe una línea suelta, con su sangría.
func (s *superficie) linea(texto string) { fmt.Fprintln(s.sal, strings.TrimRight("  "+texto, " ")) }

func (s *superficie) gris(texto string) string  { return s.p.Tinta(marca.Structure, texto) }
func (s *superficie) claro(texto string) string { return s.p.Tinta(marca.Concrete, texto) }

// titulo es «// 000  INSTALAR», con aire arriba y abajo.
func (s *superficie) titulo(texto string) {
	fmt.Fprintf(s.sal, "\n  %s\n\n", s.p.Titulo(0, texto))
}

// mientras enseña una línea viva («⠂ mirando el canal…») hasta que hace
// termina, y la borra. Sin color no enseña nada: solo espera.
func (s *superficie) mientras(texto string, hace func()) {
	parar := s.vivo(func(t float64) string { return "  " + s.p.Indicador(t) + " " + s.claro(texto) })
	hace()
	parar()
}

// vivo reescribe la línea en curso con lo que dé pinta, hasta que se llame a
// lo que devuelve, que la deja borrada.
func (s *superficie) vivo(pinta func(t float64) string) (parar func()) {
	if !s.p.Color {
		return func() {}
	}
	fin := make(chan struct{})
	var hecho sync.WaitGroup
	hecho.Add(1)
	go func() {
		defer hecho.Done()
		empieza := time.Now()
		tic := time.NewTicker(80 * time.Millisecond)
		defer tic.Stop()
		for {
			fmt.Fprintf(s.sal, "\r\x1b[2K%s", pinta(time.Since(empieza).Seconds()))
			select {
			case <-fin:
				return
			case <-tic.C:
			}
		}
	}()
	return func() {
		close(fin)
		hecho.Wait()
		fmt.Fprint(s.sal, "\r\x1b[2K")
	}
}

// fila es la línea de un paso: su marca, su nombre, la cuenta y el detalle.
// tinta es el color del nombre, que se alinea antes de pintarlo.
func (s *superficie) fila(signo, tinta, nombre, detalle string) string {
	cuenta := fmt.Sprintf("%d/%d", s.hechos+1, s.total)
	return strings.TrimRight(fmt.Sprintf("  %s %s %s  %s", signo, s.p.Tinta(tinta, fmt.Sprintf("%-10s", nombre)), s.gris(cuenta), detalle), " ")
}

// paso hace un paso y deja su línea: el indicador mientras dura, y al acabar
// «✓» con su detalle o «✗» con lo que falló. El fallo se devuelve tal cual:
// quien llama escribe su [ERR].
func (s *superficie) paso(nombre string, hace func() (detalle string, err error)) error {
	parar := s.vivo(func(t float64) string { return s.fila(s.p.Indicador(t), marca.Concrete, nombre, "") })
	detalle, err := hace()
	parar()
	if err != nil {
		fmt.Fprintln(s.sal, s.fila(s.p.Tinta(marca.Yellow, "✗"), marca.Concrete, nombre, s.p.Tinta(marca.Yellow, detalle)))
		return err
	}
	signo := "✓"
	if s.plan {
		signo = "·"
	}
	fmt.Fprintln(s.sal, s.fila(s.gris(signo), marca.Structure, nombre, s.gris(detalle)))
	s.hechos++
	return nil
}
