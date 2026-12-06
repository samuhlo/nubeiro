// Package skills lleva dentro del ejecutable lo que un agente necesita para
// manejar nubeiro: «nubeiro skill» lo saca.
package skills

import _ "embed"

// Nubeiro es la skill para n_ein (y para cualquier agente que lea SKILL.md).
//
//go:embed nubeiro/SKILL.md
var Nubeiro []byte
