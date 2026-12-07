// =============================================================================
// [UI] PANTALLA COMPLETA
// Una pila de vistas sobre Bubble Tea. La pantalla no sabe de dónde salen los
// datos: se los da una Fuente (cmd la monta sobre el hogar, el catálogo y los
// contextos; las pruebas, con datos fijos). Sin terminal se pinta una vez y
// se sale (-once).
// =============================================================================

package pantalla

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/marca"
)

// Fuente da a la pantalla lo que enseña y hace lo que se le pide.
type Fuente interface {
	Version() string
	// Linea es la línea de contexto y si es de una cuenta real.
	Linea() (string, bool)
	Inicio() DatosInicio
	Contextos() ([]FilaContexto, error)
	Usar(nombre string) error
	// Quitar quita un contexto temporal, con su perfil, y dice qué ha hecho.
	Quitar(nombre string) (aviso string, err error)
	// Pegado dice qué claves trae el bloque de credenciales y de dónde se copia.
	Pegado(nombre string) (claves []archivo.ClaveCredencial, como string, err error)
	Pegar(nombre, texto string) ([]contexto.Paso, error)
	// Sesion es la orden que inicia la sesión del contexto en la terminal
	// (sso); nil si se conecta pegando.
	Sesion(nombre string) (*exec.Cmd, error)
	TrasSesion(nombre string) ([]contexto.Paso, error)
	// Emulador arranca o para («arrancar», «parar») el emulador de ese
	// contexto. Por aviso llega cada paso según termina y, con tarda, lo que
	// va para largo mientras pasa.
	Emulador(nombre, que string, aviso func(p contexto.Paso, tarda bool)) ([]contexto.Paso, error)

	// Recetas son las recetas que montan algo; Calculos, lo que solo calcula:
	// la calculadora.
	Recetas() ([]FilaReceta, error)
	Calculos() ([]FilaReceta, error)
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
	// QuitarReceta borra una receta propia de este equipo (nada de la
	// cuenta) y FijarReceta pasa un borrador con las demás; dicen qué han
	// hecho.
	QuitarReceta(nombre string) (aviso string, err error)
	FijarReceta(nombre string) (aviso string, err error)
	// RecetaConIA le pide a la ia la receta que monta lo que dice el texto
	// (un enunciado pegado, una descripción o la ruta de un fichero con él)
	// y la deja como borrador con ese nombre. Tarda; cancelar ctx la corta.
	RecetaConIA(ctx context.Context, nombre, texto string) (RecetaEscrita, error)
	// Entrar da la orden de ssh para entrar en un recurso (suelta la
	// terminal) y cómo se enseña.
	Entrar(region, id string) (*exec.Cmd, string, error)
	// Explorador mira la cuenta del contexto actual en una región (vacía: la
	// del contexto); da también la línea de contexto.
	Explorador(region string) (x *explorar.Explorador, linea string, real bool, err error)
	// Regiones son las que se pueden mirar.
	Regiones() []string
	// Piezas son las piezas, que la pantalla enseña como acciones; con
	// tipo, solo las que actúan sobre ese tipo de recurso.
	Piezas(tipo string) ([]FilaReceta, error)
	// AgruparRecetas es cómo se agrupan las recetas al abrir: «tema»,
	// «módulo» o «servicio» (preferencia «recetas_por»).
	AgruparRecetas() string
	// Servicios son los servicios de la nube, en el orden del proveedor.
	Servicios() []Servicio
	// Sistema mira el equipo: nubeiro instalado, el programa de la nube,
	// reloj y carpetas. No llama a la nube.
	Sistema() DatosSistema
	// OrdenSistema es la orden que arregla algo del equipo en la terminal:
	// «instalar» el programa que falta, «actualizar» nubeiro o «volver» a la
	// versión anterior.
	OrdenSistema(que string) (*exec.Cmd, error)
	// Novedad dice si hay una versión más nueva publicada en el canal. Mirar
	// dice si puede preguntarlo fuera: lo que ya se sabe no llama a nadie.
	Novedad(m Mirar) Novedad
	// Reabrir dice si, tras actualizar o volver desde aquí, la versión en uso
	// ya no es la de este proceso: toca salir y abrir la nueva.
	Reabrir() bool
	// Opciones son las claves del perfil y de las preferencias, por
	// apartados, cada una con su dato y de dónde sale.
	Opciones() ([]hogar.Opcion, error)
	// CambiarOpcion guarda un dato tras validarlo (y crea la clave si es una
	// etiqueta, un patrón o un valor por defecto nuevos); QuitarOpcion la
	// borra y RenombrarOpcion le cambia el nombre. Solo tocan su línea.
	CambiarOpcion(clave, dato string) error
	QuitarOpcion(clave string) error
	RenombrarOpcion(clave, nuevo string) error
	// MotoresIA mira los motores de ia: si su programa está, si su sesión
	// vale y cuál se usa. ModelosIA y EsfuerzosIA son los del motor elegido;
	// libre dice que además vale un nombre escrito.
	MotoresIA() ([]MotorIA, error)
	ModelosIA() (modelos []string, libre bool, err error)
	EsfuerzosIA() ([]string, error)
	// EntrarIA da la orden que inicia la sesión de un motor en la terminal;
	// TrasEntrarIA mira la sesión al volver, deja elegido el motor si no
	// había ninguno y dice cómo quedó. SalirIA la cierra.
	EntrarIA(motor string) (*exec.Cmd, error)
	TrasEntrarIA(motor string) (string, error)
	SalirIA(motor string) error
	Ejecuciones() ([]*ejecucion.Ejecucion, error)
	// RecetaDe abre la receta de una ejecución con sus valores, en su
	// contexto, para seguirla o limpiarla.
	RecetaDe(ej *ejecucion.Ejecucion) (Receta, error)
}

// DatosInicio es el estado de cada entrada del menú de inicio.
type DatosInicio struct {
	Recetas, Acciones, Calculadora, Explorar, Comprobar, Ejecuciones, Contexto, Opciones, Sistema string
	// Aviso es lo que pide atención antes de trabajar («falta aws cli»).
	Aviso string
	// Fichas son los datos de la ficha de cada entrada, por vista: lo que
	// hay ahora mismo («por módulo», «lo último»). No llaman a la nube.
	Fichas map[string][]Par
}

// Mirar es cuánto se molesta Novedad en saber si hay versión nueva.
type Mirar int

const (
	LoSabido    Mirar = iota // solo lo que quedó apuntado: no llama a nadie
	SiHaceFalta              // pregunta si lo apuntado es viejo
	Ahora                    // pregunta siempre
)

// Novedad es lo que se sabe de las versiones publicadas en el canal.
type Novedad struct {
	Sabe    bool   // se ha mirado alguna vez con esta instalación
	Hay     bool   // hay una más nueva que la que está en uso
	Version string // la más nueva del canal
	Canal   string
	Texto   string // «0.1.0 disponible», «al día · mirado hoy 10:42», «no se pudo mirar · …»
}

// Par es una línea «clave   valor» de una ficha.
type Par struct{ Clave, Valor string }

// DatosSistema es lo que enseña la vista 012.
type DatosSistema struct {
	Filas []FilaSistema
	// Falta es el programa de la nube que no está instalado; vacío si está.
	Falta string
	// Instalado dice si este nubeiro viene del instalador (se puede actualizar).
	Instalado bool
	// Anterior es la versión guardada a la que se puede volver; vacía si no hay.
	Anterior string
}

// FilaSistema es una cosa mirada del equipo.
type FilaSistema struct {
	Marca  string // «✓», «✗», «·»
	Clave  string
	Valor  string
	Origen string
	Razon  string // qué pasa y cómo se arregla, si está mal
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
	// Emulador: no es una cuenta; se arranca y se para, no se conecta.
	Emulador bool
	// Temporal: de usar y tirar (un lab). Sale aparte de los fijos y se
	// puede quitar.
	Temporal bool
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
	// recetasPor es la última manera de agrupar las recetas elegida en esta
	// sesión («m»); vacía, vale la de preferencias.
	recetasPor string
	// recorta corta las líneas al ancho de la terminal; sin terminal no se
	// corta nada: lo que se pinta una vez es también para leerlo entero.
	recorta bool
	// Reabrir queda puesto al salir porque la versión en uso cambió desde la
	// vista de sistema: quien abrió la pantalla lanza la nueva.
	Reabrir bool
	// Tic, si está, hace de reloj de los avisos y las animaciones: las
	// pruebas lo ponen para no esperar.
	Tic func(time.Duration, tea.Msg) tea.Cmd
	// Animar deja que el logo haga su apertura al entrar al inicio; abierto,
	// que ya la hizo: es una sola vez por sesión. Pintando una vez no se anima.
	Animar  bool
	abierto bool
	// avisado: el aviso de versión nueva ya hizo su parpadeo en esta sesión.
	avisado bool
}

// Nueva monta la pantalla en una vista: inicio, contexto.
// coincide es cómo buscan las listas (f): sin tildes ni mayúsculas y, si la
// fuente lo sabe, con las palabras de la consola del proveedor («target
// group» encuentra «grupo de destino»).
var coincide = archivo.Proveedor{}.Coincide

func Nueva(f Fuente, vista string) (*App, error) {
	a := &App{F: f, Ancho: 80, Alto: 24}
	coincide = archivo.Proveedor{}.Coincide
	if c, ok := f.(interface {
		Coincide(texto, buscado string) bool
	}); ok {
		coincide = c.Coincide
	}
	v, err := a.vista(vista)
	if err != nil {
		return nil, err
	}
	a.pila = []Vista{v}
	return a, nil
}

// vistas de arriba, en el orden del menú de inicio, que es también el de tab.
var vistas = []string{"inicio", "recetas", "acciones", "calculadora", "explorar", "comprobar", "ejecuciones", "contexto", "opciones", "sistema"}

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
	case "acciones", "piezas": // «piezas» es el nombre que tuvo esta vista
		return &Acciones{}, nil
	case "calculadora":
		return &Recetas{calculos: true}, nil
	case "opciones":
		return &Opciones{}, nil
	case "sistema":
		return &Sistema{}, nil
	case "ayuda":
		return &Ayuda{}, nil
	}
	return nil, fmt.Errorf("no hay ninguna vista «%s»; hay %s, ayuda", nombre, strings.Join(vistas, ", "))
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

// tic manda un mensaje pasado ese rato. Las pruebas ponen Tic para no esperar.
func (a *App) tic(d time.Duration, msg tea.Msg) tea.Cmd {
	if a.Tic != nil {
		return a.Tic(d, msg)
	}
	return tea.Tick(d, func(time.Time) tea.Msg { return msg })
}

// lanzarSistema suelta la terminal y lanza una orden de nubeiro sobre el
// equipo (actualizar, novedades…); al volver llega sistemaHecho.
func (a *App) lanzarSistema(que string) tea.Cmd {
	cmd, err := a.F.OrdenSistema(que)
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	return tea.ExecProcess(cmd, func(error) tea.Msg { return sistemaHecho{} })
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
		case "tab", "shift+tab":
			// GUARD -> Solo en las vistas de arriba, donde se ven las
			// pestañas: dentro de una receta o de una ejecución en marcha,
			// tab no se lleva la vista por delante.
			if e, ok := a.arriba().(escritura); len(a.pila) == 1 && (!ok || !e.escribiendo()) {
				paso := 1
				if m.String() == "shift+tab" {
					paso = len(vistas) - 1
				}
				actual := a.pila[0].Nombre()
				for i, n := range vistas {
					if n == actual {
						return a, a.Cambiar(vistas[(i+paso)%len(vistas)])
					}
				}
				return a, a.Cambiar(vistas[0])
			}
		case "?":
			// En las vistas de arriba «?» es la ayuda; más adentro es el
			// porqué de un paso y lo atiende cada vista.
			if e, ok := a.arriba().(escritura); len(a.pila) == 1 && (!ok || !e.escribiendo()) {
				if _, yaEsta := a.arriba().(*Ayuda); !yaEsta {
					return a, a.Abrir(&Ayuda{})
				}
			}
		}
	}
	switch msg.(type) {
	case logoTic, avisoTic:
		// GUARD -> Los tics del inicio son suyos aunque tenga otra vista
		// encima (la ayuda): si se perdieran, el logo se quedaría a medias
		// o el aviso apagado. Si el inicio ya no está, se acaban.
		for _, v := range a.pila {
			if inicio, ok := v.(*Inicio); ok {
				return a, inicio.Actualizar(a, msg)
			}
		}
		return a, nil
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

// Pintar es el contenido de la vista de arriba, con las pestañas si es una
// vista de arriba y el aviso si lo hay.
func (a *App) Pintar() string {
	s := a.arriba().Pintar(a)
	if len(a.pila) == 1 {
		s = a.conPestanas(s, a.pila[0].Nombre())
	}
	if a.Aviso != "" {
		s = strings.TrimRight(s, "\n") + "\n\n  " + amarillo(a.Aviso) + "\n"
	}
	if a.recorta && a.Ancho > 0 {
		lineas := strings.Split(s, "\n")
		for i, l := range lineas {
			lineas[i] = recortar(l, a.Ancho)
		}
		s = strings.Join(lineas, "\n")
	}
	return s
}

// conPestanas pone debajo de la cabecera las vistas de arriba, con la actual
// en claro: es por donde pasa tab. El inicio y la ayuda no llevan. Si no
// caben con su separador, van más juntas; y si en la terminal tampoco caben
// así, se ven la actual y las vecinas que quepan, con «…» por donde sigue.
func (a *App) conPestanas(s, actual string) string {
	if actual == "inicio" || actual == "ayuda" {
		return s
	}
	nombres := vistas[1:]
	separador := " · "
	if largo := ancho(strings.Join(nombres, separador)); a.Ancho > 0 && 2+largo > a.Ancho {
		separador = " "
	}
	desde, hasta := 0, len(nombres)
	if a.recorta && a.Ancho > 0 && 2+ancho(strings.Join(nombres, separador)) > a.Ancho {
		desde, hasta = ventanaDePestanas(nombres, actual, a.Ancho-2)
	}
	var ps []string
	if desde > 0 {
		ps = append(ps, gris("…"))
	}
	for _, n := range nombres[desde:hasta] {
		if n == actual {
			ps = append(ps, texto(n))
		} else {
			ps = append(ps, gris(n))
		}
	}
	if hasta < len(nombres) {
		ps = append(ps, gris("…"))
	}
	cabecera, resto, _ := strings.Cut(s, "\n")
	return cabecera + "\n  " + strings.Join(ps, gris(separador)) + "\n" + resto
}

// ventanaDePestanas da el tramo de pestañas que cabe en un ancho, separadas
// por un espacio, con la actual dentro: crece hacia los dos lados mientras
// quepa, contando el «…» de cada lado por el que quedan más.
func ventanaDePestanas(nombres []string, actual string, cabe int) (desde, hasta int) {
	en := 0
	for i, n := range nombres {
		if n == actual {
			en = i
		}
	}
	desde, hasta = en, en+1
	mide := func(desde, hasta int) int {
		total := ancho(strings.Join(nombres[desde:hasta], " "))
		if desde > 0 {
			total += 2
		}
		if hasta < len(nombres) {
			total += 2
		}
		return total
	}
	for {
		crece := false
		if hasta < len(nombres) && mide(desde, hasta+1) <= cabe {
			hasta, crece = hasta+1, true
		}
		if desde > 0 && mide(desde-1, hasta) <= cabe {
			desde, crece = desde-1, true
		}
		if !crece {
			return desde, hasta
		}
	}
}

// ventana deja de una lista las líneas que caben en la terminal, con la del
// cursor (foco) a la vista; fijas son las líneas de la vista que no son de
// la lista. Lo que queda fuera se dice: «↑ 12 más», «↓ 30 más». Sin alto
// (pintando una vez) sale la lista entera.
func (a *App) ventana(lineas []string, foco, fijas int) []string {
	if a.Alto <= 0 {
		return lineas
	}
	if a.Aviso != "" {
		fijas += 2
	}
	alto := max(a.Alto-fijas, 6)
	if len(lineas) <= alto {
		return lineas
	}
	mas := func(flecha string, n int) string {
		return "    " + gris(fmt.Sprintf("%s %d más", flecha, n))
	}
	// Arriba y abajo del todo solo hace falta un aviso: cabe una línea más.
	cabe := alto - 2
	desde := min(max(foco-cabe/2, 0), len(lineas)-cabe)
	switch {
	case desde == 0:
		cabe = alto - 1
		return append(append([]string{}, lineas[:cabe]...), mas("↓", len(lineas)-cabe))
	case desde+cabe == len(lineas):
		desde = len(lineas) - (alto - 1)
		return append([]string{mas("↑", desde)}, lineas[desde:]...)
	}
	out := append([]string{mas("↑", desde)}, lineas[desde:desde+cabe]...)
	return append(out, mas("↓", len(lineas)-desde-cabe))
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
	// Pintando una vez no hay ventana: las listas salen enteras.
	a.Alto = 0
	v := a.arriba()
	v.Actualizar(a, v.Cargar(a))
	s := a.Pintar()
	if !tty {
		s = strings.TrimRight(s, "\n") + "\n\n" + "[terminal] vista única · sin TTY\n"
	}
	_, err = lipgloss.Fprint(w, s)
	return err
}

// Ejecutar abre la pantalla completa hasta que se sale. reabrir dice que se
// salió para abrir otra versión de nubeiro, recién puesta en uso.
func Ejecutar(f Fuente, vista string) (reabrir bool, err error) {
	a, err := Nueva(f, vista)
	if err != nil {
		return false, err
	}
	a.recorta = true
	a.Animar = marca.ConColor()
	_, err = tea.NewProgram(a).Run()
	return a.Reabrir, err
}

// Las flechas de los lados van y vuelven. «left» va junto a «esc» donde esc
// vuelve a la vista anterior o al inicio; «right», junto a «enter» donde
// enter abre lo señalado, y en los valores de una receta pasa a lo que va a
// hacer. Cada vista lo dice en sus teclas y no se traduce aquí arriba.
// GUARD -> «right» no va donde enter hace algo (usar un contexto, crear,
// confirmar) ni «left» donde esc sale de nubeiro (el inicio, una ejecución
// terminada); con un campo abierto, ninguna de las dos llega a esas teclas.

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
