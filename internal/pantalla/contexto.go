package pantalla

import (
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
)

// =============================================================================
// [UI] 001 · CONTEXTO
// Los contextos con su sesión, los fijos y aparte los temporales (los labs);
// elegir uno, pegar credenciales, iniciar sso, crear uno nuevo o quitar uno
// temporal. «v» enseña la orden de quién soy de cada uno. Un emulador no se
// conecta: se arranca y se para.
// =============================================================================

// Contextos es la vista 001.
type Contextos struct {
	cursor  int
	filas   []FilaContexto
	err     error
	linea   string
	real    bool
	ver     map[int]bool
	todas   bool
	cargado bool
	// porQuitar es el contexto sobre el que se pulsó d una vez: la segunda
	// lo quita.
	porQuitar string
}

type contextosCargados struct {
	filas []FilaContexto
	err   error
	linea string
	real  bool
}

func (v *Contextos) Nombre() string { return "contexto" }

func (v *Contextos) Cargar(a *App) tea.Msg {
	fs, err := a.F.Contextos()
	linea, real := a.F.Linea()
	return contextosCargados{filas: fs, err: err, linea: linea, real: real}
}

func (v *Contextos) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case contextosCargados:
		if !v.cargado {
			v.todas = a.F.VerSiempre()
		}
		v.filas, v.err, v.linea, v.real, v.cargado = m.filas, m.err, m.linea, m.real, true
		// Los fijos primero y los temporales después, cada grupo en su orden.
		sort.SliceStable(v.filas, func(i, j int) bool { return !v.filas[i].Temporal && v.filas[j].Temporal })
		if v.cursor == 0 {
			for i, f := range v.filas {
				if f.Actual {
					v.cursor = i
				}
			}
		}
		v.cursor = min(v.cursor, max(len(v.filas)-1, 0))
	case tea.KeyPressMsg:
		tecla := m.String()
		porQuitar := v.porQuitar
		v.porQuitar = ""
		if mover(&v.cursor, len(v.filas), tecla) {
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
		case "n":
			return a.Abrir(&Nuevo{})
		}
		if len(v.filas) == 0 {
			return nil
		}
		f := v.filas[v.cursor]
		switch {
		case f.Emulador && (tecla == "p" || tecla == "s"):
			a.Aviso = "«" + f.Nombre + "» no se conecta: a lo arranca y x lo para"
			return nil
		case tecla == "a" || tecla == "x":
			if !f.Emulador {
				a.Aviso = "«" + f.Nombre + "» es una cuenta, no un emulador"
				return nil
			}
			return manejarEmulador(a, f.Nombre, map[string]string{"a": "arrancar", "x": "parar"}[tecla])
		}
		switch tecla {
		case "enter":
			if err := a.F.Usar(f.Nombre); err != nil {
				a.Aviso = err.Error()
				return nil
			}
			a.Aviso = "ahora en «" + f.Nombre + "»"
			return func() tea.Msg { return v.Cargar(a) }
		case "p":
			return a.Abrir(&Pegar{nombre: f.Nombre})
		case "s":
			return iniciarSesion(a, f.Nombre)
		case "d":
			switch {
			case f.Emulador:
				a.Aviso = "«" + f.Nombre + "» es el emulador y no se quita: x lo para"
			case !f.Temporal:
				a.Aviso = "«" + f.Nombre + "» es fijo y no se quita · si es de usar y tirar: nubeiro contexto " + f.Nombre + " --temporal sí"
			case porQuitar != f.Nombre:
				v.porQuitar = f.Nombre
				a.Aviso = "d otra vez para quitar «" + f.Nombre + "»: se borra su perfil, con sus credenciales"
			default:
				aviso, err := a.F.Quitar(f.Nombre)
				if err != nil {
					aviso = err.Error()
				}
				a.Aviso = aviso
				v.cursor = 0
				return func() tea.Msg { return v.Cargar(a) }
			}
		}
	}
	return nil
}

func (v *Contextos) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("contexto", v.linea, v.real) + "\n\n")
	b.WriteString(titulo("001", "contexto", "") + "\n\n")
	switch {
	case !v.cargado:
		b.WriteString("  " + gris("mirando los contextos…") + "\n")
	case v.err != nil:
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	case len(v.filas) == 0:
		b.WriteString("  " + gris("ninguno · n para crear uno") + "\n")
	}
	var fs []Fila
	for i, f := range v.filas {
		fila := Fila{Clave: f.Nombre, Valor: f.Resumen, Estado: f.Estado, Origen: f.Origen, Aviso: f.Real}
		switch {
		case i == 0 && !f.Temporal:
			fila.Rotulo = "fijos"
		case f.Temporal && (i == 0 || !v.filas[i-1].Temporal):
			fila.Rotulo = "temporales"
		}
		if (v.todas || v.ver[i]) && f.Orden != "" {
			fila.Debajo = []string{"$ " + f.Orden}
		}
		fs = append(fs, fila)
	}
	for _, l := range filas(fs, v.cursor) {
		b.WriteString(l + "\n")
	}
	switch {
	case v.cursor < len(v.filas) && v.filas[v.cursor].Emulador:
		b.WriteString("\n" + a.pie("enter usar", "a arrancar", "x parar", "n nuevo", "v ver órdenes", "esc inicio", "q salir") + "\n")
	case v.cursor < len(v.filas) && v.filas[v.cursor].Temporal:
		b.WriteString("\n" + a.pie("enter usar", "p pegar credenciales", "d quitar", "n nuevo", "v ver órdenes", "esc inicio", "q salir") + "\n")
	default:
		b.WriteString("\n" + a.pie("enter usar", "p pegar credenciales", "s iniciar sso", "n nuevo", "v ver órdenes", "esc inicio", "q salir") + "\n")
	}
	return b.String()
}

// pasoDelEmulador es un paso del emulador que acaba de terminar o, con
// tarda, lo que está haciendo ahora.
type pasoDelEmulador struct {
	paso  contexto.Paso
	tarda bool
}

// manejarEmulador arranca o para el emulador y enseña cómo va: cada paso
// sale en cuanto termina, sin esperar al último.
func manejarEmulador(a *App, nombre, que string) tea.Cmd {
	r := &Resultado{nombre: nombre, que: que, espera: "esperando a que termine…"}
	if que == "arrancar" {
		r.espera = "arrancando… la primera vez construye la imagen y tarda un minuto"
	}
	a.pila = append(a.pila, r)
	// MOTIVO -> El trabajo va aparte y manda sus avisos por un canal: la
	// vista pide el siguiente cada vez que pinta uno.
	avisos := make(chan tea.Msg, 64)
	go func() {
		pasos, err := a.F.Emulador(nombre, que, func(p contexto.Paso, tarda bool) {
			avisos <- pasoDelEmulador{paso: p, tarda: tarda}
		})
		avisos <- conectado{pasos: pasos, err: err}
		close(avisos)
	}()
	r.avisos = avisos
	return r.siguiente()
}

// siguiente espera el próximo aviso del trabajo en marcha.
func (v *Resultado) siguiente() tea.Cmd {
	return func() tea.Msg {
		if m, ok := <-v.avisos; ok {
			return m
		}
		return nil
	}
}

// -----------------------------------------------------------------------------
// PEGAR CREDENCIALES
// -----------------------------------------------------------------------------

// Pegar recoge el bloque de credenciales, lo enseña enmascarado al instante y,
// con enter en una línea vacía, lo escribe y lo comprueba.
type Pegar struct {
	nombre   string
	claves   []archivo.ClaveCredencial
	como     string
	lineas   []string
	actual   string
	pasos    []contexto.Paso
	err      error
	enviando bool
	hecho    bool
	ver      bool
}

type pegadoListo struct {
	claves []archivo.ClaveCredencial
	como   string
	err    error
}

type conectado struct {
	pasos []contexto.Paso
	err   error
}

func (v *Pegar) escribiendo() bool { return !v.hecho }

func (v *Pegar) Nombre() string { return "contexto" }

func (v *Pegar) Cargar(a *App) tea.Msg {
	if v.claves != nil {
		return nil
	}
	claves, como, err := a.F.Pegado(v.nombre)
	return pegadoListo{claves: claves, como: como, err: err}
}

func (v *Pegar) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case pegadoListo:
		v.claves, v.como, v.err, v.ver = m.claves, m.como, m.err, a.F.VerSiempre()
	case conectado:
		v.pasos, v.err, v.enviando, v.hecho = m.pasos, m.err, false, true
	case tea.PasteMsg:
		if !v.hecho && !v.enviando {
			v.anadir(m.Content)
		}
	case tea.KeyPressMsg:
		tecla := m.String()
		if v.hecho {
			switch tecla {
			case "enter", "esc":
				return a.Volver()
			case "r":
				*v = Pegar{nombre: v.nombre, claves: v.claves, como: v.como}
			case "v":
				v.ver = !v.ver
			case "q":
				return tea.Quit
			}
			return nil
		}
		if v.enviando {
			return nil
		}
		switch tecla {
		case "esc":
			return a.Volver()
		case "enter":
			if v.actual == "" && len(v.lineas) > 0 {
				return v.enviar(a)
			}
			v.anadir("\n")
		case "backspace":
			if r := []rune(v.actual); len(r) > 0 {
				v.actual = string(r[:len(r)-1])
			}
		default:
			if m.Text != "" {
				v.actual += m.Text
			}
		}
	}
	return nil
}

// anadir mete texto pegado o escrito, partiendo por líneas.
func (v *Pegar) anadir(s string) {
	partes := strings.Split(strings.ReplaceAll(s, "\r", ""), "\n")
	v.actual += partes[0]
	for _, p := range partes[1:] {
		if strings.TrimSpace(v.actual) != "" {
			v.lineas = append(v.lineas, v.actual)
		}
		v.actual = p
	}
}

func (v *Pegar) enviar(a *App) tea.Cmd {
	v.enviando = true
	texto := strings.Join(v.lineas, "\n")
	nombre := v.nombre
	return func() tea.Msg {
		pasos, err := a.F.Pegar(nombre, texto)
		return conectado{pasos: pasos, err: err}
	}
}

func (v *Pegar) Pintar(a *App) string {
	var b strings.Builder
	linea, real := a.F.Linea()
	b.WriteString(a.cabecera("contexto", linea, real) + "\n\n")
	b.WriteString(titulo("001", "contexto", v.nombre+" · pegar credenciales") + "\n\n")
	como := v.como
	if como == "" {
		como = "pega el bloque de credenciales y pulsa enter dos veces"
	}
	b.WriteString("  " + texto(como) + "\n\n")
	visibles := append([]string{}, v.lineas...)
	if v.actual != "" {
		visibles = append(visibles, v.actual)
	}
	for _, l := range visibles {
		b.WriteString("  " + gris("│") + " " + texto(contexto.Enmascarar(l, v.claves)) + "\n")
	}
	if len(visibles) == 0 {
		b.WriteString("  " + gris("│") + "\n")
	}
	b.WriteString("\n")
	if v.enviando {
		b.WriteString("  " + gris("guardando y comprobando…") + "\n")
	}
	if v.err != nil {
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	for _, l := range filas(filasDePasos(v.pasos, v.ver), -1) {
		b.WriteString(l + "\n")
	}
	if v.hecho {
		b.WriteString("\n" + a.pie("enter seguir", "r pegar otra vez", "v ver órdenes", "q salir") + "\n")
	} else {
		b.WriteString("\n" + a.pie("pega y pulsa enter dos veces", "esc volver") + "\n")
	}
	return b.String()
}

// filasDePasos convierte el resultado de conectar en filas con su marca.
func filasDePasos(pasos []contexto.Paso, ver bool) []Fila {
	var fs []Fila
	for _, p := range pasos {
		f := Fila{Marca: "✓", Clave: p.Clave, Valor: p.Valor, Origen: p.Origen}
		switch p.Estado {
		case contexto.PasoMal:
			f.Marca, f.Aviso = "✗", true
			if f.Valor == "" {
				f.Valor = p.Razon
			} else if p.Razon != "" {
				f.Valor += " · " + p.Razon
			}
		case contexto.PasoNota:
			f.Marca = "·"
		}
		if ver && p.Orden != "" {
			for _, o := range strings.Split(p.Orden, "\n") {
				f.Debajo = append(f.Debajo, "$ "+o)
			}
		}
		fs = append(fs, f)
	}
	return fs
}

// -----------------------------------------------------------------------------
// INICIAR SESIÓN (SSO)
// -----------------------------------------------------------------------------

// iniciarSesion suelta la terminal para la orden de inicio de sesión (abre el
// navegador y enseña un código) y, al volver, comprueba.
func iniciarSesion(a *App, nombre string) tea.Cmd {
	cmd, err := a.F.Sesion(nombre)
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	if cmd == nil {
		a.Aviso = "«" + nombre + "» no se conecta con sso; pulsa p para pegar credenciales"
		return nil
	}
	r := &Resultado{nombre: nombre, que: "iniciar sesión"}
	a.pila = append(a.pila, r)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		if err != nil {
			return conectado{err: err}
		}
		pasos, err := a.F.TrasSesion(nombre)
		return conectado{pasos: pasos, err: err}
	})
}

// Resultado enseña cómo fue conectar un contexto.
type Resultado struct {
	nombre string
	que    string
	pasos  []contexto.Paso
	err    error
	listo  bool
	ver    bool
	espera string // lo que dice mientras no ha terminado
	// avisos trae los pasos de un trabajo que sigue en marcha; ahora es lo
	// que está haciendo en este momento.
	avisos chan tea.Msg
	ahora  *contexto.Paso
}

func (v *Resultado) Nombre() string        { return "contexto" }
func (v *Resultado) Cargar(a *App) tea.Msg { return nil }

func (v *Resultado) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case pasoDelEmulador:
		if m.tarda {
			v.ahora = &m.paso
		} else {
			v.pasos, v.ahora = append(v.pasos, m.paso), nil
		}
		return v.siguiente()
	case conectado:
		// Si falló a medias, lo ya hecho se queda a la vista.
		if m.pasos != nil || m.err == nil {
			v.pasos = m.pasos
		}
		v.err, v.listo, v.ahora, v.ver = m.err, true, nil, a.F.VerSiempre()
	case tea.KeyPressMsg:
		switch m.String() {
		case "enter", "esc", "left":
			return a.Volver()
		case "v":
			v.ver = !v.ver
		case "q":
			return tea.Quit
		}
	}
	return nil
}

func (v *Resultado) Pintar(a *App) string {
	var b strings.Builder
	linea, real := a.F.Linea()
	b.WriteString(a.cabecera("contexto", linea, real) + "\n\n")
	b.WriteString(titulo("001", "contexto", v.nombre+" · "+v.que) + "\n\n")
	if !v.listo && len(v.pasos) == 0 && v.ahora == nil {
		espera := v.espera
		if espera == "" {
			espera = "esperando a que termine…"
		}
		b.WriteString("  " + gris(espera) + "\n")
	}
	if v.err != nil {
		b.WriteString("  " + amarillo("✗ "+v.err.Error()) + "\n")
	}
	pasos := v.pasos
	if v.ahora != nil {
		// Lo que está haciendo ahora va el último, sin marca de hecho.
		pasos = append(append([]contexto.Paso{}, pasos...), contexto.Paso{Estado: contexto.PasoNota, Clave: v.ahora.Clave, Valor: v.ahora.Valor})
	}
	for _, l := range filas(filasDePasos(pasos, v.ver), -1) {
		b.WriteString(l + "\n")
	}
	b.WriteString("\n" + a.pie("enter seguir", "v ver órdenes", "q salir") + "\n")
	return b.String()
}

// -----------------------------------------------------------------------------
// NUEVO
// -----------------------------------------------------------------------------

// Nuevo pide el nombre de un contexto nuevo y pasa a pegar sus credenciales.
type Nuevo struct {
	nombre string
}

func (v *Nuevo) escribiendo() bool     { return true }
func (v *Nuevo) Nombre() string        { return "contexto" }
func (v *Nuevo) Cargar(a *App) tea.Msg { return nil }

func (v *Nuevo) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	m, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch m.String() {
	case "esc":
		return a.Volver()
	case "enter":
		nombre := strings.TrimSpace(v.nombre)
		if nombre == "" {
			return nil
		}
		a.pila = a.pila[:len(a.pila)-1]
		return a.Abrir(&Pegar{nombre: nombre})
	case "backspace":
		if r := []rune(v.nombre); len(r) > 0 {
			v.nombre = string(r[:len(r)-1])
		}
	default:
		if m.Text != "" && !strings.ContainsAny(m.Text, " /") {
			v.nombre += m.Text
		}
	}
	return nil
}

func (v *Nuevo) Pintar(a *App) string {
	var b strings.Builder
	linea, real := a.F.Linea()
	b.WriteString(a.cabecera("contexto", linea, real) + "\n\n")
	b.WriteString(titulo("001", "contexto", "nuevo") + "\n\n")
	b.WriteString("  " + texto("nombre del contexto (será también el del perfil de aws cli)") + "\n\n")
	b.WriteString("  " + amarillo("▸") + " " + texto(v.nombre) + amarillo("▏") + "\n\n")
	b.WriteString(a.pie("enter seguir", "esc volver") + "\n")
	return b.String()
}
