package entrega

import (
	"sort"
	"testing"
)

func TestLeerVersion(t *testing.T) {
	buenas := map[string]Canal{
		"0.1.0":                       Estable,
		"1.12.3":                      Estable,
		"0.1.0-alpha.1":               Preview,
		"0.1.0-rc.2":                  Preview,
		"0.1.0-alpha.1+local.abc1234": Preview,
		"0.1.0+local.abc1234":         Estable,
	}
	for texto, canal := range buenas {
		v, err := LeerVersion(texto)
		if err != nil {
			t.Errorf("%s: %v", texto, err)
			continue
		}
		if v.String() != texto || v.Canal() != canal {
			t.Errorf("%s: se lee %q en el canal %s, quiere %s", texto, v, v.Canal(), canal)
		}
	}
	for _, mala := range []string{"", "v0.1.0", "0.1", "0.1.0.0", "0.1.x", "01.1.0", "0.1.0-", "0.1.0-alpha..1", "0.1.0 ", "latest"} {
		if _, err := LeerVersion(mala); err == nil {
			t.Errorf("%q se da por buena", mala)
		}
	}
}

func TestOrdenDeVersiones(t *testing.T) {
	// De menor a mayor, según SemVer: lo numérico se compara como número y
	// una versión sin sufijo va después de sus alphas y candidatas.
	orden := []string{
		"0.1.0-alpha.1", "0.1.0-alpha.2", "0.1.0-alpha.10", "0.1.0-alpha.10.1",
		"0.1.0-beta", "0.1.0-rc.1", "0.1.0", "0.1.1", "0.2.0-alpha.1", "0.10.0", "1.0.0",
	}
	vs := make([]Version, len(orden))
	for i, texto := range orden {
		vs[len(orden)-1-i] = leer(t, texto)
	}
	sort.Slice(vs, func(i, j int) bool { return vs[i].Comparar(vs[j]) < 0 })
	for i, v := range vs {
		if v.String() != orden[i] {
			t.Fatalf("posición %d: %s, quiere %s", i, v, orden[i])
		}
	}
	if leer(t, "0.1.0+local.aaa").Comparar(leer(t, "0.1.0")) != 0 {
		t.Error("lo que va tras «+» no cuenta para ordenar")
	}
}

func leer(t *testing.T, texto string) Version {
	t.Helper()
	v, err := LeerVersion(texto)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
