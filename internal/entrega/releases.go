// =============================================================================
// [DATA] RELEASES PUBLICADAS
// Lo que se lee de las releases de GitHub y cómo se elige una: la más nueva
// del canal que esté completa para la plataforma. Borradores, tags que no son
// versiones y releases a las que les falta un adjunto no cuentan.
// =============================================================================

package entrega

import "strings"

// Adjunto es un archivo de una release.
type Adjunto struct {
	Nombre string `json:"name"`
	URL    string `json:"browser_download_url"`
}

// Release es una release tal como la da GitHub.
type Release struct {
	Tag      string    `json:"tag_name"`
	Borrador bool      `json:"draft"`
	Notas    string    `json:"body"` // sus notas: docs/releases/<versión>.md
	Adjuntos []Adjunto `json:"assets"`
}

// Entrega es una versión con lo que hay que bajar para una plataforma.
type Entrega struct {
	Version Version
	Binario Adjunto
	Suma    Adjunto // el .sha256 del binario
}

// NombreBinario es cómo se llama el adjunto de una versión y plataforma.
func NombreBinario(v Version, plataforma string) string {
	return "nubeiro-" + v.String() + "-" + plataforma
}

// entregaDe saca la entrega de una release, si es una versión publicada y
// tiene el binario de la plataforma con su suma.
func entregaDe(r Release, plataforma string) (Entrega, bool) {
	if r.Borrador || !strings.HasPrefix(r.Tag, "v") {
		return Entrega{}, false
	}
	v, err := LeerVersion(r.Tag[1:])
	if err != nil || v.Construccion != "" {
		return Entrega{}, false
	}
	e := Entrega{Version: v}
	nombre := NombreBinario(v, plataforma)
	for _, a := range r.Adjuntos {
		switch a.Nombre {
		case nombre:
			e.Binario = a
		case nombre + ".sha256":
			e.Suma = a
		}
	}
	return e, e.Binario.URL != "" && e.Suma.URL != ""
}

// Elegir da la entrega más nueva del canal para la plataforma. El canal
// preview incluye las estables.
func Elegir(rs []Release, canal Canal, plataforma string) (Entrega, bool) {
	var mejor Entrega
	hay := false
	for _, r := range rs {
		e, vale := entregaDe(r, plataforma)
		if !vale || (canal == Estable && e.Version.Canal() != Estable) {
			continue
		}
		if !hay || e.Version.Comparar(mejor.Version) > 0 {
			mejor, hay = e, true
		}
	}
	return mejor, hay
}
