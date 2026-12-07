package pantalla

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
)

// falsa es una Fuente con datos fijos que apunta lo que se le pide.
type falsa struct {
	entrado   string // región e id del último recurso en el que se entró
	usados    []string
	quitados  []string
	pegados   []string
	pasos     []contexto.Paso
	piezas    []FilaReceta
	servicios []Servicio
	por       string   // preferencia de cómo agrupar las recetas
	falta     string   // el programa de la nube que falta
	sistema   []string // lo pedido a OrdenSistema
	// recetasQuitadas y recetasFijadas son lo pedido a QuitarReceta y FijarReceta.
	recetasQuitadas, recetasFijadas []string

	opciones    []hogar.Opcion
	cambios     [][2]string // lo pedido a CambiarOpcion: clave y dato
	quitadas    []string
	renombradas [][2]string
	noVale      error // lo que contesta CambiarOpcion, si algo

	instalado bool // este nubeiro viene del instalador
	anterior  string
	novedad   Novedad
	miradas   []Mirar // cómo se pidió cada Novedad
	reabrir   bool

	motoresIA    []MotorIA
	modelosIA    []string
	libreIA      bool
	modelosErr   string
	esfuerzosIA  []string
	entradosIA   []string // motores con los que se pidió entrar
	trasEntrarIA []string
	salidosIA    []string

	emulador string   // si no está vacío, hay un emulador en ese estado
	emulados []string // lo pedido a Emulador
}

func (f *falsa) MotoresIA() ([]MotorIA, error) {
	motor := ""
	for _, o := range f.opciones {
		if o.Clave == "ia.motor" {
			motor = o.Dato
		}
	}
	ms := append([]MotorIA{}, f.motoresIA...)
	for i := range ms {
		ms[i].EnUso = ms[i].Nombre == motor
	}
	return ms, nil
}
func (f *falsa) ModelosIA() ([]string, bool, error) {
	if f.modelosErr != "" {
		return nil, false, errors.New(f.modelosErr)
	}
	return f.modelosIA, f.libreIA, nil
}
func (f *falsa) EsfuerzosIA() ([]string, error) { return f.esfuerzosIA, nil }
func (f *falsa) EntrarIA(motor string) (*exec.Cmd, error) {
	f.entradosIA = append(f.entradosIA, motor)
	return exec.Command("true"), nil
}
func (f *falsa) TrasEntrarIA(motor string) (string, error) {
	f.trasEntrarIA = append(f.trasEntrarIA, motor)
	for _, m := range f.motoresIA {
		if m.Nombre == motor {
			return motor + " · " + m.Estado, nil
		}
	}
	return "", errors.New("no")
}
func (f *falsa) SalirIA(motor string) error {
	f.salidosIA = append(f.salidosIA, motor)
	return nil
}

func (f *falsa) Opciones() ([]hogar.Opcion, error) { return f.opciones, nil }
func (f *falsa) CambiarOpcion(clave, dato string) error {
	if f.noVale != nil {
		return f.noVale
	}
	f.cambios = append(f.cambios, [2]string{clave, dato})
	for i, o := range f.opciones {
		if o.Clave == clave {
			f.opciones[i].Dato = dato
			return nil
		}
	}
	// Una clave nueva va al final de su apartado.
	nueva := hogar.Opcion{Clave: clave, Dato: dato, Origen: "perfil", Apartado: map[string]string{"etiquetas": "etiquetas", "patrones": "nombres", "defecto": "por defecto"}[strings.SplitN(clave, ".", 2)[0]]}
	for i := len(f.opciones) - 1; i >= 0; i-- {
		if f.opciones[i].Apartado == nueva.Apartado {
			f.opciones = append(f.opciones[:i+1], append([]hogar.Opcion{nueva}, f.opciones[i+1:]...)...)
			break
		}
	}
	return nil
}
func (f *falsa) QuitarOpcion(clave string) error {
	f.quitadas = append(f.quitadas, clave)
	for i, o := range f.opciones {
		if o.Clave == clave {
			f.opciones = append(f.opciones[:i], f.opciones[i+1:]...)
			break
		}
	}
	return nil
}
func (f *falsa) RenombrarOpcion(clave, nuevo string) error {
	f.renombradas = append(f.renombradas, [2]string{clave, nuevo})
	for i, o := range f.opciones {
		if o.Clave == clave {
			f.opciones[i].Clave = strings.SplitN(clave, ".", 2)[0] + "." + nuevo
		}
	}
	return nil
}

func (f *falsa) Emulador(nombre, que string, aviso func(p contexto.Paso, tarda bool)) ([]contexto.Paso, error) {
	f.emulados = append(f.emulados, nombre+" "+que)
	if que == "arrancar" {
		aviso(contexto.Paso{Clave: "imagen", Valor: "construyendo nubeiro-aws-emulator en macmini"}, true)
		for _, p := range f.pasos {
			aviso(p, false)
		}
	}
	return f.pasos, nil
}

func (f *falsa) Version() string { return "0.1.0" }
func (f *falsa) Linea() (string, bool) {
	return "academy · us-east-1 · 4712…8830 · 3 h 12 min", false
}
func (f *falsa) Inicio() DatosInicio {
	d := DatosInicio{Recetas: "12 · 17 variantes", Acciones: "88 · 15 servicios", Calculadora: "s3", Explorar: "us-east-1",
		Comprobar: "12 recetas", Ejecuciones: "1 a medias", Contexto: "academy · conectado", Opciones: "samuh · claude", Sistema: "listo"}
	if f.falta != "" {
		d.Sistema, d.Aviso = "falta aws cli", "falta aws cli · s para instalarlo"
	}
	d.Fichas = map[string][]Par{
		"recetas":     {{"lo último", "red pública y privada · ayer 12:49"}, {"módulos", "MP5161 3 · MP5163 2"}},
		"ejecuciones": {{"a medias", "0006 servidor web · 4 de 7"}, {"últimas", "0007 red pública y privada · hoy 10:42 · hecha"}},
	}
	return d
}
func (f *falsa) Novedad(m Mirar) Novedad {
	f.miradas = append(f.miradas, m)
	return f.novedad
}
func (f *falsa) Reabrir() bool { return f.reabrir }
func (f *falsa) Sistema() DatosSistema {
	d := DatosSistema{Falta: f.falta, Filas: []FilaSistema{
		{Marca: "·", Clave: "nubeiro", Valor: "0.1.0", Origen: "sin instalador"},
		{Marca: "✓", Clave: "aws", Valor: "2.37.9 · mínima 2.15", Origen: "aws --version"},
	}}
	if f.instalado {
		d.Instalado, d.Anterior = true, f.anterior
		d.Filas[0] = FilaSistema{Marca: "✓", Clave: "nubeiro", Valor: "0.1.0-alpha.3 · canal preview", Origen: "~/.local/share/nubeiro"}
		if f.anterior != "" {
			d.Filas[0].Valor += " · anterior " + f.anterior
		}
	}
	if f.falta != "" {
		d.Filas[1] = FilaSistema{Marca: "✗", Clave: "aws", Valor: "no instalado", Origen: "aws --version", Razon: "aws no está instalado o no está en PATH"}
	}
	return d
}
func (f *falsa) OrdenSistema(que string) (*exec.Cmd, error) {
	f.sistema = append(f.sistema, que)
	return exec.Command("true"), nil
}
func (f *falsa) Contextos() ([]FilaContexto, error) {
	cs := []FilaContexto{
		{Nombre: "academy", Resumen: "learner lab · us-east-1", Estado: "conectado · 3 h 12 min", Origen: "~/.aws", Actual: true, Temporal: true,
			Orden: "aws sts get-caller-identity --profile academy --region us-east-1 --output json --no-cli-pager"},
		{Nombre: "instituto", Resumen: "sso · eu-north-1", Estado: "sesión caducada", Origen: "~/.aws", SSO: true},
		{Nombre: "personal", Resumen: "perfil · eu-west-1 · real", Estado: "sin conectar", Origen: "~/.aws", Real: true},
	}
	if f.emulador != "" {
		cs = append(cs, FilaContexto{Nombre: "emulador", Resumen: "emulador · us-east-1", Estado: f.emulador, Origen: "~/.aws", Emulador: true})
	}
	return slices.DeleteFunc(cs, func(c FilaContexto) bool { return slices.Contains(f.quitados, c.Nombre) }), nil
}
func (f *falsa) Quitar(n string) (string, error) {
	f.quitados = append(f.quitados, n)
	return "«" + n + "» quitado: su perfil ya no está en ~/.aws", nil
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
func (f *falsa) Calculos() ([]FilaReceta, error) {
	return []FilaReceta{{Nombre: "coste-s3", Titulo: "coste de s3", Servicios: []string{"S3"}, Orden: "nubeiro coste s3",
		Describe: "Lo que cuesta al mes guardar datos en S3.", NombresVariantes: []string{"ud2-costes"}}}, nil
}
func (f *falsa) Receta(string) (Receta, error) { return nil, errors.New("no") }
func (f *falsa) AbrirEnlace(string) error      { return nil }
func (f *falsa) Entrar(region, id string) (*exec.Cmd, string, error) {
	f.entrado = region + "|" + id
	return exec.Command("true"), "ssh -i ~/.ssh/labsuser.pem ec2-user@54.1.2.3", nil
}
func (f *falsa) VerOrdenes(*ejecucion.Ejecucion) tea.Cmd { return nil }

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

                               █              ▀
                 █▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄
                 █   █  █   █  █   █  █▀▀▀▀   █   █      █   █
                 ▀   ▀   ▀▀▀▀  ▀▀▀▀    ▀▀▀   ▀▀▀  ▀       ▀▀▀

                             el que lleva las nubes
                  academy · us-east-1 · 4712…8830 · 3 h 12 min

  montar                                  │  RECETAS
  ▸ r  Recetas       12 · 17 variantes    │  una práctica entera, paso a paso:
    a  Acciones      88 · 15 servicios    │  eliges la receta, cambias lo que
    p  Calculadora   s3                   │  pide el enunciado y nubeiro la
  revisar                                 │  monta. cada una dice qué servicios
    x  Explorar      us-east-1            │  usa y lleva su esquema.
    b  Comprobar     12 recetas           │
    e  Ejecuciones   1 a medias           │  lo último  red pública y privada ·
  ajustes                                 │             ayer 12:49
    c  Contexto      academy · conectado  │  módulos    MP5161 3 · MP5163 2
    o  Opciones      samuh · claude       │
    s  Sistema       listo                │

            j/k mover · enter abrir · tab vistas · ? ayuda · q salir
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
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 001  CONTEXTO

  fijos
    instituto   sso · eu-north-1            sesión caducada          [~/.aws]
    personal    perfil · eu-west-1 · real   sin conectar             [~/.aws]
  temporales
  ▸ academy     learner lab · us-east-1     conectado · 3 h 12 min   [~/.aws]

  enter usar · p pegar credenciales · d quitar · n nuevo · v ver órdenes · esc inicio · q salir

[terminal] vista única · sin TTY
`
	if got != want {
		t.Errorf("contexto:\n%s\nquiero:\n%s", got, want)
	}
}

func TestUnaVistaQueNoExiste(t *testing.T) {
	var b strings.Builder
	err := UnaVez(&b, &falsa{}, "nada", 80, false)
	if err == nil || err.Error() != "no hay ninguna vista «nada»; hay inicio, recetas, acciones, calculadora, explorar, comprobar, ejecuciones, contexto, opciones, sistema, ayuda" {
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
	a.Tic = ticYa
	correr(a, a.Init())
	return a
}

// ticYa es el tic de las pruebas: llega sin esperar.
func ticYa(_ time.Duration, msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }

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
	_, cmd := a.Update(teclaDe(t))
	correr(a, cmd)
}

// teclaDe es la pulsación, sin mandarla: para mirar la pantalla antes de que
// termine lo que arranca.
func teclaDe(t string) tea.KeyPressMsg {
	var k tea.KeyPressMsg
	switch t {
	case "enter":
		k = tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		k = tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		k = tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	case "backspace":
		k = tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "left":
		k = tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		k = tea.KeyPressMsg{Code: tea.KeyRight}
	default:
		r := []rune(t)[0]
		k = tea.KeyPressMsg{Code: r, Text: t}
	}
	return k
}

func pantalla(a *App) string { return ansi.Strip(a.Pintar()) }

func TestTabYAtajos(t *testing.T) {
	a := abrir(t, &falsa{}, "inicio")
	// tab recorre las vistas de arriba en el orden del menú y vuelve al inicio.
	orden := []string{"// 002  RECETAS", "// 011  ACCIONES", "// 014  CALCULADORA", "// 007  EXPLORAR", "// 009  COMPROBAR", "// 010  EJECUCIONES", "// 001  CONTEXTO", "// 015  OPCIONES", "// 012  SISTEMA", "el que lleva las nubes"}
	for _, titulo := range orden {
		tecla(a, "tab")
		if !strings.Contains(pantalla(a), titulo) {
			t.Errorf("tab no llega a %q:\n%s", titulo, pantalla(a))
		}
	}
	tecla(a, "shift+tab")
	if !strings.Contains(pantalla(a), "// 012  SISTEMA") {
		t.Errorf("shift+tab no vuelve a la anterior:\n%s", pantalla(a))
	}
	for atajo, titulo := range map[string]string{"r": "// 002  RECETAS", "a": "// 011  ACCIONES", "p": "// 014  CALCULADORA", "x": "// 007  EXPLORAR", "b": "// 009  COMPROBAR", "e": "// 010  EJECUCIONES", "c": "// 001  CONTEXTO", "o": "// 015  OPCIONES", "s": "// 012  SISTEMA"} {
		tecla(a, "esc")
		if !strings.Contains(pantalla(a), "el que lleva las nubes") {
			t.Fatalf("esc no vuelve al inicio desde una vista de arriba:\n%s", pantalla(a))
		}
		tecla(a, atajo)
		if !strings.Contains(pantalla(a), titulo) {
			t.Errorf("%s no abre %q:\n%s", atajo, titulo, pantalla(a))
		}
	}
}

func TestLasVistasDeArribaEnsenanLasPestanas(t *testing.T) {
	a := abrir(t, &falsa{}, "recetas")
	if !strings.Contains(pantalla(a), "\n  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema\n") {
		t.Errorf("sin pestañas:\n%s", pantalla(a))
	}
	// «piezas», el nombre de antes, abre las acciones.
	if b := abrir(t, &falsa{}, "piezas"); !strings.Contains(pantalla(b), "// 011  ACCIONES") {
		t.Errorf("-vista piezas:\n%s", pantalla(b))
	}
	// Dentro de una vista (aquí, pegar credenciales) no hay pestañas y tab no
	// cambia de vista.
	a = abrir(t, &falsa{}, "contexto")
	tecla(a, "p")
	if strings.Contains(pantalla(a), "recetas acciones") {
		t.Errorf("pestañas dentro de una vista:\n%s", pantalla(a))
	}
	tecla(a, "esc")
	tecla(a, "enter")
}

func accionesDePrueba() []FilaReceta {
	return []FilaReceta{
		{Nombre: "vpc-crear", Titulo: "crear una vpc", Servicios: []string{"VPC"}, Describe: "Crea la red privada de la que cuelga todo lo demás.", Pide: []string{"nombre", "cidr"}, Pasos: 1},
		{Nombre: "bucket-crear", Titulo: "crear un bucket", Servicios: []string{"S3"}},
		{Nombre: "maquina-parar", Titulo: "parar la máquina", Grupo: "máquinas", Sobre: "maquina", Servicios: []string{"EC2"}},
		{Nombre: "maquina-crear", Titulo: "lanzar una máquina", Grupo: "subredes", Sobre: "subred", Servicios: []string{"EC2"},
			Describe: "Lanza una máquina de amazon linux en la subred que digas.", Pide: []string{"subred", "nombre", "tipo"}, Pasos: 2},
		{Nombre: "bucket-aviso", Titulo: "avisar por sns de los cambios de un bucket", Grupo: "buckets", Sobre: "bucket", Servicios: []string{"S3", "SNS"}},
		{Nombre: "mia", Titulo: "una pieza mía"},
	}
}

func serviciosDePrueba() []Servicio {
	return []Servicio{
		{Nombre: "vpc", Titulo: "VPC", Grupo: "redes", QueEs: "Tu red privada dentro de aws."},
		{Nombre: "ec2", Titulo: "EC2", Grupo: "cómputo", QueEs: "Máquinas virtuales por horas."},
		{Nombre: "s3", Titulo: "S3", Grupo: "almacenamiento", QueEs: "Almacén de ficheros en buckets."},
		{Nombre: "sns", Titulo: "SNS", Grupo: "gestión", QueEs: "Avisos."},
		{Nombre: "efs", Titulo: "EFS", Grupo: "almacenamiento", QueEs: "Disco de red."},
	}
}

func TestAccionesPorServicio(t *testing.T) {
	a := abrir(t, &falsa{piezas: accionesDePrueba(), servicios: serviciosDePrueba()}, "acciones")
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	p := pantalla(a)
	contiene(t, p,
		"// 011  ACCIONES · por servicio",
		// los servicios, por apartado, con cuántas acciones; a su lado, la ficha
		"    redes              │  VPC\n",
		"  ▸ VPC             1  │  tu red privada dentro de aws.\n",
		"    cómputo",
		"    EC2             2  │",
		"    S3              2  │",
		"    SNS             1  │",
		"    otros",
		"    sin servicio    1  │",
		"de cero\n", "│  crear una vpc\n",
		"enter abrir · f buscar en todas · esc inicio · q salir",
	)
	// Un servicio sin acciones no sale, y la lista no corta nada con «…».
	if strings.Contains(p, "EFS") {
		t.Errorf("sale un servicio sin acciones:\n%s", p)
	}
	for _, l := range strings.Split(p, "\n") {
		if izq, _, hay := strings.Cut(l, "│"); hay && strings.Contains(izq, "…") {
			t.Errorf("la lista corta un texto: %q", l)
		}
	}
	// EC2: las acciones enteras en la ficha, las de cero y las de sobre algo.
	tecla(a, "j")
	contiene(t, pantalla(a), "│  EC2\n", "│  máquinas virtuales por horas.", "│  sobre lo que ya hay\n", "│  parar la máquina\n", "│  lanzar una máquina\n")

	tecla(a, "enter")
	p = pantalla(a)
	contiene(t, p,
		"// 011  ACCIONES · EC2",
		"    sobre máquinas",
		"  ▸ parar la máquina",
		"    sobre subredes",
		"    lanzar una máquina",
		"PARAR LA MÁQUINA", "EC2\n",
		"parte de   máquinas, ya creado",
		"│  sin pantalla\n", "│  nubeiro pieza maquina-parar\n",
		"en explorar: a, sobre el recurso",
		"enter abrir · l leer · e editar · f buscar · esc volver",
	)
	if strings.Contains(p, "crear una vpc") || strings.Contains(p, "recetas acciones") {
		t.Errorf("el servicio enseña lo que no es suyo:\n%s", p)
	}
	// La ficha de la acción señalada dice qué hace y qué pregunta.
	tecla(a, "j")
	contiene(t, pantalla(a),
		"LANZAR UNA MÁQUINA",
		"lanza una máquina de amazon linux en la",
		"parte de   subredes, ya creado",
		"pregunta   subred, nombre, tipo",
		"pasos      2",
	)
	tecla(a, "esc")
	contiene(t, pantalla(a), "  ▸ EC2 ")

	// Una acción de dos servicios sale en los dos.
	tecla(a, "j")
	tecla(a, "enter")
	contiene(t, pantalla(a), "// 011  ACCIONES · S3", "crear un bucket", "    avisar por sns de los cambios de un b… │")
	// Un título que no cabe en la lista se lee entero en su ficha.
	tecla(a, "j")
	contiene(t, pantalla(a), "│  AVISAR POR SNS DE LOS CAMBIOS DE\n", "│  UN BUCKET\n", "│  S3 · SNS\n")
	tecla(a, "esc")
	tecla(a, "j")
	tecla(a, "enter")
	contiene(t, pantalla(a), "// 011  ACCIONES · SNS", "avisar por sns de los cambios de un b")
	tecla(a, "esc")

	// Buscar en el primer nivel mira en todas.
	tecla(a, "f")
	for _, r := range "buck" {
		tecla(a, string(r))
	}
	tecla(a, "enter")
	contiene(t, pantalla(a), "  ▸ crear un bucket", "    avisar por sns de los cambios de un b", "CREAR UN BUCKET", "esc quitar el filtro")
	tecla(a, "esc")
	contiene(t, pantalla(a), "// 011  ACCIONES · por servicio", "sin servicio")
	tecla(a, "esc")
	contiene(t, pantalla(a), "el que lleva las nubes")
}

// En una terminal estrecha la ficha no cabe al lado: va debajo de la lista.
func TestLaFichaVaDebajoSiNoCabe(t *testing.T) {
	a := abrir(t, &falsa{piezas: accionesDePrueba(), servicios: serviciosDePrueba()}, "acciones")
	a.Update(tea.WindowSizeMsg{Width: 44, Height: 30})
	p := pantalla(a)
	if strings.Contains(p, "│") {
		t.Errorf("la ficha sigue al lado en 44 columnas:\n%s", p)
	}
	contiene(t, p, "  ▸ VPC             1\n", "\n\n  VPC\n  tu red privada dentro de aws.\n")
}

func contiene(t *testing.T, texto string, trozos ...string) {
	t.Helper()
	for _, trozo := range trozos {
		if !strings.Contains(texto, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, texto)
		}
	}
}

func TestLasListasLargasVanEnVentana(t *testing.T) {
	var fs []FilaReceta
	for i := 0; i < 40; i++ {
		fs = append(fs, FilaReceta{Nombre: fmt.Sprintf("p%02d", i), Titulo: fmt.Sprintf("acción %02d", i), Grupo: "máquinas", Sobre: "maquina", Servicios: []string{"EC2"}})
	}
	a := abrir(t, &falsa{piezas: fs, servicios: serviciosDePrueba()}, "acciones")
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	tecla(a, "enter")
	p := pantalla(a)
	if n := strings.Count(p, "\n"); n > 24 {
		t.Errorf("la vista ocupa %d líneas en una terminal de 24:\n%s", n, p)
	}
	contiene(t, p, "  ▸ acción 00", "↓ ")
	if strings.Contains(p, "acción 39") || strings.Contains(p, "↑") {
		t.Errorf("la ventana no empieza arriba:\n%s", p)
	}
	tecla(a, "G")
	p = pantalla(a)
	contiene(t, p, "  ▸ acción 39", "↑ ", "esc volver")
	if strings.Contains(p, "acción 00") || strings.Count(p, "\n") > 24 {
		t.Errorf("la ventana no sigue al cursor:\n%s", p)
	}
	// Pintando una vez sale la lista entera.
	var b strings.Builder
	if err := UnaVez(&b, &falsa{piezas: fs[:1]}, "acciones", 80, false); err != nil || strings.Contains(b.String(), " más") {
		t.Errorf("una vez: %v\n%s", err, b.String())
	}
}

func TestSistema(t *testing.T) {
	f := &falsa{}
	a := abrir(t, f, "sistema")
	contiene(t, pantalla(a),
		"// 012  SISTEMA",
		"  · nubeiro   0.1.0                  [sin instalador]",
		"  ✓ aws       2.37.9 · mínima 2.15   [aws --version]",
		"todo listo",
		"  r repetir · esc inicio · q salir",
	)
	tecla(a, "i")
	if len(f.sistema) != 0 || !strings.Contains(pantalla(a), "no falta nada por instalar") {
		t.Errorf("i sin nada que instalar: %v\n%s", f.sistema, pantalla(a))
	}

	f = &falsa{falta: "aws"}
	a = abrir(t, f, "inicio")
	contiene(t, pantalla(a), "falta aws cli · s para instalarlo", "    s  Sistema       falta aws cli")
	tecla(a, "s")
	contiene(t, pantalla(a),
		"  ✗ aws       no instalado",
		"      aws no está instalado o no está en PATH",
		"1 cosa pide arreglo",
		"  i instalar aws · r repetir · esc inicio · q salir",
	)
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'i', Text: "i"})
	if cmd == nil || len(f.sistema) != 1 || f.sistema[0] != "instalar" {
		t.Errorf("i no lanza la instalación: %v", f.sistema)
	}
}

func TestAyuda(t *testing.T) {
	a := abrir(t, &falsa{}, "inicio")
	tecla(a, "?")
	contiene(t, pantalla(a), "// 013  AYUDA", "tab · shift+tab", "j/k mover · espacio página")
	tecla(a, "G")
	contiene(t, pantalla(a), "nubeiro ayuda")
	tecla(a, "esc")
	contiene(t, pantalla(a), "el que lleva las nubes")
	tecla(a, "r")
	tecla(a, "?")
	contiene(t, pantalla(a), "// 013  AYUDA")
	tecla(a, "esc")
	contiene(t, pantalla(a), "// 002  RECETAS")
}

func TestLaVersionDeCasaSaleCorta(t *testing.T) {
	for version, quiero := range map[string]string{
		"0.1.0-alpha.2": "0.1.0-alpha.2",
		"0.1.0-alpha.1.0.20261206110927-cbf9793d6ae5":       "0.1.0-alpha.1 · en desarrollo",
		"0.1.0-alpha.1.0.20261206110927-cbf9793d6ae5+dirty": "0.1.0-alpha.1 · en desarrollo",
		"0.1.0-alpha.2+local.abc1234":                       "0.1.0-alpha.2+local.abc1234",
	} {
		if got := VersionCorta(version); got != quiero {
			t.Errorf("%s: %q", version, got)
		}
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
	tecla(a, "g")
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
func (f *falsa) QuitarReceta(n string) (string, error) {
	f.recetasQuitadas = append(f.recetasQuitadas, n)
	return "«" + n + "» quitada", nil
}
func (f *falsa) RecetaConIA(context.Context, string, string) (RecetaEscrita, error) {
	return RecetaEscrita{}, errors.New("no")
}
func (f *falsa) FijarReceta(n string) (string, error) {
	f.recetasFijadas = append(f.recetasFijadas, n)
	return "«" + n + "» fijada: ya está con las demás", nil
}
func (f *falsa) Explorador(string) (*explorar.Explorador, string, bool, error) {
	return nil, "academy", false, errors.New("no")
}
func (f *falsa) Regiones() []string                  { return nil }
func (f *falsa) Piezas(string) ([]FilaReceta, error) { return f.piezas, nil }
func (f *falsa) Servicios() []Servicio               { return f.servicios }
func (f *falsa) AgruparRecetas() string              { return f.por }

// largo es una Fuente con un contexto de nombre largo, como los de sso.
type largo struct{ falsa }

func (f *largo) Linea() (string, bool) {
	return "Permisos-Alumnado-966674798967 · eu-south-2 · 9666…8967 · 3 h 12 min", false
}

func TestEnLaTerminalNadaSeSaleDelAncho(t *testing.T) {
	a := abrir(t, &largo{}, "contexto")
	a.recorta = true
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	p := pantalla(a)
	for _, l := range strings.Split(p, "\n") {
		if ancho(l) > 80 {
			t.Errorf("línea de %d columnas: %q", ancho(l), l)
		}
	}
	// La cabecera acorta el nombre del contexto y deja región, cuenta y tiempo.
	contiene(t, p, "  nubeiro   contexto        Permisos-Alum… · eu-south-2 · 9666…8967 · 3 h 12 min\n")
	// El pie que no cabe sigue en otra línea, entero.
	contiene(t, p, "  enter usar · p pegar credenciales · d quitar · n nuevo · v ver órdenes\n  esc inicio · q salir\n")

	// Pintando una vez no se corta nada.
	var b strings.Builder
	if err := UnaVez(&b, &largo{}, "contexto", 80, false); err != nil {
		t.Fatal(err)
	}
	contiene(t, b.String(), "Permisos-Alumnado-966674798967 · eu-south-2", "v ver órdenes · esc inicio · q salir")
}

// La calculadora es una vista propia: lo que solo calcula, con su ficha.
func TestCalculadora(t *testing.T) {
	a := abrir(t, &falsa{}, "inicio")
	contiene(t, pantalla(a), "    p  Calculadora   s3 ")
	tecla(a, "p")
	p := pantalla(a)
	contiene(t, p,
		"  nubeiro   calculadora ",
		"// 014  CALCULADORA · cuánto cuesta, con precios de lista",
		"  ▸ coste de s3  │  COSTE DE S3",
		"│  lo que cuesta al mes guardar datos en s3.",
		"│  variantes  ud2-costes",
		"│  nubeiro coste s3\n",
		"no crea nada ni llama a la nube",
		"enter calcular · l leer · e editar · f buscar · esc inicio · q salir",
	)
	// Sin grupos ni agrupación: es una lista corta.
	tecla(a, "m")
	if strings.Contains(pantalla(a), "por módulo") {
		t.Errorf("m agrupa la calculadora:\n%s", pantalla(a))
	}
}

// En una terminal de 24 filas el inicio va sin logo: el menú a la izquierda
// y, a la derecha, la ficha de la entrada señalada, con lo último que se hizo.
func TestElInicioConSuFicha(t *testing.T) {
	a := abrir(t, &falsa{}, "inicio")
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	p := pantalla(a)
	contiene(t, p,
		"  nubeiro   inicio          academy · us-east-1 · 4712…8830 · 3 h 12 min\n",
		"  montar                                  │  RECETAS\n",
		"  ▸ r  Recetas       12 · 17 variantes    │  una práctica entera, paso a paso:",
		"│  lo último  red pública y privada ·",
		"│  módulos    MP5161 3 · MP5163 2",
		"  nubeiro 0.1.0 · el que lleva las nubes\n",
	)
	if strings.Contains(p, "█") || strings.Count(p, "\n") > 24 {
		t.Errorf("el inicio de 24 filas lleva logo o no cabe:\n%s", p)
	}
	// La ficha sigue al cursor: en Ejecuciones dice lo que hay a medias.
	for i := 0; i < 5; i++ {
		tecla(a, "j")
	}
	contiene(t, pantalla(a),
		"  ▸ e  Ejecuciones   1 a medias ",
		"│  EJECUCIONES\n",
		"│  lo que has hecho con nubeiro: qué",
		"│  a medias  0006 servidor web · 4 de",
		"│  últimas   0007 red pública y",
	)
	// Con alto de sobra, el logo vuelve.
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 36})
	contiene(t, pantalla(a), "█▀▀▀▄", "│  EJECUCIONES\n")
}

func TestContextoQuitaUnoTemporalConDosD(t *testing.T) {
	f := &falsa{}
	a := abrir(t, f, "contexto")
	// El cursor empieza en el actual, academy, que es de un lab.
	tecla(a, "d")
	if len(f.quitados) != 0 || !strings.Contains(pantalla(a), "d otra vez para quitar «academy»: se borra su perfil, con sus credenciales") {
		t.Fatalf("la primera d solo pregunta: %v\n%s", f.quitados, pantalla(a))
	}
	// Otra tecla por medio lo deja.
	tecla(a, "k")
	tecla(a, "j")
	tecla(a, "d")
	if len(f.quitados) != 0 {
		t.Fatalf("tras moverse, una d no quita: %v", f.quitados)
	}
	tecla(a, "d")
	p := pantalla(a)
	if len(f.quitados) != 1 || f.quitados[0] != "academy" || !strings.Contains(p, "«academy» quitado") || strings.Contains(p, "learner lab") || strings.Contains(p, "temporales") {
		t.Errorf("quitados %v\n%s", f.quitados, p)
	}
}

func TestContextoUnoFijoNoSeQuita(t *testing.T) {
	f := &falsa{}
	a := abrir(t, f, "contexto")
	tecla(a, "g")
	tecla(a, "d")
	tecla(a, "d")
	p := pantalla(a)
	if len(f.quitados) != 0 || !strings.Contains(p, "«instituto» es fijo y no se quita") || !strings.Contains(p, "s iniciar sso") || strings.Contains(p, "d quitar") {
		t.Errorf("quitados %v\n%s", f.quitados, p)
	}
}

// El logo se abre una sola vez, al entrar: la nube cruza y llueve el nombre.
// Mientras, el lema, el contexto y el aviso de versión esperan; el menú ya
// está y no se mueve.
func TestElLogoSeAbreUnaVezYLuegoQuedaQuieto(t *testing.T) {
	f := instalada(Novedad{Sabe: true, Hay: true, Version: "0.1.0-alpha.4", Canal: "preview", Texto: "0.1.0-alpha.4 disponible"})
	a, err := Nueva(f, "inicio")
	if err != nil {
		t.Fatal(err)
	}
	a.Tic, a.Animar = ticYa, true
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	// Al cargar salen dos cosas a la vez: preguntar por la versión y el
	// primer tic del logo.
	_, cmd := a.Update(a.Init()())
	lote, ok := cmd().(tea.BatchMsg)
	if !ok || len(lote) != 2 {
		t.Fatalf("al cargar el inicio animado no salen la pregunta y el tic: %v", lote)
	}
	a.Update(lote[0]())
	if len(f.miradas) != 2 {
		t.Fatalf("no se preguntó por la versión nueva: %v", f.miradas)
	}
	quieto := "█▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄"
	lineas := strings.Count(pantalla(a), "\n")
	p := pantalla(a)
	if strings.Contains(p, quieto) || strings.Contains(p, "el que lleva las nubes") || strings.Contains(p, "▲ nueva versión") || !strings.Contains(p, "▸ r  Recetas") {
		t.Errorf("al abrir ya está asentado, o falta el menú:\n%s", p)
	}
	tic := lote[1]
	tics, nube := 0, false
	for ; tic != nil && tics < 200; tics++ {
		msg := tic()
		if _, es := msg.(logoTic); !es {
			break
		}
		_, tic = a.Update(msg)
		p = pantalla(a)
		nube = nube || strings.Contains(p, "███")
		if n := strings.Count(p, "\n"); n != lineas {
			t.Fatalf("tic %d: %d líneas, antes %d: el menú se mueve", tics, n, lineas)
		}
	}
	if tics != 60 || !nube {
		t.Errorf("la apertura dura %d tics (quiere 60) y la nube se vio: %v", tics, nube)
	}
	// Asentado: el logo quieto, el lema, y el aviso empieza su parpadeo.
	contiene(t, pantalla(a), quieto, "el que lleva las nubes", "▲ nueva versión 0.1.0-alpha.4")
	if tic == nil {
		t.Fatal("tras la apertura no arranca el parpadeo del aviso")
	}
	if _, es := tic().(avisoTic); !es {
		t.Errorf("tras la apertura llega %T", tic())
	}
	// Al volver al inicio desde otra vista ya no se repite.
	tecla(a, "s")
	tecla(a, "esc")
	contiene(t, pantalla(a), quieto, "el que lleva las nubes")
}

// Antes de cargar, el logo que va a abrirse no se ve asentado: sale su hueco,
// y la apertura empieza de vacío. Sin apertura (una sola pintada, sin color)
// el logo está quieto desde el principio.
func TestElLogoNoSeVeAntesDeSuApertura(t *testing.T) {
	quieto := "█▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄"
	a, err := Nueva(&falsa{}, "inicio")
	if err != nil {
		t.Fatal(err)
	}
	a.Tic, a.Animar = ticYa, true
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	antes := pantalla(a)
	if strings.Contains(antes, quieto) || strings.Contains(antes, "█") || strings.Contains(antes, "el que lleva las nubes") {
		t.Errorf("antes de cargar ya se ve el logo, que luego se borra para abrirse:\n%s", antes)
	}
	a.Update(a.Init()())
	if n, m := strings.Count(antes, "\n"), strings.Count(pantalla(a), "\n"); n != m {
		t.Errorf("al cargar el menú se mueve: %d líneas antes, %d después", n, m)
	}

	b, err := Nueva(&falsa{}, "inicio")
	if err != nil {
		t.Fatal(err)
	}
	b.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	contiene(t, pantalla(b), quieto, "el que lleva las nubes")
}

// Los tics del inicio le llegan aunque tenga otra vista encima: abrir la
// ayuda a mitad de la apertura no deja el logo a medias.
func TestLaAperturaSigueConLaAyudaEncima(t *testing.T) {
	a, err := Nueva(&falsa{}, "inicio")
	if err != nil {
		t.Fatal(err)
	}
	a.Tic, a.Animar = ticYa, true
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	_, cmd := a.Update(a.Init()())
	tic := cmd().(tea.BatchMsg)[1]
	_, tic = a.Update(tic())
	a.Update(teclaDe("?"))
	for i := 0; tic != nil && i < 200; i++ {
		_, tic = a.Update(tic())
	}
	tecla(a, "esc")
	contiene(t, pantalla(a), "█▀▀▀▄  █   █  █▀▀▀▄  ▄▀▀▀▄  ▀█   █▄▀▀▄  ▄▀▀▀▄", "el que lleva las nubes")
}
