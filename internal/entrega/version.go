// =============================================================================
// [CORE] VERSIONES Y CANALES
// Una versión es SemVer de tres números. Las que llevan sufijo (alpha, rc)
// son del canal preview; las demás, del estable. El orden es el de SemVer.
// =============================================================================

package entrega

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Canal es la serie de versiones que sigue una instalación.
type Canal string

const (
	Preview Canal = "preview" // alphas y candidatas, y también las estables
	Estable Canal = "estable"
)

// LeerCanal acepta los dos nombres de canal.
func LeerCanal(texto string) (Canal, error) {
	switch Canal(texto) {
	case Preview, Estable:
		return Canal(texto), nil
	}
	return "", fmt.Errorf("el canal es «preview» o «estable», no «%s»", texto)
}

// Version es una versión de nubeiro ya leída.
type Version struct {
	Mayor, Menor, Parche int
	Previa               []string // «alpha», «1»; vacío en una estable
	Construccion         string   // lo que va tras «+»; no cuenta para ordenar
}

var formaVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z.-]+)?$`)

// LeerVersion lee «0.1.0-alpha.1», sin la «v» de los tags.
func LeerVersion(texto string) (Version, error) {
	m := formaVersion.FindStringSubmatch(texto)
	if m == nil {
		return Version{}, fmt.Errorf("«%s» no es una versión como 0.1.0 o 0.1.0-alpha.1", texto)
	}
	var v Version
	v.Mayor, _ = strconv.Atoi(m[1])
	v.Menor, _ = strconv.Atoi(m[2])
	v.Parche, _ = strconv.Atoi(m[3])
	if m[4] != "" {
		v.Previa = strings.Split(m[4][1:], ".")
	}
	v.Construccion = strings.TrimPrefix(m[6], "+")
	return v, nil
}

func (v Version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Mayor, v.Menor, v.Parche)
	if len(v.Previa) > 0 {
		s += "-" + strings.Join(v.Previa, ".")
	}
	if v.Construccion != "" {
		s += "+" + v.Construccion
	}
	return s
}

// Canal dice a qué canal pertenece la versión.
func (v Version) Canal() Canal {
	if len(v.Previa) > 0 {
		return Preview
	}
	return Estable
}

// Comparar da -1, 0 o 1 según v vaya antes, igual o después que o.
func (v Version) Comparar(o Version) int {
	for _, par := range [][2]int{{v.Mayor, o.Mayor}, {v.Menor, o.Menor}, {v.Parche, o.Parche}} {
		if par[0] != par[1] {
			return signo(par[0] - par[1])
		}
	}
	// GUARD -> Sin sufijo va después: 0.1.0 es posterior a 0.1.0-rc.1.
	if len(v.Previa) == 0 || len(o.Previa) == 0 {
		return signo(len(o.Previa) - len(v.Previa))
	}
	for i := 0; i < len(v.Previa) && i < len(o.Previa); i++ {
		if c := compararTrozo(v.Previa[i], o.Previa[i]); c != 0 {
			return c
		}
	}
	return signo(len(v.Previa) - len(o.Previa))
}

// compararTrozo compara dos trozos de un sufijo: los números entre sí como
// números y siempre antes que los textos.
func compararTrozo(a, b string) int {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return signo(na - nb)
	case errA == nil:
		return -1
	case errB == nil:
		return 1
	}
	return strings.Compare(a, b)
}

func signo(n int) int {
	switch {
	case n < 0:
		return -1
	case n > 0:
		return 1
	}
	return 0
}
