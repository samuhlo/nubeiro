package marca

import "math"

// =============================================================================
// [UI] LOGO · CHUVIA
// Una nube cruza la pantalla y llueve el nombre: cada píxel cae a su sitio.
// La última gota, la única amarilla, es el punto de la i. Se ve una vez, al
// abrir; después el logo queda quieto, sin nube.
// =============================================================================

const (
	// Segundos es lo que dura la apertura; desde ahí el logo no cambia.
	Segundos = 2.4

	huecoLetras = 2
	altoLogo    = 12 // píxeles: cuatro de nube y ocho de letras
	filaLetras  = 4  // la fila de píxeles donde empiezan las letras
	largoNube   = 26
	cruceNube   = 1.9 // lo que tarda la nube en cruzar
)

// Ancho y Alto son lo que ocupa el logo en celdas.
var (
	Ancho = func() int { _, total := sitios(huecoLetras); return total }()
	Alto  = altoLogo / 2
)

// redondea como lo hace la fuente del diseño: la mitad, hacia arriba.
func redondea(x float64) int { return int(math.Floor(x + 0.5)) }

// Logo es el logo en el instante t, en segundos desde que se abre.
func Logo(t float64) Lienzo {
	donde, total := sitios(huecoLetras)
	l := nuevoLienzo(total, altoLogo)
	if t < Segundos {
		nube(l, t, total)
	}
	// pasa es cuándo tiene la nube su centro sobre una columna.
	pasa := func(x int) float64 { return cruceNube * (float64(x) + largoNube/2) / float64(total+largoNube) }
	for _, s := range donde {
		cadaPixel(s, func(x, fila int) {
			y := filaLetras + fila
			if s.letra == 'i' && fila == 0 {
				// La última gota: cae sola cuando la nube ya se fue.
				cae := (t - 1.95) * 16
				switch {
				case t >= Segundos || cae >= float64(y):
					l.pon(x, y, Yellow)
				case cae >= 0:
					l.pon(x, int(cae), Yellow)
				}
				return
			}
			sale := pasa(x) + azar(x, fila, 3)*0.25
			cae := filaLetras + (t-sale)*28
			switch {
			case t >= Segundos || cae >= float64(y):
				l.pon(x, y, Concrete)
			case t >= sale:
				l.pon(x, int(cae), Structure)
			}
		})
	}
	return l
}

// nube dibuja la nube en su sitio del instante t: entra por la izquierda y
// sale por la derecha, con el lomo ondulado y las puntas afinadas.
func nube(l Lienzo, t float64, total int) {
	centro := -largoNube/2 + float64(total+largoNube)*math.Min(t/cruceNube, 1)
	izquierda := redondea(centro - largoNube/2)
	for u := 0; u < largoNube; u++ {
		alto := 2 + redondea(math.Sin(float64(u)*0.55)+0.7*math.Sin(float64(u)*0.23+1.3))
		alto = max(1, min(4, alto, min(u, largoNube-1-u)+1))
		for k := 0; k < alto; k++ {
			l.pon(izquierda+u, 3-k, Structure)
		}
	}
}

// gota son los pasos del indicador de trabajo: una gota que cae.
var gota = []string{"⠁", "⠂", "⠄", "⡀"}

// Indicador es la marca de «trabajando» en el instante t: una gota que cae,
// en amarillo.
func (p Pintor) Indicador(t float64) string {
	return p.Tinta(Yellow, gota[int(t*9)%len(gota)])
}
