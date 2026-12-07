package ia

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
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

// cfg es la carpeta de configuración de la prueba: ahí va la de cada motor.
var cfg string

func sitio(t *testing.T, d *orden.Doble) Sitio {
	t.Helper()
	cfg = t.TempDir()
	return Sitio{
		Lanzador: d,
		Carpeta:  func(motor string) string { return filepath.Join(cfg, motor) },
		Hay:      func(string) bool { return true },
	}
}

func motores(t *testing.T) (claude, openai, claudeCode, openaiPi Motor) {
	t.Helper()
	ms := deSerie(t)
	if !reflect.DeepEqual(ms.Nombres, []string{"claude", "openai", "claude-code", "openai-pi"}) {
		t.Fatalf("motores: %v", ms.Nombres)
	}
	claude, _ = ms.Motor("claude")
	openai, _ = ms.Motor("openai")
	claudeCode, _ = ms.Motor("claude-code")
	openaiPi, _ = ms.Motor("openai-pi")
	return
}

func TestLosMotoresDeSerie(t *testing.T) {
	claude, openai, claudeCode, openaiPi := motores(t)
	s := sitio(t, &orden.Doble{})
	for _, c := range []struct {
		m    Motor
		e    Eleccion
		want string
	}{
		// Los dos primeros van por n_ein, con su sesión y desde una carpeta neutra.
		{claude, Eleccion{}, `nein -project CFG/claude -runtime claude -- -p --tools  --no-session-persistence`},
		{claude, Eleccion{Modelo: "opus", Esfuerzo: "high"}, `nein -project CFG/claude -runtime claude -- -p --tools  --no-session-persistence --model opus --effort high`},
		{openai, Eleccion{Modelo: "gpt-6-luna"}, `nein -project CFG/openai -runtime pi -- -p --no-tools --no-mcp --no-session --no-context-files --no-skills --no-prompt-templates --model openai/gpt-6-luna`},
		{openai, Eleccion{Esfuerzo: "low"}, `nein -project CFG/openai -runtime pi -- -p --no-tools --no-mcp --no-session --no-context-files --no-skills --no-prompt-templates --thinking low`},
		// Los sueltos, cada uno con su programa.
		{claudeCode, Eleccion{Modelo: "opus"}, `claude -p --tools  --no-session-persistence --model opus`},
		{openaiPi, Eleccion{Modelo: "gpt-5.5"}, `pi --agent-dir CFG/openai-pi -p --no-tools --no-session --no-extensions --no-skills --no-prompt-templates --no-context-files --no-mcp --model openai/gpt-5.5`},
	} {
		if got := strings.ReplaceAll(strings.Join(s.LineaPregunta(c.m, c.e), " "), cfg, "CFG"); got != c.want {
			t.Errorf("%s %v:\n%s\nquiero:\n%s", c.m.Nombre, c.e, got, c.want)
		}
	}
	// BLINDAJE -> La ia de dentro no lleva herramientas (ADR 0007): la orden
	// de preguntar de cada motor de serie las quita.
	for _, m := range []Motor{claude, claudeCode} {
		args := s.LineaPregunta(m, Eleccion{})
		if i := slices.Index(args, "--tools"); i < 0 || args[i+1] != "" {
			t.Errorf("%s tiene que ir con --tools \"\": %q", m.Nombre, args)
		}
	}
	for _, m := range []Motor{openai, openaiPi} {
		if !strings.Contains(m.Pregunta, "--no-tools") || !strings.Contains(m.Pregunta, "--no-mcp") {
			t.Errorf("%s tiene que ir sin herramientas: %s", m.Nombre, m.Pregunta)
		}
	}
	if got := strings.Join(s.Args(openaiPi, openaiPi.Entrar, Eleccion{}), " "); got != "pi --agent-dir "+filepath.Join(cfg, "openai-pi")+" auth login openai" {
		t.Errorf("entrar: %s", got)
	}
	// La carpeta que nombra una orden existe al lanzarla, y solo la lee su dueño.
	if info, err := os.Stat(filepath.Join(cfg, "openai-pi")); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
	if _, err := os.Stat(filepath.Join(cfg, "claude-code")); !os.IsNotExist(err) {
		t.Errorf("un motor que no nombra su carpeta no la crea: %v", err)
	}
	// El de openai por n_ein no tiene orden de entrar: dice cómo se entra.
	if openai.Entrar != "" || openai.ComoEntrar != "abre n_ein, entra en Pi y escribe /login" {
		t.Errorf("openai: %q %q", openai.Entrar, openai.ComoEntrar)
	}
}

const modelosDeNein = "" +
	"provider       model            context  max-out  thinking  images\n" +
	"claude-bridge  claude-fable-5   1M       128K     yes       yes   \n" +
	"nein           auto             400K     128K     yes       yes   \n" +
	"openai         gpt-6-luna       272K     128K     yes       yes   \n" +
	"openai         gpt-5.3-codex    400K     128K     yes       yes   \n"

func TestMirarLaSesion(t *testing.T) {
	claude, openai, claudeCode, openaiPi := motores(t)
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{}}
	s := sitio(t, d)
	en := func(motor, resto string) string {
		return "nein -project " + filepath.Join(cfg, motor) + " -runtime " + resto
	}
	piSuelto := "pi --agent-dir " + filepath.Join(cfg, "openai-pi") + " auth check --provider openai --json"
	d.Respuestas[en("claude", "claude -- auth status --json")] = orden.Respuesta{Salida: []byte(`{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro"}`)}
	d.Respuestas[en("openai", "pi -- --list-models")] = orden.Respuesta{Salida: []byte(modelosDeNein)}
	d.Respuestas["claude auth status --json"] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"loggedIn": false, "authMethod": "none"}`)}
	d.Respuestas[piSuelto] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"status":"not_ready","provider":"openai","reason":"credentials_not_configured"}`)}
	for _, c := range []struct {
		m    Motor
		want Estado
	}{
		{claude, Estado{Instalado: true, Sesion: true, Dice: "pro"}},
		{openai, Estado{Instalado: true, Sesion: true}},
		{claudeCode, Estado{Instalado: true}},
		{openaiPi, Estado{Instalado: true}},
	} {
		if e := s.Mirar(context.Background(), c.m); e != c.want {
			t.Errorf("%s: %+v, quiero %+v", c.m.Nombre, e, c.want)
		}
	}
	// Al revés: n_ein sin sesión de openai (no lista sus modelos) y los sueltos con ella.
	d.Respuestas[en("claude", "claude -- auth status --json")] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"loggedIn": false}`)}
	d.Respuestas[en("openai", "pi -- --list-models")] = orden.Respuesta{Salida: []byte("provider  model\nclaude-bridge  claude-fable-5\n")}
	d.Respuestas["claude auth status --json"] = orden.Respuesta{Salida: []byte(`{"loggedIn": true, "subscriptionType": "max"}`)}
	d.Respuestas[piSuelto] = orden.Respuesta{Salida: []byte(`{"status":"ready","provider":"openai","authType":"oauth"}`)}
	for _, c := range []struct {
		m    Motor
		want Estado
	}{
		{claude, Estado{Instalado: true}},
		{openai, Estado{Instalado: true}},
		{claudeCode, Estado{Instalado: true, Sesion: true, Dice: "max"}},
		{openaiPi, Estado{Instalado: true, Sesion: true}},
	} {
		if e := s.Mirar(context.Background(), c.m); e != c.want {
			t.Errorf("%s: %+v, quiero %+v", c.m.Nombre, e, c.want)
		}
	}
	// Sin el programa no se lanza nada.
	antes := len(d.Pedidas)
	s.Hay = func(string) bool { return false }
	if e := s.Mirar(context.Background(), claude); e != (Estado{}) || len(d.Pedidas) != antes {
		t.Errorf("sin programa: %+v, pedidas %v", e, d.Pedidas[antes:])
	}
}

func TestModelosDeLaListaYDeLaOrden(t *testing.T) {
	claude, openai, _, _ := motores(t)
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{}}
	s := sitio(t, d)
	lista := "nein -project " + filepath.Join(cfg, "openai") + " -runtime pi -- --list-models"
	d.Respuestas[lista] = orden.Respuesta{Salida: []byte(modelosDeNein)}
	if modelos, fija, err := s.Modelos(context.Background(), claude); err != nil || !fija || !reflect.DeepEqual(modelos, []string{"fable", "opus", "sonnet", "haiku"}) {
		t.Errorf("claude: %v %v %v", modelos, fija, err)
	}
	// De lo que lista n_ein, solo los de openai: los de claude van por su motor.
	if modelos, fija, err := s.Modelos(context.Background(), openai); err != nil || fija || !reflect.DeepEqual(modelos, []string{"gpt-6-luna", "gpt-5.3-codex"}) {
		t.Errorf("openai: %v %v %v", modelos, fija, err)
	}
	d.Respuestas[lista] = orden.Respuesta{Codigo: 1, Error: []byte("No models available.\n")}
	if _, _, err := s.Modelos(context.Background(), openai); err == nil || !strings.Contains(err.Error(), "No models available") {
		t.Errorf("sin sesión: %v", err)
	}
}

// De serie, cada motor pregunta con un modelo capaz y esfuerzo medio: lo que
// nubeiro pregunta son decisiones de arquitectura y cosas que se montan en
// la nube. Lo elegido gana a lo de serie, y lo de una sola orden a lo elegido.
func TestElModeloYElEsfuerzoDeSerie(t *testing.T) {
	claude, openai, claudeCode, openaiPi := motores(t)
	for _, c := range []struct {
		m    Motor
		want Eleccion
	}{
		{claude, Eleccion{Modelo: "opus", Esfuerzo: "medium"}},
		{claudeCode, Eleccion{Modelo: "opus", Esfuerzo: "medium"}},
		{openai, Eleccion{Modelo: "gpt-6.2-sol", Esfuerzo: "medium"}},
		{openaiPi, Eleccion{Modelo: "gpt-6.2-sol", Esfuerzo: "medium"}},
	} {
		if c.m.DeSerie != c.want {
			t.Errorf("%s de serie: %+v, quiero %+v", c.m.Nombre, c.m.DeSerie, c.want)
		}
		if !slices.Contains(c.m.Esfuerzos, c.m.DeSerie.Esfuerzo) {
			t.Errorf("%s: su esfuerzo de serie no está entre los que admite", c.m.Nombre)
		}
	}
	for _, c := range []struct {
		elegidas []Eleccion
		want     Eleccion
	}{
		{nil, Eleccion{"opus", "medium"}},
		{[]Eleccion{{}, {Modelo: "sonnet"}}, Eleccion{"sonnet", "medium"}},
		{[]Eleccion{{Esfuerzo: "low"}, {Modelo: "sonnet", Esfuerzo: "high"}}, Eleccion{"sonnet", "low"}},
		{[]Eleccion{{Modelo: "haiku", Esfuerzo: "max"}, {Modelo: "sonnet", Esfuerzo: "high"}}, Eleccion{"haiku", "max"}},
	} {
		if got := claude.Con(c.elegidas...); got != c.want {
			t.Errorf("%v: %+v, quiero %+v", c.elegidas, got, c.want)
		}
	}
	// Un motor propio que no dice nada de serie deja elegir al programa.
	ms := deSerie(t, "motores:\n  local:\n    programa: ollama\n    pregunta: ollama run llama3\n")
	if local, _ := ms.Motor("local"); local.Con() != (Eleccion{}) {
		t.Errorf("local: %+v", local.Con())
	}
}

// GUARD -> Samu no distinguía los motores de n_ein de los sueltos: cada uno
// dice por quién va, y de ahí sale el grupo en el que se enseña.
func TestLosMotoresDicenPorQuienVan(t *testing.T) {
	claude, openai, claudeCode, openaiPi := motores(t)
	if claude.Por != "n_ein" || openai.Por != "n_ein" || claudeCode.Por != "" || openaiPi.Por != "" {
		t.Errorf("por: %q %q %q %q", claude.Por, openai.Por, claudeCode.Por, openaiPi.Por)
	}
	ms := deSerie(t, `motores:
  local:
    programa: ollama
    pregunta: ollama run llama3
  otro:
    programa: nein
    por: n_ein
    pregunta: nein -runtime otro
`)
	var grupos []string
	for _, g := range ms.Grupos() {
		grupos = append(grupos, g.Por+": "+strings.Join(g.Nombres, " "))
	}
	// Los que van por otro programa, primero y juntos; los sueltos, al final.
	if want := []string{"n_ein: claude openai otro", ": claude-code openai-pi local"}; !reflect.DeepEqual(grupos, want) {
		t.Errorf("grupos = %q, quiero %q", grupos, want)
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
	if !reflect.DeepEqual(ms.Nombres, []string{"claude", "openai", "claude-code", "openai-pi", "local"}) {
		t.Errorf("motores: %v", ms.Nombres)
	}
	if m, _ := ms.Motor("claude"); m.Pregunta != `claude -p --tools "" --bare` || m.Entrar != "" {
		t.Errorf("el propio gana entero: %+v", m)
	}
	// Uno sin sesión que mirar ni lista de modelos se da por bueno y lo dice.
	local, _ := ms.Motor("local")
	s := sitio(t, &orden.Doble{})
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
		"motores:\n  x:\n    programa: x\n    pregunta: x\n    sesion: { orden: x, contiene: \"(\" }\n",
	} {
		if _, err := Cargar([]byte(malo)); err == nil {
			t.Errorf("tendría que fallar:\n%s", malo)
		}
	}
}
