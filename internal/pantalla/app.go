// =============================================================================
// [UI] PANTALLA COMPLETA
// Una pila de vistas sobre Bubble Tea. La pantalla no sabe de dónde salen los
// datos: se los da una Fuente (cmd la monta sobre el hogar, el catálogo y los
// contextos; las pruebas, con datos fijos). Sin terminal se pinta una vez y
// se sale (-once).
// =============================================================================

package pantalla

import (
	"fmt"
	"io"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
)

// Fuente da a la pantalla lo que enseña y hace lo que se le pide.
type Fuente interface {
	Version() string
	// Linea es la línea de contexto y si es de una cuenta real.
	Linea() (string, bool)
	Inicio() DatosInicio
	Contextos() ([]FilaContexto, error)
	Usar(nombre string) error
	// Pegado dice qué claves trae el bloque de credenciales y de dónde se copia.
	Pegado(nombre string) (claves []archivo.ClaveCredencial, como string, err error)
	Pegar(nombre, texto string) ([]contexto.Paso, error)
	// Sesion es la orden que inicia la sesión del contexto en la terminal
	// (sso); nil si se conecta pegando.
	Sesion(nombre string) (*exec.Cmd, error)
	TrasSesion(nombre string) ([]contexto.Paso, error)

	Recetas() ([]FilaReceta, error)
	// Receta abre una receta en el contexto actual, con su formulario.
	Receta(nombre string) (Receta, error)
	// AbrirEnlace abre una página (la consola) en el navegador.
	AbrirEnlace(url string) error
	// VerOrdenes enseña el ordenes.sh de una ejecución (suelta la terminal).
	VerOrdenes(ej *ejecucion.Ejecucion) tea.Cmd
	// VerSiempre dice si las órdenes salen sin pulsar v (preferencia
	// «ver_ordenes: siempre»).
	VerSiempre() bool
	// VerTexto enseña un texto en el paginador (suelta la terminal).
	VerTexto(nombre string, datos []byte) tea.Cmd
	// EditarReceta da la orden del editor para una receta (con copia propia
	// si es de serie) y un aviso de lo hecho.
	EditarReceta(nombre string) (*exec.Cmd, string, error)
	// NuevaReceta crea una receta desde la plantilla y da la orden del editor.
	NuevaReceta(nombre string) (*exec.Cmd, error)
	// TrasEditar dice cómo ha quedado una receta.
	TrasEditar(nombre string) string
	// Explorador mira la cuenta del contexto actual en una región (vacía: la
	// del contexto); da también la línea de contexto.
	Explorador(region string) (x *explorar.Explorador, linea string, real bool, err error)
	// Regiones son las que se pueden mirar.
	Regiones() []string
	// Piezas son las piezas; con tipo, solo las que actúan sobre ese tipo.
	Piezas(tipo string) ([]FilaReceta, error)
	Ejecuciones() ([]*ejecucion.Ejecucion, error)
	// RecetaDe abre la receta de una ejecución con sus valores, en su
	// contexto, para seguirla o limpiarla.
	RecetaDe(ej *ejecucion.Ejecucion) (Receta, error)
}

// DatosInicio son los textos de la derecha del menú de inicio.
type DatosInicio struct {
	Contexto, Recetas, Piezas, Explorar, Comprobar, Ejecuciones string
}

// FilaContexto es un contexto en la vista 001.
type FilaContexto struct {
	Nombre  string
	Resumen string // «learner lab · us-east-1»
	Estado  string // «conectado · 3 h 12 min»
	Origen  string
	Orden   string // la de quién soy, para «v»
	Actual  bool
	Real    bool
	SSO     bool
}

// Vista es una pantalla de la pila.
type Vista interface {
	Nombre() string
	// Cargar trae los datos; en la terminal va aparte y su resultado vuelve
	// como mensaje a Actualizar.
	Cargar(a *App) tea.Msg
	Actualizar(a *App, msg tea.Msg) tea.Cmd
	Pintar(a *App) string
}

// App es el modelo de Bubble Tea.
type App struct {
	F     Fuente
	pila  []Vista
	Ancho int
	Alto  int
	Aviso string // una línea que sale sobre el pie hasta la siguiente tecla
}

// Nueva monta la pantalla en una vista: inicio, contexto.
func Nueva(f Fuente, vista string) (*App, error) {
	a := &App{F: f, Ancho: 80, Alto: 24}
	v, err := a.vista(vista)
	if err != nil {
		return nil, err
	}
	a.pila = []Vista{v}
	return a, nil
}

// vistas de arriba, en el orden de tab.
var vistas = []string{"inicio", "contexto", "recetas", "piezas", "explorar", "comprobar", "ejecuciones"}

func (a *App) vista(nombre string) (Vista, error) {
	switch nombre {
	case "", "inicio":
		return &Inicio{}, nil
	case "contexto":
		return &Contextos{}, nil
	case "recetas":
		return &Recetas{}, nil
	case "ejecuciones":
		return &Ejecuciones{}, nil
	case "comprobar":
		return &Recetas{comprobar: true}, nil
	case "explorar":
		return &ExplorarTipos{}, nil
	case "piezas":
		return &Recetas{piezas: true}, nil
	}
	return nil, fmt.Errorf("no hay ninguna vista «%s»; hay %s", nombre, strings.Join(vistas, ", "))
}

func (a *App) arriba() Vista { return a.pila[len(a.pila)-1] }

// Abrir pone una vista encima y la carga.
func (a *App) Abrir(v Vista) tea.Cmd {
	a.pila = append(a.pila, v)
	return func() tea.Msg { return v.Cargar(a) }
}

// Volver quita la vista de arriba; en la última, sale.
func (a *App) Volver() tea.Cmd {
	if len(a.pila) == 1 {
		return tea.Quit
	}
	a.pila = a.pila[:len(a.pila)-1]
	return func() tea.Msg { return a.arriba().Cargar(a) }
}

// Cambiar sustituye toda la pila por una vista de arriba (tab y atajos).
func (a *App) Cambiar(nombre string) tea.Cmd {
	v, err := a.vista(nombre)
	if err != nil {
		a.Aviso = "todavía no está"
		return nil
	}
	a.pila = []Vista{v}
	return func() tea.Msg { return v.Cargar(a) }
}

func (a *App) Init() tea.Cmd {
	v := a.arriba()
	return func() tea.Msg { return v.Cargar(a) }
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		a.Ancho, a.Alto = m.Width, m.Height
		return a, nil
	case tea.KeyPressMsg:
		a.Aviso = ""
		switch m.String() {
		case "ctrl+c":
			if p, ok := a.arriba().(pausable); !ok || !p.pausa() {
				return a, tea.Quit
			}
		case "tab":
			if e, ok := a.arriba().(escritura); !ok || !e.escribiendo() {
				actual := a.pila[0].Nombre()
				for i, n := range vistas {
					if n == actual {
						return a, a.Cambiar(vistas[(i+1)%len(vistas)])
					}
				}
				return a, a.Cambiar(vistas[0])
			}
		}
	}
	return a, a.arriba().Actualizar(a, msg)
}

// escritura la cumplen las vistas que a ratos reciben texto: mientras
// escriben, tab y q son letras.
type escritura interface{ escribiendo() bool }

// pausable la cumple la vista de una ejecución en marcha: ahí ctrl+c pausa.
type pausable interface{ pausa() bool }

func (a *App) View() tea.View {
	v := tea.NewView(a.Pintar())
	v.AltScreen = true
	v.BackgroundColor = carbon
	v.ForegroundColor = concrete
	return v
}

// Pintar es el contenido de la vista de arriba, con el aviso si lo hay.
func (a *App) Pintar() string {
	s := a.arriba().Pintar(a)
	if a.Aviso != "" {
		s = strings.TrimRight(s, "\n") + "\n\n  " + amarillo(a.Aviso) + "\n"
	}
	return s
}

// UnaVez pinta la vista una vez, con sus datos, y la escribe. Los colores se
// quitan o se rebajan según dónde se escriba.
func UnaVez(w io.Writer, f Fuente, vista string, ancho int, tty bool) error {
	a, err := Nueva(f, vista)
	if err != nil {
		return err
	}
	if ancho > 0 {
		a.Ancho = ancho
	}
	v := a.arriba()
	v.Actualizar(a, v.Cargar(a))
	s := a.Pintar()
	if !tty {
		s = strings.TrimRight(s, "\n") + "\n\n" + "[terminal] vista única · sin TTY\n"
	}
	_, err = lipgloss.Fprint(w, s)
	return err
}

// Ejecutar abre la pantalla completa hasta que se sale.
func Ejecutar(f Fuente, vista string) error {
	a, err := Nueva(f, vista)
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(a).Run()
	return err
}

// mover lleva un cursor con j/k, flechas y g/G; dice si la tecla era de mover.
func mover(cursor *int, total int, tecla string) bool {
	switch tecla {
	case "j", "down":
		if *cursor < total-1 {
			*cursor++
		}
	case "k", "up":
		if *cursor > 0 {
			*cursor--
		}
	case "g", "home":
		*cursor = 0
	case "G", "end":
		*cursor = max(total-1, 0)
	default:
		return false
	}
	return true
}
