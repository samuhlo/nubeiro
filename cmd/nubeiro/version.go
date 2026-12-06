package main

import (
	"runtime/debug"
	"strings"
)

// inyectada la pone la construcción con -ldflags "-X main.inyectada=…": la de
// VERSION en una release, con «+local.<commit>» si se construye en casa.
var inyectada string

// version es la que enseña nubeiro y la que compara al actualizarse.
var version = versionDelBinario()

func versionDelBinario() string {
	info, _ := debug.ReadBuildInfo()
	return versionConstruida(inyectada, info)
}

// versionConstruida elige la versión: la inyectada; si no, la del módulo, que
// es la del tag con «go install …@v0.1.0»; si no hay ninguna, 0.0.0-dev.
func versionConstruida(inyectada string, info *debug.BuildInfo) string {
	if inyectada != "" {
		return inyectada
	}
	if info != nil && strings.HasPrefix(info.Main.Version, "v") {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "0.0.0-dev"
}
