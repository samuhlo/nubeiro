package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] IA: MOTORES, SESIÓN, MODELO Y ESFUERZO
// nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [m]|esfuerzo [nivel]]
// nubeiro no inicia sesión en ninguna ia: lanza un programa que ya entró
// con tu suscripción (los motores de catalogo/ia.yaml; de serie, n_ein) y
// apunta en preferencias.yaml cuál se usa, con qué modelo y con cuánto
// esfuerzo.
// =============================================================================

const usoIA = "nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [<modelo>]|esfuerzo [<nivel>]] [--json]"

// motoresIA son los motores de serie con los propios encima.
func (a *app) motoresIA() (ia.Motores, error) {
	fuentes := [][]byte{catalogo.MotoresIA}
	propios, err := os.ReadFile(a.rutas.ArchivoIA())
	switch {
	case err == nil:
		fuentes = append(fuentes, propios)
	case !os.IsNotExist(err):
		return ia.Motores{}, &errorOrden{1, "IA_ROTA", []string{"archivo", a.conTilde(a.rutas.ArchivoIA()), "reason", err.Error()}}
	}
	ms, err := ia.Cargar(fuentes...)
	if err != nil {
		return ms, &errorOrden{1, "IA_ROTA", []string{"archivo", a.conTilde(a.rutas.ArchivoIA()), "reason", err.Error()}}
	}
	return ms, nil
}

func (a *app) sitioIA() ia.Sitio {
	return ia.Sitio{Lanzador: a.lanzador, Carpeta: a.rutas.CarpetaIA, Hay: a.tiene}
}

// motorDesconocido es el fallo de nombrar un motor que no está.
func motorDesconocido(ms ia.Motores, nombre string) error {
	return &errorOrden{2, "MOTOR_DESCONOCIDO", []string{"motor", nombre, "reason", "no hay ningún motor con ese nombre; están " + strings.Join(ms.Nombres, ", ")}}
}

// prepararIA mira un dato de ia contra los motores antes de guardarlo y lo
// devuelve como se guarda: de un modelo, su nombre entero.
func (a *app) prepararIA(clave, dato string) (string, error) {
	ms, err := a.motoresIA()
	if err != nil {
		return "", err
	}
	switch {
	case dato == "":
	case clave == "ia.motor":
		if _, ok := ms.Motor(dato); !ok {
			return "", motorDesconocido(ms, dato)
		}
	case clave == "ia.modelo":
		m, _, err := a.motorElegido()
		if err != nil {
			return "", err
		}
		dato, _, err = a.resolverModelo(m, dato)
		return dato, err
	case clave == "ia.esfuerzo":
		m, _, err := a.motorElegido()
		if err != nil {
			return "", err
		}
		return dato, esfuerzoVale(m, dato)
	}
	return dato, nil
}

// motorElegido es el motor de las preferencias, o el fallo que dice cómo
// elegir uno.
func (a *app) motorElegido() (ia.Motor, hogar.Preferencias, error) {
	h, err := a.hogar()
	if err != nil {
		return ia.Motor{}, hogar.Preferencias{}, &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	ms, err := a.motoresIA()
	if err != nil {
		return ia.Motor{}, h.Preferencias, err
	}
	nombre := h.Preferencias.IA.Motor
	if nombre == "" {
		return ia.Motor{}, h.Preferencias, &errorOrden{1, "SIN_AGENTE", []string{"reason", "no hay ninguna ia elegida" + comoEntrar(ms, a.tiene)}}
	}
	m, ok := ms.Motor(nombre)
	if !ok {
		return ia.Motor{}, h.Preferencias, motorDesconocido(ms, nombre)
	}
	return m, h.Preferencias, nil
}

func esfuerzoVale(m ia.Motor, esfuerzo string) error {
	switch {
	case m.ConEsfuerzo == "":
		return &errorOrden{2, "ESFUERZO_NO_VALE", []string{"motor", m.Nombre, "esfuerzo", esfuerzo, "reason", m.Nombre + " no tiene esfuerzo que elegir"}}
	case len(m.Esfuerzos) > 0 && !slices.Contains(m.Esfuerzos, esfuerzo):
		return &errorOrden{2, "ESFUERZO_NO_VALE", []string{"motor", m.Nombre, "esfuerzo", esfuerzo, "reason", m.Nombre + " admite " + strings.Join(m.Esfuerzos, ", ")}}
	}
	return nil
}

// modelosDe son los modelos de un motor. Si no puede listarlos y es porque
// no hay sesión, lo dice así.
func (a *app) modelosDe(m ia.Motor) (modelos []string, fija bool, err error) {
	s := a.sitioIA()
	if !a.tiene(m.Programa) && len(m.Modelos.Lista) == 0 {
		return nil, false, &errorOrden{1, "FALTA_PROGRAMA", []string{"motor", m.Nombre, "programa", m.Programa, "reason", "no está instalado"}}
	}
	modelos, fija, err = s.Modelos(context.Background(), m)
	switch {
	case err == nil || errors.Is(err, ia.ErrSinLista):
		return modelos, fija, err
	case !s.Mirar(context.Background(), m).Sesion:
		return nil, false, &errorOrden{1, "SIN_SESION", []string{"motor", m.Nombre, "reason", "sin sesión no se pueden ver sus modelos; " + comoSeEntra(m)}}
	}
	return nil, false, &errorOrden{1, "AGENTE_FALLA", []string{"motor", m.Nombre, "reason", err.Error()}}
}

// resolverModelo da el nombre entero de un modelo a partir de lo escrito: el
// nombre tal cual o un trozo que solo tenga uno. Con una lista fija (alias),
// un nombre que no está en ella vale tal cual y se avisa.
func (a *app) resolverModelo(m ia.Motor, escrito string) (nombre, aviso string, err error) {
	modelos, fija, err := a.modelosDe(m)
	if errors.Is(err, ia.ErrSinLista) {
		return escrito, "", nil
	}
	if err != nil {
		return "", "", err
	}
	if slices.Contains(modelos, escrito) {
		return escrito, "", nil
	}
	if fija {
		return escrito, "no está entre los de " + m.Nombre + " (" + strings.Join(modelos, ", ") + "): se usará tal cual", nil
	}
	var asi []string
	for _, modelo := range modelos {
		if strings.Contains(strings.ToLower(modelo), strings.ToLower(escrito)) {
			asi = append(asi, modelo)
		}
	}
	switch len(asi) {
	case 1:
		return asi[0], "", nil
	case 0:
		return "", "", &errorOrden{2, "MODELO_DESCONOCIDO", []string{"motor", m.Nombre, "modelo", escrito, "reason", m.Nombre + " no tiene ninguno así; mira «nubeiro ia modelo»"}}
	}
	return "", "", &errorOrden{2, "MODELO_AMBIGUO", []string{"motor", m.Nombre, "modelo", escrito, "reason", "hay varios así: " + strings.Join(asi, ", ")}}
}

// iaModelo lista los modelos del motor elegido o guarda uno.
//
//	nubeiro ia modelo [<modelo>]
func (a *app) iaModelo(args []string, comoJSON bool) int {
	if len(args) > 1 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", usoIA)
	}
	m, pr, err := a.motorElegido()
	if err != nil {
		return a.informar(err)
	}
	if len(args) == 0 {
		modelos, _, err := a.modelosDe(m)
		if errors.Is(err, ia.ErrSinLista) {
			plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: m.Nombre, Valor: "no dice cuáles son sus modelos · pon uno con: nubeiro ia modelo <modelo>"}})
			return 0
		}
		if err != nil {
			return a.informar(err)
		}
		return a.listaDeIA("modelo", "modelos", "modelo", m, modelos, pr.IA.Modelo, m.DeSerie.Modelo, comoJSON)
	}
	nombre, aviso, err := a.resolverModelo(m, args[0])
	if err != nil {
		return a.informar(err)
	}
	o, err := hogar.CambiarOpcion(a.rutas, "ia.modelo", nombre)
	if err != nil {
		return a.opcionNoVale(err)
	}
	if comoJSON {
		a.escribirJSON(o)
		return 0
	}
	filas := []plano.Fila{filaOpcion(o)}
	if aviso != "" {
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "aviso", Valor: aviso})
	}
	plano.Escribir(a.sal, filas)
	return 0
}

// iaEsfuerzo lista los niveles del motor elegido o guarda uno.
//
//	nubeiro ia esfuerzo [<nivel>]
func (a *app) iaEsfuerzo(args []string, comoJSON bool) int {
	if len(args) > 1 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", usoIA)
	}
	m, pr, err := a.motorElegido()
	if err != nil {
		return a.informar(err)
	}
	if len(args) == 0 {
		return a.listaDeIA("esfuerzo", "esfuerzos", "nivel", m, m.Esfuerzos, pr.IA.Esfuerzo, m.DeSerie.Esfuerzo, comoJSON)
	}
	o, err := a.cambiarOpcion("ia.esfuerzo", args[0])
	if err != nil {
		return a.opcionNoVale(err)
	}
	return a.enseñarOpcion(o, comoJSON)
}

// listaDeIA enseña los modelos o los esfuerzos de un motor, con ▸ en el
// elegido; sin elegir, dice con cuál se pregunta de serie.
func (a *app) listaDeIA(que, plural, dato string, m ia.Motor, lista []string, elegido, deSerie string, comoJSON bool) int {
	if comoJSON {
		for _, x := range lista {
			linea := map[string]any{que: x}
			if x == elegido {
				linea["en_uso"] = true
			}
			a.escribirJSON(linea)
		}
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · ia · "+plural+" de "+m.Nombre)
	var filas [][]string
	for _, x := range lista {
		marca := ""
		if x == elegido {
			marca = "▸"
		}
		filas = append(filas, []string{marca, x})
	}
	plano.Tabla(a.sal, filas)
	if elegido == "" {
		if deSerie == "" {
			deSerie = "el que " + m.Nombre + " use de serie"
		}
		fmt.Fprintln(a.sal, "elige uno: nubeiro ia "+que+" <"+dato+"> · sin elegir, "+deSerie)
	}
	return 0
}

// estadoMotor es un motor mirado, como se enseña en una línea.
type estadoMotor struct {
	Motor     string `json:"motor"`
	Titulo    string `json:"titulo,omitempty"`
	Programa  string `json:"programa"`
	Por       string `json:"por,omitempty"` // por qué programa va: usa su sesión
	Instalado bool   `json:"instalado"`
	Sesion    bool   `json:"sesion"`
	Dice      string `json:"dice,omitempty"`
	EnUso     bool   `json:"en_uso,omitempty"`
	Modelo    string `json:"modelo,omitempty"`
	Esfuerzo  string `json:"esfuerzo,omitempty"`

	// Modelo y Esfuerzo son con los que se pregunta: los elegidos o, si no
	// se ha elegido, los de serie del motor. Estos dos dicen cuál es cuál.
	modeloElegido, esfuerzoElegido bool

	sinSesionQueMirar bool
	propio            bool
	// comoEntrar dice cómo se abre la sesión: la orden de nubeiro o, si el
	// motor no tiene orden de entrar, lo que diga él.
	comoEntrar string
}

func (a *app) mirarMotor(m ia.Motor, pr hogar.Preferencias) estadoMotor {
	return estadoDe(m, a.sitioIA().Mirar(context.Background(), m), pr)
}

// estadoDe junta lo mirado de un motor con lo elegido en las preferencias.
func estadoDe(m ia.Motor, e ia.Estado, pr hogar.Preferencias) estadoMotor {
	em := estadoMotor{Motor: m.Nombre, Titulo: m.Titulo, Programa: m.Programa, Por: m.Por, Instalado: e.Instalado, Sesion: e.Sesion, Dice: e.Dice,
		sinSesionQueMirar: m.Sesion.Orden == "", propio: m.Propio, comoEntrar: comoSeEntra(m)}
	if pr.IA.Motor == m.Nombre {
		con := m.Con(ia.Eleccion{Modelo: pr.IA.Modelo, Esfuerzo: pr.IA.Esfuerzo})
		em.EnUso, em.Modelo, em.Esfuerzo = true, con.Modelo, con.Esfuerzo
		em.modeloElegido, em.esfuerzoElegido = pr.IA.Modelo != "", pr.IA.Esfuerzo != ""
	}
	return em
}

// comoSeEntra dice cómo se abre la sesión de un motor: con la orden de
// nubeiro si tiene la suya de entrar; si no, como diga el motor.
func comoSeEntra(m ia.Motor) string {
	switch {
	case m.Entrar != "":
		return "entra con: nubeiro ia entrar " + m.Nombre
	case m.ComoEntrar != "":
		return m.ComoEntrar
	}
	return "su programa no dice cómo se entra"
}

// texto es el estado del motor en una frase; ok dice si está para preguntar.
func (e estadoMotor) texto(agenteAMano bool) (texto string, ok bool) {
	var partes []string
	switch {
	case e.EnUso && agenteAMano:
		partes = append(partes, "elegido")
	case e.EnUso:
		partes = append(partes, "en uso")
	}
	switch {
	case !e.Instalado:
		return strings.Join(append(partes, "falta el programa "+e.Programa), " · "), false
	case !e.Sesion:
		return strings.Join(append(partes, "sin sesión", e.comoEntrar), " · "), false
	case e.sinSesionQueMirar:
		partes = append(partes, "lista para preguntar")
	default:
		partes = append(partes, "sesión abierta")
	}
	if e.Dice != "" {
		partes = append(partes, e.Dice)
	}
	return strings.Join(append(partes, e.conQue()...), " · "), true
}

// conQue dice con qué modelo y esfuerzo se pregunta, y si son los elegidos o
// los de serie del motor.
func (e estadoMotor) conQue() []string {
	deSerie := func(elegido bool) string {
		if elegido {
			return ""
		}
		return " (de serie)"
	}
	var partes []string
	if !e.modeloElegido && !e.esfuerzoElegido {
		for _, x := range []string{e.Modelo, e.Esfuerzo} {
			if x != "" {
				partes = append(partes, x)
			}
		}
		if len(partes) == 0 {
			return nil
		}
		return []string{"de serie: " + strings.Join(partes, " · ")}
	}
	if e.Modelo != "" {
		partes = append(partes, "modelo "+e.Modelo+deSerie(e.modeloElegido))
	}
	if e.Esfuerzo != "" {
		partes = append(partes, "esfuerzo "+e.Esfuerzo+deSerie(e.esfuerzoElegido))
	}
	return partes
}

func (a *app) ia(args []string) int {
	comoJSON := false
	var sueltos []string
	for _, arg := range args {
		if arg == "--json" || arg == "-json" {
			comoJSON = true
			continue
		}
		sueltos = append(sueltos, arg)
	}
	if len(sueltos) == 0 {
		return a.iaEstado(comoJSON)
	}
	switch sueltos[0] {
	case "motor":
		if len(sueltos) != 2 {
			return a.fallo(2, "OPCION_NO_VALE", "reason", usoIA)
		}
		if _, err := a.hogar(); err != nil {
			return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
		}
		o, err := a.cambiarOpcion("ia.motor", sueltos[1])
		if err != nil {
			return a.opcionNoVale(err)
		}
		return a.enseñarOpcion(o, comoJSON)
	case "modelo":
		return a.iaModelo(sueltos[1:], comoJSON)
	case "esfuerzo":
		return a.iaEsfuerzo(sueltos[1:], comoJSON)
	case "entrar":
		return a.iaEntrar(sueltos[1:])
	case "salir":
		return a.iaSalir(sueltos[1:])
	}
	return a.fallo(2, "ORDEN_DESCONOCIDA", "orden", "ia "+sueltos[0], "reason", usoIA)
}

// motorPedido es el motor que se nombra o, si no se nombra y se admite, el
// elegido.
func (a *app) motorPedido(args []string, verbo, preposicion string, valeElegido bool) (ia.Motor, *hogar.Hogar, int) {
	h, err := a.hogar()
	if err != nil {
		return ia.Motor{}, nil, a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ms, err := a.motoresIA()
	if err != nil {
		return ia.Motor{}, nil, a.informar(err)
	}
	nombre := ""
	switch {
	case len(args) == 1:
		nombre = args[0]
	case len(args) == 0 && valeElegido && h.Preferencias.IA.Motor != "":
		nombre = h.Preferencias.IA.Motor
	default:
		return ia.Motor{}, nil, a.fallo(2, "OPCION_NO_VALE", "reason", "di "+preposicion+" cuál: nubeiro ia "+verbo+" <motor>; están "+strings.Join(ms.Nombres, ", "))
	}
	m, ok := ms.Motor(nombre)
	if !ok {
		return ia.Motor{}, nil, a.informar(motorDesconocido(ms, nombre))
	}
	return m, h, 0
}

// iaEntrar deja un motor con la sesión abierta: si ya la tiene (la de n_ein)
// no hay nada que lanzar; si no, suelta la terminal al inicio de sesión de
// su programa y, al volver, mira si vale. El primero con el que se entra
// queda elegido.
//
//	nubeiro ia entrar <motor>
func (a *app) iaEntrar(args []string) int {
	m, h, codigo := a.motorPedido(args, "entrar", "con", false)
	if codigo != 0 {
		return codigo
	}
	mirado, err := a.entrarEnMotor(m, func(linea string) {
		fmt.Fprintln(a.sal, "nubeiro · ia · entrar · "+m.Nombre)
		fmt.Fprintln(a.sal, "       $ "+linea)
	})
	if err != nil {
		return a.informar(err)
	}
	elegido, err := a.elegirSiNoHay(m, h.Preferencias)
	if err != nil {
		return a.opcionNoVale(err)
	}
	pr := h.Preferencias
	if elegido {
		pr.IA.Motor = m.Nombre
	}
	texto, _ := estadoDe(m, mirado, pr).texto(strings.TrimSpace(pr.Agente) != "")
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: m.Nombre, Valor: texto}})
	if otro := pr.IA.Motor; otro != m.Nombre {
		fmt.Fprintln(a.sal, "se sigue usando "+otro+" · para cambiar: nubeiro ia motor "+m.Nombre)
	}
	return 0
}

// entrarEnMotor deja el motor con sesión: si no la tiene, lanza su inicio de
// sesión en la terminal y mira, al volver, que vale. antes recibe la orden
// que se va a lanzar, para enseñarla.
func (a *app) entrarEnMotor(m ia.Motor, antes func(linea string)) (ia.Estado, error) {
	if !a.tiene(m.Programa) {
		return ia.Estado{}, &errorOrden{1, "FALTA_PROGRAMA", []string{"motor", m.Nombre, "programa", m.Programa, "reason", "no está instalado; instálalo y vuelve a entrar"}}
	}
	// MOTIVO -> Con la sesión ya abierta no se lanza nada: es lo normal con
	// los motores que usan la de n_ein.
	if ya := a.sitioIA().Mirar(context.Background(), m); ya.Sesion && m.Sesion.Orden != "" {
		return ya, nil
	}
	if m.Entrar == "" && m.Sesion.Orden != "" {
		return ia.Estado{}, &errorOrden{1, "SIN_SESION", []string{"motor", m.Nombre, "reason", "no tiene sesión y no se abre desde nubeiro: " + comoSeEntra(m)}}
	}
	if m.Entrar != "" {
		args, err := a.ordenDeEntrar(m)
		if err != nil {
			return ia.Estado{}, err
		}
		if antes != nil {
			antes(orden.Mostrar(args, nil))
		}
		// El resultado lo dice la sesión, no la salida del programa: hay
		// inicios de sesión que terminan bien sin haber entrado.
		if _, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: args, Interactiva: true}); err != nil {
			return ia.Estado{}, &errorOrden{1, "AGENTE_FALLA", []string{"motor", m.Nombre, "reason", err.Error()}}
		}
	}
	mirado := a.sitioIA().Mirar(context.Background(), m)
	if !mirado.Sesion {
		return mirado, &errorOrden{1, "SIN_SESION", []string{"motor", m.Nombre, "reason", "el inicio de sesión no terminó; repite: nubeiro ia entrar " + m.Nombre}}
	}
	return mirado, nil
}

// ordenDeEntrar es la orden de inicio de sesión del motor, con su carpeta
// ya creada si la usa.
func (a *app) ordenDeEntrar(m ia.Motor) ([]string, error) {
	args := a.sitioIA().Args(m, m.Entrar, ia.Eleccion{})
	// GUARD -> Sin la carpeta donde el programa guarda la sesión, entrar
	// acabaría bien y no dejaría nada.
	if strings.Contains(m.Entrar, "{carpeta}") {
		if _, err := os.Stat(a.rutas.CarpetaIA(m.Nombre)); err != nil {
			return nil, &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
		}
	}
	return args, nil
}

// elegirSiNoHay deja elegido el motor si no había ninguno.
func (a *app) elegirSiNoHay(m ia.Motor, pr hogar.Preferencias) (bool, error) {
	if pr.IA.Motor != "" {
		return false, nil
	}
	_, err := a.cambiarOpcion("ia.motor", m.Nombre)
	return err == nil, err
}

// iaSalir cierra la sesión del motor que se diga o, si no, del elegido.
//
//	nubeiro ia salir [motor]
func (a *app) iaSalir(args []string) int {
	m, _, codigo := a.motorPedido(args, "salir", "de", true)
	if codigo != 0 {
		return codigo
	}
	if err := a.salirDeMotor(m); err != nil {
		return a.informar(err)
	}
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: m.Nombre, Valor: "sesión cerrada"}})
	return 0
}

func (a *app) salirDeMotor(m ia.Motor) error {
	if m.Salir == "" {
		return &errorOrden{1, "AGENTE_FALLA", []string{"motor", m.Nombre, "reason", "su sesión no se cierra desde nubeiro: es la de " + m.Programa}}
	}
	if !a.tiene(m.Programa) {
		return &errorOrden{1, "FALTA_PROGRAMA", []string{"motor", m.Nombre, "programa", m.Programa, "reason", "no está instalado"}}
	}
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: a.sitioIA().Args(m, m.Salir, ia.Eleccion{})})
	switch {
	case err != nil:
		return &errorOrden{1, "AGENTE_FALLA", []string{"motor", m.Nombre, "reason", err.Error()}}
	case r.Codigo != 0:
		return &errorOrden{1, "AGENTE_FALLA", []string{"motor", m.Nombre, "reason", m.Programa + " terminó con salida " + strconv.Itoa(r.Codigo) + ": " + strings.TrimSpace(string(r.Error))}}
	}
	return nil
}

// iaEstado enseña cada motor: si su programa está, si su sesión vale y cuál
// se usa. Con «agente:» escrito a mano, que gana, también se dice.
func (a *app) iaEstado(comoJSON bool) int {
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ms, err := a.motoresIA()
	if err != nil {
		return a.informar(err)
	}
	pr := h.Preferencias
	agente := strings.TrimSpace(pr.Agente)
	var filas []plano.Fila
	if agente != "" && !comoJSON {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "agente", Valor: agente + " · escrito a mano: gana al motor", Origen: "preferencias"})
	}
	// Los motores salen por grupos: los que van por n_ein y, aparte, los
	// programas sueltos.
	for _, g := range ms.Grupos() {
		if ms.ConGrupos() && !comoJSON {
			filas = append(filas, plano.Fila{Apartado: ia.Rotulo(g.Por)})
		}
		for _, nombre := range g.Nombres {
			m, _ := ms.Motor(nombre)
			e := a.mirarMotor(m, pr)
			if comoJSON {
				a.escribirJSON(e)
				continue
			}
			texto, ok := e.texto(agente != "")
			fila := plano.Fila{Marca: plano.Nada, Clave: nombre, Valor: texto, Origen: "serie"}
			if ok {
				fila.Marca = plano.Ok
			}
			if e.propio {
				fila.Origen = "propia"
			}
			filas = append(filas, fila)
		}
	}
	if comoJSON {
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · ia")
	plano.Escribir(a.sal, filas)
	if pr.IA.Motor == "" && agente == "" {
		fmt.Fprintln(a.sal, "ningún motor elegido: nubeiro ia motor <nombre>")
	}
	return 0
}

// doctorIA es la fila del doctor sobre la ia. Solo mira, y que no haya
// sesión no es un fallo del equipo: se dice cómo entrar.
func (a *app) doctorIA() []doctor.Fila {
	pr, err := hogar.LeerPreferencias(a.rutas)
	if err != nil {
		return nil // lo dice ya la fila de preferencias
	}
	f := doctor.Fila{Estado: doctor.Desconocido, Clave: "ia"}
	ms, err := a.motoresIA()
	var eo *errorOrden
	switch {
	case errors.As(err, &eo):
		f.Estado, f.Codigo, f.Razon = doctor.Mal, eo.cod, eo.Error()
	case strings.TrimSpace(pr.Agente) != "":
		f.Estado, f.Valor, f.Origen = doctor.Bien, "agente escrito a mano: "+strings.TrimSpace(pr.Agente), "preferencias"
	case pr.IA.Motor == "":
		f.Valor = "ningún motor elegido · entra con: nubeiro ia entrar <motor>"
	default:
		m, ok := ms.Motor(pr.IA.Motor)
		if !ok {
			f.Valor = pr.IA.Motor + " · no hay ningún motor con ese nombre; están " + strings.Join(ms.Nombres, ", ")
			break
		}
		e := a.mirarMotor(m, pr)
		e.EnUso = false // en el doctor solo sale el elegido: no hace falta decirlo
		texto, listo := e.texto(false)
		f.Valor = m.Nombre + " · " + texto
		if listo {
			f.Estado = doctor.Bien
		}
	}
	return []doctor.Fila{f}
}
