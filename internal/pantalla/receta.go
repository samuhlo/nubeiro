package pantalla

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/documento"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [UI] 002–006 · RECETA
// La lista de recetas, los valores, lo que va a pasar, la ejecución en marcha
// (con su fallo y arreglos) y el final para las capturas.
// =============================================================================

// FilaReceta es una receta en la lista.
type FilaReceta struct {
	Nombre    string
	Titulo    string
	Grupo     string
	Resumen   string // qué lleva: «vpc, subredes, igw, máquinas»
	Origen    string // la práctica: «MP5163»
	Variantes int
	// Sobre es, en una pieza, el tipo de recurso del que parte; vacío si
	// no parte de ninguno. Su Grupo es entonces el plural de ese tipo.
	Sobre string
	// Servicios son los servicios de la nube que usa, con su título («VPC»).
	Servicios []string
	// Describe dice qué hace y cuándo se usa; Pide, los valores que pregunta;
	// Pasos, cuántos pasos tiene. Son para la ficha.
	Describe string
	Pide     []string
	Pasos    int
	// OrigenEntero es la práctica con todo su texto; NombresVariantes, las
	// variantes que trae; Esquema, el dibujo de lo que monta.
	OrigenEntero     string
	NombresVariantes []string
	Esquema          string
	// Orden es cómo se lanza sin pantalla, si no es «nubeiro receta <nombre>».
	Orden string
	// Propia: es del usuario, no de serie, y se puede quitar. Borrador: la
	// creó desde nubeiro y aún no la ha fijado; va arriba, en su grupo.
	Propia   bool
	Borrador bool
}

// Destino es dónde va a caer una receta.
type Destino struct {
	Contexto string
	Cuenta   string // ya corta: «4712…8830»
	Real     bool
	Regiones []string
}

// Receta es una receta abierta en un contexto, con su formulario.
type Receta interface {
	Nombre() string
	Titulo() string
	Linea() (string, bool)
	Form() *valores.Formulario
	Variantes() archivo.Ordenado[archivo.Variante]
	GuardarVariante(nombre string) error
	Plan() ([]ejecucion.PasoPlan, error)
	Destino() Destino
	Nueva() (*ejecucion.Ejecucion, error)
	// Ejecutar hace (o sigue) la ejecución con los valores del formulario.
	Ejecutar(ctx context.Context, ej *ejecucion.Ejecucion, avisar func(ejecucion.Evento), pausa func() bool) error
	Limpiar(ctx context.Context, ej *ejecucion.Ejecucion, confirmacion string, avisar func(ejecucion.Evento)) error
	// Enlace es la página de la consola de lo que creó un paso; vacío si no hay.
	Enlace(ej *ejecucion.Ejecucion, paso string) string
	// SoloCalcula dice si la receta no toca la nube (pasa de los valores al
	// resultado).
	SoloCalcula() bool
	// Tarifa es el archivo de tarifas que usa, para enseñarlo.
	Tarifa() (nombre string, datos []byte, err error)
	// ActualizarTarifa es la orden que pide sus precios a la nube en la
	// terminal (nubeiro tarifa actualizar); Recargar vuelve a leer el
	// catálogo después, para calcular con lo guardado.
	ActualizarTarifa() (*exec.Cmd, error)
	Recargar() error
	// Informe escribe informe.md de la ejecución y da su ruta.
	Informe(ej *ejecucion.Ejecucion) (string, error)
	// Comprobar pasa las comprobaciones contra lo que hay (ej nil) o contra
	// lo que hizo una ejecución.
	Comprobar(ctx context.Context, ej *ejecucion.Ejecucion) ([]comprobar.Linea, error)
	// InformeComprobar escribe el informe de la última comprobación.
	InformeComprobar(ls []comprobar.Linea) (string, error)
	// Documento es la receta para leer (008).
	Documento() (origen string, ls []documento.Linea)
	// Guion escribe la receta con sus valores como bash y da la ruta.
	Guion() (string, error)
}

// -----------------------------------------------------------------------------
// 002 · RECETAS
// -----------------------------------------------------------------------------

// Recetas es la vista 002.
type Recetas struct {
	comprobar bool // la lista de 009: abrir una receta es para comprobarla
	calculos  bool // la calculadora (014): lo que solo calcula
	// irA es la receta en la que poner el cursor al cargar (la recién
	// creada); leer, que además se abre para leerla.
	irA  string
	leer bool
	// quitando es la receta propia que se va a quitar, mientras se pregunta.
	quitando  *FilaReceta
	por       string // cómo se agrupan: tema, módulo o servicio
	cursor    int
	filas     []FilaReceta
	err       error
	buscar    string
	buscando  bool
	cargado   bool
	linea     string
	real      bool
	servicios []Servicio
}

type recetasCargadas struct {
	filas     []FilaReceta
	servicios []Servicio
	err       error
	linea     string
	real      bool
}

func (v *Recetas) Nombre() string {
	switch {
	case v.comprobar:
		return "comprobar"
	case v.calculos:
		return "calculadora"
	}
	return "recetas"
}

func (v *Recetas) Cargar(a *App) tea.Msg {
	fs, err := a.F.Recetas()
	if v.calculos {
		fs, err = a.F.Calculos()
	}
	linea, real := a.F.Linea()
	return recetasCargadas{fs, a.F.Servicios(), err, linea, real}
}

// Maneras de agrupar las recetas, en el orden en que «m» las recorre.
var agrupaciones = []string{"tema", "módulo", "servicio"}

// sinModulo y sinServicioReceta agrupan las recetas que no dicen el suyo.
const sinModulo = "sin módulo"

// agrupadas son las recetas con el grupo que les toca según cómo se agrupen.
// Por tema y por módulo cada receta sale una vez; por servicio, una vez en
// cada servicio que usa, en el orden de los servicios.
func agrupadas(todas []FilaReceta, por string, servicios []Servicio) []FilaReceta {
	// Los borradores van arriba, en su grupo, se agrupe como se agrupe: son
	// lo que está por decidir.
	var borradores, fs []FilaReceta
	for _, f := range todas {
		if f.Borrador {
			f.Grupo = grupoBorradores
			borradores = append(borradores, f)
			continue
		}
		fs = append(fs, f)
	}
	out := make([]FilaReceta, 0, len(todas))
	switch por {
	case "módulo":
		for _, f := range fs {
			f.Grupo = f.Origen
			if f.Grupo == "" {
				f.Grupo = sinModulo
			}
			out = append(out, f)
		}
		// Estable: dentro de un módulo se conserva el orden por tema.
		sort.SliceStable(out, func(i, j int) bool {
			if (out[i].Grupo == sinModulo) != (out[j].Grupo == sinModulo) {
				return out[j].Grupo == sinModulo
			}
			return out[i].Grupo < out[j].Grupo
		})
	case "servicio":
		for _, s := range append(append([]Servicio{}, servicios...), Servicio{Titulo: sinServicio}) {
			for _, f := range fs {
				if es(f, s.Titulo) {
					f.Grupo = s.Titulo
					out = append(out, f)
				}
			}
		}
	default:
		out = append(out, fs...)
	}
	return append(borradores, out...)
}

// grupoBorradores es el grupo de las recetas creadas desde nubeiro y sin fijar.
const grupoBorradores = "borradores"

func (v *Recetas) visibles() []FilaReceta {
	por := v.por
	if v.calculos {
		por = agrupaciones[0] // la calculadora es una lista corta, sin grupos
	}
	fs := agrupadas(v.filas, por, v.servicios)
	if v.buscar == "" {
		if v.conNueva() {
			// La entrada para crear una va la primera, antes de los grupos.
			fs = append([]FilaReceta{{Nombre: filaNueva, Titulo: "+ receta nueva"}}, fs...)
		}
		return fs
	}
	var out []FilaReceta
	for _, f := range fs {
		if coincide(f.Nombre+" "+f.Titulo+" "+f.Resumen+" "+f.Describe+" "+f.OrigenEntero+" "+f.Origen+" "+strings.Join(f.Servicios, " "), v.buscar) {
			out = append(out, f)
		}
	}
	return out
}

// filaNueva es el nombre de la fila que no es una receta sino la entrada
// para crear una. No vale como nombre de receta, así que no choca con ninguna.
const filaNueva = "+"

// conNueva dice si la lista lleva esa entrada: solo la de recetas. En
// comprobar y en la calculadora la lista es para elegir.
func (v *Recetas) conNueva() bool { return !v.comprobar && !v.calculos }

// primera es la fila en la que empieza el cursor: la primera receta, no la
// entrada para crear una, que está a un «g» o a una flecha.
func (v *Recetas) primera() int {
	if fs := v.visibles(); len(fs) > 1 && fs[0].Nombre == filaNueva {
		return 1
	}
	return 0
}

// fichaNueva es la ficha de la entrada para crear una receta.
func fichaNueva(n int) []string {
	out := cabeceraFicha("receta nueva", nil, n)
	out = append(out, parrafo("una receta tuya, de dos maneras:", n)...)
	out = append(out, "")
	out = append(out, parrafo("con ia: pegas un enunciado o cuentas con tus palabras qué quieres montar, y la ia la escribe con las piezas del catálogo, su esquema y su explicación.", n)...)
	out = append(out, "")
	out = append(out, parrafo("a mano: parte de la plantilla y se abre en nvim.", n)...)
	out = append(out, "")
	return append(out, parrafo("nace borrador: la pruebas y, si te convence, la fijas.", n)...)
}

// fichaReceta es la ficha de una receta: de dónde sale, su esquema, qué
// monta y lo que trae. El esquema va delante de la explicación: es lo que se
// entiende de un vistazo, y en una terminal baja es lo que no se corta.
func fichaReceta(f FilaReceta, n int) []string {
	out := cabeceraFicha(f.Titulo, f.Servicios, n)
	if f.Borrador {
		out = append(out, amarillo("borrador")+gris(recortar(" · F lo fija con las demás · d lo quita", n-8)))
	}
	origen := f.OrigenEntero
	if origen == "" {
		origen = f.Origen
	}
	for _, l := range partir(origen, n) {
		out = append(out, gris(l))
	}
	if e := strings.Trim(f.Esquema, "\n"); strings.TrimSpace(e) != "" {
		out = append(out, "")
		for _, l := range strings.Split(e, "\n") {
			out = append(out, texto(recortar(strings.TrimRight(l, " "), n)))
		}
	}
	if que := strings.TrimSpace(f.Describe); que != "" {
		out = append(out, "")
		out = append(out, parrafo(strings.ToLower(que), n)...)
	} else if f.Resumen != "" {
		out = append(out, "", texto(recortar(f.Resumen, n)))
	}
	out = append(out, "")
	if f.Pasos > 0 {
		out = append(out, gris("pasos      ")+texto(fmt.Sprint(f.Pasos)))
	}
	variantes := []string{"ninguna"}
	if len(f.NombresVariantes) > 0 {
		variantes = partir(strings.Join(f.NombresVariantes, ", "), n-11)
	}
	for i, l := range variantes {
		if i == 0 {
			out = append(out, gris("variantes  ")+texto(l))
		} else {
			out = append(out, strings.Repeat(" ", 11)+texto(l))
		}
	}
	orden := f.Orden
	if orden == "" {
		orden = "nubeiro receta " + f.Nombre
	}
	return append(out, "", gris("sin pantalla"), texto(recortar(orden, n)))
}

func (v *Recetas) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case recetasCargadas:
		primeraVez := !v.cargado
		v.filas, v.servicios, v.err, v.linea, v.real, v.cargado = m.filas, m.servicios, m.err, m.linea, m.real, true
		// La manera de agrupar es la última que se eligió en esta sesión;
		// si no, la de preferencias.
		if v.por == "" {
			v.por = a.recetasPor
		}
		if v.por == "" {
			v.por = a.F.AgruparRecetas()
		}
		if !slices.Contains(agrupaciones, v.por) {
			v.por = agrupaciones[0]
		}
		// Tras quitar una, el cursor no se queda más allá de la última.
		v.cursor = max(min(v.cursor, len(v.visibles())-1), 0)
		if primeraVez {
			v.cursor = v.primera()
		}
		if v.irA != "" {
			nombre, leer := v.irA, v.leer
			v.irA, v.leer = "", false
			for i, f := range v.visibles() {
				if f.Nombre == nombre {
					v.cursor = i
					break
				}
			}
			if leer {
				if r, err := a.F.Receta(nombre); err == nil {
					return a.Abrir(&Leer{r: r})
				}
			}
		}
	case recetaCreada:
		// Vuelve de «receta nueva»: se señala la que se ha creado.
		a.Aviso, v.irA, v.leer = m.aviso, m.nombre, m.leer
		return func() tea.Msg { return v.Cargar(a) }
	case editadoMsg:
		a.Aviso = m.aviso
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		tecla := m.String()
		if v.quitando != nil {
			// GUARD -> Solo enter quita: cualquier otra tecla lo deja.
			q := v.quitando
			v.quitando = nil
			if tecla != "enter" {
				return nil
			}
			aviso, err := a.F.QuitarReceta(q.Nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			a.Aviso = aviso
			return func() tea.Msg { return v.Cargar(a) }
		}
		if v.buscando {
			switch tecla {
			case "enter", "esc":
				v.buscando = false
				if tecla == "esc" {
					v.buscar = ""
				}
			case "backspace":
				if r := []rune(v.buscar); len(r) > 0 {
					v.buscar = string(r[:len(r)-1])
				}
			default:
				v.buscar += m.Text
			}
			// Sin filtro vuelve la entrada para crear una: el cursor, a la
			// primera receta.
			v.cursor = v.primera()
			return nil
		}
		fs := v.visibles()
		if mover(&v.cursor, len(fs), tecla) {
			return nil
		}
		// sobreNueva: el cursor está en la entrada para crear una receta, que
		// no es una receta: solo se abre.
		sobreNueva := v.cursor < len(fs) && fs[v.cursor].Nombre == filaNueva
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Cambiar("inicio")
		case "f", "/":
			v.buscando = true
		case "m":
			if v.calculos {
				return nil
			}
			// Cambia la manera de agrupar y deja el cursor en la misma receta.
			nombre := ""
			if v.cursor < len(fs) {
				nombre = fs[v.cursor].Nombre
			}
			v.por = agrupaciones[(slices.Index(agrupaciones, v.por)+1)%len(agrupaciones)]
			a.recetasPor, v.cursor = v.por, 0
			for i, f := range v.visibles() {
				if f.Nombre == nombre {
					v.cursor = i
					break
				}
			}
		case "l":
			if len(fs) == 0 || sobreNueva {
				return nil
			}
			r, err := a.F.Receta(fs[v.cursor].Nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return a.Abrir(&Leer{r: r})
		case "e":
			if len(fs) == 0 || sobreNueva {
				return nil
			}
			return editar(a, fs[v.cursor].Nombre)
		case "n":
			if v.conNueva() {
				return a.Abrir(&RecetaNueva{})
			}
		case "d", "F":
			// En comprobar la lista es solo para elegir.
			if v.comprobar || len(fs) == 0 || sobreNueva {
				return nil
			}
			f := fs[v.cursor]
			switch {
			case !f.Propia && tecla == "d":
				a.Aviso = "«" + f.Titulo + "» es de serie y no se quita"
			case !f.Propia:
				a.Aviso = "«" + f.Titulo + "» es de serie: ya está en el catálogo"
			case tecla == "d":
				v.quitando = &f
			case !f.Borrador:
				a.Aviso = "«" + f.Titulo + "» ya está fijada"
			default:
				aviso, err := a.F.FijarReceta(f.Nombre)
				if err != nil {
					a.Aviso = err.Error()
					return nil
				}
				a.Aviso = aviso
				return func() tea.Msg { return v.Cargar(a) }
			}
		case "enter", "right":
			if len(fs) == 0 {
				return nil
			}
			if sobreNueva {
				return a.Abrir(&RecetaNueva{})
			}
			r, err := a.F.Receta(fs[v.cursor].Nombre)
			if err != nil {
				a.Aviso = err.Error()
				return nil
			}
			return a.Abrir(&Valores{r: r, comprobar: v.comprobar})
		}
	}
	return nil
}

// teclasDeLaPropia son las teclas que solo valen sobre una receta del
// usuario: quitarla y, si es un borrador, fijarla.
func (v *Recetas) teclasDeLaPropia(fs []FilaReceta) []string {
	if v.cursor >= len(fs) || !fs[v.cursor].Propia {
		return nil
	}
	if fs[v.cursor].Borrador {
		return []string{"d quitar", "F fijar"}
	}
	return []string{"d quitar"}
}

func (v *Recetas) escribiendo() bool { return v.buscando || v.quitando != nil }

func (v *Recetas) Pintar(a *App) string {
	var b strings.Builder
	por := v.por
	if por == "" {
		por = agrupaciones[0]
	}
	if v.comprobar {
		b.WriteString(a.cabecera("comprobar", v.linea, v.real) + "\n\n")
		b.WriteString(titulo("009", "comprobar", "elige la receta · por "+por) + "\n\n")
	} else if v.calculos {
		b.WriteString(a.cabecera("calculadora", v.linea, v.real) + "\n\n")
		b.WriteString(titulo("014", "calculadora", "cuánto cuesta, con precios de lista") + "\n\n")
	} else {
		b.WriteString(a.cabecera("recetas", v.linea, v.real) + "\n\n")
		b.WriteString(titulo("002", "recetas", "por "+por) + "\n\n")
	}
	fs := v.visibles()
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("leyendo las recetas…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	case len(fs) == 0:
		b.WriteString("  " + gris("ninguna") + "\n")
	}
	var lineas []string
	foco := 0
	grupo := "\x00"
	for i, f := range fs {
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		if f.Nombre == filaNueva {
			// La entrada para crear una: destacada y fuera de los grupos.
			if i == v.cursor {
				foco = len(lineas)
			}
			lineas = append(lineas, "  "+marca+amarillo(f.Titulo))
			continue
		}
		if f.Grupo != grupo && !v.calculos {
			grupo = f.Grupo
			lineas = append(lineas, "    "+gris(grupo))
		}
		if i == v.cursor {
			foco = len(lineas)
		}
		lineas = append(lineas, "  "+marca+texto(f.Titulo))
	}
	ficha := func(int) []string { return nil }
	if v.cursor < len(fs) {
		f := fs[v.cursor]
		ficha = func(n int) []string { return fichaReceta(f, n) }
		if f.Nombre == filaNueva {
			ficha = fichaNueva
		}
	}
	fijas := 8
	if v.calculos {
		fijas++
	}
	if v.buscando || v.buscar != "" {
		fijas += 2
	}
	if v.quitando != nil {
		fijas += 2
	}
	for _, l := range a.columnas(lineas, foco, fijas, ficha) {
		b.WriteString(l + "\n")
	}
	if v.quitando != nil {
		b.WriteString("\n  " + amarillo("quitar «"+v.quitando.Nombre+"»: se borra de este equipo, y nada de la cuenta") + gris(" · enter quitarla · esc dejarla") + "\n")
	}
	if v.buscando || v.buscar != "" {
		b.WriteString("\n  " + amarillo("f") + " " + texto(v.buscar))
		if v.buscando {
			b.WriteString(amarillo("▏"))
		}
		b.WriteString("\n")
	}
	if v.comprobar {
		b.WriteString("\n" + a.pie("enter elegir", "l leer", "m agrupar", "f buscar", "esc inicio", "q salir") + "\n")
	} else if v.calculos {
		b.WriteString("\n  " + gris("no crea nada ni llama a la nube: multiplica cantidades por una tarifa") + "\n")
		b.WriteString(a.pie(append(append([]string{"enter calcular", "l leer", "e editar"}, v.teclasDeLaPropia(fs)...), "f buscar", "esc inicio", "q salir")...) + "\n")
	} else {
		b.WriteString("\n" + a.pie(append(append([]string{"enter abrir", "l leer", "e editar", "n nueva"}, v.teclasDeLaPropia(fs)...), "m agrupar", "f buscar", "esc inicio", "q salir")...) + "\n")
	}
	return b.String()
}

// -----------------------------------------------------------------------------
// 003 · VALORES
// -----------------------------------------------------------------------------

// Valores es la vista 003: el formulario de la receta.
type Valores struct {
	comprobar bool // x comprueba en vez de seguir a crear
	r         Receta
	cursor    int
	avanzado  bool
	editando  bool
	entrada   string
	opciones  []string // si se está eligiendo de una lista
	opcion    int
	guardar   bool // pidiendo el nombre de la variante
	explica   map[int]bool
}

func (v *Valores) Nombre() string        { return "receta" }
func (v *Valores) Cargar(a *App) tea.Msg { return nil }
func (v *Valores) escribiendo() bool     { return v.editando || v.guardar }

// fila es una línea del formulario: la variante o un valor.
type filaValor struct {
	variante bool
	v        *valores.Valor
}

func (v *Valores) filasValor() []filaValor {
	fs := []filaValor{{variante: true}}
	f := v.r.Form()
	for _, x := range f.Valores() {
		if !f.Visible(x.Nombre) || (bool(x.Def.Avanzado) && !v.avanzado) {
			continue
		}
		fs = append(fs, filaValor{v: x})
	}
	return fs
}

func (v *Valores) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	tecla := m.String()
	fs := v.filasValor()
	actual := fs[min(v.cursor, len(fs)-1)]
	f := v.r.Form()

	switch {
	case v.opciones != nil:
		if mover(&v.opcion, len(v.opciones), tecla) {
			return nil
		}
		switch tecla {
		case "esc":
			v.opciones = nil
		case "enter":
			elegida := v.opciones[v.opcion]
			v.opciones = nil
			var err error
			if actual.variante {
				err = f.ElegirVariante(elegida)
			} else {
				err = f.Cambiar(actual.v.Nombre, elegida)
			}
			if err != nil {
				a.Aviso = err.Error()
			}
		}
		return nil
	case v.editando || v.guardar:
		switch tecla {
		case "esc":
			v.editando, v.guardar = false, false
		case "enter":
			if v.guardar {
				v.guardar = false
				if err := v.r.GuardarVariante(strings.TrimSpace(v.entrada)); err != nil {
					a.Aviso = err.Error()
				} else {
					a.Aviso = "variante «" + strings.TrimSpace(v.entrada) + "» guardada"
				}
				return nil
			}
			if err := f.Cambiar(actual.v.Nombre, v.entrada); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			v.editando = false
		case "backspace":
			if r := []rune(v.entrada); len(r) > 0 {
				v.entrada = string(r[:len(r)-1])
			}
		default:
			v.entrada += m.Text
		}
		return nil
	}

	// MOTIVO -> En el formulario «g» guarda la variante (terminal.md, 003);
	// no lleva al principio como en las listas.
	if tecla != "g" && mover(&v.cursor, len(fs), tecla) {
		return nil
	}
	switch tecla {
	case "q":
		return tea.Quit
	case "esc", "left":
		return a.Volver()
	case "a":
		v.avanzado = !v.avanzado
		v.cursor = min(v.cursor, len(v.filasValor())-1)
	case "g":
		v.guardar, v.entrada = true, ""
	case "?":
		if v.explica == nil {
			v.explica = map[int]bool{}
		}
		v.explica[v.cursor] = !v.explica[v.cursor]
	case "x", "right":
		if errs := f.Validar(); len(errs) > 0 {
			a.Aviso = errs[0].Error()
			return nil
		}
		switch {
		case v.comprobar:
			return a.Abrir(&Comprobando{r: v.r})
		case v.r.SoloCalcula():
			return a.Abrir(&Calculado{r: v.r})
		}
		return a.Abrir(&Plan{r: v.r})
	case "enter":
		switch {
		case actual.variante:
			vs := v.r.Variantes()
			if len(vs.Claves) == 0 {
				a.Aviso = "esta receta no tiene variantes"
				return nil
			}
			v.opciones, v.opcion = vs.Claves, 0
		case actual.v.Def.Tipo == "si_no":
			nuevo := "sí"
			if f.Si(actual.v.Nombre) {
				nuevo = "no"
			}
			if err := f.Cambiar(actual.v.Nombre, nuevo); err != nil {
				a.Aviso = err.Error()
			}
		case actual.v.Def.Tipo == "eleccion" && actual.v.Def.De.EsLista:
			v.opciones, v.opcion = actual.v.Def.De.Lista, 0
		default:
			v.editando, v.entrada = true, actual.v.Texto()
		}
	}
	return nil
}

func (v *Valores) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	f := v.r.Form()
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("003", "receta", v.r.Titulo()) + "\n\n")
	var fs []Fila
	for i, fv := range v.filasValor() {
		if fv.variante {
			valor := "ninguna"
			if f.Variante != "" {
				valor = f.Variante
				if d := v.r.Variantes().Mapa[f.Variante].Describe; d != "" {
					valor += " · " + d
				}
			}
			fs = append(fs, Fila{Clave: "variante", Valor: valor, Origen: "receta"})
			continue
		}
		valor := fv.v.Texto()
		if i == v.cursor && v.editando {
			valor = v.entrada + "▏"
		}
		fila := Fila{Clave: fv.v.Titulo(), Valor: valor, Origen: string(fv.v.Origen)}
		if v.explica[i] {
			explica := fv.v.Def.Explica
			if explica == "" {
				explica = "sin explicación"
			}
			for _, l := range partir(strings.ToLower(strings.TrimSpace(explica)), 70) {
				fila.Debajo = append(fila.Debajo, " "+l)
			}
		}
		fs = append(fs, fila)
	}
	for _, l := range filas(fs, v.cursor) {
		b.WriteString(l + "\n")
	}
	if v.opciones != nil {
		b.WriteString("\n")
		for i, o := range v.opciones {
			marca := "    "
			if i == v.opcion {
				marca = "  " + amarillo("▸") + " "
			}
			b.WriteString("  " + marca + texto(o) + "\n")
		}
	}
	if v.guardar {
		b.WriteString("\n  " + texto("nombre de la variante: "+v.entrada) + amarillo("▏") + "\n")
	}
	total := len(f.Valores())
	b.WriteString("\n  " + gris(fmt.Sprintf("%s · %d cambiados", contarTexto(total, "valor", "valores"), f.CuantosCambiados())) + "\n")
	b.WriteString(a.pie("enter cambiar", "a avanzado", "g guardar variante", "? explica", "x seguir", "esc volver") + "\n")
	return b.String()
}

func contarTexto(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// -----------------------------------------------------------------------------
// 004 · LO QUE VA A PASAR
// -----------------------------------------------------------------------------

// Plan es la vista 004.
type Plan struct {
	r         Receta
	pasos     []ejecucion.PasoPlan
	err       error
	cursor    int
	ver       map[int]bool
	explica   map[int]bool
	todas     bool
	confirmar bool // cuenta real: escribiendo su nombre
	entrada   string
}

type planCargado struct {
	pasos []ejecucion.PasoPlan
	err   error
}

func (v *Plan) Nombre() string    { return "receta" }
func (v *Plan) escribiendo() bool { return v.confirmar }

func (v *Plan) Cargar(a *App) tea.Msg {
	ps, err := v.r.Plan()
	return planCargado{ps, err}
}

func (v *Plan) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case planCargado:
		v.pasos, v.err = m.pasos, m.err
		v.todas = v.todas || a.F.VerSiempre()
	case tea.KeyPressMsg:
		tecla := m.String()
		if v.confirmar {
			switch tecla {
			case "esc":
				v.confirmar = false
			case "enter":
				v.confirmar = false
				if strings.TrimSpace(v.entrada) != v.r.Destino().Contexto {
					a.Aviso = "no se ha escrito «" + v.r.Destino().Contexto + "»; no se crea nada"
					return nil
				}
				return v.crear(a)
			case "backspace":
				if r := []rune(v.entrada); len(r) > 0 {
					v.entrada = string(r[:len(r)-1])
				}
			default:
				v.entrada += m.Text
			}
			return nil
		}
		if mover(&v.cursor, len(v.pasos), tecla) {
			return nil
		}
		if v.ver == nil {
			v.ver, v.explica = map[int]bool{}, map[int]bool{}
		}
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Volver()
		case "v":
			v.ver[v.cursor] = !v.ver[v.cursor]
		case "V":
			v.todas = !v.todas
		case "?":
			v.explica[v.cursor] = !v.explica[v.cursor]
		case "s":
			a.Aviso = guionEscrito(v.r)
		case "x":
			if v.err != nil {
				return nil
			}
			if v.r.Destino().Real {
				v.confirmar, v.entrada = true, ""
				return nil
			}
			return v.crear(a)
		}
	}
	return nil
}

func (v *Plan) crear(a *App) tea.Cmd {
	ej, err := v.r.Nueva()
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	e := &Ejecutando{r: v.r, ej: ej, plan: v.pasos}
	a.pila = append(a.pila, e)
	return e.arrancar(a)
}

func (v *Plan) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	d := v.r.Destino()
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	donde := "en " + d.Contexto
	if len(d.Regiones) > 1 {
		donde += " · " + strings.Join(d.Regiones[:len(d.Regiones)-1], ", ") + " y " + d.Regiones[len(d.Regiones)-1]
	} else if d.Cuenta != "" {
		donde += " · cuenta " + d.Cuenta
	}
	b.WriteString(titulo("004", "va a crear", donde) + "\n\n")
	if v.err != nil {
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	varias := len(d.Regiones) > 1
	var aT int
	for _, p := range v.pasos {
		aT = max(aT, ancho(p.Titulo))
	}
	hace := 0
	for i, p := range v.pasos {
		marca := "  "
		if i == v.cursor {
			marca = amarillo("▸") + " "
		}
		detalle := ""
		if !p.Hace {
			detalle = gris("no se hace")
		} else {
			hace++
		}
		linea := "  " + marca + fmt.Sprintf("%2d  ", p.Numero) + rellenar(texto(p.Titulo), aT+3) + detalle
		if varias {
			linea = rellenar(linea, 4+4+aT+3+14) + gris(p.Region)
		}
		b.WriteString(strings.TrimRight(linea, " ") + "\n")
		if v.explica[i] && p.Explica != "" {
			b.WriteString("\n")
			for _, l := range partir(strings.ToLower(strings.TrimSpace(p.Explica)), 70) {
				b.WriteString("       " + texto(l) + "\n")
			}
			b.WriteString("\n")
		}
		if p.Manual != "" && p.Hace {
			// Un paso a mano se ve siempre: conviene saberlo antes de crear.
			for _, l := range partir("a mano: "+p.Manual, 70) {
				b.WriteString("       " + gris(l) + "\n")
			}
			if p.Sugiere != "" {
				b.WriteString("       " + gris("$ "+p.Sugiere) + "\n")
			}
		}
		if (v.todas || v.ver[i]) && p.Hace {
			for _, o := range p.Ordenes {
				b.WriteString("       " + gris("$ "+o) + "\n")
			}
		}
	}
	b.WriteString("\n  " + gris(contarTexto(hace, "paso", "pasos")) + "\n")
	if v.confirmar {
		b.WriteString("\n  " + amarillo(d.Contexto+" es una cuenta real · escribe "+d.Contexto+" para crear: ") + texto(v.entrada) + amarillo("▏") + "\n")
	}
	b.WriteString(a.pie("x crear", "v ver órdenes", "? explica", "s exportar guion", "esc cambiar valores") + "\n")
	return b.String()
}

// partir parte un texto en líneas de como mucho n columnas.
func partir(s string, n int) []string {
	var out []string
	actual := ""
	for _, p := range strings.Fields(s) {
		if actual != "" && ancho(actual)+1+ancho(p) > n {
			out = append(out, actual)
			actual = ""
		}
		if actual != "" {
			actual += " "
		}
		actual += p
	}
	if actual != "" {
		out = append(out, actual)
	}
	return out
}

// -----------------------------------------------------------------------------
// 005 · EJECUTANDO
// -----------------------------------------------------------------------------

var giro = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// estadoPaso es lo que la vista sabe de un paso mientras corre.
type estadoPaso struct {
	estado  string // «», «corre», «hecho», «saltado», «fallado», «a mano»
	texto   string
	dicho   string // el resto de un texto de varias líneas: va debajo
	ordenes []string
	inicio  time.Time
	fin     time.Time
}

// Ejecutando es la vista 005.
type Ejecutando struct {
	r       Receta
	ej      *ejecucion.Ejecucion
	plan    []ejecucion.PasoPlan
	pasos   map[string]*estadoPaso
	eventos chan tea.Msg
	parar   atomic.Bool
	vuelta  int
	todas   bool
	explica bool
	ver     bool // órdenes y error entero del fallo
	err     error
	fallo   *ejecucion.ErrorPaso
	parada  *ejecucion.Parada // paró en un paso a mano: lo que hay que hacer
	termino bool
	pausada bool
	cursor  int // opción del fallo
	borrar  bool
	entrada string
	inicio  time.Time
}

type eventoMsg ejecucion.Evento
type finMsg struct{ err error }
type giroMsg struct{}

func (v *Ejecutando) Nombre() string        { return "receta" }
func (v *Ejecutando) Cargar(a *App) tea.Msg { return nil }
func (v *Ejecutando) escribiendo() bool     { return v.borrar }
func (v *Ejecutando) pausa() bool           { return !v.termino }

// arrancar lanza la ejecución aparte; los eventos llegan por un canal.
func (v *Ejecutando) arrancar(a *App) tea.Cmd {
	if v.pasos == nil {
		v.pasos = map[string]*estadoPaso{}
		for _, p := range v.ej.Pasos {
			e := &estadoPaso{}
			switch p.Estado {
			case ejecucion.Hecho, ejecucion.Reutilizado:
				e.estado = "hecho"
			case ejecucion.Saltado:
				e.estado, e.texto = "saltado", "no se hace"
			}
			for _, t := range p.Tramos {
				e.ordenes = append(e.ordenes, t.Ordenes...)
			}
			v.pasos[p.ID] = e
		}
		v.inicio = time.Now()
		v.todas = a.F.VerSiempre()
	}
	v.err, v.fallo, v.parada, v.termino, v.pausada, v.borrar = nil, nil, nil, false, false, false
	v.parar.Store(false)
	v.eventos = make(chan tea.Msg, 64)
	canal := v.eventos
	go func() {
		err := v.r.Ejecutar(context.Background(), v.ej,
			func(e ejecucion.Evento) { canal <- eventoMsg(e) },
			v.parar.Load)
		canal <- finMsg{err}
	}()
	return tea.Batch(esperar(canal), tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return giroMsg{} }))
}

func esperar(c chan tea.Msg) tea.Cmd { return func() tea.Msg { return <-c } }

func (v *Ejecutando) paso(id string) *estadoPaso {
	if e, ok := v.pasos[id]; ok {
		return e
	}
	e := &estadoPaso{}
	v.pasos[id] = e
	return e
}

func (v *Ejecutando) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case giroMsg:
		v.vuelta++
		if v.termino {
			return nil
		}
		return tea.Tick(100*time.Millisecond, func(time.Time) tea.Msg { return giroMsg{} })
	case eventoMsg:
		e := v.paso(m.Paso)
		switch m.Tipo {
		case ejecucion.Empieza:
			e.estado, e.inicio = "corre", time.Now()
		case ejecucion.OrdenTipo:
			e.ordenes = append(e.ordenes, m.Orden)
		case ejecucion.Esperando:
			e.texto = m.Texto
			if e.texto == "" {
				e.texto = "esperando"
			}
		case ejecucion.HechoTipo, ejecucion.Reutiliza:
			// Lo que dice una orden lanzada dentro de una máquina trae
			// varias líneas: la primera va en la fila y el resto debajo.
			e.texto, e.dicho, _ = strings.Cut(strings.TrimRight(m.Texto, "\n"), "\n")
			if m.Tipo == ejecucion.Reutiliza {
				e.texto = strings.TrimPrefix(m.Texto+" · ya existe · se reutiliza", " · ")
			}
			if p := v.ej.Paso(m.Paso); p != nil && p.Estado.Terminado() {
				e.estado, e.fin = "hecho", time.Now()
			}
		case ejecucion.Salta:
			e.estado, e.texto, e.fin = "saltado", "no se hace", time.Now()
		case ejecucion.FallaTipo:
			e.estado, e.texto, e.fin = "fallado", m.Texto, time.Now()
		case ejecucion.AManoTipo:
			e.estado, e.texto, e.fin = "a mano", "a mano", time.Now()
		}
		return esperar(v.eventos)
	case finMsg:
		v.termino = true
		var ep *ejecucion.ErrorPaso
		var pa *ejecucion.Parada
		switch {
		case m.err == nil:
			a.pila[len(a.pila)-1] = &Hecho{r: v.r, ej: v.ej, plan: v.plan, dura: time.Since(v.inicio)}
		case errors.Is(m.err, ejecucion.ErrPausa):
			v.pausada = true
		case errors.As(m.err, &pa):
			// Un paso a mano: no es un fallo. Se dice qué hay que hacer y la
			// misma tecla que sigue una pausa lo da por hecho.
			v.pausada, v.parada = true, pa
		case errors.As(m.err, &ep):
			v.fallo = ep
		default:
			v.err = m.err
		}
	case tea.KeyPressMsg:
		return v.tecla(a, m)
	}
	return nil
}

// opcionFallo es una salida tras un fallo.
type opcionFallo struct{ texto, tecla string }

func (v *Ejecutando) opciones() []opcionFallo {
	var os []opcionFallo
	if v.fallo != nil && v.fallo.Fallo.Arreglo != nil && v.fallo.Fallo.Arreglo.Cambia != "" {
		valor := v.r.Form().Valor(v.fallo.Fallo.Arreglo.Cambia)
		nombre := v.fallo.Fallo.Arreglo.Cambia
		if valor != nil {
			nombre = valor.Titulo()
		}
		os = append(os, opcionFallo{"cambiar " + nombre + " y reintentar", "t"})
	}
	return append(os,
		opcionFallo{"reintentar igual", "r"},
		opcionFallo{"saltar este paso", "s"},
		opcionFallo{"ver la orden y el error entero", "v"},
		opcionFallo{"guardar y salir", "q"},
		opcionFallo{"deshacer lo creado", "d"},
	)
}

func (v *Ejecutando) tecla(a *App, m tea.KeyPressMsg) tea.Cmd {
	tecla := m.String()
	if !v.termino {
		switch tecla {
		case "ctrl+c":
			v.parar.Store(true)
			a.Aviso = "se para al acabar lo que está haciendo; no se corta ninguna orden"
		case "v", "V":
			v.todas = !v.todas
		case "?":
			v.explica = !v.explica
		}
		return nil
	}
	if v.borrar {
		switch tecla {
		case "esc":
			v.borrar = false
		case "enter":
			v.borrar = false
			if strings.TrimSpace(v.entrada) != v.ej.Numero {
				a.Aviso = "no se ha escrito " + v.ej.Numero + "; no se borra nada"
				return nil
			}
			l := &Limpiando{r: v.r, ej: v.ej}
			a.pila[len(a.pila)-1] = l
			return l.arrancar(a, v.entrada)
		case "backspace":
			if r := []rune(v.entrada); len(r) > 0 {
				v.entrada = string(r[:len(r)-1])
			}
		default:
			v.entrada += m.Text
		}
		return nil
	}
	if v.fallo == nil && !v.pausada {
		switch tecla {
		case "q", "esc", "ctrl+c":
			return tea.Quit
		}
		return nil
	}
	ops := v.opciones()
	if v.fallo != nil && mover(&v.cursor, len(ops), tecla) {
		return nil
	}
	if tecla == "enter" && v.fallo != nil {
		tecla = ops[v.cursor].tecla
	}
	switch tecla {
	case "t":
		if v.fallo != nil && v.fallo.Fallo.Arreglo != nil {
			return a.Abrir(&Corregir{r: v.r, valor: v.fallo.Fallo.Arreglo.Cambia, sigue: v})
		}
	case "r", "x":
		return v.arrancar(a)
	case "s":
		if v.fallo != nil {
			if err := v.ej.SaltarPaso(v.fallo.Paso); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			v.paso(v.fallo.Paso).estado = "saltado"
			v.paso(v.fallo.Paso).texto = "saltado"
			return v.arrancar(a)
		}
	case "v":
		v.ver = !v.ver
	case "q", "esc", "ctrl+c":
		return tea.Quit
	case "d":
		v.borrar, v.entrada = true, ""
	}
	return nil
}

func (v *Ejecutando) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("005", "ejecutando", v.r.Titulo()+" · ejecución "+v.ej.Numero) + "\n\n")
	b.WriteString(pintarPasos(v.plan, v.pasos, v.todas, v.explica, v.vuelta))
	hechos := 0
	for _, p := range v.plan {
		if e := v.pasos[p.ID]; e != nil && (e.estado == "hecho" || e.estado == "saltado") {
			hechos++
		}
	}
	b.WriteString("\n")
	switch {
	case v.fallo != nil:
		f := v.fallo.Fallo
		b.WriteString("  " + amarillo("✗ "+tituloPaso(v.plan, v.fallo.Paso)) + "   " + texto(f.Claro) + "\n")
		detalle := strings.TrimSpace(f.Codigo + " · " + ordenCortaP(f.Orden))
		b.WriteString("    " + gris(strings.Trim(detalle, " ·")) + "\n")
		if v.ver {
			if f.Orden != "" {
				b.WriteString("    " + gris("$ "+f.Orden) + "\n")
			}
			if f.Mensaje != "" {
				b.WriteString("    " + gris(f.Mensaje) + "\n")
			}
		}
		b.WriteString("\n  " + texto("lo creado se queda como está · ejecución "+v.ej.Numero+" guardada") + "\n\n")
		for i, o := range v.opciones() {
			marca := "  "
			if i == v.cursor {
				marca = amarillo("▸") + " "
			}
			b.WriteString("  " + marca + rellenar(texto(o.texto), 34) + gris(o.tecla) + "\n")
		}
	case v.pausada && v.parada != nil && v.parada.Manual != "":
		b.WriteString("  " + amarillo("a mano · "+v.parada.Titulo) + "\n")
		for _, l := range partir(v.parada.Manual, 70) {
			b.WriteString("    " + texto(l) + "\n")
		}
		if v.parada.Sugiere != "" {
			// Entera en su línea, sin partir: es para copiarla.
			b.WriteString("\n    " + amarillo("$ "+v.parada.Sugiere) + "\n")
		}
		b.WriteString("\n  " + texto("ejecución "+v.ej.Numero+" guardada · x hecho, sigue · d deshacer · q salir") + "\n")
	case v.pausada:
		b.WriteString("  " + texto("pausada · ejecución "+v.ej.Numero+" guardada · x sigue · d deshacer · q salir") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	default:
		b.WriteString(a.pie(fmt.Sprintf("%d de %d", hechos, len(v.plan)), "si algo falla no se borra nada", "v ver órdenes", "? explica", "ctrl+c pausa") + "\n")
	}
	if v.borrar {
		b.WriteString("\n  " + amarillo("escribe "+v.ej.Numero+" para borrar: ") + texto(v.entrada) + amarillo("▏") + "\n")
	}
	return b.String()
}

func tituloPaso(plan []ejecucion.PasoPlan, id string) string {
	for _, p := range plan {
		if p.ID == id {
			return p.Titulo
		}
	}
	return id
}

func ordenCortaP(o string) string {
	cs := strings.Fields(o)
	if len(cs) > 3 {
		cs = cs[:3]
	}
	return strings.Join(cs, " ")
}

// pintarPasos pinta las líneas de los pasos con su marca y su tiempo.
func pintarPasos(plan []ejecucion.PasoPlan, pasos map[string]*estadoPaso, conOrdenes, conExplica bool, vuelta int) string {
	var b strings.Builder
	var aT, aX int
	for _, p := range plan {
		aT = max(aT, ancho(p.Titulo))
		if e := pasos[p.ID]; e != nil {
			aX = max(aX, ancho(e.texto))
		}
	}
	for _, p := range plan {
		e := pasos[p.ID]
		if e == nil {
			e = &estadoPaso{}
		}
		marca, t := gris("·"), gris(p.Titulo)
		switch e.estado {
		case "corre":
			marca, t = amarillo(giro[vuelta%len(giro)]), texto(p.Titulo)
		case "hecho":
			marca, t = texto("✓"), texto(p.Titulo)
		case "saltado":
			t = gris(p.Titulo)
		case "fallado":
			marca, t = amarillo("✗"), texto(p.Titulo)
		case "a mano":
			t = texto(p.Titulo)
		}
		tiempo := ""
		if !e.inicio.IsZero() {
			fin := e.fin
			if fin.IsZero() {
				fin = time.Now()
			}
			tiempo = duracionCorta(fin.Sub(e.inicio))
		}
		linea := "  " + marca + " " + rellenar(t, aT+3) + rellenar(texto(e.texto), aX+3) + gris(tiempo)
		b.WriteString(strings.TrimRight(linea, " ") + "\n")
		if conExplica && p.Explica != "" {
			for _, l := range partir(strings.ToLower(strings.TrimSpace(p.Explica)), 70) {
				b.WriteString("      " + texto(l) + "\n")
			}
		}
		if e.dicho != "" {
			for _, l := range strings.Split(e.dicho, "\n") {
				b.WriteString(strings.TrimRight("      "+texto(l), " ") + "\n")
			}
		}
		if conOrdenes {
			for _, o := range e.ordenes {
				b.WriteString("      " + gris("$ "+o) + "\n")
			}
		}
	}
	return b.String()
}

func duracionCorta(d time.Duration) string {
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%d s", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%d min", int(d.Minutes()))
	}
	return contexto.Duracion(d)
}

// Corregir cambia el valor que propone el arreglo y sigue la ejecución.
type Corregir struct {
	r       Receta
	valor   string
	entrada string
	listo   bool
	sigue   *Ejecutando
}

func (v *Corregir) Nombre() string    { return "receta" }
func (v *Corregir) escribiendo() bool { return true }
func (v *Corregir) Cargar(a *App) tea.Msg {
	if !v.listo {
		v.listo = true
		if x := v.r.Form().Valor(v.valor); x != nil {
			v.entrada = x.Texto()
		}
	}
	return nil
}

func (v *Corregir) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch m.String() {
	case "esc":
		return a.Volver()
	case "enter":
		if err := v.r.Form().Cambiar(v.valor, v.entrada); err != nil {
			a.Aviso = err.Error()
			return nil
		}
		a.pila = a.pila[:len(a.pila)-1]
		return v.sigue.arrancar(a)
	case "backspace":
		if r := []rune(v.entrada); len(r) > 0 {
			v.entrada = string(r[:len(r)-1])
		}
	default:
		v.entrada += m.Text
	}
	return nil
}

func (v *Corregir) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	titulo_ := v.valor
	if x := v.r.Form().Valor(v.valor); x != nil {
		titulo_ = x.Titulo()
	}
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("005", "ejecutando", "cambiar "+titulo_) + "\n\n")
	b.WriteString("  " + amarillo("▸") + " " + rellenar(texto(titulo_), 18) + texto(v.entrada) + amarillo("▏") + "\n\n")
	b.WriteString(a.pie("enter cambiar y seguir", "esc volver") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// 006 · HECHO
// -----------------------------------------------------------------------------

// Hecho es la vista 006.
type Hecho struct {
	r      Receta
	ej     *ejecucion.Ejecucion
	plan   []ejecucion.PasoPlan
	dura   time.Duration
	cursor int
	ver    map[int]bool
	todas  bool
	visto  bool // ya se ha mirado la preferencia
}

func (v *Hecho) Nombre() string        { return "receta" }
func (v *Hecho) Cargar(a *App) tea.Msg { return nil }

// creados son los pasos que dejaron algo, en orden.
func (v *Hecho) creados() []ejecucion.PasoPlan {
	var out []ejecucion.PasoPlan
	for _, p := range v.plan {
		if pe := v.ej.Paso(p.ID); pe != nil && (pe.Estado == ejecucion.Hecho || pe.Estado == ejecucion.Reutilizado) && resumenPaso(pe) != "" {
			out = append(out, p)
		}
	}
	return out
}

// resumenPaso junta lo que dejó cada tramo de un paso: «sg-0f4a5b6c · sg-0a7b8c9d».
func resumenPaso(p *ejecucion.Paso) string {
	var ids []string
	for _, t := range p.Tramos {
		if t.Resumen != "" {
			ids = append(ids, t.Resumen)
		}
	}
	return strings.Join(ids, " · ")
}

func (v *Hecho) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	cs := v.creados()
	tecla := m.String()
	if mover(&v.cursor, len(cs), tecla) {
		return nil
	}
	switch tecla {
	case "q":
		return tea.Quit
	case "esc", "left":
		return a.Cambiar("inicio")
	case "v":
		if v.ver == nil {
			v.ver = map[int]bool{}
		}
		v.ver[v.cursor] = !v.ver[v.cursor]
	case "V":
		v.todas = !v.todas
	case "enter":
		if len(cs) == 0 {
			return nil
		}
		enlace := v.r.Enlace(v.ej, cs[v.cursor].ID)
		if enlace == "" {
			a.Aviso = "no hay página de la consola para esto"
			return nil
		}
		if err := a.F.AbrirEnlace(enlace); err != nil {
			a.Aviso = err.Error()
		}
	case "c":
		var ids []string
		for _, p := range cs {
			ids = append(ids, p.Titulo+": "+resumenPaso(v.ej.Paso(p.ID)))
		}
		a.Aviso = "ids copiados"
		return tea.SetClipboard(strings.Join(ids, "\n"))
	case "o":
		return a.F.VerOrdenes(v.ej)
	case "x", "m":
		a.Aviso = "todavía no está"
	}
	return nil
}

func (v *Hecho) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	hechos := 0
	for _, p := range v.ej.Pasos {
		if p.Estado.Terminado() {
			hechos++
		}
	}
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("006", "hecho", fmt.Sprintf("%d de %d · %s", hechos, len(v.ej.Pasos), duracionCorta(v.dura))) + "\n\n")
	b.WriteString("  " + gris("para las capturas") + "\n")
	if !v.visto {
		v.visto, v.todas = true, a.F.VerSiempre()
	}
	var fs []Fila
	for i, p := range v.creados() {
		flecha := ""
		if v.r.Enlace(v.ej, p.ID) != "" {
			flecha = "↗"
		}
		fila := Fila{Clave: p.Titulo, Valor: resumenPaso(v.ej.Paso(p.ID)), Estado: flecha}
		if v.todas || v.ver[i] {
			for _, t := range v.ej.Paso(p.ID).Tramos {
				for _, o := range t.Ordenes {
					fila.Debajo = append(fila.Debajo, "$ "+o)
				}
			}
		}
		fs = append(fs, fila)
	}
	for _, l := range filas(fs, v.cursor) {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n" + a.pie("enter abrir en la consola", "v ver órdenes", "x explorar", "c copiar ids", "m informe", "o órdenes", "esc inicio") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// LIMPIAR DESDE LA EJECUCIÓN
// -----------------------------------------------------------------------------

// Limpiando borra lo creado y enseña cómo va.
type Limpiando struct {
	r       Receta
	ej      *ejecucion.Ejecucion
	lineas  []string
	err     error
	listo   bool
	eventos chan tea.Msg
}

func (v *Limpiando) Nombre() string        { return "receta" }
func (v *Limpiando) Cargar(a *App) tea.Msg { return nil }

func (v *Limpiando) arrancar(a *App, confirmacion string) tea.Cmd {
	v.eventos = make(chan tea.Msg, 64)
	canal := v.eventos
	go func() {
		err := v.r.Limpiar(context.Background(), v.ej, confirmacion, func(e ejecucion.Evento) { canal <- eventoMsg(e) })
		canal <- finMsg{err}
	}()
	return esperar(canal)
}

func (v *Limpiando) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case eventoMsg:
		if m.Tipo == ejecucion.Borrado {
			v.lineas = append(v.lineas, texto("✓ "+m.Titulo+" borrado"))
		} else {
			v.lineas = append(v.lineas, gris("· "+m.Titulo+" · "+m.Orden))
		}
		return esperar(v.eventos)
	case finMsg:
		v.err, v.listo = m.err, true
	case tea.KeyPressMsg:
		if v.listo {
			switch m.String() {
			case "q":
				return tea.Quit
			case "esc", "left", "enter":
				return a.Cambiar("inicio")
			}
		}
	}
	return nil
}

func (v *Limpiando) Pintar(a *App) string {
	var b strings.Builder
	linea, real := v.r.Linea()
	b.WriteString(a.cabecera("receta", linea, real) + "\n\n")
	b.WriteString(titulo("010", "limpiar", "ejecución "+v.ej.Numero+" · "+v.r.Titulo()) + "\n\n")
	for _, l := range v.lineas {
		b.WriteString("  " + l + "\n")
	}
	switch {
	case v.err != nil:
		b.WriteString("\n  " + amarillo("✗ "+v.err.Error()) + "\n  " + texto("lo borrado queda apuntado · sigue con: nubeiro limpiar "+v.ej.Numero) + "\n")
	case v.listo:
		b.WriteString("\n  " + texto("✓ limpiada · ejecución "+v.ej.Numero) + "\n")
	default:
		b.WriteString("\n  " + gris("borrando…") + "\n")
	}
	b.WriteString("\n" + a.pie("esc inicio", "q salir") + "\n")
	return b.String()
}

// guionEscrito exporta el guion y dice dónde ha quedado.
func guionEscrito(r Receta) string {
	ruta, err := r.Guion()
	if err != nil {
		return err.Error()
	}
	return "guion en " + ruta + " · corre con bash y aws cli, sin nubeiro"
}

// editadoMsg vuelve del editor con cómo ha quedado la receta.
type editadoMsg struct{ aviso string }

// editar abre una receta en el editor (con la terminal suelta) y, al
// volver, dice cómo ha quedado.
func editar(a *App, nombre string) tea.Cmd {
	cmd, aviso, err := a.F.EditarReceta(nombre)
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	return tea.ExecProcess(cmd, func(error) tea.Msg { return editadoMsg{aviso + a.F.TrasEditar(nombre)} })
}
