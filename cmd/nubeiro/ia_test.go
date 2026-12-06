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
