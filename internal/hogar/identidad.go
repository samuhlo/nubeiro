package hogar

import (
	"fmt"
	"sort"
	"strings"
)

// =============================================================================
// [DATA] IDENTIDADES
// Una identidad es un juego con nombre: el sufijo de los nombres (alumno), el
// nombre completo y unas etiquetas. Lo escrito arriba en perfil.yaml es la
// identidad de base, que se llama como su alumno; las guardadas van en
// «identidades» y la que está en uso, en «identidad».
// =============================================================================

// Identidad es lo que cambia de una identidad a otra. Lo que deja vacío se
// queda como en la de base.
type Identidad struct {
	Alumno         string `yaml:"alumno"`
	NombreCompleto string `yaml:"nombre_completo"`
	Etiquetas      Pares  `yaml:"etiquetas"`
}

// Con devuelve el perfil con esa identidad puesta, partiendo siempre de lo
// escrito arriba. Vacía, o el nombre de la de base, la deja como está escrita.
func (p Perfil) Con(nombre string) (Perfil, error) {
	if p.base == nil {
		return p, nil
	}
	p.Alumno, p.NombreCompleto, p.enUso = p.base.Alumno, p.base.NombreCompleto, ""
	p.Etiquetas = append(Pares(nil), p.base.Etiquetas...)
	id, guardada := p.Identidades[nombre]
	switch {
	case nombre == "" || (!guardada && nombre == p.base.Alumno):
	case !guardada:
		return p, fmt.Errorf("no hay ninguna identidad «%s»; están %s", nombre, strings.Join(p.NombresIdentidades(), ", "))
	default:
		p.enUso = nombre
		if id.Alumno != "" {
			p.Alumno = id.Alumno
		}
		if id.NombreCompleto != "" {
			p.NombreCompleto = id.NombreCompleto
		}
		for _, e := range id.Etiquetas {
			p.Etiquetas = p.Etiquetas.con(e)
		}
	}
	// MOTIVO -> {perfil.alumno} se lee de los datos del archivo: tienen que
	// decir lo mismo que la identidad puesta. Se copian para no tocar los de
	// quien llamó.
	datos := make(map[string]any, len(p.datos)+2)
	for k, v := range p.datos {
		datos[k] = v
	}
	datos["alumno"], datos["nombre_completo"] = p.Alumno, p.NombreCompleto
	p.datos = datos
	return p, nil
}

// con pone un par: cambia el dato si la clave ya está y, si no, lo añade.
func (ps Pares) con(nuevo Par) Pares {
	for i, e := range ps {
		if e.Clave == nuevo.Clave {
			ps[i] = nuevo
			return ps
		}
	}
	return append(ps, nuevo)
}

// EnUso es el nombre de la identidad puesta: la guardada o, si no hay
// ninguna puesta, la de base.
func (p Perfil) EnUso() string {
	if p.enUso != "" || p.base == nil {
		return p.enUso
	}
	return p.base.Alumno
}

// Base es la identidad de lo escrito arriba, con su nombre.
func (p Perfil) Base() (string, Identidad) {
	if p.base == nil {
		return p.Alumno, Identidad{Alumno: p.Alumno, NombreCompleto: p.NombreCompleto, Etiquetas: p.Etiquetas}
	}
	return p.base.Alumno, *p.base
}

// NombresIdentidades son los nombres de todas: la de base y las guardadas.
func (p Perfil) NombresIdentidades() []string {
	base, _ := p.Base()
	nombres := []string{}
	for n := range p.Identidades {
		if n != base {
			nombres = append(nombres, n)
		}
	}
	sort.Strings(nombres)
	return append([]string{base}, nombres...)
}

// deLaIdentidad dice si la identidad puesta es una guardada que pone ese dato:
// entonces es ahí donde se cambia.
func (p Perfil) deLaIdentidad(dato string, etiqueta string) bool {
	id, ok := p.Identidades[p.enUso]
	if !ok || p.enUso == "" {
		return false
	}
	switch dato {
	case "alumno":
		return id.Alumno != ""
	case "nombre_completo":
		return id.NombreCompleto != ""
	}
	for _, e := range id.Etiquetas {
		if e.Clave == etiqueta {
			return true
		}
	}
	return false
}
