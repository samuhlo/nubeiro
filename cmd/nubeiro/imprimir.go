package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
)

// =============================================================================
// [UI] EJECUCIÓN EN MODO PLANO
// Pinta lo que va pasando, una línea por tramo: «[ok]   vpc   vpc-0a1b2c3d».
// Las órdenes (--ordenes) y el porqué (--explica) van debajo de su línea; con
// --json, cada evento es una línea JSON y no hay nada más.
// =============================================================================

type impresora struct {
	sal      io.Writer
	ancho    int
	ordenes  bool
	explica  bool
	json     bool
	titulos  map[string]string // título de cada paso
	explicas map[string]string
	dichos   map[string]bool // pasos cuyo porqué ya se ha dicho
	colas    map[string][]string
}

func nuevaImpresora(sal io.Writer, pasos []archivo.Paso, ordenes, explica, comoJSON bool) *impresora {
	im := &impresora{sal: sal, ordenes: ordenes, explica: explica, json: comoJSON,
		titulos: map[string]string{}, explicas: map[string]string{}, dichos: map[string]bool{}, colas: map[string][]string{}}
	for _, p := range pasos {
		t := p.Titulo
		if t == "" {
			t = p.ID
		}
		im.titulos[p.ID], im.explicas[p.ID] = t, p.Explica
		im.ancho = max(im.ancho, utf8.RuneCountInString(t))
	}
	return im
}

// titulo es el del paso y, si el tramo es parte de él, cuál: «reglas · 2»,
// «nat gateway · ip elástica».
func (im *impresora) titulo(e ejecucion.Evento) string {
	t := im.titulos[e.Paso]
	if t == "" {
		t = e.Titulo
	}
	if e.Tramo == "" {
		return t
	}
	for _, parte := range strings.Split(e.Tramo, "/") {
		if n, err := strconv.Atoi(parte); err == nil {
			t += " · " + strconv.Itoa(n+1)
		} else {
			t += " · " + e.Titulo
		}
	}
	return t
}

func (im *impresora) linea(marca, titulo, texto string) {
	// MOTIVO -> Lo que dice una orden lanzada dentro de una máquina trae
	// varias líneas: la primera va en la fila y el resto debajo, sangrado
	// como las órdenes, para que cada línea de la salida siga siendo una fila
	// o algo que cuelga de ella.
	texto, resto, _ := strings.Cut(strings.TrimRight(texto, "\n"), "\n")
	defer func() {
		if resto == "" {
			return
		}
		for _, l := range strings.Split(resto, "\n") {
			fmt.Fprintln(im.sal, strings.TrimRight("       "+l, " "))
		}
	}()
	relleno := im.ancho + 3 - utf8.RuneCountInString(titulo)
	if texto == "" {
		fmt.Fprintln(im.sal, strings.TrimRight(fmt.Sprintf("%-7s%s", marca, titulo), " "))
		return
	}
	fmt.Fprintf(im.sal, "%-7s%s%s%s\n", marca, titulo, strings.Repeat(" ", max(relleno, 1)), texto)
}

// evento pinta un evento del motor.
func (im *impresora) evento(e ejecucion.Evento) {
	if im.json {
		l := map[string]any{"tipo": e.Tipo, "paso": e.Paso, "titulo": im.titulo(e), "orden": e.Orden, "texto": e.Texto, "region": e.Region}
		if e.Sugiere != "" {
			l["sugiere"] = e.Sugiere
		}
		im.escribirJSON(l)
		return
	}
	clave := e.Paso + "|" + e.Tramo
	switch e.Tipo {
	case ejecucion.OrdenTipo:
		im.colas[clave] = append(im.colas[clave], e.Orden)
	case ejecucion.Borrando:
		// MOTIVO -> Un recurso que se borra con varias órdenes (terminar y
		// esperar) sale una vez como «borrando», y sus órdenes con «borrado».
		clave += "|" + e.Titulo
		if len(im.colas[clave]) == 0 {
			im.linea("[..]", im.titulo(e), "borrando")
		}
		im.colas[clave] = append(im.colas[clave], e.Orden)
	case ejecucion.Borrado:
		clave += "|" + e.Titulo
		im.linea("[ok]", im.titulo(e), "borrado")
		im.vaciar(clave)
	case ejecucion.Esperando:
		texto := e.Texto
		if texto == "" {
			texto = "esperando"
		}
		im.linea("[..]", im.titulo(e), texto)
	case ejecucion.HechoTipo:
		im.linea("[ok]", im.titulo(e), e.Texto)
		im.debajo(e.Paso, clave)
	case ejecucion.Reutiliza:
		im.linea("[ok]", im.titulo(e), strings.TrimPrefix(e.Texto+" · ya existía, se reutiliza", " · "))
		im.debajo(e.Paso, clave)
	case ejecucion.Salta:
		im.linea("[--]", im.titulo(e), "no se hace")
		im.debajo(e.Paso, clave)
	case ejecucion.AManoTipo:
		texto := "a mano: " + e.Texto
		if e.Sugiere != "" {
			// Debajo de la fila, como las órdenes: se copia de ahí.
			texto += "\n$ " + e.Sugiere
		}
		im.linea("[--]", im.titulo(e), texto)
		im.debajo(e.Paso, clave)
	}
}

// debajo escribe el porqué (una vez por paso) y las órdenes del tramo.
func (im *impresora) debajo(paso, clave string) {
	if im.explica && !im.dichos[paso] && im.explicas[paso] != "" {
		im.dichos[paso] = true
		for _, l := range partirTexto(strings.ToLower(strings.TrimSpace(im.explicas[paso])), 70) {
			fmt.Fprintln(im.sal, "       "+l)
		}
	}
	im.vaciar(clave)
}

func (im *impresora) vaciar(clave string) {
	if im.ordenes {
		for _, o := range im.colas[clave] {
			fmt.Fprintln(im.sal, "       $ "+o)
		}
	}
	delete(im.colas, clave)
}

// vaciarPaso escribe las órdenes que quedan de un paso (tras un fallo).
func (im *impresora) vaciarPaso(paso string) {
	for clave := range im.colas {
		if strings.HasPrefix(clave, paso+"|") {
			im.vaciar(clave)
		}
	}
}

func (im *impresora) escribirJSON(v any) {
	b, _ := json.Marshal(v)
	fmt.Fprintln(im.sal, string(b))
}

// partirTexto parte un texto en líneas de como mucho ancho caracteres.
func partirTexto(texto string, ancho int) []string {
	var lineas []string
	actual := ""
	for _, palabra := range strings.Fields(texto) {
		if actual != "" && utf8.RuneCountInString(actual)+1+utf8.RuneCountInString(palabra) > ancho {
			lineas = append(lineas, actual)
			actual = ""
		}
		if actual != "" {
			actual += " "
		}
		actual += palabra
	}
	if actual != "" {
		lineas = append(lineas, actual)
	}
	return lineas
}
