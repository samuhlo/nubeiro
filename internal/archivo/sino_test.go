package archivo

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestSiNoLeeLasFormasEnCastellanoYEnIngles(t *testing.T) {
	casos := map[string]bool{"sí": true, "si": true, "Sí": true, "true": true, "yes": true, "no": false, "false": false}
	for texto, want := range casos {
		var v struct {
			X SiNo `yaml:"x"`
		}
		if err := Decodificar([]byte("x: "+texto+"\n"), &v); err != nil {
			t.Errorf("%q: %v", texto, err)
			continue
		}
		if bool(v.X) != want {
			t.Errorf("%q = %v", texto, v.X)
		}
	}
	var v struct {
		X SiNo `yaml:"x"`
	}
	if err := Decodificar([]byte("x: quizá\n"), &v); err == nil || err.Error() != "línea 1: «quizá» no es sí ni no" {
		t.Errorf("error = %v", err)
	}
}

func TestSiNoSeEscribeEnCastellano(t *testing.T) {
	b, _ := yaml.Marshal(struct {
		A SiNo `yaml:"a"`
		B SiNo `yaml:"b"`
	}{true, false})
	if string(b) != "a: sí\nb: no\n" {
		t.Errorf("yaml = %q", b)
	}
}
