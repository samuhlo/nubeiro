package archivo

import (
	"fmt"
	"strings"
)

// =============================================================================
// [DATA] SIMULACROS
// Un simulacro es un enunciado para practicar sin instrucciones: dice qué
// tiene que quedar montado, no cómo. Lo corrige la receta que lo resolvería,
// con los valores del simulacro, sobre lo que haya en la cuenta: da igual si
// se montó en la consola, con aws o con nubeiro.
// =============================================================================

// Simulacro es un enunciado y con qué se corrige.
type Simulacro struct {
	Nombre    string         `yaml:"simulacro"`
	Titulo    string         `yaml:"titulo"`
	Origen    string         `yaml:"origen"` // a qué práctica se parece
	Tiempo    string         `yaml:"tiempo"` // cuánto debería llevar
	Receta    string         `yaml:"receta"`
	Variante  string         `yaml:"variante"`
	Valores   Ordenado[Dato] `yaml:"valores"`
	Enunciado string         `yaml:"enunciado"`
}

// LeerSimulacro lee un simulacro.
func LeerSimulacro(datos []byte) (Simulacro, error) { return leer[Simulacro](datos) }

// validarSimulacro mira que el simulacro se pueda corregir: que su receta
// exista y tenga esa variante y esos valores.
func (n *Nube) validarSimulacro(e Entrada[Simulacro]) []Aviso {
	var avisos []Aviso
	mal := func(texto string) {
		avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Linea: 1, Texto: texto})
	}
	s := e.Valor
	if s.Nombre != e.Nombre {
		mal(fmt.Sprintf("el simulacro se llama «%s» y su archivo «%s»", s.Nombre, e.Nombre))
	}
	if strings.TrimSpace(s.Titulo) == "" {
		mal("el simulacro no tiene título")
	}
	if strings.TrimSpace(s.Enunciado) == "" {
		mal("el simulacro no tiene enunciado")
	}
	r, ok := n.Recetas[s.Receta]
	if !ok {
		mal(fmt.Sprintf("no hay ninguna receta «%s» con la que corregirlo", s.Receta))
		return avisos
	}
	if _, ok := r.Valor.Variantes.Mapa[s.Variante]; s.Variante != "" && !ok {
		mal(fmt.Sprintf("la receta «%s» no tiene ninguna variante «%s»", s.Receta, s.Variante))
	}
	for _, k := range s.Valores.Claves {
		if _, ok := r.Valor.Valores.Mapa[k]; !ok {
			mal(fmt.Sprintf("la receta «%s» no tiene ningún valor «%s»", s.Receta, k))
		}
	}
	return avisos
}
