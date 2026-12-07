package pantalla

import (
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/samuhlo/nubeiro/internal/marca"
)

// =============================================================================
// [UI] 000 · INICIO
// Logo, lema, línea de contexto y el menú, centrado como el inicio de n_ein.
// El menú va en secciones, en el orden en que se trabaja; cada entrada dice
// qué es, cómo está ahora y su atajo.
// =============================================================================

// logoTic es un paso de la apertura del logo.
type logoTic struct{}

// La apertura del logo dura lo que dice la marca, a 25 pasos por segundo.
const (
	ticDelLogo  = 40 * time.Millisecond
	ticsDelLogo = int(marca.Segundos*1000) / 40
)

// pintarLogo es el logo de la marca en el instante t, línea a línea, con los
// colores de la pantalla.
func pintarLogo(t float64) []string {
	celdas := marca.Celdas(marca.Logo(t))
	lineas := make([]string, len(celdas))
	for f, fila := range celdas {
		var b strings.Builder
		blancos := 0
		for _, c := range fila {
			if c.Glifo == "" {
				blancos++
				continue
			}
			b.WriteString(strings.Repeat(" ", blancos))
			blancos = 0
			estilo := lipgloss.NewStyle().Foreground(lipgloss.Color(c.Tinta))
			if c.Fondo != "" {
				estilo = estilo.Background(lipgloss.Color(c.Fondo))
			}
			b.WriteString(estilo.Render(c.Glifo))
		}
		lineas[f] = b.String()
	}
	return lineas
}

const lema = "el que lleva las nubes"

type entradaInicio struct {
	seccion        string // se pinta encima de la primera entrada que la lleva
	titulo, estado string
	atajo, vista   string
	que            string // qué es, para su ficha
}

// Inicio es la vista 000.
type Inicio struct {
	cargado bool
	cursor  int
	datos   DatosInicio
	linea   string
	real    bool
	version string
	novedad Novedad
	// parpadeo cuenta los tics del aviso de versión nueva mientras parpadea.
	parpadeo int
	// abriendo: el logo está haciendo su apertura; pasos, los que lleva.
	abriendo bool
	pasos    int
}

type inicioCargado struct {
	datos   DatosInicio
	linea   string
	real    bool
	version string
	novedad Novedad
}

func (v *Inicio) Nombre() string { return "inicio" }

func (v *Inicio) Cargar(a *App) tea.Msg {
	// GUARD -> Inicio antes que Linea: Inicio ya mira la sesión y la deja
	// guardada; al revés se preguntaría dos veces.
	datos := a.F.Inicio()
	linea, real := a.F.Linea()
	return inicioCargado{datos: datos, linea: linea, real: real, version: a.F.Version(), novedad: a.F.Novedad(LoSabido)}
}

// avisoTic es un paso del parpadeo del aviso de versión nueva.
type avisoTic struct{}

// El aviso de versión nueva aparece, se apaga y vuelve dos veces, y se queda:
// después el inicio no se vuelve a pintar solo.
const (
	ticDelAviso  = 300 * time.Millisecond
	ticsDelAviso = 4
)

// avisoVersion es la fila de la versión nueva, en sus dos partes: lo que
// avisa y las teclas que lo atienden. Vacía si no hay versión nueva; apagada
// en su parpadeo deja el hueco, para que el menú no se mueva.
func (v *Inicio) avisoVersion() (hay bool, fila string) {
	if !v.novedad.Hay {
		return false, ""
	}
	if v.parpadeo < ticsDelAviso && v.parpadeo%2 == 1 {
		return true, ""
	}
	return true, amarilloFuerte("▲ nueva versión "+v.novedad.Version) + gris(" · u actualizar · n novedades")
}

// avisar arranca el parpadeo del aviso de versión nueva. Es una vez por
// sesión: al volver al inicio el aviso está ya quieto.
func (v *Inicio) avisar(a *App) tea.Cmd {
	if !v.novedad.Hay || a.avisado {
		return nil
	}
	a.avisado, v.parpadeo = true, 0
	return a.tic(ticDelAviso, avisoTic{})
}

// entradas es el menú, en el orden de las vistas de arriba (el de tab).
func (v *Inicio) entradas() []entradaInicio {
	d := v.datos
	if d.Aviso == "" && v.novedad.Hay {
		d.Sistema = "hay " + v.novedad.Version
	}
	return []entradaInicio{
		{"montar", "Recetas", d.Recetas, "r", "recetas",
			"Una práctica entera, paso a paso: eliges la receta, cambias lo que pide el enunciado y nubeiro la monta. Cada una dice qué servicios usa y lleva su esquema."},
		{"montar", "Acciones", d.Acciones, "a", "acciones",
			"Una sola operación, sin receta: crear algo suelto o tocar lo que ya hay. Van por servicio de aws, y cada una dice qué hace."},
		{"montar", "Calculadora", d.Calculadora, "p", "calculadora",
			"Cuánto cuesta algo al mes, con precios de lista, antes de montarlo. No crea nada ni llama a la nube."},
		{"revisar", "Explorar", d.Explorar, "x", "explorar",
			"Lo que hay ahora en la cuenta, por servicio y tipo de recurso. Se entra en un recurso, se ve con qué está relacionado y se cambia o se borra."},
		{"revisar", "Comprobar", d.Comprobar, "b", "comprobar",
			"Pasa las comprobaciones de una receta contra lo que hay en la cuenta, aunque se montara a mano: qué está bien, qué falta y qué hay que mirar a mano."},
		{"revisar", "Ejecuciones", d.Ejecuciones, "e", "ejecuciones",
			"Lo que has hecho con nubeiro: qué receta, con qué valores y qué creó. Desde aquí se sigue una a medias y se limpia lo creado."},
		{"ajustes", "Contexto", d.Contexto, "c", "contexto",
			"Dónde cae lo que hagas: la cuenta y la región. Aquí se pegan las credenciales del lab o se inicia la sesión de sso."},
		{"ajustes", "Opciones", d.Opciones, "o", "opciones",
			"Tu nubeiro, sin abrir archivos: quién eres y con qué identidad, cómo se llaman las cosas, qué etiquetas llevan, qué se usa por defecto y con qué ia preguntas."},
		{"ajustes", "Sistema", d.Sistema, "s", "sistema",
			"El equipo: aws cli y su versión, el reloj, las carpetas y la versión de nubeiro. Instala lo que falta, dice si hay versión nueva y actualiza o vuelve a la anterior."},
	}
}

func (v *Inicio) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case inicioCargado:
		v.datos, v.linea, v.real, v.version, v.novedad, v.cargado = m.datos, m.linea, m.real, m.version, m.novedad, true
		// La versión nueva se pregunta aparte, y solo si lo sabido es viejo:
		// el inicio no espera a la red.
		mirar := func() tea.Msg { return novedadMirada{a.F.Novedad(SiHaceFalta)} }
		if !a.Animar || a.abierto {
			return mirar
		}
		// La primera vez que se entra, el logo hace su apertura.
		a.abierto, v.abriendo, v.pasos = true, true, 0
		return tea.Batch(mirar, a.tic(ticDelLogo, logoTic{}))
	case logoTic:
		if v.pasos++; v.pasos < ticsDelLogo {
			return a.tic(ticDelLogo, logoTic{})
		}
		v.abriendo = false
		return v.avisar(a)
	case novedadMirada:
		v.novedad = m.novedad
		// Con el logo abriéndose el aviso espera: entra cuando se asienta.
		if !v.abriendo {
			return v.avisar(a)
		}
	case avisoTic:
		if v.parpadeo++; v.parpadeo < ticsDelAviso {
			return a.tic(ticDelAviso, avisoTic{})
		}
	case sistemaHecho:
		// GUARD -> Si desde aquí se actualizó, este proceso es ya la versión
		// de antes: se sale para abrir la que está en uso.
		if a.F.Reabrir() {
			a.Reabrir = true
			return tea.Quit
		}
		v.cargado = false
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		es := v.entradas()
		tecla := m.String()
		if mover(&v.cursor, len(es), tecla) {
			return nil
		}
		switch tecla {
		case "q", "esc":
			return tea.Quit
		case "enter", "right":
			return a.Cambiar(es[v.cursor].vista)
		case "u", "n":
			// Solo con una versión nueva a la vista: es lo que dice su fila.
			if !v.novedad.Hay {
				return nil
			}
			if tecla == "u" {
				return a.lanzarSistema("actualizar")
			}
			return a.lanzarSistema("novedades")
		}
		for _, e := range es {
			if e.atajo == tecla {
				return a.Cambiar(e.vista)
			}
		}
	}
	return nil
}

// pseudoVersion es la versión que Go pone a lo construido sin tag: número,
// fecha y commit.
var pseudoVersion = regexp.MustCompile(`^(.+?)[-.]0\.\d{14}-[0-9a-f]{12}(\+.*)?$`)

// VersionCorta deja la versión de una construcción hecha en casa en su
// número y «en desarrollo», sin la fecha ni el commit.
func VersionCorta(version string) string {
	if m := pseudoVersion.FindStringSubmatch(version); m != nil {
		return m[1] + " · en desarrollo"
	}
	return version
}

// altoConLogo es la terminal más baja en la que el inicio lleva logo y
// lema; por debajo va una cabecera de una línea, para que quepan el menú y
// su ficha.
const altoConLogo = 30

func (v *Inicio) Pintar(a *App) string {
	var b strings.Builder
	total := a.Ancho
	linea := gris(v.linea)
	if !v.cargado {
		linea = gris("mirando el contexto…")
	}
	if v.real {
		linea = amarillo(v.linea)
	}
	aviso := v.datos.Aviso
	hayVersion, filaVersion := v.avisoVersion()
	conLogo := a.Alto <= 0 || a.Alto >= altoConLogo
	fijas := 5
	if conLogo {
		fijas = 13
		// El logo ocupa seis filas: las dos de arriba son de la nube, que
		// solo pasa en la apertura. Hasta que se asienta, el lema, el
		// contexto y los avisos dejan su hueco: el menú no se mueve.
		// GUARD -> Antes de cargar, si el logo va a abrirse, lo que se pinta es
		// su primer instante, vacío: asentado se vería un momento y se
		// borraría para empezar.
		abre := v.abriendo || (!v.cargado && a.Animar && !a.abierto)
		t := marca.Segundos
		if abre {
			t = float64(v.pasos) * ticDelLogo.Seconds()
		}
		margen := strings.Repeat(" ", max((total-marca.Ancho)/2, 0))
		for _, l := range pintarLogo(t) {
			if l != "" {
				l = margen + l
			}
			b.WriteString(l + "\n")
		}
		b.WriteString("\n")
		deja := func(l string) {
			if abre {
				l = ""
			}
			b.WriteString(l + "\n")
		}
		deja(centrar(texto(lema), total))
		deja(centrar(linea, total))
		if aviso != "" {
			deja(centrar(amarillo(aviso), total))
		}
		if hayVersion {
			deja(centrar(filaVersion, total))
		}
	} else {
		// La misma cabecera que las demás vistas, que acorta el nombre del
		// contexto si no cabe.
		texto := v.linea
		if !v.cargado {
			texto = "mirando el contexto…"
		}
		b.WriteString(a.cabecera("inicio", texto, v.real) + "\n")
		if aviso != "" {
			b.WriteString("  " + amarillo(aviso) + "\n")
		}
		if hayVersion {
			b.WriteString(strings.TrimRight("  "+filaVersion, " ") + "\n")
		}
	}
	if aviso != "" {
		fijas++
	}
	if hayVersion {
		fijas++
	}
	b.WriteString("\n")

	// El menú a la izquierda: atajo, título y cómo está ahora. A la derecha,
	// la ficha de la entrada señalada.
	es := v.entradas()
	aTitulo, aEstado := 0, 0
	for _, e := range es {
		aTitulo, aEstado = max(aTitulo, ancho(e.titulo)), max(aEstado, min(ancho(e.estado), 20))
	}
	var lineas []string
	foco := 0
	seccion := ""
	for i, e := range es {
		if e.seccion != seccion {
			seccion = e.seccion
			lineas = append(lineas, "  "+gris(seccion))
		}
		marca := "  "
		if i == v.cursor {
			marca, foco = amarillo("▸")+" ", len(lineas)
		}
		estado := texto(recortar(e.estado, 20))
		if e.vista == "sistema" && (aviso != "" || hayVersion) {
			estado = amarillo(recortar(e.estado, 20))
		}
		lineas = append(lineas, "  "+marca+gris(e.atajo)+"  "+rellenar(texto(e.titulo), aTitulo+3)+rellenar(estado, aEstado))
	}
	ficha := func(int) []string { return nil }
	if v.cursor < len(es) {
		e := es[v.cursor]
		ficha = func(n int) []string {
			out := cabeceraFicha(e.titulo, nil, n)
			out = append(out, parrafo(strings.ToLower(e.que), n)...)
			if ps := v.datos.Fichas[e.vista]; len(ps) > 0 {
				out = append(out, "")
				out = append(out, pares(ps, n)...)
			}
			return out
		}
	}
	for _, l := range a.columnas(lineas, foco, fijas, ficha) {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n")
	teclas := "j/k mover · enter abrir · tab vistas · ? ayuda · q salir"
	version := "nubeiro " + VersionCorta(v.version)
	if conLogo {
		b.WriteString(centrar(gris(teclas), total) + "\n")
		b.WriteString(centrar(gris(version), total) + "\n")
	} else {
		b.WriteString("  " + gris(teclas) + "\n")
		b.WriteString("  " + gris(version+" · "+lema) + "\n")
	}
	return b.String()
}
