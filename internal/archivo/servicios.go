// =============================================================================
// [DATA] SERVICIOS
// Los servicios de una nube tal como los enseña su consola (VPC aparte de
// EC2, aunque las órdenes de los dos sean «aws ec2 …»). Sirven para ordenar y
// explicar: cada receta y cada pieza dice cuáles usa. No se adivinan de la
// orden: los declara el proveedor, con los tipos de recurso de cada uno.
// =============================================================================

package archivo

import (
	"fmt"
	"slices"
)

// Servicio es un servicio de la nube, en proveedor.yaml · servicios.
type Servicio struct {
	Nombre string `yaml:"servicio"` // «vpc», como se escribe en recetas y piezas
	Titulo string `yaml:"titulo"`   // «VPC», como se enseña
	Grupo  string `yaml:"grupo"`    // apartado del menú: redes, cómputo…
	QueEs  string `yaml:"que_es"`   // qué es, en una o dos frases
	// Recursos son los tipos de recurso del servicio: una pieza que actúa
	// «sobre» uno de ellos es de este servicio si no dice otra cosa.
	Recursos []string `yaml:"recursos"`
}

// Servicio busca un servicio por su nombre.
func (n *Nube) Servicio(nombre string) (Servicio, bool) {
	for _, s := range n.Proveedor.Servicios {
		if s.Nombre == nombre {
			return s, true
		}
	}
	return Servicio{}, false
}

// ServicioDeRecurso es el servicio de un tipo de recurso; vacío si ninguno
// lo lleva.
func (n *Nube) ServicioDeRecurso(tipo string) string {
	for _, s := range n.Proveedor.Servicios {
		if slices.Contains(s.Recursos, tipo) {
			return s.Nombre
		}
	}
	return ""
}

// ServiciosDe son los servicios de una receta o una pieza: los que declara
// y, si no declara ninguno, el del tipo de recurso sobre el que actúa.
func (n *Nube) ServiciosDe(cab *Cabecera, sobre string) []string {
	if len(cab.Servicios) > 0 {
		return cab.Servicios
	}
	if s := n.ServicioDeRecurso(sobre); s != "" {
		return []string{s}
	}
	return nil
}

// TitulosDeServicios son los títulos de unos servicios, en su orden; el que
// el proveedor no conoce sale con su nombre.
func (n *Nube) TitulosDeServicios(nombres []string) []string {
	ts := make([]string, len(nombres))
	for i, nombre := range nombres {
		ts[i] = nombre
		if s, ok := n.Servicio(nombre); ok && s.Titulo != "" {
			ts[i] = s.Titulo
		}
	}
	return ts
}

// nombresDeServicios son los nombres que conoce el proveedor, en su orden.
func (n *Nube) nombresDeServicios() []string {
	ns := make([]string, len(n.Proveedor.Servicios))
	for i, s := range n.Proveedor.Servicios {
		ns[i] = s.Nombre
	}
	return ns
}

// validarServicios revisa los servicios del proveedor: completos, sin
// repetir, con tipos de recurso que existen y ninguno en dos servicios. Un
// tipo de recurso que ningún servicio lleva es un aviso: sus acciones no
// saldrían en ninguno.
func (n *Nube) validarServicios(ruta string) []Aviso {
	if len(n.Proveedor.Servicios) == 0 {
		return nil
	}
	var as []Aviso
	falla := func(nivel Nivel, formato string, args ...any) {
		as = append(as, Aviso{Nivel: nivel, Ruta: ruta, Texto: fmt.Sprintf(formato, args...)})
	}
	vistos := map[string]bool{}
	duenos := map[string]string{}
	for _, s := range n.Proveedor.Servicios {
		switch {
		case s.Nombre == "":
			falla(NivelError, "un servicio no tiene nombre (servicio: …)")
			continue
		case vistos[s.Nombre]:
			falla(NivelError, "el servicio «%s» está dos veces", s.Nombre)
		}
		vistos[s.Nombre] = true
		for _, falta := range []struct{ clave, valor string }{{"titulo", s.Titulo}, {"grupo", s.Grupo}, {"que_es", s.QueEs}} {
			if falta.valor == "" {
				falla(NivelError, "el servicio «%s» no tiene «%s»", s.Nombre, falta.clave)
			}
		}
		for _, r := range s.Recursos {
			if _, ok := n.Recursos[r]; !ok {
				falla(NivelError, "el servicio «%s» lleva «%s», que no es un tipo de recurso", s.Nombre, r)
			}
			if otro, ya := duenos[r]; ya {
				falla(NivelError, "el tipo de recurso «%s» está en dos servicios: «%s» y «%s»", r, otro, s.Nombre)
			}
			duenos[r] = s.Nombre
		}
	}
	for _, r := range claves(n.Recursos) {
		if _, ok := duenos[r]; !ok {
			falla(NivelAviso, "ningún servicio lleva el tipo de recurso «%s» (servicios · recursos)", r)
		}
	}
	return as
}
