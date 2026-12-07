package pantalla

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/hogar"
)

func opcionesConIA(motor, modelo, esfuerzo string) []hogar.Opcion {
	return append(opcionesDePrueba()[:8:8],
		hogar.Opcion{Clave: "ia.motor", Dato: motor, Origen: "preferencias", Apartado: "ia", Archivo: "preferencias.yaml", Que: "Con qué programa de ia pregunta nubeiro."},
		hogar.Opcion{Clave: "ia.modelo", Dato: modelo, Origen: "preferencias", Apartado: "ia", Archivo: "preferencias.yaml", Que: "El modelo del motor elegido."},
		hogar.Opcion{Clave: "ia.esfuerzo", Dato: esfuerzo, Origen: "preferencias", Apartado: "ia", Archivo: "preferencias.yaml", Que: "Cuánto piensa el modelo."},
		hogar.Opcion{Clave: "agente", Dato: "", Origen: "serie", Apartado: "ia", Archivo: "preferencias.yaml", Que: "Una orden escrita a mano."},
	)
}

func falsaConIA(motor, modelo, esfuerzo string) *falsa {
	return &falsa{
		opciones: opcionesConIA(motor, modelo, esfuerzo),
		motoresIA: []MotorIA{
			{Nombre: "claude", Titulo: "Claude, con tu suscripción", Estado: "sesión abierta · pro", Listo: true, EnUso: motor == "claude"},
			{Nombre: "openai", Titulo: "OpenAI, con tu plan de ChatGPT", Estado: "sin sesión", EnUso: motor == "openai"},
		},
		modelosIA:   []string{"gpt-5.5", "gpt-5.5-pro", "gpt-5.3-codex"},
		esfuerzosIA: []string{"low", "medium", "high"},
	}
}

func abrirOpciones(t *testing.T, f *falsa) *App {
	t.Helper()
	a := abrir(t, f, "opciones")
	a.recorta = true
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	return a
}

func TestOpcionesIALaFichaDiceComoEstanLosMotores(t *testing.T) {
	a := abrirOpciones(t, falsaConIA("claude", "opus", "high"))
	irA(t, a, "ia.motor")
	contiene(t, pantalla(a),
		"  ▸ motor             claude ",
		"    modelo            opus ",
		"    esfuerzo          high ",
		"claude  en uso · sesión abierta · pro",
		"openai  sin sesión",
		"  j/k mover · enter cambiar · e entrar · s salir · esc inicio · q salir\n")
	// Fuera del apartado de ia no salen sus teclas ni sus motores.
	irA(t, a, "alumno")
	if p := pantalla(a); strings.Contains(p, "e entrar") || strings.Contains(p, "sin sesión") {
		t.Errorf("la ia se cuela en otra opción:\n%s", p)
	}
}

func TestOpcionesIAElegirMotor(t *testing.T) {
	f := falsaConIA("claude", "", "")
	a := abrirOpciones(t, f)
	irA(t, a, "ia.motor")
	tecla(a, "enter")
	contiene(t, pantalla(a),
		"    ▸ claude    sesión abierta · pro\n",
		"      openai    sin sesión\n",
		"      ninguno   nubeiro no llama a ninguna ia\n",
		"  j/k mover · enter elegir · e entrar · esc dejarlo\n")
	tecla(a, "j")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"ia.motor", "openai"} {
		t.Fatalf("cambios: %v", f.cambios)
	}
	// Elegido uno sin sesión, se dice cómo entrar.
	contiene(t, pantalla(a), "openai no tiene sesión: pulsa e para entrar")
	tecla(a, "enter")
	tecla(a, "G")
	tecla(a, "enter")
	if len(f.cambios) != 2 || f.cambios[1] != [2]string{"ia.motor", ""} {
		t.Errorf("cambios: %v", f.cambios)
	}
}

func TestOpcionesIAEntrarSueltaLaTerminalYVuelveConLaSesion(t *testing.T) {
	f := falsaConIA("openai", "", "")
	a := abrirOpciones(t, f)
	irA(t, a, "ia.modelo")
	tecla(a, "e")
	if len(f.entradosIA) != 1 || f.entradosIA[0] != "openai" {
		t.Fatalf("no se lanzó el inicio de sesión del motor elegido: %v", f.entradosIA)
	}
	// Al volver de la terminal se mira la sesión y se dice cómo quedó.
	f.motoresIA[1].Estado, f.motoresIA[1].Listo = "sesión abierta", true
	correr(a, func() tea.Msg { return iaEntrado{motor: "openai"} })
	contiene(t, pantalla(a), "openai · sesión abierta", "openai  en uso · sesión abierta")
	if len(f.trasEntrarIA) != 1 || f.trasEntrarIA[0] != "openai" {
		t.Errorf("no se miró la sesión al volver: %v", f.trasEntrarIA)
	}
	// Desde la lista de motores, e entra con el señalado aunque no sea el elegido.
	irA(t, a, "ia.motor")
	tecla(a, "enter")
	tecla(a, "k")
	tecla(a, "e")
	if len(f.entradosIA) != 2 || f.entradosIA[1] != "claude" {
		t.Errorf("entrados: %v", f.entradosIA)
	}
	// s cierra la sesión del elegido.
	a = abrirOpciones(t, f)
	irA(t, a, "ia.motor")
	tecla(a, "s")
	if len(f.salidosIA) != 1 || f.salidosIA[0] != "openai" {
		t.Errorf("salidos: %v", f.salidosIA)
	}
	contiene(t, pantalla(a), "openai · sesión cerrada")
	// Sin motor elegido, e y s dicen qué hacer antes.
	g := falsaConIA("", "", "")
	a = abrirOpciones(t, g)
	irA(t, a, "ia.esfuerzo")
	tecla(a, "e")
	tecla(a, "enter")
	if len(g.entradosIA) != 0 || !strings.Contains(pantalla(a), "elige antes un motor: enter en «motor»") {
		t.Errorf("sin motor: %v\n%s", g.entradosIA, pantalla(a))
	}
}

func TestOpcionesIAModeloConBusqueda(t *testing.T) {
	f := falsaConIA("openai", "gpt-5.5", "")
	a := abrirOpciones(t, f)
	irA(t, a, "ia.modelo")
	tecla(a, "enter")
	// La lista sale con el cursor en el de ahora, y arriba el de serie.
	contiene(t, pantalla(a),
		"      el de serie     el que openai use si no se dice otro\n",
		"    ▸ gpt-5.5\n",
		"      gpt-5.5-pro\n",
		"      gpt-5.3-codex\n",
		"  j/k mover · f buscar · enter elegir · esc dejarlo\n")
	tecla(a, "f")
	escribir(a, "cod")
	if p := pantalla(a); !strings.Contains(p, "buscar: cod▏") || !strings.Contains(p, "    ▸ gpt-5.3-codex\n") || strings.Contains(p, "gpt-5.5-pro") {
		t.Errorf("el filtro no deja solo lo que casa:\n%s", p)
	}
	tecla(a, "enter") // deja el filtro
	tecla(a, "enter") // elige
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"ia.modelo", "gpt-5.3-codex"} {
		t.Fatalf("cambios: %v", f.cambios)
	}
	// «el de serie» quita el modelo.
	tecla(a, "enter")
	tecla(a, "g")
	tecla(a, "enter")
	if len(f.cambios) != 2 || f.cambios[1] != [2]string{"ia.modelo", ""} {
		t.Errorf("cambios: %v", f.cambios)
	}
	// Si la lista no llega (sin sesión), se dice y no se abre nada.
	f.modelosErr = "sin sesión no se pueden ver sus modelos; entra con e"
	tecla(a, "enter")
	if !strings.Contains(pantalla(a), "sin sesión no se pueden ver sus modelos") || a.arriba().(*Opciones).modo != "" {
		t.Errorf("sin lista:\n%s", pantalla(a))
	}
}

func TestOpcionesIAModeloEscritoYEsfuerzo(t *testing.T) {
	// Un motor con alias (claude) admite además un nombre entero, escrito.
	f := falsaConIA("claude", "", "")
	f.modelosIA, f.libreIA = []string{"fable", "opus"}, true
	a := abrirOpciones(t, f)
	irA(t, a, "ia.modelo")
	tecla(a, "enter")
	contiene(t, pantalla(a), "      otro…         escribe su nombre entero\n")
	tecla(a, "G")
	tecla(a, "enter")
	escribir(a, "claude-opus-5-5")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"ia.modelo", "claude-opus-5-5"} {
		t.Fatalf("cambios: %v", f.cambios)
	}
	irA(t, a, "ia.esfuerzo")
	tecla(a, "enter")
	contiene(t, pantalla(a), "    ▸ el de serie", "      low\n", "      medium\n", "      high\n")
	tecla(a, "G")
	tecla(a, "enter")
	if len(f.cambios) != 2 || f.cambios[1] != [2]string{"ia.esfuerzo", "high"} {
		t.Errorf("cambios: %v", f.cambios)
	}
}

// Sin modelo ni esfuerzo elegidos, la vista dice con cuáles se pregunta de serie.
func TestOpcionesIAEnseñaElModeloYElEsfuerzoDeSerie(t *testing.T) {
	f := falsaConIA("claude", "", "")
	f.motoresIA[0].ModeloDeSerie, f.motoresIA[0].EsfuerzoDeSerie = "opus", "medium"
	f.modelosIA, f.libreIA = []string{"fable", "opus"}, true
	a := abrirOpciones(t, f)
	irA(t, a, "ia.modelo")
	contiene(t, pantalla(a),
		"  ▸ modelo            opus ",
		"    esfuerzo          medium ",
		"ahora   sin elegir · de serie, opus")
	tecla(a, "enter")
	contiene(t, pantalla(a), "    ▸ el de serie   opus\n")
	tecla(a, "esc")
	irA(t, a, "ia.esfuerzo")
	tecla(a, "enter")
	contiene(t, pantalla(a), "    ▸ el de serie   medium\n")
	// Elegido uno, se ve el elegido.
	tecla(a, "G")
	tecla(a, "enter")
	contiene(t, pantalla(a), "  ▸ esfuerzo          high ", "ahora   high")
}

// GUARD -> Lo que Samu pidió: «no tengo ni idea de cuáles son los de nein
// (los que debería usar) y cuáles los otros, pusiste todo igual».
func TestOpcionesIALosMotoresDeNeinVanAparteDeLosSueltos(t *testing.T) {
	f := falsaConIA("claude", "", "")
	f.motoresIA = []MotorIA{
		{Nombre: "claude", Estado: "sesión abierta · pro", Listo: true, Por: "n_ein"},
		{Nombre: "claude-code", Estado: "sesión abierta · pro", Listo: true},
		{Nombre: "openai", Estado: "sesión abierta", Listo: true, Por: "n_ein"},
		{Nombre: "openai-pi", Estado: "sin sesión"},
	}
	a := abrirOpciones(t, f)
	irA(t, a, "ia.motor")
	// En la ficha, cada grupo bajo su rótulo.
	contiene(t, pantalla(a),
		"por n_ein\n",
		"claude       en uso · sesión abierta · pro",
		"sueltos\n",
		"openai-pi    sin sesión")
	tecla(a, "enter")
	contiene(t, pantalla(a), ""+
		"    por n_ein · con su sesión, sin entrar en ningún sitio más\n"+
		"    ▸ claude        sesión abierta · pro\n"+
		"      openai        sesión abierta\n"+
		"    sueltos · cada programa con su propia sesión\n"+
		"      claude-code   sesión abierta · pro\n"+
		"      openai-pi     sin sesión\n"+
		"    sin ia\n"+
		"      ninguno       nubeiro no llama a ninguna ia\n")
	// Los rótulos no se eligen: bajar una vez va al siguiente motor.
	tecla(a, "j")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"ia.motor", "openai"} {
		t.Errorf("cambios: %v", f.cambios)
	}
}
