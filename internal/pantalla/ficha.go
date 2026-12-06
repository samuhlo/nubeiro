package pantalla

import "strings"

// =============================================================================
// [UI] LISTA Y FICHA
// La forma de todas las listas: la lista a la izquierda y, a la derecha, la
// ficha de lo señalado, que dice qué es sin pulsar nada. Así los textos largos
// no compiten con la lista por el ancho. Si la terminal es estrecha, la
// ficha va debajo.
// =============================================================================

// anchoFicha es lo mínimo que se le da a una ficha al lado de su lista, y
// anchoDosColumnas, la terminal más estrecha en la que van lado a lado.
const (
	anchoFicha       = 34
	anchoDosColumnas = 70
)

// Servicio es un servicio de la nube para enseñar: «VPC», su apartado y qué es.
type Servicio struct {
	Nombre string
	Titulo string
	Grupo  string
	QueEs  string
}

// columnas pinta una lista con la ficha de lo señalado al lado. foco es la
// línea de la lista con el cursor; fijas, las líneas de la vista que no son
// de aquí; ficha da sus líneas para el ancho que le toque. La lista va en
// ventana y la ficha se corta al mismo alto.
func (a *App) columnas(lista []string, foco, fijas int, ficha func(ancho int) []string) []string {
	total := a.Ancho
	if total <= 0 {
		total = 80
	}
	aIzq := 0
	for _, l := range lista {
		aIzq = max(aIzq, ancho(l))
	}
	aIzq += 2
	// GUARD -> Sin sitio para leer la ficha al lado, va debajo, corta: la
	// lista sigue siendo lo primero.
	if total < anchoDosColumnas {
		debajo := ficha(max(total-4, 20))
		if a.Alto > 0 && len(debajo) > 6 {
			debajo = append(debajo[:5], "  "+gris("…"))
		}
		out := a.ventana(lista, foco, fijas+len(debajo)+1)
		if len(debajo) == 0 {
			return out
		}
		out = append(out, "")
		for _, l := range debajo {
			out = append(out, "  "+l)
		}
		return out
	}
	// La lista no se come la ficha: una fila más larga que su hueco se corta
	// en la lista, y entera se lee en la ficha.
	if tope := total - 3 - anchoFicha; aIzq > tope {
		aIzq = tope
		lista = append([]string{}, lista...)
		for i, l := range lista {
			lista[i] = recortar(l, aIzq-1)
		}
	}
	izq := a.ventana(lista, foco, fijas)
	der := ficha(total - aIzq - 3)
	alto := max(len(izq), len(der))
	if a.Alto > 0 {
		alto = max(a.Alto-fijas, 6)
		if len(der) > alto {
			der = append(der[:alto-1], gris("…"))
		}
		alto = max(len(izq), len(der))
	}
	out := make([]string, alto)
	for i := range out {
		l, d := "", ""
		if i < len(izq) {
			l = izq[i]
		}
		if i < len(der) {
			d = der[i]
		}
		out[i] = strings.TrimRight(rellenar(l, aIzq)+gris("│")+"  "+d, " ")
	}
	return out
}

// parrafo parte un texto en líneas de un ancho, en claro.
func parrafo(s string, n int) []string {
	ls := partir(strings.TrimSpace(s), n)
	for i, l := range ls {
		ls[i] = texto(l)
	}
	return ls
}

// elemento es un elemento de una lista dentro de una ficha: entero, y si no
// cabe en una línea, sigue en la de debajo con sangría.
func elemento(s string, n int) []string {
	ls := partir(s, n)
	for i, l := range ls {
		if i > 0 {
			l = "  " + l
		}
		ls[i] = texto(recortar(l, n))
	}
	return ls
}

// pares pinta líneas «clave   valor» de una ficha: la clave en gris y el
// valor en claro, que si no cabe sigue debajo, alineado.
func pares(ps []Par, n int) []string {
	aClave := 0
	for _, p := range ps {
		aClave = max(aClave, ancho(p.Clave))
	}
	aClave += 2
	var out []string
	for _, p := range ps {
		for i, l := range partir(p.Valor, max(n-aClave, 10)) {
			clave := ""
			if i == 0 {
				clave = p.Clave
			}
			out = append(out, rellenar(gris(clave), aClave)+texto(l))
		}
	}
	return out
}

// cabeceraFicha es el principio de una ficha: el título entero, en
// mayúsculas, y los servicios; en la misma línea si caben.
func cabeceraFicha(titulo string, servicios []string, n int) []string {
	t := strings.ToUpper(titulo)
	s := strings.Join(servicios, " · ")
	if s != "" && ancho(t)+3+ancho(s) <= n {
		return []string{rellenar(amarillo(t), n-ancho(s)) + gris(s)}
	}
	var out []string
	for _, l := range partir(t, n) {
		out = append(out, amarillo(l))
	}
	if s != "" {
		out = append(out, gris(recortar(s, n)))
	}
	return out
}
