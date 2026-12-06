package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/samuhlo/nubeiro/skills"
)

// skill saca la skill que enseña a un agente a manejar nubeiro: va dentro del
// ejecutable, así que siempre es la de esta versión.
//
//	nubeiro skill                 la escribe por la salida
//	nubeiro skill --en <carpeta>  la deja en <carpeta>/nubeiro/SKILL.md
func (a *app) skill(args []string) int {
	fs := flag.NewFlagSet("skill", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	en := fs.String("en", "", "carpeta de skills del agente")
	if sueltos, err := leerOpciones(fs, args); err != nil || len(sueltos) != 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro skill [--en <carpeta de skills>]")
	}
	if *en == "" {
		fmt.Fprint(a.sal, string(skills.Nubeiro))
		return 0
	}
	dir := filepath.Join(*en, "nubeiro")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return a.fallo(1, "SKILL_NO_SE_ESCRIBE", "reason", err.Error())
	}
	ruta := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(ruta, skills.Nubeiro, 0o644); err != nil {
		return a.fallo(1, "SKILL_NO_SE_ESCRIBE", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "skill: "+a.conTilde(ruta))
	return 0
}
