package main

import (
	"runtime/debug"
	"testing"
)

func TestVersionConstruida(t *testing.T) {
	modulo := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	casos := []struct {
		nombre    string
		inyectada string
		info      *debug.BuildInfo
		quiere    string
	}{
		{"la de la construcción manda", "0.1.0-alpha.1", modulo("v9.9.9"), "0.1.0-alpha.1"},
		{"go install de un tag", "", modulo("v0.1.0-alpha.1"), "0.1.0-alpha.1"},
		{"go build sin más", "", modulo("(devel)"), "0.0.0-dev"},
		{"sin datos de construcción", "", nil, "0.0.0-dev"},
	}
	for _, c := range casos {
		if da := versionConstruida(c.inyectada, c.info); da != c.quiere {
			t.Errorf("%s: %q, quiere %q", c.nombre, da, c.quiere)
		}
	}
}
