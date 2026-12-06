package pantalla

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/hogar"
)

// =============================================================================
// [UI] 015 · OPCIONES
// El perfil y las preferencias, por apartados, con la forma de las demás
// listas: a la izquierda cada opción con su dato y su origen, a la derecha la
// ficha que dice qué es y dónde se usa. Cada línea se cambia en su sitio; las
// de pocas posibilidades, eligiendo de una lista.
// =============================================================================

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
	lista   []string
	elegida int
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
	case tea.KeyPressMsg:
		if v.modo != "" {
			return v.escribir(a, m)
		}
		tecla := m.String()
		if mover(&v.cursor, len(v.ops), tecla) {
			return nil
		}
		o, hay := v.actual()
		switch tecla {
		case "q":
			return tea.Quit
		case "esc":
			return a.Cambiar("inicio")
		}
		if !hay {
			return nil
		}
		grupo, _ := grupoDe(o.Clave)
		switch tecla {
		case "enter":
			if len(o.Vale) > 0 {
				v.modo, v.lista, v.elegida = "elegir", o.Vale, 0
				for i, x := range o.Vale {
					if x == o.Dato {
						v.elegida = i
					}
				}
				return nil
			}
			v.modo, v.entrada = "editar", o.Dato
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

// escribir atiende las teclas mientras se cambia, se elige o se añade algo.
func (v *Opciones) escribir(a *App, m tea.KeyPressMsg) tea.Cmd {
	tecla := m.String()
	o, _ := v.actual()
	if v.modo == "elegir" {
		if mover(&v.elegida, len(v.lista), tecla) {
			return nil
		}
		switch tecla {
		case "esc":
			v.modo = ""
		case "enter":
			if err := a.F.CambiarOpcion(o.Clave, v.lista[v.elegida]); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			v.modo = ""
			return v.recargar(a, o.Clave)
		}
		return nil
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
	if ahora == "" {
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
	return append(append(out, ""), pares(ps, n)...)
}

// debajo es lo que sale bajo la lista mientras se elige o se escribe algo
// que no es el dato de la línea.
func (v *Opciones) debajo(o hogar.Opcion) []string {
	switch v.modo {
	case "elegir":
		out := []string{""}
		for i, x := range v.lista {
			marca := "    "
			if i == v.elegida {
				marca = "  " + amarillo("▸") + " "
			}
			out = append(out, "  "+marca+texto(x))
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
	switch v.modo {
	case "elegir":
		return []string{"j/k mover", "enter elegir", "esc dejarlo"}
	case "":
	default:
		return []string{"enter guardar", "esc dejarlo"}
	}
	teclas := []string{"j/k mover", "enter cambiar"}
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
