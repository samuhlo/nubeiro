package pantalla

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"nubeiro/internal/archivo"
	"nubeiro/internal/contexto"
	"nubeiro/internal/ejecucion"
	"nubeiro/internal/explorar"
)

// falsa es una Fuente con datos fijos que apunta lo que se le pide.
type falsa struct {
	usados  []string
	pegados []string
	pasos   []contexto.Paso
}

func (f *falsa) Version() string { return "0.1.0" }
func (f *falsa) Linea() (string, bool) {
	return "academy · us-east-1 · 4712…8830 · 3 h 12 min", false
}
func (f *falsa) Inicio() DatosInicio {
	return DatosInicio{Contexto: "academy · conectado", Recetas: "12 · 17 variantes", Piezas: "una sola cosa",
		Explorar: "lo que hay", Comprobar: "¿está bien?", Ejecuciones: "1 a medias"}
}
func (f *falsa) Contextos() ([]FilaContexto, error) {
	return []FilaContexto{
		{Nombre: "academy", Resumen: "learner lab · us-east-1", Estado: "conectado · 3 h 12 min", Origen: "~/.aws", Actual: true,
			Orden: "aws sts get-caller-identity --profile academy --region us-east-1 --output json --no-cli-pager"},
		{Nombre: "instituto", Resumen: "sso · eu-north-1", Estado: "sesión caducada", Origen: "~/.aws", SSO: true},
		{Nombre: "personal", Resumen: "perfil · eu-west-1 · real", Estado: "sin conectar", Origen: "~/.aws", Real: true},
	}, nil
}
func (f *falsa) Usar(n string) error { f.usados = append(f.usados, n); return nil }
func (f *falsa) Pegado(string) ([]archivo.ClaveCredencial, string, error) {
	return []archivo.ClaveCredencial{{Nombre: "aws_access_key_id", Muestra: 4}, {Nombre: "aws_secret_access_key"}, {Nombre: "aws_session_token"}},
		"pega el bloque de «AWS Details › AWS CLI › Show» y pulsa enter dos veces", nil
}
func (f *falsa) Pegar(n, texto string) ([]contexto.Paso, error) {
	f.pegados = append(f.pegados, n+"\n"+texto)
	return f.pasos, nil
}
func (f *falsa) Sesion(n string) (*exec.Cmd, error) {
	if n == "instituto" {
		return exec.Command("true"), nil
	}
	return nil, nil
}
func (f *falsa) TrasSesion(string) ([]contexto.Paso, error) { return nil, errors.New("no") }
func (f *falsa) Recetas() ([]FilaReceta, error)             { return nil, nil }
func (f *falsa) Receta(string) (Receta, error)              { return nil, errors.New("no") }
func (f *falsa) AbrirEnlace(string) error                   { return nil }
func (f *falsa) VerOrdenes(*ejecucion.Ejecucion) tea.Cmd    { return nil }

func unaVez(t *testing.T, vista string) string {
	t.Helper()
	var b strings.Builder
	if err := UnaVez(&b, &falsa{}, vista, 80, false); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestInicioUnaVez(t *testing.T) {
	got := unaVez(t, "inicio")
	want := `
                              █                ▀
              █▀▀▀▄   █   █   █▀▀▀▄   ▄▀▀▀▄   ▀█    █▄▀▀▀   ▄▀▀▀▄
              █   █   █   █   █   █   █▀▀▀▀    █    █       █   █
              ▀   ▀    ▀▀▀    ▀▀▀▀     ▀▀▀    ▀▀▀   ▀        ▀▀▀


                             el que lleva las nubes
                  academy · us-east-1 · 4712…8830 · 3 h 12 min

                ▸ Contexto            academy · conectado     c
                  Recetas             12 · 17 variantes       r
                  Piezas              una sola cosa           p
                  Explorar            lo que hay              x
                  Comprobar           ¿está bien?             b
                  Ejecuciones         1 a medias              e

                 tab vistas · j/k mover · enter abrir · q salir
                                 nubeiro 0.1.0

[terminal] vista única · sin TTY
`
	if got != want {
		t.Errorf("inicio:\n%s\nquiero:\n%s", got, want)
	}
}

func TestContextoUnaVez(t *testing.T) {
	got := unaVez(t, "contexto")
	want := `  nubeiro   contexto        academy · us-east-1 · 4712…8830 · 3 h 12 min

  // 001  CONTEXTO

  ▸ academy     learner lab · us-east-1     conectado · 3 h 12 min   [~/.aws]
    instituto   sso · eu-north-1            sesión caducada          [~/.aws]
    personal    perfil · eu-west-1 · real   sin conectar             [~/.aws]

  enter usar · p pegar credenciales · s iniciar sso · n nuevo · v ver órdenes · q salir

[terminal] vista única · sin TTY
`
	if got != want {
		t.Errorf("contexto:\n%s\nquiero:\n%s", got, want)
	}
}

func TestUnaVistaQueNoExiste(t *testing.T) {
	var b strings.Builder
	err := UnaVez(&b, &falsa{}, "nada", 80, false)
	if err == nil || err.Error() != "no hay ninguna vista «nada»; hay inicio, contexto, recetas, explorar, comprobar, ejecuciones" {
		t.Errorf("err = %v", err)
	}
}

// --- interacción ---

func abrir(t *testing.T, f Fuente, vista string) *App {
	t.Helper()
	a, err := Nueva(f, vista)
	if err != nil {
		t.Fatal(err)
	}
	correr(a, a.Init())
	return a
}

// correr lanza un comando y los que vengan detrás, como haría Bubble Tea.
func correr(a *App, cmd tea.Cmd) {
	for i := 0; cmd != nil && i < 10; i++ {
		msg := cmd()
		if msg == nil {
			return
		}
		if _, esSalir := msg.(tea.QuitMsg); esSalir {
			return
		}
		_, cmd = a.Update(msg)
	}
}

func tecla(a *App, t string) {
	var k tea.KeyPressMsg
	switch t {
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab}
	case "backspace":
		k = tea.KeyPressMsg{Code: tea.KeyBackspace}
	default:
		r := []rune(t)[0]
		k = tea.KeyPressMsg{Code: r, Text: t}
	}
	_, cmd := a.Update(k)
	correr(a, cmd)
}

func pantalla(a *App) string { return ansi.Strip(a.Pintar()) }

func TestTabYAtajos(t *testing.T) {
	a := abrir(t, &falsa{}, "inicio")
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "// 001  CONTEXTO") {
		t.Errorf("tab lleva a contexto:\n%s", pantalla(a))
	}
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "// 002  RECETAS") {
		t.Error("tab sigue a recetas")
	}
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "// 007  EXPLORAR") {
		t.Error("tab sigue a explorar")
	}
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "// 009  COMPROBAR") {
		t.Error("tab sigue a comprobar")
	}
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "// 010  EJECUCIONES") {
		t.Error("tab sigue a ejecuciones")
	}
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "el que lleva las nubes") {
		t.Error("tab vuelve a inicio")
	}
	tecla(a, "c")
	if !strings.Contains(pantalla(a), "// 001  CONTEXTO") {
		t.Error("c abre contexto")
	}
	tecla(a, "esc")
	tecla(a, "p")
	if !strings.Contains(pantalla(a), "todavía no está") {
		t.Errorf("lo que aún no existe lo dice:\n%s", pantalla(a))
	}
}

func TestContextoUsarYVerOrden(t *testing.T) {
	f := &falsa{}
	a := abrir(t, f, "contexto")
	tecla(a, "v")
	if !strings.Contains(pantalla(a), "  ▸ academy") || !strings.Contains(pantalla(a), "      $ aws sts get-caller-identity --profile academy") {
		t.Errorf("v enseña la orden debajo:\n%s", pantalla(a))
	}
	tecla(a, "v")
	if strings.Contains(pantalla(a), "$ aws") {
		t.Error("otra v la esconde")
	}
	tecla(a, "j")
	tecla(a, "enter")
	if len(f.usados) != 1 || f.usados[0] != "instituto" || !strings.Contains(pantalla(a), "ahora en «instituto»") {
		t.Errorf("usados %v\n%s", f.usados, pantalla(a))
	}
}

func TestPegarEnmascaraYConecta(t *testing.T) {
	f := &falsa{pasos: []contexto.Paso{
		{Clave: "credenciales", Valor: "guardadas en el perfil «academy»", Origen: "~/.aws/credentials", Orden: "aws configure set aws_secret_access_key '<oculto>' --profile academy"},
		{Clave: "identidad", Valor: "voclabs/user3141592", Origen: "STS"},
		{Estado: contexto.PasoMal, Clave: "LabRole", Valor: "no está", Origen: "IAM", Razon: "The role with name LabRole cannot be found."},
		{Estado: contexto.PasoNota, Clave: "caduca", Valor: "en unas 4 h, contadas desde ahora"},
	}}
	a := abrir(t, f, "contexto")
	tecla(a, "p")
	_, cmd := a.Update(tea.PasteMsg{Content: "[default]\naws_access_key_id=ASIAEJEMPLO12345\naws_secret_access_key=SECRETO\naws_session_token=TOKEN\n"})
	correr(a, cmd)
	p := pantalla(a)
	for _, trozo := range []string{
		"// 001  CONTEXTO · academy · pegar credenciales",
		"pega el bloque de «AWS Details › AWS CLI › Show» y pulsa enter dos veces",
		"  │ [default]\n  │ aws_access_key_id=ASIA············\n  │ aws_secret_access_key=············\n  │ aws_session_token=············\n",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	if strings.Contains(p, "SECRETO") || strings.Contains(p, "EJEMPLO") {
		t.Fatal("el secreto sale en pantalla")
	}
	tecla(a, "enter")
	if len(f.pegados) != 1 || !strings.Contains(f.pegados[0], "aws_secret_access_key=SECRETO") {
		t.Fatalf("pegados = %q", f.pegados)
	}
	p = pantalla(a)
	for _, trozo := range []string{
		"  ✓ credenciales   guardadas en el perfil «academy»",
		"  ✗ LabRole        no está · The role with name LabRole cannot be found.",
		"  · caduca         en unas 4 h, contadas desde ahora",
		"enter seguir · r pegar otra vez · v ver órdenes · q salir",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	tecla(a, "v")
	if !strings.Contains(pantalla(a), "      $ aws configure set aws_secret_access_key '<oculto>' --profile academy") {
		t.Errorf("v enseña las órdenes:\n%s", pantalla(a))
	}
	tecla(a, "enter")
	if !strings.Contains(pantalla(a), "// 001  CONTEXTO\n") {
		t.Errorf("enter vuelve a la lista:\n%s", pantalla(a))
	}
}

func TestNuevoPideNombreYPasaAPegar(t *testing.T) {
	a := abrir(t, &falsa{}, "contexto")
	tecla(a, "n")
	for _, l := range []string{"l", "a", "b", "x", "backspace", "2"} {
		tecla(a, l)
	}
	if !strings.Contains(pantalla(a), "▸ lab2") {
		t.Errorf("nombre escrito:\n%s", pantalla(a))
	}
	tecla(a, "tab")
	tecla(a, "enter")
	if !strings.Contains(pantalla(a), "// 001  CONTEXTO · lab2 · pegar credenciales") {
		t.Errorf("pasa a pegar:\n%s", pantalla(a))
	}
}

func TestSSOEnUnContextoQueNoEsDeSSO(t *testing.T) {
	a := abrir(t, &falsa{}, "contexto")
	tecla(a, "s")
	if !strings.Contains(pantalla(a), "«academy» no se conecta con sso; pulsa p para pegar credenciales") {
		t.Errorf("pantalla:\n%s", pantalla(a))
	}
}
func (f *falsa) VerSiempre() bool                              { return false }
func (f *falsa) Ejecuciones() ([]*ejecucion.Ejecucion, error)  { return nil, nil }
func (f *falsa) RecetaDe(*ejecucion.Ejecucion) (Receta, error) { return nil, errors.New("no") }
func (f *falsa) VerTexto(string, []byte) tea.Cmd               { return nil }
func (f *falsa) EditarReceta(n string) (*exec.Cmd, string, error) {
	return exec.Command("true"), "copia propia en ~/x · ", nil
}
func (f *falsa) NuevaReceta(n string) (*exec.Cmd, error) {
	if n == "" {
		return nil, errors.New("sin nombre")
	}
	return exec.Command("true"), nil
}
func (f *falsa) TrasEditar(n string) string { return "«" + n + "»: sin errores · sin avisos" }
func (f *falsa) Explorador(string) (*explorar.Explorador, string, bool, error) {
	return nil, "academy", false, errors.New("no")
}
func (f *falsa) Regiones() []string { return nil }
