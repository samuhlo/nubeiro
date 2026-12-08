package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// Las órdenes de los motores de serie, como las lanza nubeiro: los dos
// primeros por n_ein, desde la carpeta del motor.
func carpetaIA(p *prueba, motor string) string { return filepath.Join(p.rutas.Config, "ia", motor) }

func porNein(p *prueba, motor, resto string) string {
	return "nein -project " + carpetaIA(p, motor) + " -runtime " + resto
}

func claudeSesion(p *prueba) string { return porNein(p, "claude", "claude -- auth status --json") }

// claudeBase es la orden de preguntar sin modelo ni esfuerzo; claudePregunta,
// con los de serie del motor, que es como sale si no se ha elegido nada.
func claudeBase(p *prueba) string {
	return porNein(p, "claude", "claude -- -p --tools  --no-session-persistence")
}
func claudePregunta(p *prueba) string { return claudeBase(p) + " --model opus --effort medium" }

// La sesión de openai se mira en lo que lista el Pi de n_ein: es la misma
// orden que da sus modelos.
func openaiLista(p *prueba) string { return porNein(p, "openai", "pi -- --list-models") }
func openaiBase(p *prueba) string {
	return porNein(p, "openai", "pi -- -p --no-tools --no-mcp --no-session --no-context-files --no-skills --no-prompt-templates")
}
func openaiPregunta(p *prueba) string {
	return openaiBase(p) + " --model openai/gpt-6.2-sol --thinking medium"
}

const (
	claudeConSesion = `{"loggedIn": true, "authMethod": "claude.ai", "subscriptionType": "pro"}`
	claudeSinSesion = `{"loggedIn": false, "authMethod": "none"}`
	// Lo que lista el Pi de n_ein con la sesión de openai abierta, y sin ella.
	modelosDeNein = "" +
		"provider       model          context  max-out  thinking  images\n" +
		"claude-bridge  claude-fable-5 1M       128K     yes       yes   \n" +
		"openai         gpt-5.5        272K     128K     yes       yes   \n" +
		"openai         gpt-5.5-pro    1.1M     128K     yes       yes   \n" +
		"openai         gpt-5.3-codex  400K     128K     yes       yes   \n"
	modelosSinOpenai = "" +
		"provider       model          context  max-out  thinking  images\n" +
		"claude-bridge  claude-fable-5 1M       128K     yes       yes   \n"
)

// conMotores deja el equipo como el de quien trabaja con n_ein: su claude con
// la sesión abierta y su pi sin la de openai. Los programas sueltos están
// instalados y sin sesión.
func conMotores(p *prueba) {
	p.hay = func(string) bool { return true }
	p.responde(claudeSesion(p), claudeConSesion)
	p.responde(openaiLista(p), modelosSinOpenai)
	p.doble.Respuestas["claude auth status --json"] = orden.Respuesta{Codigo: 1, Salida: []byte(claudeSinSesion)}
	p.doble.Respuestas["pi --agent-dir "+carpetaIA(p, "openai-pi")+" auth check --provider openai --json"] =
		orden.Respuesta{Codigo: 1, Salida: []byte(`{"status":"not_ready","provider":"openai","reason":"credentials_not_configured"}`)}
}

func TestIADiceQueMotoresHayYComoEstan(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	if codigo := p.correr("ia"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia\n" +
		"// por n_ein · con su sesión, sin entrar en ningún sitio más\n" +
		"[ok]   claude        sesión abierta · pro                                    [serie]\n" +
		"[--]   openai        sin sesión · abre n_ein, entra en Pi y escribe /login   [serie]\n" +
		"// sueltos · cada programa con su propia sesión\n" +
		"[--]   claude-code   sin sesión · entra con: nubeiro ia entrar claude-code   [serie]\n" +
		"[--]   openai-pi     sin sesión · entra con: nubeiro ia entrar openai-pi     [serie]\n" +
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
	if !strings.Contains(p.sal.String(), "[ok]   claude        en uso · sesión abierta · pro · de serie: opus · medium ") || strings.Contains(p.sal.String(), "ningún motor elegido") {
		t.Errorf("salida:\n%s", p.sal)
	}
	p.correr("ia", "--json")
	want = `{"motor":"claude","titulo":"Claude, con la sesión de n_ein","programa":"nein","por":"n_ein","instalado":true,"sesion":true,"dice":"pro","en_uso":true,"modelo":"opus","esfuerzo":"medium"}` + "\n" +
		`{"motor":"openai","titulo":"OpenAI, con la sesión de n_ein","programa":"nein","por":"n_ein","instalado":true,"sesion":false}` + "\n" +
		`{"motor":"claude-code","titulo":"Claude, con la sesión de Claude Code suelto","programa":"claude","instalado":true,"sesion":false}` + "\n" +
		`{"motor":"openai-pi","titulo":"OpenAI, con un Pi suelto y su propia sesión","programa":"pi","instalado":true,"sesion":false}` + "\n"
	if p.sal.String() != want {
		t.Errorf("json:\n%s\nquiero:\n%s", p.sal, want)
	}

	// Sin el programa se dice cuál falta, y no se le pregunta nada.
	p.hay = func(programa string) bool { return programa != "nein" }
	antes := cuantasPedidas(p.doble, "nein ")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[--]   claude        en uso · falta el programa nein") ||
		!strings.Contains(p.sal.String(), "[--]   openai        falta el programa nein") || cuantasPedidas(p.doble, "nein ") != antes {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestIAMotorQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	want := "[ERR] :: MOTOR_DESCONOCIDO :: motor: nadie · reason: no hay ningún motor con ese nombre; están claude, openai, claude-code, openai-pi\n"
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
	for _, trozo := range []string{
		"[ok]   agente        mi-agente --texto · escrito a mano: gana al motor ",
		"[preferencias]\n",
		"[ok]   claude        elegido · sesión abierta · pro ",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	p.responde(lineaAgente, "hola\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 0 || p.sal.String() != "hola\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, " -p ") != 0 {
		t.Errorf("con agente a mano no se lanza el motor: %v", p.doble.Pedidas)
	}
}

func TestIAConUnMotorPropio(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	escribirPropia(t, p, "ia.yaml", "motores:\n  local:\n    titulo: uno mío\n    programa: ollama\n    pregunta: ollama run llama3\n")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   local         lista para preguntar") || !strings.Contains(p.sal.String(), "[propia]\n") {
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
	if codigo := p.correr("doctor"); codigo != 0 || !strings.Contains(p.sal.String(), "[--]   ia              openai · sin sesión · abre n_ein, entra en Pi y escribe /login") {
		t.Errorf("con openai: código %d\n%s%s", codigo, p.sal, p.err)
	}
}

// Con la sesión de n_ein abierta, entrar no lanza nada: comprueba y elige.
func TestIAEntrarConLaSesionDeNeinNoLanzaNada(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	if codigo := p.correr("ia", "entrar", "claude"); codigo != 0 || p.sal.String() != "[ok]   claude   en uso · sesión abierta · pro · de serie: opus · medium\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if got := strings.Join(p.doble.Pedidas, "\n"); got != claudeSesion(p) {
		t.Errorf("pedidas:\n%s", got)
	}
	// Era el primero: queda elegido.
	p.correr("opciones", "ia.motor")
	if p.sal.String() != "[ok]   ia.motor   claude   [preferencias]\n" {
		t.Errorf("salida %q", p.sal)
	}
	// El de openai por n_ein no se abre desde nubeiro: sin sesión, dice dónde.
	if codigo := p.correr("ia", "entrar", "openai"); codigo != 1 ||
		p.err.String() != "[ERR] :: SIN_SESION :: motor: openai · reason: no tiene sesión y no se abre desde nubeiro: abre n_ein, entra en Pi y escribe /login\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Con ella, entrar con otro no cambia el elegido: se dice cómo usarlo.
	p.responde(openaiLista(p), modelosDeNein)
	if codigo := p.correr("ia", "entrar", "openai"); codigo != 0 ||
		p.sal.String() != "[ok]   openai   sesión abierta\nse sigue usando claude · para cambiar: nubeiro ia motor openai\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
}

// Un motor sin sesión suelta la terminal al inicio de sesión de su programa
// y, al volver, la comprueba.
func TestIAEntrarSueltaLaTerminalYCompruebaLaSesion(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	// Antes de entrar no hay sesión; después, sí.
	p.doble.Secuencias = map[string][]orden.Respuesta{claudeSesion(p): {{Codigo: 1, Salida: []byte(claudeSinSesion)}}}
	entrar := porNein(p, "claude", "claude -- auth login")
	p.responde(entrar, "")
	if codigo := p.correr("ia", "entrar", "claude"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia · entrar · claude\n" +
		"       $ " + entrar + "\n" +
		"[ok]   claude   en uso · sesión abierta · pro · de serie: opus · medium\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if got := strings.Join(p.doble.Pedidas, "\n"); got != claudeSesion(p)+"\n"+entrar+"\n"+claudeSesion(p) {
		t.Errorf("pedidas:\n%s", got)
	}

	// El Pi suelto guarda su sesión en la carpeta del motor, solo para ti.
	carpeta := carpetaIA(p, "openai-pi")
	entrar = "pi --agent-dir " + carpeta + " auth login openai"
	sesion := "pi --agent-dir " + carpeta + " auth check --provider openai --json"
	p.responde(entrar, "")
	p.doble.Secuencias[sesion] = []orden.Respuesta{{Codigo: 1, Salida: []byte(`{"status":"not_ready"}`)}}
	p.responde(sesion, `{"status":"ready","provider":"openai","authType":"oauth"}`)
	if codigo := p.correr("ia", "entrar", "openai-pi"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want = "nubeiro · ia · entrar · openai-pi\n" +
		"       $ " + entrar + "\n" +
		"[ok]   openai-pi   sesión abierta\n" +
		"se sigue usando claude · para cambiar: nubeiro ia motor openai-pi\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if info, err := os.Stat(carpeta); err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
}

func TestIAEntrarQueNoTermina(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.doble.Respuestas["claude auth login"] = orden.Respuesta{Codigo: 1}
	if codigo := p.correr("ia", "entrar", "claude-code"); codigo != 1 ||
		p.err.String() != "[ERR] :: SIN_SESION :: motor: claude-code · reason: el inicio de sesión no terminó; repite: nubeiro ia entrar claude-code\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	p.correr("opciones", "ia.motor")
	if p.sal.String() != "[ok]   ia.motor   \"\"   [serie]\n" {
		t.Errorf("sin sesión no se elige: %q", p.sal)
	}
	motores := "claude, openai, claude-code, openai-pi"
	for _, c := range []struct {
		args   []string
		codigo int
		want   string
	}{
		{[]string{"entrar", "nadie"}, 2, "[ERR] :: MOTOR_DESCONOCIDO :: motor: nadie · reason: no hay ningún motor con ese nombre; están " + motores + "\n"},
		{[]string{"entrar"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: di con cuál: nubeiro ia entrar <motor>; están " + motores + "\n"},
		{[]string{"salir"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: di de cuál: nubeiro ia salir <motor>; están " + motores + "\n"},
	} {
		if codigo := p.correr(append([]string{"ia"}, c.args...)...); codigo != c.codigo || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
	p.hay = func(programa string) bool { return programa != "pi" }
	if codigo := p.correr("ia", "entrar", "openai-pi"); codigo != 1 ||
		p.err.String() != "[ERR] :: FALTA_PROGRAMA :: motor: openai-pi · programa: pi · reason: no está instalado; instálalo y vuelve a entrar\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestIASalirCierraLaSesionDelMotor(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude-code")
	p.responde("claude auth logout", "Successfully logged out\n")
	// Sin decir cuál, el elegido.
	if codigo := p.correr("ia", "salir"); codigo != 0 || p.sal.String() != "[ok]   claude-code   sesión cerrada\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "claude auth logout") != 1 {
		t.Errorf("pedidas: %v", p.doble.Pedidas)
	}
	salir := "pi --agent-dir " + carpetaIA(p, "openai-pi") + " auth logout openai"
	p.doble.Respuestas[salir] = orden.Respuesta{Codigo: 1, Error: []byte("no se pudo\n")}
	if codigo := p.correr("ia", "salir", "openai-pi"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: motor: openai-pi · reason: pi terminó con salida 1: no se pudo\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// BLINDAJE -> La sesión de n_ein es de n_ein: nubeiro no la cierra.
	antes := len(p.doble.Pedidas)
	if codigo := p.correr("ia", "salir", "claude"); codigo != 1 || len(p.doble.Pedidas) != antes ||
		p.err.String() != "[ERR] :: AGENTE_FALLA :: motor: claude · reason: su sesión no se cierra desde nubeiro: es la de nein\n" {
		t.Errorf("código %d, %s%v", codigo, p.err, p.doble.Pedidas[antes:])
	}
}

func TestPreguntaUsaElMotorElegido(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.responde(claudePregunta(p), "Con la receta bucket.\n")
	if codigo := p.correr("pregunta", "cómo", "monto", "un", "bucket"); codigo != 0 || p.sal.String() != "Con la receta bucket.\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.doble.Entradas[claudePregunta(p)], "cómo monto un bucket") {
		t.Errorf("la pregunta no le llega al motor por la entrada")
	}
	// Del catálogo le llega qué hace cada pieza, no solo su título.
	if !strings.Contains(p.doble.Entradas[claudePregunta(p)], "- batch-entorno · crear un entorno de cómputo de batch · Crea un entorno de cómputo de Batch sobre Fargate") {
		t.Errorf("al motor no le llega la descripción de las piezas")
	}
	// n_ein trabaja desde la carpeta del motor, no desde donde se lanza nubeiro.
	if info, err := os.Stat(carpetaIA(p, "claude")); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
}

// Sin haber elegido modelo ni esfuerzo se pregunta con los de serie del
// motor: un modelo capaz y esfuerzo medio. Lo elegido, y lo de una sola
// orden, cambian solo lo que dicen.
func TestSinElegirSePreguntaConElModeloYElEsfuerzoDeSerie(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.responde(openaiLista(p), modelosDeNein)
	for _, c := range []struct {
		motor string
		args  []string
		linea string
	}{
		{"claude", nil, claudeBase(p) + " --model opus --effort medium"},
		{"claude", []string{"--esfuerzo", "high"}, claudeBase(p) + " --model opus --effort high"},
		{"claude", []string{"--modelo", "haiku"}, claudeBase(p) + " --model haiku --effort medium"},
		{"openai", nil, openaiBase(p) + " --model openai/gpt-6.2-sol --thinking medium"},
		{"openai", []string{"--modelo", "gpt-5.5"}, openaiBase(p) + " --model openai/gpt-5.5 --thinking medium"},
	} {
		p.correr("ia", "motor", c.motor)
		p.responde(c.linea, "vale\n")
		if codigo := p.correr(append([]string{"pregunta", "hola"}, c.args...)...); codigo != 0 || p.sal.String() != "vale\n" {
			t.Errorf("%s %v: código %d, salida %q%s\n%s", c.motor, c.args, codigo, p.sal, p.err, p.doble.Pedidas[len(p.doble.Pedidas)-1])
		}
	}
	// Lo de serie no se escribe en las preferencias: sigue sin elegir.
	p.correr("opciones", "ia.modelo")
	if p.sal.String() != "[ok]   ia.modelo   \"\"   [serie]\n" {
		t.Errorf("salida %q", p.sal)
	}
	// Elegido el modelo, el esfuerzo sigue siendo el de serie, y se dice cuál es cuál.
	p.correr("ia", "modelo", "codex")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   openai        en uso · sesión abierta · modelo gpt-5.3-codex · esfuerzo medium (de serie) ") {
		t.Errorf("salida:\n%s", p.sal)
	}
	p.correr("ia", "esfuerzo")
	if !strings.Contains(p.sal.String(), "sin elegir, medium\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestSinSesionLasOrdenesConIADicenComoEntrar(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	p.doble.Respuestas[claudeSesion(p)] = orden.Respuesta{Codigo: 1, Salida: []byte(claudeSinSesion)}
	// Claude dice que no ha entrado por la salida, y n_ein añade sus líneas a la de errores.
	p.doble.Respuestas[claudePregunta(p)] = orden.Respuesta{Codigo: 1, Salida: []byte("Not logged in · Please run /login\n"),
		Error: []byte("[WARN] :: CODEGRAPH_SKIP :: reason: sin repositorio git en /x\n[ERR] :: LAUNCH_FAIL :: reason: exit status 1\n")}
	want := "[ERR] :: SIN_SESION :: motor: claude · reason: no has entrado o la sesión se acabó; entra con: nubeiro ia entrar claude\n"
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != want || p.sal.String() != "" {
		t.Errorf("código %d, salida %q\nerrores: %squiero:  %s", codigo, p.sal, p.err, want)
	}
	// Con openai por n_ein, la sesión se abre en n_ein: se dice eso.
	p.correr("ia", "motor", "openai")
	p.doble.Respuestas[openaiPregunta(p)] = orden.Respuesta{Codigo: 1, Error: []byte("No models available.\n")}
	want = "[ERR] :: SIN_SESION :: motor: openai · reason: no has entrado o la sesión se acabó; abre n_ein, entra en Pi y escribe /login\n"
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != want {
		t.Errorf("código %d\nerrores: %squiero:  %s", codigo, p.err, want)
	}
	// Con la sesión abierta, un fallo del motor es un fallo del motor, en una
	// sola línea y sin los avisos de n_ein.
	p.responde(openaiLista(p), modelosDeNein)
	p.doble.Respuestas[openaiPregunta(p)] = orden.Respuesta{Codigo: 1,
		Error: []byte("[WARN] :: CODEGRAPH_SKIP :: reason: sin repositorio git en /x\nOpenAI API error (400): model_not_found\n[ERR] :: LAUNCH_FAIL :: reason: exit status 1\n")}
	want = "[ERR] :: AGENTE_FALLA :: agente: nein · reason: terminó con salida 1: OpenAI API error (400): model_not_found · [ERR] :: LAUNCH_FAIL :: reason: exit status 1\n"
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != want {
		t.Errorf("código %d\nerrores: %squiero:  %s", codigo, p.err, want)
	}
	// El fallo se lee también de la salida, que es donde lo dice claude.
	p.correr("ia", "motor", "claude")
	p.responde(claudeSesion(p), claudeConSesion)
	p.doble.Respuestas[claudePregunta(p)] = orden.Respuesta{Codigo: 1, Salida: []byte("Credit balance is too low\n")}
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: agente: nein · reason: terminó con salida 1: Credit balance is too low\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Y uno que termina bien sin decir nada, también.
	p.responde(claudePregunta(p), "\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: AGENTE_FALLA :: agente: nein · reason: no contestó nada\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Sin el programa del motor elegido.
	p.hay = func(programa string) bool { return programa != "nein" }
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != "[ERR] :: SIN_AGENTE :: agente: nein · reason: no está instalado\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestIAModeloYEsfuerzoSeEligenYSeUsan(t *testing.T) {
	p := nuevaPrueba(t)
	conMotores(p)
	p.correr("ia", "motor", "claude")
	if codigo := p.correr("ia", "modelo"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · ia · modelos de claude\n" +
		"  fable\n  opus\n  sonnet\n  haiku\n" +
		"elige uno: nubeiro ia modelo <modelo> · sin elegir, opus\n"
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
		"elige uno: nubeiro ia esfuerzo <nivel> · sin elegir, medium\n"; p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if codigo := p.correr("ia", "esfuerzo", "high"); codigo != 0 || p.sal.String() != "[ok]   ia.esfuerzo   high   [preferencias]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if !strings.HasSuffix(p.leer(t, "preferencias.yaml"), "\nia:\n  motor: claude\n  modelo: opus\n  esfuerzo: high\n") {
		t.Errorf("preferencias.yaml:\n%s", p.leer(t, "preferencias.yaml"))
	}
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   claude        en uso · sesión abierta · pro · modelo opus · esfuerzo high") {
		t.Errorf("salida:\n%s", p.sal)
	}

	// Y la pregunta va con ese modelo y ese esfuerzo.
	conElegidos := claudeBase(p) + " --model opus --effort high"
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
	p.falla(openaiLista(p), 1, "No models available.\n")
	if codigo := p.correr("ia", "modelo"); codigo != 1 ||
		p.err.String() != "[ERR] :: SIN_SESION :: motor: openai · reason: sin sesión no se pueden ver sus modelos; abre n_ein, entra en Pi y escribe /login\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	p.responde(openaiLista(p), modelosDeNein)
	// De lo que lista n_ein, solo los de openai.
	if codigo := p.correr("ia", "modelo"); codigo != 0 || !strings.HasPrefix(p.sal.String(), "nubeiro · ia · modelos de openai\n  gpt-5.5\n  gpt-5.5-pro\n  gpt-5.3-codex\nelige uno") {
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
	pregunta := openaiBase(p) + " --model openai/gpt-5.5 --thinking minimal"
	p.responde(pregunta, "hola desde openai\n")
	if codigo := p.correr("pregunta", "hola"); codigo != 0 || p.sal.String() != "hola desde openai\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}

	// Al cambiar de motor, el modelo del otro no vale: se quita. El esfuerzo
	// se queda solo si el motor nuevo lo admite.
	p.correr("ia", "motor", "claude")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   claude        en uso · sesión abierta · pro · de serie: opus · medium   ") {
		t.Errorf("claude tras venir de openai con gpt-5.5 y minimal:\n%s", p.sal)
	}
	p.correr("ia", "esfuerzo", "xhigh")
	p.correr("ia", "modelo", "opus")
	p.correr("ia", "motor", "openai")
	p.correr("ia")
	if !strings.Contains(p.sal.String(), "[ok]   openai        en uso · sesión abierta · modelo gpt-6.2-sol (de serie) · esfuerzo xhigh   ") {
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
	want := "[ERR] :: SIN_AGENTE :: reason: no hay ninguna ia elegida; elige una con «nubeiro ia entrar claude», o mira las que hay con «nubeiro ia»\n"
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
	deEstaVez := claudeBase(p) + " --model sonnet --effort low"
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
	if cuantasPedidas(p.doble, claudeBase(p)+" --model opus --effort high") != 1 {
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
	if err != nil || len(ms) != 4 {
		t.Fatalf("motores: %v %v", ms, err)
	}
	if ms[0].Nombre != "claude" || ms[0].Estado != "sesión abierta · pro" || !ms[0].Listo || ms[0].EnUso || ms[0].ModeloDeSerie != "opus" || ms[0].EsfuerzoDeSerie != "medium" {
		t.Errorf("claude: %+v", ms[0])
	}
	// De un motor que no se abre desde aquí, la vista dice dónde se abre.
	if ms[1].Nombre != "openai" || ms[1].Estado != "sin sesión · abre n_ein, entra en Pi y escribe /login" || ms[1].Listo {
		t.Errorf("openai: %+v", ms[1])
	}
	if ms[2].Nombre != "claude-code" || ms[2].Estado != "sin sesión" {
		t.Errorf("claude-code: %+v", ms[2])
	}
	// Sin motor no hay modelos ni esfuerzos que elegir, y se dice por dónde empezar.
	if _, _, err := f.ModelosIA(); err == nil || !strings.Contains(err.Error(), "no hay ninguna ia elegida; elige una con") {
		t.Errorf("modelos sin motor: %v", err)
	}

	// Entrar con un motor que ya tiene sesión no lanza nada, y con uno que no
	// se abre desde aquí se dice dónde.
	if _, err := f.EntrarIA("claude"); err == nil || err.Error() != "claude ya tiene la sesión abierta" {
		t.Errorf("entrar con sesión: %v", err)
	}
	if _, err := f.EntrarIA("openai"); err == nil || err.Error() != "openai no se abre desde aquí: abre n_ein, entra en Pi y escribe /login" {
		t.Errorf("entrar con openai: %v", err)
	}
	// Con uno suelto, la orden es el inicio de sesión del programa, con su carpeta hecha.
	carpeta := carpetaIA(p, "openai-pi")
	cmd, err := f.EntrarIA("openai-pi")
	if err != nil || strings.Join(cmd.Args, " ") != "pi --agent-dir "+carpeta+" auth login openai" {
		t.Fatalf("orden de entrar: %v %v", cmd, err)
	}
	if info, err := os.Stat(carpeta); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("carpeta del motor: %v %v", info, err)
	}
	// Si al volver no hay sesión, se dice; si la hay, queda elegido el primero.
	if _, err := f.TrasEntrarIA("openai-pi"); err == nil || err.Error() != "openai-pi · el inicio de sesión no terminó; repite con e" {
		t.Errorf("sin sesión al volver: %v", err)
	}
	p.responde("pi --agent-dir "+carpeta+" auth check --provider openai --json", `{"status":"ready","provider":"openai","authType":"oauth"}`)
	if texto, err := f.TrasEntrarIA("openai-pi"); err != nil || texto != "openai-pi · en uso · sesión abierta" {
		t.Errorf("al volver: %q %v", texto, err)
	}
	if ms, _ := f.MotoresIA(); !ms[3].EnUso || ms[0].EnUso {
		t.Errorf("tras entrar, el elegido es openai-pi: %+v", ms)
	}

	// Con openai por n_ein y su sesión abierta: sus modelos y sus esfuerzos.
	p.responde(openaiLista(p), modelosDeNein)
	if err := f.CambiarOpcion("ia.motor", "openai"); err != nil {
		t.Fatal(err)
	}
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
	// La sesión de n_ein no se cierra desde aquí; la de un programa suelto, sí.
	if err := f.SalirIA("claude"); err == nil || err.Error() != "su sesión no se cierra desde nubeiro: es la de nein" {
		t.Errorf("salir de claude: %v", err)
	}
	p.responde("claude auth logout", "")
	if err := f.SalirIA("claude-code"); err != nil || cuantasPedidas(p.doble, "claude auth logout") != 1 {
		t.Errorf("salir: %v", err)
	}
	// Lo que no se puede, con su razón.
	p.hay = func(programa string) bool { return programa != "pi" }
	if _, err := f.EntrarIA("openai-pi"); err == nil || err.Error() != "falta el programa pi: instálalo y vuelve a entrar" {
		t.Errorf("sin programa: %v", err)
	}
	if _, err := f.EntrarIA("nadie"); err == nil || err.Error() != "no hay ningún motor con ese nombre; están claude, openai, claude-code, openai-pi" {
		t.Errorf("motor que no existe: %v", err)
	}
}
