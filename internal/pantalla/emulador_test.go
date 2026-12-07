package pantalla

import (
	"slices"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/contexto"
)

// irAlEmulador va a la fila del emulador: el último de los fijos, antes de
// los temporales.
func irAlEmulador(a *App) {
	tecla(a, "g")
	for range 2 {
		tecla(a, "j")
	}
}

func TestContextoEnsenaElEmuladorYLoArrancaYLoPara(t *testing.T) {
	f := &falsa{emulador: "parado", pasos: []contexto.Paso{
		{Clave: "emulador", Valor: "en marcha · AWS Emulator 1.0.1046", Origen: "docker", Orden: "docker run -d --rm --name nubeiro-emulador"},
		{Clave: "contexto", Valor: "emulador · us-east-1 · 0000…0000", Origen: "STS"},
	}}
	a := abrir(t, f, "contexto")
	// En una cuenta fija, el pie es el de siempre.
	tecla(a, "g")
	if !strings.Contains(pantalla(a), "enter usar · p pegar credenciales · s iniciar sso · n nuevo · v ver órdenes · esc inicio · q salir") {
		t.Errorf("pie de una cuenta:\n%s", pantalla(a))
	}
	irAlEmulador(a)
	p := pantalla(a)
	if !strings.Contains(p, "  ▸ emulador    emulador · us-east-1        parado") ||
		!strings.Contains(p, "enter usar · a arrancar · x parar · n nuevo · v ver órdenes · esc inicio · q salir") {
		t.Errorf("fila y pie del emulador:\n%s", p)
	}

	// Un emulador no se conecta.
	tecla(a, "p")
	if !strings.Contains(pantalla(a), "«emulador» no se conecta: a lo arranca y x lo para") || len(f.pegados) > 0 {
		t.Errorf("p en el emulador:\n%s", pantalla(a))
	}

	_, cmd := a.Update(teclaDe("a"))
	if !strings.Contains(pantalla(a), "// 001  CONTEXTO · emulador · arrancar") || !strings.Contains(pantalla(a), "la primera vez construye la imagen y tarda un minuto") {
		t.Errorf("mientras arranca:\n%s", pantalla(a))
	}
	// Lo que Samu preguntó: se ve por dónde va. Primero lo que tarda…
	_, cmd = a.Update(cmd())
	if !strings.Contains(pantalla(a), "· imagen   construyendo nubeiro-aws-emulator en macmini") {
		t.Errorf("lo que tarda:\n%s", pantalla(a))
	}
	// …y cada paso en cuanto termina, sin esperar al último.
	_, cmd = a.Update(cmd())
	if p := pantalla(a); !strings.Contains(p, "✓ emulador   en marcha · AWS Emulator 1.0.1046") || strings.Contains(p, "✓ contexto") || strings.Contains(p, "construyendo") {
		t.Errorf("tras el primer paso:\n%s", p)
	}
	correr(a, cmd)
	p = pantalla(a)
	if !slices.Equal(f.emulados, []string{"emulador arrancar"}) ||
		!strings.Contains(p, "✓ emulador   en marcha · AWS Emulator 1.0.1046   [docker]") ||
		!strings.Contains(p, "✓ contexto   emulador · us-east-1 · 0000…0000    [STS]") {
		t.Errorf("emulados %v\n%s", f.emulados, p)
	}
	tecla(a, "v")
	if !strings.Contains(pantalla(a), "$ docker run -d --rm --name nubeiro-emulador") {
		t.Errorf("v enseña las órdenes:\n%s", pantalla(a))
	}
	tecla(a, "enter")
	if !strings.Contains(pantalla(a), "  ▸ emulador") {
		t.Errorf("vuelve a la lista, en el emulador:\n%s", pantalla(a))
	}
	_, cmd = a.Update(teclaDe("x"))
	correr(a, cmd)
	if !slices.Equal(f.emulados, []string{"emulador arrancar", "emulador parar"}) || !strings.Contains(pantalla(a), "// 001  CONTEXTO · emulador · parar") {
		t.Errorf("emulados %v\n%s", f.emulados, pantalla(a))
	}
}

func TestArrancarLoQueNoEsUnEmulador(t *testing.T) {
	f := &falsa{emulador: "parado"}
	a := abrir(t, f, "contexto")
	tecla(a, "a")
	if !strings.Contains(pantalla(a), "«academy» es una cuenta, no un emulador") || len(f.emulados) > 0 {
		t.Errorf("a en una cuenta:\n%s", pantalla(a))
	}
}
