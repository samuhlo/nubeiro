package valores

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// =============================================================================
// [CORE] TIPOS DE VALOR
// Cómo se lee y se valida un dato escrito a mano según su tipo, y las
// relaciones entre cidr (dentro de otro, sin pisarse).
// =============================================================================

var reTamano = regexp.MustCompile(`^(?i)\s*([0-9]+(?:[.,][0-9]+)?)\s*(MB|GB|TB)\s*$`)

// leer convierte lo escrito en el dato del valor, o dice por qué no vale.
func leer(v *Valor, texto string, prov archivo.Proveedor) (archivo.Dato, error) {
	texto = strings.TrimSpace(texto)
	t := v.Titulo()
	d := archivo.Dato{Texto: texto, Hay: true}
	switch v.Def.Tipo {
	case "cidr":
		p, err := netip.ParsePrefix(texto)
		if err != nil || !p.Addr().Is4() {
			return d, fmt.Errorf("%s: «%s» no es un cidr", t, texto)
		}
		if p.Masked() != p {
			return d, fmt.Errorf("%s: «%s» no empieza la red; sería %s", t, texto, p.Masked())
		}
	case "numero":
		if _, err := strconv.ParseFloat(strings.Replace(texto, ",", ".", 1), 64); err != nil {
			return d, fmt.Errorf("%s: «%s» no es un número", t, texto)
		}
	case "si_no":
		s, err := archivo.LeerSiNo(texto)
		if err != nil {
			return d, fmt.Errorf("%s: %w", t, err)
		}
		d.Texto = s.String()
	case "region":
		if len(prov.Regiones) > 0 && !slices.Contains(prov.Regiones, texto) {
			return d, fmt.Errorf("%s: «%s» no es una región de %s", t, texto, prov.Proveedor)
		}
	case "eleccion":
		if v.Def.De.EsLista && !slices.Contains(v.Def.De.Lista, texto) {
			return d, fmt.Errorf("%s: «%s» no es una de: %s", t, texto, strings.Join(v.Def.De.Lista, ", "))
		}
	case "tamaño":
		m := reTamano.FindStringSubmatch(texto)
		if m == nil {
			return d, fmt.Errorf("%s: «%s» no es un tamaño; escribe por ejemplo 500 GB o 5 TB", t, texto)
		}
		d.Texto = m[1] + " " + strings.ToUpper(m[2])
	case "lista":
		return partirLista(texto), nil
	case "carpeta":
		d.Texto = ConHome(texto)
		st, err := os.Stat(d.Texto)
		switch {
		// Con «crea», la carpeta puede faltar: se crea al empezar a ejecutar.
		case err != nil && bool(v.Def.Crea) && errors.Is(err, os.ErrNotExist):
		case err != nil:
			return d, fmt.Errorf("%s: no hay ninguna carpeta «%s»", t, texto)
		case !st.IsDir():
			return d, fmt.Errorf("%s: «%s» no es una carpeta", t, texto)
		}
	}
	return d, nil
}

// ConHome cambia un «~» del principio por la carpeta de casa: los programas
// que se lanzan sin shell (AWS CLI) no lo entienden.
func ConHome(ruta string) string {
	if ruta != "~" && !strings.HasPrefix(ruta, "~/") {
		return ruta
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ruta
	}
	return filepath.Join(home, strings.TrimPrefix(ruta, "~"))
}

// partirLista lee «a, b ,c» como una lista.
func partirLista(texto string) archivo.Dato {
	d := archivo.Dato{EsLista: true, Hay: true}
	for _, e := range strings.Split(texto, ",") {
		if e = strings.TrimSpace(e); e != "" {
			d.Lista = append(d.Lista, e)
		}
	}
	return d
}

// Gigas convierte un tamaño («5 TB») en GB, con los GB que tiene un TB.
func Gigas(texto string, tbEnGB float64) (float64, error) {
	m := reTamano.FindStringSubmatch(texto)
	if m == nil {
		return 0, fmt.Errorf("«%s» no es un tamaño", texto)
	}
	n, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
	if err != nil {
		return 0, err
	}
	switch strings.ToUpper(m[2]) {
	case "TB":
		return n * tbEnGB, nil
	case "MB":
		return n / tbEnGB, nil
	}
	return n, nil
}

// validarRelaciones mira que un cidr quepa en el que dice dentro_de y no
// pise a los de sin_solape. Lo que todavía no se sabe no se compara.
func (f *Formulario) validarRelaciones(v *Valor, d archivo.Dato) error {
	if v.Def.Tipo != "cidr" || d.Texto == "" {
		return nil
	}
	p, err := netip.ParsePrefix(d.Texto)
	if err != nil {
		return nil
	}
	if padre := f.por[v.Def.DentroDe]; padre != nil {
		if pp, err := netip.ParsePrefix(padre.Texto()); err == nil {
			if !pp.Contains(p.Addr()) || p.Bits() < pp.Bits() {
				return fmt.Errorf("%s: %s no cabe en %s (%s)", v.Titulo(), p, padre.Titulo(), pp)
			}
		}
	}
	for _, nombre := range listaDe(v.Def.SinSolape) {
		otro := f.por[nombre]
		if otro == nil || !f.Visible(nombre) {
			continue
		}
		if op, err := netip.ParsePrefix(otro.Texto()); err == nil && op.Overlaps(p) {
			return fmt.Errorf("%s: %s pisa a %s (%s)", v.Titulo(), p, otro.Titulo(), op)
		}
	}
	return nil
}

// Solapa dice si dos cidr se pisan; para comparar con lo que ya hay en la cuenta.
func Solapa(a, b string) bool {
	pa, errA := netip.ParsePrefix(a)
	pb, errB := netip.ParsePrefix(b)
	return errA == nil && errB == nil && pa.Overlaps(pb)
}

func listaDe(d archivo.Dato) []string {
	if d.EsLista {
		return d.Lista
	}
	if d.Texto != "" {
		return []string{d.Texto}
	}
	return nil
}
