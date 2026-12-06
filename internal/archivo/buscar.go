package archivo

import "strings"

// =============================================================================
// [CORE] BUSCAR
// Buscar en el catálogo con las palabras que se tengan a mano: sin tildes ni
// mayúsculas, y con las de la consola del proveedor («target group»), que el
// proveedor traduce a como lo dice el catálogo («grupo de destino»).
// =============================================================================

var sinTildes = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u")

// Llano deja un texto en minúsculas, sin tildes y con los espacios justos.
func Llano(s string) string {
	return strings.Join(strings.Fields(sinTildes.Replace(strings.ToLower(s))), " ")
}

// Coincide dice si lo buscado está en un texto: tal cual o cambiando una
// palabra del proveedor por la del catálogo.
func (p Proveedor) Coincide(texto, buscado string) bool {
	texto, buscado = Llano(texto), Llano(buscado)
	if buscado == "" || strings.Contains(texto, buscado) {
		return true
	}
	for suya, nuestra := range p.Palabras {
		suya = Llano(suya)
		if strings.Contains(buscado, suya) && strings.Contains(texto, strings.ReplaceAll(buscado, suya, Llano(nuestra))) {
			return true
		}
	}
	return false
}
