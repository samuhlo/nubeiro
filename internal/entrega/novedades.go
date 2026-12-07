// =============================================================================
// [FLOW] NOVEDADES
// Las notas de las versiones publicadas: el cuerpo de cada release, que es su
// docs/releases/<versión>.md. Se leen con la misma consulta que elige la
// versión que toca; no se pregunta a ningún sitio más.
// =============================================================================

package entrega

import (
	"context"
	"slices"
)

// Nota son las notas de una versión publicada.
type Nota struct {
	Version string
	Texto   string
}

// maxNovedades es cuántas versiones enseñan sus notas como mucho.
const maxNovedades = 10

// Novedades da las notas de las versiones del canal posteriores a la que está
// en uso, de la más nueva a la más vieja, y dice que lo son. Si no hay
// ninguna posterior, da las de la versión en uso; si no se sabe cuál está en
// uso (enUso vacío: una construida en casa), las de la más nueva. Con una
// versión pedida, solo las de esa.
func (i *Instalador) Novedades(ctx context.Context, p Peticion, enUso string) (notas []Nota, posteriores bool, err error) {
	if p.Version != "" {
		v, err := LeerVersion(p.Version)
		if err != nil || v.Construccion != "" {
			return nil, false, fallo("VERSION_INVALIDA", "«%s» no es una versión publicada como 0.1.0 o 0.1.0-alpha.1", p.Version)
		}
		var r Release
		hallada, err := i.pedirJSON(ctx, "/releases/tags/v"+v.String(), &r)
		if err != nil {
			return nil, false, err
		}
		if _, completa := entregaDe(r, i.Plataforma); !hallada || !completa {
			return nil, false, fallo("SIN_VERSION", "no hay una versión %s publicada para %s", v, i.Plataforma)
		}
		return []Nota{{Version: v.String(), Texto: r.Notas}}, false, nil
	}

	var rs []Release
	if _, err := i.pedirJSON(ctx, "/releases?per_page=100", &rs); err != nil {
		return nil, false, err
	}
	canal := p.Canal
	if canal == "" {
		// MOTIVO -> Sin instalación no hay canal que seguir: se enseña todo
		// lo publicado, que es lo que ve quien sigue preview.
		canal = Preview
		if estado, instalado, err := i.Estado(); err == nil && instalado {
			canal = estado.Canal
		}
	}
	type publicada struct {
		version Version
		notas   string
	}
	var todas []publicada
	for _, r := range rs {
		e, vale := entregaDe(r, i.Plataforma)
		if !vale || (canal == Estable && e.Version.Canal() != Estable) {
			continue
		}
		todas = append(todas, publicada{e.Version, r.Notas})
	}
	if len(todas) == 0 {
		return nil, false, fallo("SIN_VERSION", "no hay ninguna versión del canal %s publicada para %s", canal, i.Plataforma)
	}
	slices.SortFunc(todas, func(a, b publicada) int { return b.version.Comparar(a.version) })

	// De serie, la más nueva: vale cuando no se sabe la versión en uso y
	// cuando es más nueva que todo lo del canal.
	elegidas := todas[:1]
	if actual, err := LeerVersion(enUso); err == nil && actual.Construccion == "" {
		// todas va de la más nueva a la más vieja: lo de delante de la
		// primera que no supera a la que está en uso es lo posterior.
		corte := slices.IndexFunc(todas, func(t publicada) bool { return t.version.Comparar(actual) <= 0 })
		if corte < 0 {
			corte = len(todas)
		}
		if corte > 0 {
			elegidas, posteriores = todas[:corte], true
		}
	}
	for _, t := range elegidas[:min(len(elegidas), maxNovedades)] {
		notas = append(notas, Nota{Version: t.version.String(), Texto: t.notas})
	}
	return notas, posteriores, nil
}
