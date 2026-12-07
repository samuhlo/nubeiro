package pantalla

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
)

// =============================================================================
// [UI] 015 · OPCIONES
// El perfil y las preferencias, por apartados, con la forma de las demás
// listas: a la izquierda cada opción con su dato y su origen, a la derecha la
// ficha que dice qué es y dónde se usa. Cada línea se cambia en su sitio; las
// de pocas posibilidades, eligiendo de una lista.
//
// El apartado de ia hace además lo de «nubeiro ia»: elegir motor viendo su
// sesión, entrar con la cuenta (suelta la terminal y vuelve), y elegir modelo
// (con búsqueda) y esfuerzo de las listas del motor.
// =============================================================================

// MotorIA es un motor de ia como lo enseña la vista: su sesión y si se usa.
type MotorIA struct {
	Nombre string
	Titulo string
	// Por dice a través de qué programa va, si usa la sesión de otro
	// («n_ein»); vacío, es un programa suelto con la suya.
	Por    string
	Estado string // «sesión abierta · pro», «sin sesión», «falta el programa pi»
	Listo  bool   // está para preguntar
	EnUso  bool
	// ModeloDeSerie y EsfuerzoDeSerie son con los que pregunta si no se ha
	// elegido otro; vacíos, los que decida su programa.
	ModeloDeSerie   string
	EsfuerzoDeSerie string
}

// eleccion es una línea de la lista que se abre para elegir.
type eleccion struct {
	dato     string // lo que se guarda
	texto    string // lo que se lee; vacío, el dato
	nota     string
	escribir bool // no es un dato: abre la línea para escribir uno
	// grupo, si está, es el rótulo bajo el que sale: se pinta una vez, antes
	// de la primera línea de cada grupo, y no se elige.
	grupo string
}

// porGrupos deja los motores juntos por quién los lleva: primero los que van
// por otro programa (n_ein) y al final los sueltos. hay dice si alguno va por
// otro: solo entonces se rotulan los grupos.
func porGrupos(ms []MotorIA) (ordenados []MotorIA, hay bool) {
	var grupos []string
	for _, m := range ms {
		if m.Por != "" && !slices.Contains(grupos, m.Por) {
			grupos = append(grupos, m.Por)
		}
	}
	for _, g := range append(grupos, "") {
		for _, m := range ms {
			if m.Por == g {
				ordenados = append(ordenados, m)
			}
		}
	}
	return ordenados, len(grupos) > 0
}

// Opciones es la vista 015.
type Opciones struct {
	cargado bool
	ops     []hogar.Opcion
	err     error
	cursor  int
	linea   string
	real    bool

	// modo es lo que se está haciendo con la opción del cursor: nada,
	// «editar» su dato, «elegir» de una lista, «nueva» en su apartado o
	// «renombrar».
	modo    string
	entrada string
	lista   []eleccion
	elegida int
	// buscando y filtro son la búsqueda dentro de la lista (f), como en las
	// demás: mientras se escribe, deja solo lo que casa.
	buscando bool
	filtro   string

	// porQuitar es la clave sobre la que se pulsó d una vez: la segunda la quita.
	porQuitar string

	// motores es lo último mirado de los motores de ia; iaMirada dice si ya
	// se miró alguna vez, e iaErr por qué no se pudieron mirar.
	motores  []MotorIA
	iaMirada bool
	iaErr    error
}

// iaMirada llega con el estado de los motores, que se mira aparte porque
// lanza el programa de cada uno.
type iaMirada struct {
	motores []MotorIA
	err     error
}

// iaEntrado llega al volver del inicio de sesión lanzado en la terminal;
// iaHecho, con lo que hay que decir tras mirar cómo quedó.
type (
	iaEntrado struct{ motor string }
	iaHecho   struct{ aviso string }
)

// modelosIA llega con los modelos del motor elegido.
type modelosIA struct {
	modelos []string
	libre   bool
	err     error
}

type opcionesCargadas struct {
	ops   []hogar.Opcion
	err   error
	linea string
	real  bool
	// en es la clave en la que dejar el cursor; vacía, donde estaba.
	en string
}

func (v *Opciones) Nombre() string    { return "opciones" }
func (v *Opciones) escribiendo() bool { return v.modo != "" }

// mirarIA mira los motores de ia sin parar la pantalla.
func (v *Opciones) mirarIA(a *App) tea.Cmd {
	return func() tea.Msg {
		ms, err := a.F.MotoresIA()
		return iaMirada{ms, err}
	}
}

// motorElegido es el motor de las opciones, o nada.
func (v *Opciones) motorElegido() string {
	for _, o := range v.ops {
		if o.Clave == "ia.motor" {
			return o.Dato
		}
	}
	return ""
}

// deSerie es con qué pregunta el motor elegido si una opción de ia está sin
// poner: su modelo o su esfuerzo de serie. Vacío si no lo dice.
func (v *Opciones) deSerie(clave string) string {
	for _, m := range v.motores {
		if m.Nombre != v.motorElegido() {
			continue
		}
		switch clave {
		case "ia.modelo":
			return m.ModeloDeSerie
		case "ia.esfuerzo":
			return m.EsfuerzoDeSerie
		}
	}
	return ""
}

// notaDeSerie es lo que dice la línea «el de serie» de una lista.
func (v *Opciones) notaDeSerie(clave string) string {
	if d := v.deSerie(clave); d != "" {
		return d
	}
	return "el que " + v.motorElegido() + " use si no se dice otro"
}

// visibles son las líneas de la lista que casan con el filtro.
func (v *Opciones) visibles() []eleccion {
	if v.filtro == "" {
		return v.lista
	}
	var out []eleccion
	for _, e := range v.lista {
		if !e.escribir && coincide(e.dato+" "+e.texto, v.filtro) {
			out = append(out, e)
		}
	}
	return out
}

// elegir abre una lista con el cursor en el dato de ahora.
func (v *Opciones) elegir(lista []eleccion, ahora string) {
	v.modo, v.lista, v.elegida, v.buscando, v.filtro = "elegir", lista, 0, false, ""
	for i, e := range lista {
		if e.dato == ahora && !e.escribir {
			v.elegida = i
		}
	}
}

// entrar lanza en la terminal el inicio de sesión de un motor.
func (v *Opciones) entrar(a *App, motor string) tea.Cmd {
	if motor == "" {
		a.Aviso = "elige antes un motor: enter en «motor»"
		return nil
	}
	cmd, err := a.F.EntrarIA(motor)
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	v.modo = ""
	return tea.ExecProcess(cmd, func(error) tea.Msg { return iaEntrado{motor} })
}

func (v *Opciones) Cargar(a *App) tea.Msg { return v.cargar(a, "") }

func (v *Opciones) cargar(a *App, en string) tea.Msg {
	ops, err := a.F.Opciones()
	linea, real := a.F.Linea()
	return opcionesCargadas{ops: ordenadas(ops), err: err, linea: linea, real: real, en: en}
}

// ordenadas deja las opciones juntas por apartado, en el orden de la vista.
func ordenadas(ops []hogar.Opcion) []hogar.Opcion {
	var out []hogar.Opcion
	for _, apartado := range hogar.Apartados {
		for _, o := range ops {
			if o.Apartado == apartado {
				out = append(out, o)
			}
		}
	}
	return out
}

// recargar vuelve a leer las opciones tras un cambio y deja el cursor en una.
func (v *Opciones) recargar(a *App, en string) tea.Cmd {
	return func() tea.Msg { return v.cargar(a, en) }
}

func (v *Opciones) actual() (hogar.Opcion, bool) {
	if v.cursor < 0 || v.cursor >= len(v.ops) {
		return hogar.Opcion{}, false
	}
	return v.ops[v.cursor], true
}

// grupoDe es el grupo de una clave con punto («etiquetas», «patrones»,
// «defecto») y lo que va detrás; vacío si la clave no es de un grupo.
func grupoDe(clave string) (grupo, nombre string) {
	grupo, nombre, ok := strings.Cut(clave, ".")
	if !ok || (grupo != "etiquetas" && grupo != "patrones" && grupo != "defecto") {
		return "", clave
	}
	return grupo, nombre
}

// nuevaEn dice qué se añade en un apartado: el grupo de su clave y cómo se
// pide. Vacío si ahí no se añade nada.
func nuevaEn(apartado string) (grupo, pide, forma string) {
	switch apartado {
	case "etiquetas":
		return "etiquetas", "etiqueta nueva", "clave=valor"
	case "nombres":
		return "patrones", "patrón nuevo", "tipo=patrón"
	case "por defecto":
		return "defecto", "valor por defecto nuevo", "clave=dato"
	}
	return "", "", ""
}

func (v *Opciones) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case opcionesCargadas:
		v.ops, v.err, v.linea, v.real, v.cargado = m.ops, m.err, m.linea, m.real, true
		for i, o := range v.ops {
			if m.en != "" && o.Clave == m.en {
				v.cursor = i
			}
		}
		v.cursor = max(min(v.cursor, len(v.ops)-1), 0)
		// MOTIVO -> Los motores se miran al abrir y tras tocar algo de ia, no
		// en cada cambio: mirar la sesión lanza el programa de cada uno.
		if !v.iaMirada || strings.HasPrefix(m.en, "ia.") {
			return v.mirarIA(a)
		}
	case iaMirada:
		v.iaMirada, v.iaErr = true, m.err
		if m.err == nil {
			v.motores = m.motores
		}
	case iaEntrado:
		return func() tea.Msg {
			texto, err := a.F.TrasEntrarIA(m.motor)
			if err != nil {
				texto = err.Error()
			}
			return iaHecho{texto}
		}
	case iaHecho:
		a.Aviso = m.aviso
		return v.recargar(a, "ia.motor")
	case modelosIA:
		o, hay := v.actual()
		if !hay || o.Clave != "ia.modelo" {
			return nil
		}
		a.Aviso = ""
		if m.err != nil {
			a.Aviso = m.err.Error()
			return nil
		}
		lista := []eleccion{{texto: "el de serie", nota: v.notaDeSerie("ia.modelo")}}
		for _, modelo := range m.modelos {
			lista = append(lista, eleccion{dato: modelo})
		}
		if m.libre {
			lista = append(lista, eleccion{texto: "otro…", nota: "escribe su nombre entero", escribir: true})
		}
		if len(m.modelos) == 0 {
			v.modo, v.entrada = "editar", o.Dato
			return nil
		}
		v.elegir(lista, o.Dato)
	case tea.KeyPressMsg:
		if v.modo != "" {
			return v.escribir(a, m)
		}
		porQuitar := v.porQuitar
		v.porQuitar = ""
		tecla := m.String()
		if mover(&v.cursor, len(v.ops), tecla) {
			return nil
		}
		o, hay := v.actual()
		switch tecla {
		case "q":
			return tea.Quit
		case "esc", "left":
			return a.Cambiar("inicio")
		}
		if !hay {
			return nil
		}
		grupo, _ := grupoDe(o.Clave)
		switch tecla {
		case "enter":
			return v.cambiar(a, o)
		case "e", "s":
			if o.Apartado != "ia" {
				return nil
			}
			motor := v.motorElegido()
			if tecla == "e" || motor == "" {
				return v.entrar(a, motor)
			}
			if err := a.F.SalirIA(motor); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			a.Aviso = motor + " · sesión cerrada"
			return v.mirarIA(a)
		case "n":
			if g, _, _ := nuevaEn(o.Apartado); g == "" {
				a.Aviso = "aquí no se añade nada: n vale en etiquetas, nombres y por defecto"
				return nil
			}
			v.modo, v.entrada = "nueva", ""
		case "r":
			if grupo != "etiquetas" && grupo != "patrones" {
				a.Aviso = "solo cambian de nombre las etiquetas y los patrones"
				return nil
			}
			v.modo, v.entrada = "renombrar", ""
		case "d":
			if grupo == "" {
				a.Aviso = "esta no se quita: cámbiala con enter"
				return nil
			}
			// GUARD -> Quitar es una sola tecla sobre el archivo de quien usa
			// nubeiro: se pide dos veces, y cualquier otra tecla lo deja.
			if porQuitar != o.Clave {
				v.porQuitar = o.Clave
				a.Aviso = "d otra vez para quitar " + o.Clave
				return nil
			}
			if err := a.F.QuitarOpcion(o.Clave); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			a.Aviso = "quitada: " + o.Clave + " (era «" + o.Dato + "»)"
			return v.recargar(a, "")
		}
	}
	return nil
}

// cambiar abre lo que toca para cambiar una opción: su lista si la tiene (la
// suya, o la del motor de ia) o la línea para escribir.
func (v *Opciones) cambiar(a *App, o hogar.Opcion) tea.Cmd {
	switch {
	case o.Clave == "ia.motor":
		var lista []eleccion
		motores, hayGrupos := porGrupos(v.motores)
		ninguno := eleccion{texto: "ninguno", nota: "nubeiro no llama a ninguna ia"}
		for _, m := range motores {
			e := eleccion{dato: m.Nombre, nota: m.Estado}
			if hayGrupos {
				e.grupo, ninguno.grupo = ia.Rotulo(m.Por), "sin ia"
			}
			lista = append(lista, e)
		}
		switch {
		case v.iaErr != nil:
			a.Aviso = v.iaErr.Error()
			return nil
		case len(lista) == 0:
			a.Aviso = "todavía se están mirando los motores"
			return nil
		}
		v.elegir(append(lista, ninguno), o.Dato)
	case o.Clave == "ia.modelo" || o.Clave == "ia.esfuerzo":
		if v.motorElegido() == "" {
			a.Aviso = "elige antes un motor: enter en «motor»"
			return nil
		}
		if o.Clave == "ia.modelo" {
			// La lista de modelos puede ser una orden del motor: va aparte.
			a.Aviso = "pidiendo los modelos…"
			return func() tea.Msg {
				ms, libre, err := a.F.ModelosIA()
				return modelosIA{ms, libre, err}
			}
		}
		niveles, err := a.F.EsfuerzosIA()
		if err != nil {
			a.Aviso = err.Error()
			return nil
		}
		if len(niveles) == 0 {
			v.modo, v.entrada = "editar", o.Dato
			return nil
		}
		lista := []eleccion{{texto: "el de serie", nota: v.notaDeSerie("ia.esfuerzo")}}
		for _, n := range niveles {
			lista = append(lista, eleccion{dato: n})
		}
		v.elegir(lista, o.Dato)
	case len(o.Vale) > 0:
		var lista []eleccion
		for _, x := range o.Vale {
			lista = append(lista, eleccion{dato: x})
		}
		v.elegir(lista, o.Dato)
	default:
		v.modo, v.entrada = "editar", o.Dato
	}
	return nil
}

// eligiendo atiende las teclas con una lista abierta.
func (v *Opciones) eligiendo(a *App, m tea.KeyPressMsg, o hogar.Opcion) tea.Cmd {
	tecla := m.String()
	if v.buscando {
		switch tecla {
		case "esc":
			v.buscando, v.filtro, v.elegida = false, "", 0
		case "enter":
			v.buscando = false
		case "backspace":
			if r := []rune(v.filtro); len(r) > 0 {
				v.filtro = string(r[:len(r)-1])
			}
			v.elegida = 0
		default:
			v.filtro += m.Text
			v.elegida = 0
		}
		return nil
	}
	visibles := v.visibles()
	if mover(&v.elegida, len(visibles), tecla) {
		return nil
	}
	switch tecla {
	case "esc":
		v.modo = ""
	case "f":
		v.buscando = true
	case "e":
		if o.Clave == "ia.motor" && v.elegida < len(visibles) {
			return v.entrar(a, visibles[v.elegida].dato)
		}
	case "enter":
		if v.elegida >= len(visibles) {
			return nil
		}
		e := visibles[v.elegida]
		if e.escribir {
			v.modo, v.entrada = "editar", ""
			return nil
		}
		if err := a.F.CambiarOpcion(o.Clave, e.dato); err != nil {
			a.Aviso = err.Error()
			return nil
		}
		v.modo = ""
		if o.Clave == "ia.motor" && e.dato != "" {
			for _, mo := range v.motores {
				if mo.Nombre == e.dato && !mo.Listo {
					a.Aviso = e.dato + " no tiene sesión: pulsa e para entrar"
				}
			}
		}
		return v.recargar(a, o.Clave)
	}
	return nil
}

// escribir atiende las teclas mientras se cambia, se elige o se añade algo.
func (v *Opciones) escribir(a *App, m tea.KeyPressMsg) tea.Cmd {
	tecla := m.String()
	o, _ := v.actual()
	if v.modo == "elegir" {
		return v.eligiendo(a, m, o)
	}
	switch tecla {
	case "esc":
		v.modo = ""
	case "backspace":
		if r := []rune(v.entrada); len(r) > 0 {
			v.entrada = string(r[:len(r)-1])
		}
	case "enter":
		// GUARD -> Si el dato no vale se dice y se sigue escribiendo: lo
		// tecleado no se pierde por una errata.
		en, err := v.guardar(a, o)
		if err != nil {
			a.Aviso = err.Error()
			return nil
		}
		v.modo = ""
		return v.recargar(a, en)
	default:
		v.entrada += m.Text
	}
	return nil
}

// guardar hace lo que se estaba escribiendo y dice en qué clave dejar el cursor.
func (v *Opciones) guardar(a *App, o hogar.Opcion) (string, error) {
	switch v.modo {
	case "nueva":
		grupo, _, forma := nuevaEn(o.Apartado)
		nombre, dato, ok := strings.Cut(v.entrada, "=")
		if nombre = strings.TrimSpace(nombre); !ok || nombre == "" {
			return "", errorTexto("se escribe " + forma)
		}
		clave := grupo + "." + nombre
		return clave, a.F.CambiarOpcion(clave, dato)
	case "renombrar":
		grupo, _ := grupoDe(o.Clave)
		nuevo := strings.TrimSpace(v.entrada)
		return grupo + "." + nuevo, a.F.RenombrarOpcion(o.Clave, nuevo)
	}
	return o.Clave, a.F.CambiarOpcion(o.Clave, v.entrada)
}

// cmpTexto es lo que se lee de una línea de la lista.
func cmpTexto(e eleccion) string {
	if e.texto != "" {
		return e.texto
	}
	return e.dato
}

type errorTexto string

func (e errorTexto) Error() string { return string(e) }

// etiqueta es cómo se llama una opción en su apartado: sin el grupo delante,
// que ya lo dice el título de encima.
func etiqueta(o hogar.Opcion) string {
	if grupo, nombre := grupoDe(o.Clave); grupo != "" {
		return nombre
	}
	return strings.TrimPrefix(o.Clave, "ia.")
}

func (v *Opciones) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("opciones", v.linea, v.real) + "\n\n")
	b.WriteString(titulo("015", "opciones", "") + "\n\n")
	if !v.cargado {
		b.WriteString("  " + gris("leyendo tu perfil…") + "\n")
		return b.String()
	}
	if v.err != nil {
		b.WriteString("  " + amarillo(v.err.Error()) + "\n\n" + a.pie("esc inicio", "q salir") + "\n")
		return b.String()
	}

	aClave, aDato := 0, 0
	for _, o := range v.ops {
		aClave, aDato = max(aClave, ancho(etiqueta(o))), max(aDato, min(ancho(o.Dato), anchoDato))
	}
	var lineas []string
	foco, apartado := 0, ""
	for i, o := range v.ops {
		if o.Apartado != apartado {
			apartado = o.Apartado
			lineas = append(lineas, "  "+gris(apartado))
		}
		marca := "  "
		if i == v.cursor {
			marca, foco = amarillo("▸")+" ", len(lineas)
		}
		dato := texto(recortar(o.Dato, anchoDato))
		switch {
		case i == v.cursor && v.modo == "editar":
			dato = texto(v.entrada) + amarillo("▏")
		case o.Dato == "" && v.deSerie(o.Clave) != "":
			// Sin elegir, se ve en gris con cuál se pregunta de serie.
			dato = gris(recortar(v.deSerie(o.Clave), anchoDato))
		case o.Dato == "":
			dato = gris("—")
		}
		lineas = append(lineas, "  "+marca+rellenar(texto(etiqueta(o)), aClave+3)+rellenar(dato, aDato))
	}
	o, hay := v.actual()
	ficha := func(int) []string { return nil }
	if hay {
		ficha = func(n int) []string { return v.ficha(o, n) }
	}
	debajo := v.debajo(o)
	for _, l := range a.columnas(lineas, foco, 7+len(debajo), ficha) {
		b.WriteString(l + "\n")
	}
	for _, l := range debajo {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n" + a.pie(v.teclas(o, hay)...) + "\n")
	return b.String()
}

// anchoDato es lo que se ve de un dato en la lista; entero está en la ficha.
const anchoDato = 20

// ficha dice qué es la opción señalada, qué vale ahora, de dónde sale y
// dónde se guarda.
// MOTIVO -> El origen va aquí y no en la lista: con la ficha al lado, la
// lista no tiene ancho para las tres columnas.
func (v *Opciones) ficha(o hogar.Opcion, n int) []string {
	out := cabeceraFicha(o.Clave, nil, n)
	out = append(out, parrafo(strings.ToLower(o.Que), n)...)
	ahora := o.Dato
	switch {
	case ahora == "" && v.deSerie(o.Clave) != "":
		ahora = "sin elegir · de serie, " + v.deSerie(o.Clave)
	case ahora == "":
		ahora = "sin poner"
	}
	ps := []Par{{"ahora", ahora}}
	if len(o.Vale) > 0 {
		ps = append(ps, Par{"vale", strings.Join(o.Vale, " · ")})
	}
	origen := o.Origen
	switch {
	case origen == "serie" && o.Archivo != "":
		origen = "de serie: no está escrito en " + o.Archivo
	case o.Archivo != "":
		origen += " · " + o.Archivo
	}
	ps = append(ps, Par{"origen", origen})
	out = append(append(out, ""), pares(ps, n)...)
	if o.Apartado != "ia" {
		return out
	}
	// En el apartado de ia, cómo está cada motor: es lo que dice si se puede
	// preguntar ya o hay que entrar antes.
	out = append(out, "")
	switch {
	case !v.iaMirada:
		return append(out, gris("mirando la sesión de los motores…"))
	case v.iaErr != nil:
		return append(out, parrafo(v.iaErr.Error(), n)...)
	}
	// Los de n_ein y los sueltos, cada grupo bajo su rótulo; los nombres van
	// rellenos al mismo ancho para que los dos grupos queden alineados.
	motores, hayGrupos := porGrupos(v.motores)
	aNombre := 0
	for _, m := range motores {
		aNombre = max(aNombre, ancho(m.Nombre))
	}
	for i, m := range motores {
		if hayGrupos && (i == 0 || motores[i-1].Por != m.Por) {
			out = append(out, gris(ia.RotuloCorto(m.Por)))
		}
		estado := m.Estado
		if m.EnUso {
			estado = "en uso · " + estado
		}
		out = append(out, pares([]Par{{m.Nombre + strings.Repeat(" ", aNombre-ancho(m.Nombre)), estado}}, n)...)
	}
	return out
}

// debajo es lo que sale bajo la lista mientras se elige o se escribe algo
// que no es el dato de la línea.
func (v *Opciones) debajo(o hogar.Opcion) []string {
	switch v.modo {
	case "elegir":
		out := []string{""}
		if v.buscando || v.filtro != "" {
			cursor := ""
			if v.buscando {
				cursor = amarillo("▏")
			}
			out = append(out, "    "+gris("buscar: ")+texto(v.filtro)+cursor)
		}
		visibles := v.visibles()
		aTexto := 0
		for _, e := range visibles {
			aTexto = max(aTexto, ancho(cmpTexto(e)))
		}
		for i, e := range visibles {
			if e.grupo != "" && (i == 0 || visibles[i-1].grupo != e.grupo) {
				out = append(out, "    "+gris(e.grupo))
			}
			marca := "    "
			if i == v.elegida {
				marca = "  " + amarillo("▸") + " "
			}
			linea := "  " + marca + texto(cmpTexto(e))
			if e.nota != "" {
				linea = "  " + marca + rellenar(texto(cmpTexto(e)), aTexto+3) + gris(e.nota)
			}
			out = append(out, linea)
		}
		if len(visibles) == 0 {
			out = append(out, "      "+gris("ninguno casa con eso"))
		}
		return out
	case "nueva":
		_, pide, forma := nuevaEn(o.Apartado)
		return []string{"", "  " + texto(pide+" ("+forma+"): "+v.entrada) + amarillo("▏")}
	case "renombrar":
		return []string{"", "  " + texto("nombre nuevo de "+o.Clave+": "+v.entrada) + amarillo("▏")}
	}
	return nil
}

func (v *Opciones) teclas(o hogar.Opcion, hay bool) []string {
	switch {
	case v.modo == "elegir" && v.buscando:
		return []string{"enter dejar el filtro", "esc quitarlo"}
	case v.modo == "elegir" && o.Clave == "ia.motor":
		return []string{"j/k mover", "enter elegir", "e entrar", "esc dejarlo"}
	case v.modo == "elegir" && o.Clave == "ia.modelo":
		return []string{"j/k mover", "f buscar", "enter elegir", "esc dejarlo"}
	case v.modo == "elegir":
		return []string{"j/k mover", "enter elegir", "esc dejarlo"}
	case v.modo != "":
		return []string{"enter guardar", "esc dejarlo"}
	}
	teclas := []string{"j/k mover", "enter cambiar"}
	if hay && o.Apartado == "ia" {
		teclas = append(teclas, "e entrar", "s salir")
	}
	if hay {
		if g, _, _ := nuevaEn(o.Apartado); g != "" {
			teclas = append(teclas, "n nueva")
		}
		switch grupo, _ := grupoDe(o.Clave); grupo {
		case "etiquetas", "patrones":
			teclas = append(teclas, "r renombrar", "d quitar")
		case "defecto":
			teclas = append(teclas, "d quitar")
		}
	}
	return append(teclas, "esc inicio", "q salir")
}
