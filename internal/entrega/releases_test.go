package entrega

import "testing"

// release monta una release con los adjuntos de las plataformas que se digan.
func release(version string, plataformas ...string) Release {
	r := Release{Tag: "v" + version}
	for _, p := range plataformas {
		nombre := "nubeiro-" + version + "-" + p
		r.Adjuntos = append(r.Adjuntos,
			Adjunto{Nombre: nombre, URL: "https://ejemplo.test/" + nombre},
			Adjunto{Nombre: nombre + ".sha256", URL: "https://ejemplo.test/" + nombre + ".sha256"},
		)
	}
	return r
}

func TestElegir(t *testing.T) {
	const linux, mac = "linux-amd64", "darwin-arm64"
	borrador := release("0.3.0", linux, mac)
	borrador.Borrador = true
	sinSuma := release("0.2.1", linux)
	sinSuma.Adjuntos = sinSuma.Adjuntos[:1]
	rs := []Release{
		release("0.1.0", linux, mac),
		release("0.2.0-alpha.2", linux, mac),
		release("0.2.0-alpha.10", linux), // sin macOS: allí no cuenta
		release("0.2.0", linux, mac),
		release("0.2.2-rc.1", linux, mac),
		borrador,
		sinSuma,
		{Tag: "pruebas"},
		{Tag: "v0.9"},
	}
	casos := []struct {
		canal      Canal
		plataforma string
		quiere     string
	}{
		{Estable, linux, "0.2.0"},
		{Preview, linux, "0.2.2-rc.1"},
		{Estable, mac, "0.2.0"},
		{Estable, "linux-arm64", ""},
	}
	for _, c := range casos {
		e, hay := Elegir(rs, c.canal, c.plataforma)
		if !hay {
			if c.quiere != "" {
				t.Errorf("%s en %s: no elige nada, quiere %s", c.canal, c.plataforma, c.quiere)
			}
			continue
		}
		if e.Version.String() != c.quiere {
			t.Errorf("%s en %s: elige %s, quiere %q", c.canal, c.plataforma, e.Version, c.quiere)
		}
		if nombre := "nubeiro-" + c.quiere + "-" + c.plataforma; e.Binario.Nombre != nombre || e.Suma.Nombre != nombre+".sha256" {
			t.Errorf("%s en %s: adjuntos %q y %q", c.canal, c.plataforma, e.Binario.Nombre, e.Suma.Nombre)
		}
	}
	// MOTIVO -> Quien sigue preview recibe también las estables: si no, se
	// quedaría en la última candidata cuando sale la versión buena.
	e, _ := Elegir(append(rs, release("0.3.0", linux)), Preview, linux)
	if e.Version.String() != "0.3.0" {
		t.Errorf("preview con una estable más nueva elige %s", e.Version)
	}
	solo := []Release{release("0.1.0-alpha.1", linux)}
	if _, hay := Elegir(solo, Estable, linux); hay {
		t.Error("estable elige una alpha")
	}
}
