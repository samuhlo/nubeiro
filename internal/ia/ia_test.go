package ia

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

func deSerie(t *testing.T, propias ...string) Motores {
	t.Helper()
	fuentes := [][]byte{catalogo.MotoresIA}
	for _, p := range propias {
		fuentes = append(fuentes, []byte(p))
	}
	ms, err := Cargar(fuentes...)
	if err != nil {
		t.Fatal(err)
	}
	return ms
}

func sitio(d *orden.Doble) Sitio {
	return Sitio{
		Lanzador: d,
		Carpeta:  func(motor string) string { return "/cfg/ia/" + motor },
		Hay:      func(string) bool { return true },
	}
}

func TestLosMotoresDeSerie(t *testing.T) {
	ms := deSerie(t)
	if !reflect.DeepEqual(ms.Nombres, []string{"claude", "openai"}) {
		t.Fatalf("motores: %v", ms.Nombres)
	}
	claude, _ := ms.Motor("claude")
	openai, _ := ms.Motor("openai")
	s := sitio(&orden.Doble{})
	for _, c := range []struct {
		m    Motor
		e    Eleccion
		want string
	}{
		{claude, Eleccion{}, `claude -p --tools  --no-session-persistence`},
		{claude, Eleccion{Modelo: "opus", Esfuerzo: "high"}, `claude -p --tools  --no-session-persistence --model opus --effort high`},
		{openai, Eleccion{Modelo: "gpt-5.5"}, `pi --agent-dir /cfg/ia/openai -p --no-tools --no-session --no-extensions --no-skills --no-prompt-templates --no-context-files --no-mcp --model openai/gpt-5.5`},
		{openai, Eleccion{Esfuerzo: "low"}, `pi --agent-dir /cfg/ia/openai -p --no-tools --no-session --no-extensions --no-skills --no-prompt-templates --no-context-files --no-mcp --thinking low`},
	} {
		if got := strings.Join(s.LineaPregunta(c.m, c.e), " "); got != c.want {
			t.Errorf("%s %v:\n%s\nquiero:\n%s", c.m.Nombre, c.e, got, c.want)
		}
	}
	// BLINDAJE -> La ia de dentro no lleva herramientas (ADR 0007): la orden
	// de preguntar de cada motor de serie las quita.
	if args := s.LineaPregunta(claude, Eleccion{}); args[2] != "--tools" || args[3] != "" {
		t.Errorf("claude tiene que ir con --tools \"\": %q", args)
	}
	if !strings.Contains(openai.Pregunta, "--no-tools") || !strings.Contains(openai.Pregunta, "--no-mcp") || !strings.Contains(openai.Pregunta, "--no-extensions") {
		t.Errorf("pi tiene que ir sin herramientas: %s", openai.Pregunta)
	}
	if got := strings.Join(s.Args(openai, openai.Entrar, Eleccion{}), " "); got != "pi --agent-dir /cfg/ia/openai auth login openai" {
		t.Errorf("entrar: %s", got)
	}
}

func TestMirarLaSesion(t *testing.T) {
	ms := deSerie(t)
	claude, _ := ms.Motor("claude")
	openai, _ := ms.Motor("openai")
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"claude auth status --json":                                         {Salida: []byte(`{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro"}`)},
		"pi --agent-dir /cfg/ia/openai auth check --provider openai --json": {Codigo: 1, Salida: []byte(`{"status":"not_ready","provider":"openai","reason":"credentials_not_configured"}`)},
	}}
	s := sitio(d)
	if e := s.Mirar(context.Background(), claude); e != (Estado{Instalado: true, Sesion: true, Dice: "pro"}) {
		t.Errorf("claude: %+v", e)
	}
	if e := s.Mirar(context.Background(), openai); e != (Estado{Instalado: true}) {
		t.Errorf("openai sin sesión: %+v", e)
	}
	d.Respuestas["claude auth status --json"] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"loggedIn": false, "authMethod": "none"}`)}
	d.Respuestas["pi --agent-dir /cfg/ia/openai auth check --provider openai --json"] = orden.Respuesta{Salida: []byte(`{"status":"ready","provider":"openai","authType":"oauth"}`)}
	if e := s.Mirar(context.Background(), claude); e != (Estado{Instalado: true}) {
		t.Errorf("claude sin sesión: %+v", e)
	}
	if e := s.Mirar(context.Background(), openai); e != (Estado{Instalado: true, Sesion: true}) {
		t.Errorf("openai: %+v", e)
	}
	// Sin el programa no se lanza nada.
	antes := len(d.Pedidas)
	s.Hay = func(string) bool { return false }
	if e := s.Mirar(context.Background(), claude); e != (Estado{}) || len(d.Pedidas) != antes {
		t.Errorf("sin programa: %+v, pedidas %v", e, d.Pedidas[antes:])
	}
}

func TestModelosDeLaListaYDeLaOrden(t *testing.T) {
	ms := deSerie(t)
	claude, _ := ms.Motor("claude")
	openai, _ := ms.Motor("openai")
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"pi --agent-dir /cfg/ia/openai --list-models": {Salida: []byte("" +
			"provider  model          context  max-out  thinking  images\n" +
			"openai    gpt-5.5        272K     128K     yes       yes   \n" +
			"openai    gpt-5.3-codex  400K     128K     yes       yes   \n" +
			"anthropic claude-opus    200K     64K      yes       yes   \n")},
	}}
	s := sitio(d)
	if modelos, fija, err := s.Modelos(context.Background(), claude); err != nil || !fija || !reflect.DeepEqual(modelos, []string{"fable", "opus", "sonnet", "haiku"}) {
		t.Errorf("claude: %v %v %v", modelos, fija, err)
	}
	if modelos, fija, err := s.Modelos(context.Background(), openai); err != nil || fija || !reflect.DeepEqual(modelos, []string{"gpt-5.5", "gpt-5.3-codex"}) {
		t.Errorf("openai: %v %v %v", modelos, fija, err)
	}
	d.Respuestas["pi --agent-dir /cfg/ia/openai --list-models"] = orden.Respuesta{Codigo: 1, Error: []byte("No models available.\n")}
	if _, _, err := s.Modelos(context.Background(), openai); err == nil || !strings.Contains(err.Error(), "No models available") {
		t.Errorf("sin sesión: %v", err)
	}
}

func TestUnMotorPropioGanaYSeSuma(t *testing.T) {
	ms := deSerie(t, `motores:
  local:
    titulo: uno mío
    programa: ollama
    pregunta: ollama run llama3
  claude:
    programa: claude
    pregunta: claude -p --tools "" --bare
`)
	if !reflect.DeepEqual(ms.Nombres, []string{"claude", "openai", "local"}) {
		t.Errorf("motores: %v", ms.Nombres)
	}
	if m, _ := ms.Motor("claude"); m.Pregunta != `claude -p --tools "" --bare` || m.Entrar != "" {
		t.Errorf("el propio gana entero: %+v", m)
	}
	// Uno sin sesión que mirar ni lista de modelos se da por bueno y lo dice.
	local, _ := ms.Motor("local")
	s := sitio(&orden.Doble{})
	if e := s.Mirar(context.Background(), local); !e.Sesion {
		t.Errorf("local: %+v", e)
	}
	if _, _, err := s.Modelos(context.Background(), local); err != ErrSinLista {
		t.Errorf("local: %v", err)
	}
	for _, malo := range []string{
		"motores:\n  x:\n    programa: x\n",
		"motores:\n  x:\n    programa: x\n    pregunta: x\n    pregunto: y\n",
		"motores:\n  x:\n    programa: x\n    pregunta: \"x 'sin cerrar\"\n",
	} {
		if _, err := Cargar([]byte(malo)); err == nil {
			t.Errorf("tendría que fallar:\n%s", malo)
		}
	}
}
