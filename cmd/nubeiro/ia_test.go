package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

const claudeSesion = "claude auth status --json"

func piSesion(p *prueba) string {
	return "pi --agent-dir " + filepath.Join(p.rutas.Config, "ia", "openai") + " auth check --provider openai --json"
}

// conMotores deja los dos programas de ia instalados: claude con la sesión
// abierta y pi sin ella.
func conMotores(p *prueba) {
	p.hay = func(string) bool { return true }
	p.responde(claudeSesion, `{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro"}`)
	p.doble.Respuestas[piSesion(p)] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"status":"not_ready","provider":"openai","reason":"credentials_not_configured"}`)}
}

func TestIADiceQueMotoresHayYComoEstan(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	if codigo := p.correr("ia"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia\n" +
		"[ok]   claude   sesión abierta · pro                               [serie]\n" +
		"[--]   openai   sin sesión · entra con: nubeiro ia entrar openai   [serie]\n" +
		"ningún motor elegido: nubeiro ia motor <nombre>\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}

	if codigo := p.correr("ia", "motor", "claude"); codigo != 0 || p.sal.String() != "[ok]   ia.motor   claude   [preferencias]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if !strings.HasSuffix(p.leer(t, "preferencias.yaml"), "agente: \"\"\n\nia:\n  motor: claude\n") {
		t.Errorf("preferencias.yaml:\n%s", p.leer(t, "preferencias.yaml"))
	}
	p.correr("ia")
	want = "nubeiro · ia\n" +
		"[ok]   claude   en uso · sesión abierta · pro                      [serie]\n" +
		"[--]   openai   sin sesión · entra con: nubeiro ia entrar openai   [serie]\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	p.correr("ia", "--json")
	want = `{"motor":"claude","titulo":"Claude, con tu suscripción (por Claude Code)","programa":"claude","instalado":true,"sesion":true,"dice":"pro","en_uso":true}` + "\n" +
		`{"motor":"openai","titulo":"OpenAI, con tu plan de ChatGPT (por Pi)","programa":"pi","instalado":true,"sesion":false}` + "\n"
	if p.sal.String() != want {
		t.Errorf("json:\n%s\nquiero:\n%s", p.sal, want)
	}

	// Sin el programa se dice cuál falta, y no se le pregunta nada.
	p.hay = func(programa string) bool { return programa != "pi" }
	antes := cuantasPedidas(p.doble, "pi ")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[--]   openai   falta el programa pi") || cuantasPedidas(p.doble, "pi ") != antes {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestIAMotorQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	want := "[ERR] :: MOTOR_DESCONOCIDO :: motor: nadie · reason: no hay ningún motor con ese nombre; están claude, openai\n"
	if codigo := p.correr("ia", "motor", "nadie"); codigo != 2 || p.err.String() != want {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("opciones", "ia.motor", "nadie"); codigo != 2 || p.err.String() != want {
		t.Errorf("por opciones: código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("ia", "volar"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: ORDEN_DESCONOCIDA :: orden: ia volar") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Desde opciones también se elige, y sin motor no se llama a nadie.
	if codigo := p.correr("opciones", "ia.motor", "openai"); codigo != 0 || p.sal.String() != "[ok]   ia.motor   openai   [preferencias]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("opciones", "ia.motor", ""); codigo != 0 || p.sal.String() != "[ok]   ia.motor   \"\"   [preferencias]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
}

// La línea «agente:» escrita a mano sigue valiendo, y gana al motor elegido.
func TestIAConAgenteEscritoAMano(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	conAgente(t, p)
	p.correr("ia", "motor", "claude")
	p.correr("ia")
	want := "nubeiro · ia\n" +
		"[ok]   agente   mi-agente --texto · escrito a mano: gana al motor   [preferencias]\n" +
		"[ok]   claude   elegido · sesión abierta · pro                      [serie]\n" +
		"[--]   openai   sin sesión · entra con: nubeiro ia entrar openai    [serie]\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	p.responde(lineaAgente, "hola\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 0 || p.sal.String() != "hola\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "claude -p") != 0 {
		t.Errorf("con agente a mano no se lanza el motor: %v", p.doble.Pedidas)
	}
}

func TestIAConUnMotorPropio(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	escribirPropia(t, p, "ia.yaml", "motores:\n  local:\n    titulo: uno mío\n    programa: ollama\n    pregunta: ollama run llama3\n")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   local    lista para preguntar") || !strings.Contains(p.sal.String(), "[propia]\n") {
		t.Errorf("salida:\n%s%s", p.sal, p.err)
	}
	escribirPropia(t, p, "ia.yaml", "motores:\n  local:\n    programa: ollama\n")
	if codigo := p.correr("ia"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: IA_ROTA :: archivo: ~/.config/nubeiro/ia.yaml · reason: motor «local»: faltan «programa» y «pregunta»") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestDoctorDiceComoEstaLaIA(t *testing.T) {
	p := nuevaPrueba(t)
	p.responde("aws --version", "aws-cli/2.37.9 Python/3.14\n")
	p.responde("timedatectl show --property=NTPSynchronized --value", "yes\n")
	p.correr("doctor")
	if !strings.Contains(p.sal.String(), "[--]   ia              ningún motor elegido · entra con: nubeiro ia entrar <motor>\n") {
		t.Errorf("sin motor:\n%s%s", p.sal, p.err)
	}
	conMotores(p)
	p.correr("ia", "motor", "claude")
	if codigo := p.correr("doctor"); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   ia              claude · sesión abierta · pro") {
		t.Errorf("con claude: código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("ia", "motor", "openai")
	// Sin sesión no es un fallo del equipo: se dice cómo entrar.
	if codigo := p.correr("doctor"); codigo != 0 || !strings.Contains(p.sal.String(), "[--]   ia              openai · sin sesión · entra con: nubeiro ia entrar openai") {
		t.Errorf("con openai: código %d\n%s%s", codigo, p.sal, p.err)
	}
}

const claudePregunta = "claude -p --tools  --no-session-persistence"

func TestIAEntrarSueltaLaTerminalYCompruebaLaSesion(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.responde("claude auth login", "")
	if codigo := p.correr("ia", "entrar", "claude"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia · entrar · claude\n" +
		"       $ claude auth login\n" +
		"[ok]   claude   en uso · sesión abierta · pro\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	// Se lanzó el inicio de sesión del programa y, al volver, se miró la sesión.
	if got := strings.Join(p.doble.Pedidas, "\n"); got != "claude auth login\n"+claudeSesion {
		t.Errorf("pedidas:\n%s", got)
	}
	// Era el primero: queda elegido.
	p.correr("opciones", "ia.motor")
	if p.sal.String() != "[ok]   ia.motor   claude   [preferencias]\n" {
		t.Errorf("salida %q", p.sal)
	}

	// Entrar con otro no cambia el elegido: se dice cómo usarlo.
	carpeta := filepath.Join(p.rutas.Config, "ia", "openai")
	p.responde("pi --agent-dir "+carpeta+" auth login openai", "")
	p.responde(piSesion(p), `{"status":"ready","provider":"openai","authType":"oauth"}`)
	if codigo := p.correr("ia", "entrar", "openai"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want = "nubeiro · ia · entrar · openai\n" +
		"       $ pi --agent-dir " + carpeta + " auth login openai\n" +
		"[ok]   openai   sesión abierta\n" +
		"se sigue usando claude · para cambiar: nubeiro ia motor openai\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	// La sesión de pi para nubeiro va en su propia carpeta, solo para ti.
	if info, err := os.Stat(carpeta); err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
}

func TestIAEntrarQueNoTermina(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	carpeta := filepath.Join(p.rutas.Config, "ia", "openai")
	p.doble.Respuestas["pi --agent-dir "+carpeta+" auth login openai"] = orden.Respuesta{Codigo: 1}
	if codigo := p.correr("ia", "entrar", "openai"); codigo != 1 ||
		p.err.String() != "[ERR] :: SIN_SESION :: motor: openai · reason: el inicio de sesión no terminó; repite: nubeiro ia entrar openai\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	p.correr("opciones", "ia.motor")
	if p.sal.String() != "[ok]   ia.motor   \"\"   [serie]\n" {
		t.Errorf("sin sesión no se elige: %q", p.sal)
	}
	for _, c := range []struct {
		args   []string
		codigo int
		want   string
	}{
		{[]string{"entrar", "nadie"}, 2, "[ERR] :: MOTOR_DESCONOCIDO :: motor: nadie · reason: no hay ningún motor con ese nombre; están claude, openai\n"},
		{[]string{"entrar"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: di con cuál: nubeiro ia entrar <motor>; están claude, openai\n"},
		{[]string{"salir"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: di de cuál: nubeiro ia salir <motor>; están claude, openai\n"},
	} {
		if codigo := p.correr(append([]string{"ia"}, c.args...)...); codigo != c.codigo || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
	p.hay = func(programa string) bool { return programa != "pi" }
	if codigo := p.correr("ia", "entrar", "openai"); codigo != 1 ||
		p.err.String() != "[ERR] :: FALTA_PROGRAMA :: motor: openai · programa: pi · reason: no está instalado; instálalo y vuelve a entrar\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestIASalirCierraLaSesionDelMotor(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.responde("claude auth logout", "Successfully logged out\n")
	// Sin decir cuál, el elegido.
	if codigo := p.correr("ia", "salir"); codigo != 0 || p.sal.String() != "[ok]   claude   sesión cerrada\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "claude auth logout") != 1 {
		t.Errorf("pedidas: %v", p.doble.Pedidas)
	}
	carpeta := filepath.Join(p.rutas.Config, "ia", "openai")
	p.doble.Respuestas["pi --agent-dir "+carpeta+" auth logout openai"] = orden.Respuesta{Codigo: 1, Error: []byte("no se pudo\n")}
	if codigo := p.correr("ia", "salir", "openai"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: motor: openai · reason: pi terminó con salida 1: no se pudo\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestPreguntaUsaElMotorElegido(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.responde(claudePregunta, "Con la receta bucket.\n")
	if codigo := p.correr("pregunta", "cómo", "monto", "un", "bucket"); codigo != 0 || p.sal.String() != "Con la receta bucket.\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.doble.Entradas[claudePregunta], "cómo monto un bucket") {
		t.Errorf("la pregunta no le llega al motor por la entrada")
	}
}

func TestSinSesionLasOrdenesConIADicenComoEntrar(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.doble.Respuestas[claudeSesion] = orden.Respuesta{Codigo: 1, Salida: []byte(`{"loggedIn": false, "authMethod": "none"}`)}
	p.doble.Respuestas[claudePregunta] = orden.Respuesta{Codigo: 1, Error: []byte("Not logged in · Please run /login\n")}
	want := "[ERR] :: SIN_SESION :: motor: claude · reason: no has entrado o la sesión se acabó; entra con «nubeiro ia entrar claude»\n"
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != want || p.sal.String() != "" {
		t.Errorf("código %d, salida %q\nerrores: %squiero:  %s", codigo, p.sal, p.err, want)
	}
	// Con la sesión abierta, un fallo del motor es un fallo del motor.
	p.responde(claudeSesion, `{"loggedIn": true}`)
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: agente: claude · reason: terminó con salida 1: Not logged in · Please run /login\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// El fallo se lee también de la salida, que es donde lo dice claude.
	p.doble.Respuestas[claudePregunta] = orden.Respuesta{Codigo: 1, Salida: []byte("Credit balance is too low\n")}
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: agente: claude · reason: terminó con salida 1: Credit balance is too low\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Y uno que termina bien sin decir nada, también.
	p.responde(claudePregunta, "\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: agente: claude · reason: no contestó nada\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Sin el programa del motor elegido.
	p.hay = func(programa string) bool { return programa != "claude" }
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: SIN_AGENTE :: agente: claude · reason: no está instalado\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func listaDePi(p *prueba) string {
	return "pi --agent-dir " + filepath.Join(p.rutas.Config, "ia", "openai") + " --list-models"
}

const modelosDePi = "" +
	"provider  model          context  max-out  thinking  images\n" +
	"openai    gpt-5.5        272K     128K     yes       yes   \n" +
	"openai    gpt-5.5-pro    1.1M     128K     yes       yes   \n" +
	"openai    gpt-5.3-codex  400K     128K     yes       yes   \n"

func TestIAModeloYEsfuerzoSeEligenYSeUsan(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	if codigo := p.correr("ia", "modelo"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia · modelos de claude\n" +
		"  fable\n  opus\n  sonnet\n  haiku\n" +
		"elige uno: nubeiro ia modelo <modelo> · sin elegir, el que claude use de serie\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if codigo := p.correr("ia", "modelo", "opus"); codigo != 0 || p.sal.String() != "[ok]   ia.modelo   opus   [preferencias]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	p.correr("ia", "modelo")
	if !strings.Contains(p.sal.String(), "  fable\n▸ opus\n  sonnet\n") || strings.Contains(p.sal.String(), "elige uno") {
		t.Errorf("salida:\n%s", p.sal)
	}
	p.correr("ia", "modelo", "--json")
	if p.sal.String() != `{"modelo":"fable"}`+"\n"+`{"en_uso":true,"modelo":"opus"}`+"\n"+`{"modelo":"sonnet"}`+"\n"+`{"modelo":"haiku"}`+"\n" {
		t.Errorf("json:\n%s", p.sal)
	}

	p.correr("ia", "esfuerzo")
	if want := "nubeiro · ia · esfuerzos de claude\n  low\n  medium\n  high\n  xhigh\n  max\n" +
		"elige uno: nubeiro ia esfuerzo <nivel> · sin elegir, el que claude use de serie\n"; p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if codigo := p.correr("ia", "esfuerzo", "high"); codigo != 0 || p.sal.String() != "[ok]   ia.esfuerzo   high   [preferencias]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if !strings.HasSuffix(p.leer(t, "preferencias.yaml"), "\nia:\n  motor: claude\n  modelo: opus\n  esfuerzo: high\n") {
		t.Errorf("preferencias.yaml:\n%s", p.leer(t, "preferencias.yaml"))
	}
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   claude   en uso · sesión abierta · pro · modelo opus · esfuerzo high") {
		t.Errorf("salida:\n%s", p.sal)
	}

	// Y la pregunta va con ese modelo y ese esfuerzo.
	conElegidos := claudePregunta + " --model opus --effort high"
	p.responde(conElegidos, "hola, soy opus\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 0 || p.sal.String() != "hola, soy opus\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"esfuerzo", "enorme"}, "[ERR] :: ESFUERZO_NO_VALE :: motor: claude · esfuerzo: enorme · reason: claude admite low, medium, high, xhigh, max\n"},
		{[]string{"modelo", "a", "b"}, "[ERR] :: OPCION_NO_VALE :: reason: " + usoIA + "\n"},
	} {
		if codigo := p.correr(append([]string{"ia"}, c.args...)...); codigo != 2 || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
	if codigo := p.correr("opciones", "ia.esfuerzo", "enorme"); codigo != 2 || !strings.Contains(p.err.String(), "ESFUERZO_NO_VALE") {
		t.Errorf("por opciones: código %d, %s", codigo, p.err)
	}
	// Un nombre entero que no está entre los alias de claude vale tal cual, y se dice.
	if codigo := p.correr("ia", "modelo", "claude-opus-5-5"); codigo != 0 ||
		p.sal.String() != "[ok]   ia.modelo   claude-opus-5-5   [preferencias]\n[--]   aviso       no está entre los de claude (fable, opus, sonnet, haiku): se usará tal cual\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
}

func TestIAModelosDeUnMotorQueLosLista(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "openai")
	// Sin sesión no hay lista: se dice cómo entrar.
	p.falla(listaDePi(p), 1, "No models available.\n")
	if codigo := p.correr("ia", "modelo"); codigo != 1 ||
		p.err.String() != "[ERR] :: SIN_SESION :: motor: openai · reason: sin sesión no se pueden ver sus modelos; entra con «nubeiro ia entrar openai»\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	p.responde(piSesion(p), `{"status":"ready","provider":"openai","authType":"oauth"}`)
	p.responde(listaDePi(p), modelosDePi)
	if codigo := p.correr("ia", "modelo"); codigo != 0 || !strings.HasPrefix(p.sal.String(), "nubeiro · ia · modelos de openai\n  gpt-5.5\n  gpt-5.5-pro\n  gpt-5.3-codex\n") {
		t.Errorf("código %d, salida:\n%s%s", codigo, p.sal, p.err)
	}
	// Vale un trozo del nombre si solo hay uno así; el nombre entero gana a los que lo contienen.
	if codigo := p.correr("ia", "modelo", "codex"); codigo != 0 || p.sal.String() != "[ok]   ia.modelo   gpt-5.3-codex   [preferencias]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("ia", "modelo", "gpt-5.5"); codigo != 0 || p.sal.String() != "[ok]   ia.modelo   gpt-5.5   [preferencias]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	for _, c := range []struct{ modelo, want string }{
		{"gpt", "[ERR] :: MODELO_AMBIGUO :: motor: openai · modelo: gpt · reason: hay varios así: gpt-5.5, gpt-5.5-pro, gpt-5.3-codex\n"},
		{"llama", "[ERR] :: MODELO_DESCONOCIDO :: motor: openai · modelo: llama · reason: openai no tiene ninguno así; mira «nubeiro ia modelo»\n"},
	} {
		if codigo := p.correr("ia", "modelo", c.modelo); codigo != 2 || p.err.String() != c.want {
			t.Errorf("%s: código %d\nerrores: %squiero:  %s", c.modelo, codigo, p.err, c.want)
		}
		if codigo := p.correr("opciones", "ia.modelo", c.modelo); codigo != 2 || p.err.String() != c.want {
			t.Errorf("%s por opciones: código %d\nerrores: %s", c.modelo, codigo, p.err)
		}
	}
	p.correr("ia", "esfuerzo", "minimal")
	pregunta := "pi --agent-dir " + filepath.Join(p.rutas.Config, "ia", "openai") + " -p --no-tools --no-session --no-extensions --no-skills --no-prompt-templates --no-context-files --no-mcp --model openai/gpt-5.5 --thinking minimal"
	p.responde(pregunta, "hola desde openai\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 0 || p.sal.String() != "hola desde openai\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}

	// Al cambiar de motor, el modelo del otro no vale: se quita. El esfuerzo
	// se queda solo si el motor nuevo lo admite.
	p.correr("ia", "motor", "claude")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   claude   en uso · sesión abierta · pro   ") {
		t.Errorf("claude tras venir de openai con gpt-5.5 y minimal:\n%s", p.sal)
	}
	p.correr("ia", "esfuerzo", "xhigh")
	p.correr("ia", "modelo", "opus")
	p.correr("ia", "motor", "openai")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   openai   en uso · sesión abierta · esfuerzo xhigh   ") {
		t.Errorf("openai tras venir de claude con opus y xhigh:\n%s", p.sal)
	}
	// Elegir el mismo motor otra vez no borra nada.
	p.correr("ia", "modelo", "codex")
	p.correr("ia", "motor", "openai")
	p.correr("opciones", "ia.modelo")
	if p.sal.String() != "[ok]   ia.modelo   gpt-5.3-codex   [preferencias]\n" {
		t.Errorf("salida %q", p.sal)
	}
}

func TestSinMotorNoHayModelosNiEsfuerzos(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	want := "[ERR] :: SIN_AGENTE :: reason: no hay ninguna ia elegida; entra con «nubeiro ia entrar claude» o «nubeiro ia entrar openai»\n"
	for _, args := range [][]string{{"modelo"}, {"modelo", "opus"}, {"esfuerzo"}, {"esfuerzo", "high"}} {
		if codigo := p.correr(append([]string{"ia"}, args...)...); codigo != 1 || p.err.String() != want {
			t.Errorf("%v: código %d, %s", args, codigo, p.err)
		}
	}
}

// --modelo y --esfuerzo valen para una sola orden, en las cuatro órdenes con ia.
func TestModeloYEsfuerzoParaUnaSolaOrden(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.correr("ia", "modelo", "opus")
	p.correr("ia", "esfuerzo", "high")
	// Una ejecución fallada, para arreglo, y un enunciado en un fichero.
	p.cuentaVacia("cloud-samu")
	p.falla("aws ec2 run-instances --instance-type t9.enorme --subnet vpc-0a1b2c3d"+awsAcademy, 254, "An error occurred (InvalidParameterValue) when calling the RunInstances operation: no")
	p.correr("receta", "red", "--variante", "lab", "--valor", "tipo=t9.enorme", "--si")
	enunciado := filepath.Join(t.TempDir(), "enunciado.txt")
	if err := os.WriteFile(enunciado, []byte("monta una vpc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	deEstaVez := claudePregunta + " --model sonnet --effort low"
	for _, args := range [][]string{
		{"pregunta", "--modelo", "sonnet", "cómo", "va", "--esfuerzo", "low"},
		{"arreglo", "1", "--modelo=sonnet", "--esfuerzo=low"},
		{"enunciado", enunciado, "--modelo", "sonnet", "--esfuerzo", "low"},
		{"receta", "nueva", "mi-red", "--esfuerzo", "low", "--modelo", "sonnet", "--desde", "una", "vpc"},
	} {
		antes := cuantasPedidas(p.doble, deEstaVez)
		p.correr(args...)
		if cuantasPedidas(p.doble, deEstaVez) != antes+1 {
			t.Errorf("%v: no se preguntó con el modelo y el esfuerzo de esta vez:\n%s\n%s", args, strings.Join(p.doble.Pedidas[len(p.doble.Pedidas)-3:], "\n"), p.err)
		}
	}
	// A la pregunta no le llegan las opciones como texto.
	if strings.Contains(p.doble.Entradas[deEstaVez], "--modelo") {
		t.Errorf("las opciones se colaron en la petición")
	}
	// Lo guardado no cambia, y la siguiente orden vuelve a ello.
	p.correr("pregunta", "hola")
	if cuantasPedidas(p.doble, claudePregunta+" --model opus --effort high") != 1 {
		t.Errorf("la siguiente no usó lo guardado: %v", p.doble.Pedidas[len(p.doble.Pedidas)-2:])
	}
	for _, c := range []struct {
		args   []string
		codigo int
		want   string
	}{
		{[]string{"pregunta", "hola", "--esfuerzo", "enorme"}, 2, "[ERR] :: ESFUERZO_NO_VALE :: motor: claude · esfuerzo: enorme · reason: claude admite low, medium, high, xhigh, max\n"},
		{[]string{"pregunta", "hola", "--modelo"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: di cuál: --modelo <modelo>\n"},
		// En las demás órdenes no es una opción suya.
		{[]string{"recetas", "--modelo", "opus"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: nubeiro recetas [--por tema|modulo|servicio] [--json]\n"},
	} {
		if codigo := p.correr(c.args...); codigo != c.codigo || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
	// Con el agente escrito a mano, el modelo va en su línea: aquí no vale.
	conAgente(t, p)
	if codigo := p.correr("pregunta", "hola", "--modelo", "sonnet"); codigo != 2 ||
		p.err.String() != "[ERR] :: OPCION_NO_VALE :: reason: con «agente:» escrito a mano, el modelo y el esfuerzo van en esa línea; quítala para usar el motor (nubeiro opciones agente --quitar)\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

// La vista de opciones hace con la ia lo mismo que las órdenes de «nubeiro ia».
func TestLaVistaDeOpcionesConLaIA(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	f := &fuente{a: p.app}
	ms, err := f.MotoresIA()
	if err != nil || len(ms) != 2 {
		t.Fatalf("motores: %v %v", ms, err)
	}
	if ms[0].Nombre != "claude" || ms[0].Estado != "sesión abierta · pro" || !ms[0].Listo || ms[0].EnUso {
		t.Errorf("claude: %+v", ms[0])
	}
	if ms[1].Nombre != "openai" || ms[1].Estado != "sin sesión" || ms[1].Listo {
		t.Errorf("openai: %+v", ms[1])
	}
	// Sin motor no hay modelos ni esfuerzos que elegir, y se dice con cuál entrar.
	if _, _, err := f.ModelosIA(); err == nil || !strings.Contains(err.Error(), "no hay ninguna ia elegida; entra con") {
		t.Errorf("modelos sin motor: %v", err)
	}

	// Entrar: la orden es el inicio de sesión del programa, con su carpeta hecha.
	carpeta := filepath.Join(p.rutas.Config, "ia", "openai")
	cmd, err := f.EntrarIA("openai")
	if err != nil || strings.Join(cmd.Args, " ") != "pi --agent-dir "+carpeta+" auth login openai" {
		t.Fatalf("orden de entrar: %v %v", cmd, err)
	}
	if info, err := os.Stat(carpeta); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
	// Si al volver no hay sesión, se dice; si la hay, queda elegido el primero.
	if _, err := f.TrasEntrarIA("openai"); err == nil || err.Error() != "openai · el inicio de sesión no terminó; repite con e" {
		t.Errorf("sin sesión al volver: %v", err)
	}
	p.responde(piSesion(p), `{"status":"ready","provider":"openai","authType":"oauth"}`)
	if texto, err := f.TrasEntrarIA("openai"); err != nil || texto != "openai · en uso · sesión abierta" {
		t.Errorf("al volver: %q %v", texto, err)
	}
	if ms, _ := f.MotoresIA(); !ms[1].EnUso || ms[0].EnUso {
		t.Errorf("tras entrar, el elegido es openai: %+v", ms)
	}
	p.responde(listaDePi(p), modelosDePi)
	if modelos, libre, err := f.ModelosIA(); err != nil || libre || strings.Join(modelos, ",") != "gpt-5.5,gpt-5.5-pro,gpt-5.3-codex" {
		t.Errorf("modelos: %v %v %v", modelos, libre, err)
	}
	if niveles, err := f.EsfuerzosIA(); err != nil || strings.Join(niveles, ",") != "off,minimal,low,medium,high,xhigh,max" {
		t.Errorf("esfuerzos: %v %v", niveles, err)
	}
	if err := f.CambiarOpcion("ia.modelo", "gpt-5.3-codex"); err != nil {
		t.Fatal(err)
	}
	// Con claude, la lista son alias y vale además un nombre escrito.
	if err := f.CambiarOpcion("ia.motor", "claude"); err != nil {
		t.Fatal(err)
	}
	if modelos, libre, err := f.ModelosIA(); err != nil || !libre || strings.Join(modelos, ",") != "fable,opus,sonnet,haiku" {
		t.Errorf("modelos de claude: %v %v %v", modelos, libre, err)
	}
	p.responde("claude auth logout", "")
	if err := f.SalirIA("claude"); err != nil || cuantasPedidas(p.doble, "claude auth logout") != 1 {
		t.Errorf("salir: %v", err)
	}
	// Lo que no se puede, con su razón.
	p.hay = func(programa string) bool { return programa != "pi" }
	if _, err := f.EntrarIA("openai"); err == nil || err.Error() != "falta el programa pi: instálalo y vuelve a entrar" {
		t.Errorf("sin programa: %v", err)
	}
	if _, err := f.EntrarIA("nadie"); err == nil || err.Error() != "no hay ningún motor con ese nombre; están claude, openai" {
		t.Errorf("motor que no existe: %v", err)
	}
}
