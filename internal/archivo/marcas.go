package archivo

import (
	"fmt"
	"strings"
)

// Marca es una sustitución «{…}» dentro de un texto:
//
//	{vpc_cidr}               Nombre
//	{perfil.alumno}          Nombre «perfil», Campo «alumno»
//	{etiquetas:vpc}          Clase «etiquetas», Nombre «vpc»
//	{patron:subred:Publica}  Clase «patron», Nombre «subred», Papel «Publica»
type Marca struct {
	Texto  string // lo de dentro de las llaves
	Clase  string
	Nombre string
	Campo  string
	Papel  string
}

// Marcas saca las sustituciones de un texto en orden. Una llave sin pareja,
// llaves dentro de llaves o unas llaves vacías son un error: las llaves son
// de nubeiro (lo que necesite llaves propias va en un fichero).
func Marcas(texto string) ([]Marca, error) {
	var ms []Marca
	abierta := -1
	for i, c := range texto {
		switch c {
		case '{':
			if abierta >= 0 {
				return nil, fmt.Errorf("llave dentro de llave en «%s»", recortar(texto[abierta:]))
			}
			abierta = i
		case '}':
			if abierta < 0 {
				return nil, fmt.Errorf("llave «}» suelta en «%s»", recortar(texto[max(0, i-20):]))
			}
			dentro := texto[abierta+1 : i]
			if strings.TrimSpace(dentro) == "" {
				return nil, fmt.Errorf("llaves vacías en «%s»", recortar(texto[abierta:]))
			}
			ms = append(ms, leerMarca(dentro))
			abierta = -1
		}
	}
	if abierta >= 0 {
		return nil, fmt.Errorf("llave «{» sin cerrar en «%s»", recortar(texto[abierta:]))
	}
	return ms, nil
}

func leerMarca(dentro string) Marca {
	m := Marca{Texto: dentro}
	if clase, resto, ok := strings.Cut(dentro, ":"); ok {
		m.Clase = clase
		m.Nombre, m.Papel, _ = strings.Cut(resto, ":")
		return m
	}
	m.Nombre, m.Campo, _ = strings.Cut(dentro, ".")
	return m
}

func recortar(s string) string {
	if r := []rune(s); len(r) > 40 {
		return string(r[:40]) + "…"
	}
	return s
}
