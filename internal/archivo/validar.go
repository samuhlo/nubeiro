package archivo

import (
	"fmt"
	"github.com/jmespath/go-jmespath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// =============================================================================
// [FLOW] COMPROBAR UN ARCHIVO
// «nubeiro receta comprobar»: lee una receta o una pieza y avisa de lo que no
// va a funcionar, sin llamar a la nube. Las reglas están en recetas.md,
// «Comprobar un archivo».
// =============================================================================

// Nivel de un aviso: un error impide usar el archivo; un aviso, no.
type Nivel int

const (
	NivelError Nivel = iota
	NivelAviso
)

// Aviso es algo que el validador encontró en un archivo.
type Aviso struct {
	Nivel Nivel
	Ruta  string
	Linea int
	Texto string
}

func (a Aviso) String() string {
	if a.Linea > 0 {
		return fmt.Sprintf("%s:%d: %s", a.Ruta, a.Linea, a.Texto)
	}
	return a.Ruta + ": " + a.Texto
}

// OpcionesValidar es lo que el validador necesita saber de fuera.
type OpcionesValidar struct {
	Patrones []string // los patrones del perfil
}

// TiposDeValor son los tipos que puede tener un valor.
var TiposDeValor = []string{"texto", "cidr", "numero", "si_no", "eleccion", "recurso", "lista", "region", "tamaño", "carpeta"}

// Sustituciones que no son valores ni algo guardado.
var propias = []string{"cuenta", "mi_ip", "region"}

// ValidarReceta comprueba una receta.
func (n *Nube) ValidarReceta(nombre string, op OpcionesValidar) []Aviso {
	e, ok := n.Recetas[nombre]
	if !ok {
		return []Aviso{{Nivel: NivelError, Ruta: nombre, Texto: "no hay ninguna receta «" + nombre + "»"}}
	}
	v := n.validador(e.Ruta, op, &e.Valor.Cabecera, e.Fichero)
	if e.Valor.Nombre != e.Nombre {
		v.error(1, fmt.Sprintf("la receta se llama «%s» y su carpeta «%s»", e.Valor.Nombre, e.Nombre))
	}
	v.servicios("")
	v.esquema()
	v.cabecera()
	return v.resultado()
}

// ValidarPieza comprueba una pieza.
func (n *Nube) ValidarPieza(nombre string, op OpcionesValidar) []Aviso {
	e, ok := n.Piezas[nombre]
	if !ok {
		return []Aviso{{Nivel: NivelError, Ruta: nombre, Texto: "no hay ninguna pieza «" + nombre + "»"}}
	}
	v := n.validador(e.Ruta, op, &e.Valor.Cabecera, e.Fichero)
	if e.Valor.Nombre != e.Nombre {
		v.error(1, fmt.Sprintf("la pieza se llama «%s» y su archivo «%s»", e.Valor.Nombre, e.Nombre))
	}
	if e.Valor.Sobre != "" {
		if _, ok := n.BuscarRecurso(e.Valor.Sobre); !ok {
			v.error(1, "«sobre: "+e.Valor.Sobre+"» no es un tipo de recurso")
		}
	}
	v.servicios(e.Valor.Sobre)
	if strings.TrimSpace(e.Valor.Describe) == "" && len(n.Proveedor.Servicios) > 0 {
		v.aviso(1, "no tiene «describe»: qué hace y cuándo se usa, para su ficha")
	}
	v.cabecera()
	return v.resultado()
}

var reLineaError = regexp.MustCompile(`^línea (\d+): `)

// ValidarTodo comprueba todo lo de la nube: lo que no se pudo leer, recetas,
// piezas, tipos de recurso, listas y tarifas.
func (n *Nube) ValidarTodo(op OpcionesValidar) []Aviso {
	var avisos []Aviso
	for _, e := range n.Errores {
		a := Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: e.Err.Error()}
		if m := reLineaError.FindStringSubmatch(a.Texto); m != nil {
			a.Linea, _ = strconv.Atoi(m[1])
			a.Texto = strings.TrimPrefix(a.Texto, m[0])
		}
		avisos = append(avisos, a)
	}
	avisos = append(avisos, n.validarServicios(n.Proveedor.Proveedor+"/proveedor.yaml")...)
	if n.Emulador != nil {
		avisos = append(avisos, n.validarEmulador(*n.Emulador)...)
	}
	for _, nombre := range claves(n.Recetas) {
		avisos = append(avisos, n.ValidarReceta(nombre, op)...)
	}
	for _, nombre := range claves(n.Piezas) {
		avisos = append(avisos, n.ValidarPieza(nombre, op)...)
	}
	for _, nombre := range claves(n.Recursos) {
		avisos = append(avisos, n.validarRecurso(n.Recursos[nombre])...)
	}
	for _, nombre := range claves(n.Listas) {
		e := n.Listas[nombre]
		if e.Valor.Nombre != e.Nombre {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Linea: 1, Texto: fmt.Sprintf("la lista se llama «%s» y su archivo «%s»", e.Valor.Nombre, e.Nombre)})
		}
		if e.Valor.Orden == "" {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "la lista no dice con qué orden se pide"})
		}
	}
	for _, nombre := range claves(n.Simulacros) {
		avisos = append(avisos, n.validarSimulacro(n.Simulacros[nombre])...)
	}
	for _, nombre := range claves(n.Tarifas) {
		avisos = append(avisos, n.validarTarifa(n.Tarifas[nombre])...)
	}
	return avisos
}

func (n *Nube) validarRecurso(e Entrada[Recurso]) []Aviso {
	var avisos []Aviso
	r := e.Valor
	if r.Nombre != e.Nombre {
		avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Linea: 1, Texto: fmt.Sprintf("el recurso se llama «%s» y su archivo «%s»", r.Nombre, e.Nombre)})
	}
	if strings.TrimSpace(r.QueEs) == "" && len(n.Proveedor.Servicios) > 0 {
		avisos = append(avisos, Aviso{Nivel: NivelAviso, Ruta: e.Ruta, Linea: 1, Texto: "no tiene «que_es»: qué es este tipo de recurso, para su ficha"})
	}
	for _, d := range r.Detalle {
		if _, ok := n.BuscarRecurso(d.Recurso); !ok {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "detalle «" + d.Titulo + "»: «" + d.Recurso + "» no es un tipo de recurso"})
		}
	}
	if d := r.Lista.Desde; d != "" {
		if p, ok := n.BuscarRecurso(d); !ok {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "«lista.desde: " + d + "» no es un tipo de recurso"})
		} else if !slices.ContainsFunc(p.Valor.Detalle, func(x DetalleRecurso) bool { return x.Recurso == e.Nombre }) {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "«lista.desde: " + d + "»: «" + d + "» no tiene un detalle con «recurso: " + e.Nombre + "», que dice cómo listarlos dentro"})
		}
	}
	textos := append([]string{r.Consola, r.Lista.Orden, r.Ver.Orden, r.Etiquetar, r.Desetiquetar}, r.Borrar...)
	for _, d := range r.Detalle {
		textos = append(textos, d.Filtro)
	}
	for _, c := range r.Ver.Campos {
		if _, ok := n.BuscarRecurso(c.Recurso); c.Recurso != "" && !ok {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "campo «" + c.Titulo + "»: «" + c.Recurso + "» no es un tipo de recurso"})
		}
	}
	for _, texto := range textos {
		ms, err := Marcas(texto)
		if err != nil {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: err.Error()})
			continue
		}
		for _, m := range ms {
			if m.Clase != "" || !slices.Contains([]string{"id", "nombre", "region", "cuenta", "clave", "valor"}, m.Nombre) {
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "«{" + m.Texto + "}» no vale en un tipo de recurso; valen {id}, {nombre}, {region}, {cuenta}, {clave} y {valor}"})
			}
		}
	}
	return avisos
}

func (n *Nube) validarTarifa(e Entrada[Tarifa]) []Aviso {
	var avisos []Aviso
	t := e.Valor
	if t.Nombre != e.Nombre {
		avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Linea: 1, Texto: fmt.Sprintf("la tarifa se llama «%s» y su archivo «%s»", t.Nombre, e.Nombre)})
	}
	if t.Fecha == "" {
		avisos = append(avisos, Aviso{Nivel: NivelAviso, Ruta: e.Ruta, Texto: "la tarifa no dice de qué fecha son los precios"})
	}
	for _, c := range claves(t.Conceptos) {
		con := t.Conceptos[c]
		switch {
		case con.Precio == nil && len(con.Tramos) == 0:
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "concepto «" + c + "»: no tiene precio ni tramos"})
		case con.Precio != nil && len(con.Tramos) > 0:
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "concepto «" + c + "»: tiene precio y tramos; es uno u otro"})
		}
		for i, tr := range con.Tramos {
			if tr.GB < 0 || tr.GB == 0 && i < len(con.Tramos)-1 {
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: fmt.Sprintf("concepto «%s»: el tramo %d no dice cuántos GB abarca (solo el último puede no tener límite)", c, i+1)})
			}
		}
		if con.Pide != nil {
			switch {
			case t.Actualiza == nil:
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "concepto «" + c + "»: dice «pide» y la tarifa no tiene «actualiza»"})
			case con.Pide.Servicio == "" && strings.Contains(t.Actualiza.Orden, "{servicio}"):
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "concepto «" + c + "»: «pide» no dice el servicio"})
			}
		}
	}
	if a := t.Actualiza; a != nil {
		if a.Orden == "" {
			avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "«actualiza» no tiene orden"})
		}
		for _, x := range []struct{ campo, expr string }{{"productos", a.Productos}, {"tramos", a.Tramos}, {"desde", a.Desde}, {"hasta", a.Hasta}, {"precio", a.Precio}} {
			if x.expr == "" {
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: "«actualiza» no dice «" + x.campo + "»"})
			} else if _, err := jmespath.Compile(x.expr); err != nil {
				avisos = append(avisos, Aviso{Nivel: NivelError, Ruta: e.Ruta, Texto: fmt.Sprintf("«actualiza.%s»: «%s» no es una expresión válida", x.campo, x.expr)})
			}
		}
	}
	return avisos
}

func claves[T any](m map[string]T) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// -----------------------------------------------------------------------------
// RECETAS Y PIEZAS
// -----------------------------------------------------------------------------

type validador struct {
	n         *Nube
	ruta      string
	cab       *Cabecera
	fichero   func(string) ([]byte, error)
	patrones  map[string]bool
	programas []string
	avisos    []Aviso
	vistos    map[string]bool // ficheros ya revisados
}

func (n *Nube) validador(ruta string, op OpcionesValidar, cab *Cabecera, fichero func(string) ([]byte, error)) *validador {
	v := &validador{n: n, ruta: ruta, cab: cab, fichero: fichero, patrones: map[string]bool{}, vistos: map[string]bool{}}
	for _, p := range op.Patrones {
		v.patrones[p] = true
	}
	for p := range cab.Patrones {
		v.patrones[p] = true
	}
	v.programas = cab.Programas
	if len(v.programas) == 0 {
		v.programas = []string{n.Proveedor.Programa}
	}
	return v
}

func (v *validador) error(linea int, texto string) {
	v.avisos = append(v.avisos, Aviso{Nivel: NivelError, Ruta: v.ruta, Linea: linea, Texto: texto})
}

func (v *validador) aviso(linea int, texto string) {
	v.avisos = append(v.avisos, Aviso{Nivel: NivelAviso, Ruta: v.ruta, Linea: linea, Texto: texto})
}

// servicios revisa que los servicios que dice una receta o una pieza sean del
// proveedor, y avisa si no se le conoce ninguno: no saldría en ningún
// servicio de las listas. Un proveedor que no declara servicios no pide nada.
func (v *validador) servicios(sobre string) {
	if len(v.n.Proveedor.Servicios) == 0 {
		return
	}
	for _, s := range v.cab.Servicios {
		if _, ok := v.n.Servicio(s); !ok {
			v.error(1, fmt.Sprintf("el servicio «%s» no existe; los servicios son %s", s, strings.Join(v.n.nombresDeServicios(), ", ")))
		}
	}
	if len(v.n.ServiciosDe(v.cab, sobre)) == 0 {
		v.aviso(1, "no dice qué servicios usa (servicios: ["+v.n.Proveedor.Servicios[0].Nombre+", …]): no saldrá en ninguno")
	}
}

// Anchos de un esquema: hasta el primero cabe en la ficha de una terminal de
// 80 columnas; más allá del segundo no cabe ni al leer la receta.
const (
	anchoEsquemaFicha = 44
	anchoEsquemaMax   = 72
)

// esquema revisa el dibujo de una receta: que quepa, y que lo tenga si
// monta algo. Una receta que solo calcula no tiene nada que dibujar.
func (v *validador) esquema() {
	monta := false
	for _, p := range v.cab.Pasos {
		monta = monta || p.Calcula == nil
	}
	if strings.TrimSpace(v.cab.Esquema) == "" {
		// MOTIVO -> Lo didáctico (servicios, esquema, descripciones) solo se
		// pide en un proveedor que lo cuida: el que declara sus servicios.
		if monta && len(v.n.Proveedor.Servicios) > 0 {
			v.aviso(1, "no tiene «esquema»: el dibujo de lo que monta, para su ficha")
		}
		return
	}
	mayor := 0
	for _, l := range strings.Split(v.cab.Esquema, "\n") {
		mayor = max(mayor, utf8.RuneCountInString(strings.TrimRight(l, " ")))
	}
	switch {
	case mayor > anchoEsquemaMax:
		v.error(1, fmt.Sprintf("el esquema tiene %d columnas y caben %d", mayor, anchoEsquemaMax))
	case mayor > anchoEsquemaFicha:
		v.aviso(1, fmt.Sprintf("el esquema tiene %d columnas: en la ficha de una terminal de 80 caben %d", mayor, anchoEsquemaFicha))
	}
}

func (v *validador) resultado() []Aviso {
	sort.SliceStable(v.avisos, func(i, j int) bool { return v.avisos[i].Linea < v.avisos[j].Linea })
	return v.avisos
}

func (v *validador) valor(nombre string) (Valor, bool) {
	val, ok := v.cab.Valores.Mapa[nombre]
	return val, ok
}

func (v *validador) esValorDeTipo(nombre, tipo string) bool {
	val, ok := v.valor(nombre)
	return ok && val.Tipo == tipo
}

// ambito es lo que se puede sustituir en un sitio.
type ambito struct {
	nombres   map[string]bool
	repite    bool
	escenario bool
}

func (a ambito) con(nombres ...string) ambito {
	b := ambito{nombres: map[string]bool{}, repite: a.repite, escenario: a.escenario}
	for k := range a.nombres {
		b.nombres[k] = true
	}
	for _, n := range nombres {
		b.nombres[n] = true
	}
	return b
}

func (v *validador) cabecera() {
	base := ambito{nombres: map[string]bool{}}
	for _, k := range v.cab.Valores.Claves {
		base.nombres[k] = true
	}

	for _, k := range v.cab.Valores.Claves {
		val := v.cab.Valores.Mapa[k]
		donde := "valor «" + k + "»"
		if val.Tipo != "" && !slices.Contains(TiposDeValor, val.Tipo) {
			v.error(val.Linea, fmt.Sprintf("%s: el tipo «%s» no existe; los tipos son %s", donde, val.Tipo, strings.Join(TiposDeValor, ", ")))
		}
		if bool(val.Crea) && val.Tipo != "carpeta" {
			v.error(val.Linea, donde+": «crea» solo vale en un valor de tipo carpeta")
		}
		if val.DentroDe != "" && !v.esValorDeTipo(val.DentroDe, "cidr") {
			v.error(val.Linea, fmt.Sprintf("%s: «dentro_de: %s» tiene que ser un valor de tipo cidr", donde, val.DentroDe))
		}
		for _, s := range listaDe(val.SinSolape) {
			if !v.esValorDeTipo(s, "cidr") {
				v.error(val.Linea, fmt.Sprintf("%s: «sin_solape: %s» tiene que ser un valor de tipo cidr", donde, s))
			}
		}
		if val.Cuando != "" && !v.esCondicion(val.Cuando) {
			v.error(val.Linea, fmt.Sprintf("%s: «cuando: %s» tiene que ser un valor de tipo si_no", donde, val.Cuando))
		}
		if val.De.Hay && !val.De.EsLista && !v.n.HayOrigenDeOpciones(val.De.Texto) {
			v.error(val.Linea, fmt.Sprintf("%s: «de: %s» no es una lista ni un tipo de recurso", donde, val.De.Texto))
		}
		for _, t := range textosDe(val.Defecto) {
			v.textos(donde, val.Linea, base, t)
			// MOTIVO -> La ip se pregunta al lanzar la orden; en un defecto
			// quedaría escrita tal cual.
			if ms, err := Marcas(t); err == nil && slices.ContainsFunc(ms, func(m Marca) bool { return m.Clase == "" && m.Nombre == "mi_ip" }) {
				v.error(val.Linea, donde+": «{mi_ip}» no vale en un valor por defecto; ponlo en la orden")
			}
		}
	}

	for _, k := range v.cab.Variantes.Claves {
		va := v.cab.Variantes.Mapa[k]
		for _, vk := range va.Valores.Claves {
			if _, ok := v.valor(vk); !ok {
				texto := fmt.Sprintf("variante «%s»: «%s» no es un valor de la receta", k, vk)
				if va.Ruta != "" {
					v.avisos = append(v.avisos, Aviso{Nivel: NivelError, Ruta: va.Ruta, Linea: va.Linea, Texto: texto})
				} else {
					v.error(va.Linea, texto)
				}
			}
			for _, t := range textosDe(va.Valores.Mapa[vk]) {
				v.textos("variante «"+k+"»", va.Linea, base, t)
			}
		}
	}
	for _, k := range v.cab.Etiquetas.Claves {
		v.textos("etiqueta «"+k+"»", 0, base, v.cab.Etiquetas.Mapa[k])
	}

	guardados := map[string]bool{}
	ids := map[string]bool{}
	for i := range v.cab.Pasos {
		p := &v.cab.Pasos[i]
		for _, g := range v.paso(p, base, guardados, ids) {
			guardados[g] = true
		}
	}

	todo := base.con(claves(guardados)...)
	for _, c := range v.cab.Comprobaciones {
		v.comprobacion(c, todo)
	}
}

// paso valida un paso y devuelve lo que guarda para los siguientes.
func (v *validador) paso(p *Paso, base ambito, guardados, ids map[string]bool) []string {
	donde := "paso «" + p.ID + "»"
	switch {
	case p.ID == "":
		v.error(p.Linea, "hay un paso sin id")
	case ids[p.ID]:
		v.error(p.Linea, donde+": hay otro paso con ese id")
	}
	ids[p.ID] = true
	// GUARD -> El título se enseña tal cual: unas llaves ahí saldrían en pantalla.
	if ms, err := Marcas(p.Titulo); err == nil && len(ms) > 0 {
		v.aviso(p.Linea, fmt.Sprintf("%s: el título no se sustituye: «{%s}» saldría tal cual", donde, ms[0].Texto))
	}

	hace := 0
	for _, s := range []bool{p.Orden != "", p.Usa != "", p.Calcula != nil, p.Manual != ""} {
		if s {
			hace++
		}
	}
	switch {
	case hace == 0 && p.Espera == nil:
		v.error(p.Linea, donde+": no tiene orden, ni usa, ni calcula, ni manual, ni espera")
	case hace > 1:
		v.error(p.Linea, donde+": tiene más de una de orden, usa, calcula y manual; es una sola")
	case p.Manual != "" && (p.Repite != "" || p.Espera != nil || p.Existe != ""):
		v.error(p.Linea, donde+": un paso a mano solo lleva su texto, su «sugiere», su «cuando» y su «explica»")
	}
	if p.Sugiere != "" && p.Manual == "" {
		v.error(p.Linea, donde+": «sugiere» solo va en un paso a mano: es la orden que se enseña para copiarla")
	}
	v.cuando(donde, p.Linea, p.Cuando)
	v.region(donde, p.Linea, p.Region)

	antes := base.con(claves(guardados)...)
	if p.Repite != "" {
		if !v.esValorDeTipo(p.Repite, "lista") && !guardados[p.Repite] {
			v.error(p.Linea, fmt.Sprintf("%s: «repite: %s» tiene que ser un valor de tipo lista o algo guardado antes", donde, p.Repite))
		}
		antes.repite = true
	}

	var propios []string
	if p.Existe != "" {
		v.textos(donde, p.Linea, antes, p.Existe)
		v.programa(donde, p.Linea, p.Existe)
	}
	v.expresiones(donde, p.Linea, antes, p.GuardaSiExiste)
	propios = append(propios, p.GuardaSiExiste.Claves...)
	if p.Usa == "" {
		v.expresiones(donde, p.Linea, antes, p.Guarda)
	}
	if p.Orden != "" {
		v.textos(donde, p.Linea, antes, p.Orden)
		v.programa(donde, p.Linea, p.Orden)
	}
	if p.Manual != "" {
		v.textos(donde, p.Linea, antes, p.Manual)
		if p.Sugiere != "" {
			v.textos(donde, p.Linea, antes, p.Sugiere)
		}
	}
	for _, c := range p.Opciones.Claves {
		for _, x := range CuandoDeOpcion(c) {
			if !v.esCondicion(x) {
				v.error(p.Linea, fmt.Sprintf("%s: «opciones» de «%s»: tiene que ser un valor de tipo si_no", donde, x))
			}
		}
		v.textos(donde, p.Linea, antes, p.Opciones.Mapa[c])
	}
	for _, k := range p.Etiquetas.Claves {
		v.textos(donde, p.Linea, antes, p.Etiquetas.Mapa[k])
	}
	if p.Entrada != "" {
		v.textos(donde, p.Linea, antes, p.Entrada)
		v.programa(donde, p.Linea, p.Entrada)
		if p.Orden == "" {
			v.error(p.Linea, donde+": «entrada» va a una «orden» y este paso no tiene")
		}
	}
	if len(p.Opciones.Claves) > 0 && p.Orden == "" {
		v.error(p.Linea, donde+": «opciones» se añaden a una «orden» y este paso no tiene")
	}
	propios = append(propios, p.Guarda.Claves...)
	despues := antes.con(propios...)
	if p.Espera != nil {
		v.textos(donde, p.Espera.Linea, despues, p.Espera.Orden)
		v.programa(donde, p.Espera.Linea, p.Espera.Orden)
		if !p.Espera.EsWait && p.Espera.Hasta == "" {
			v.error(p.Espera.Linea, donde+": la espera pregunta pero no dice «hasta» qué respuesta")
		}
		v.expresiones(donde, p.Espera.Linea, despues, p.Espera.Guarda)
		v.textos(donde, p.Espera.Linea, despues, p.Espera.Hasta)
		v.textos(donde, p.Espera.Linea, despues, p.Espera.FallaSi)
		if p.Espera.Extrae != "" {
			v.expresion(donde, p.Espera.Linea, despues, p.Espera.Extrae)
		}
		if p.Espera.Dice != "" {
			v.expresion(donde, p.Espera.Linea, despues, p.Espera.Dice)
		}
		propios = append(propios, p.Espera.Guarda.Claves...)
		despues = despues.con(p.Espera.Guarda.Claves...)
	}
	switch {
	case p.Deshace.No():
	case len(p.Deshace) > 0:
		for i, d := range p.Deshace {
			v.textos(donde, p.Linea, despues, d)
			v.programa(donde, p.Linea, d)
			if pr := p.DeshacePreguntas[i]; pr != nil {
				v.expresion(donde, pr.Linea, despues, pr.Extrae)
				v.textos(donde, pr.Linea, despues, pr.Hasta)
			}
		}
	case p.Orden != "":
		v.aviso(p.Linea, donde+": no dice cómo se deshace; si no hay nada que deshacer, pon «deshace: \"no\"»")
	}
	if g := p.GuardaEnFichero; g != nil {
		v.textos(donde, p.Linea, antes, g.Ruta)
		if g.Ruta == "" || g.Extrae == "" {
			v.error(p.Linea, donde+": «guarda_en_fichero» necesita «ruta» y «extrae»")
		} else {
			v.expresion(donde, p.Linea, antes, g.Extrae)
		}
		if p.Orden == "" {
			v.error(p.Linea, donde+": «guarda_en_fichero» solo vale con «orden»")
		}
	}
	if p.Consola != "" {
		if _, ok := v.n.BuscarRecurso(p.Consola); !ok {
			v.error(p.Linea, fmt.Sprintf("%s: «consola: %s» no es un tipo de recurso", donde, p.Consola))
		}
	}
	for _, codigo := range claves(p.SiFalla) {
		if a := p.SiFalla[codigo]; a.Cambia != "" {
			if _, ok := v.valor(a.Cambia); !ok {
				v.error(p.Linea, fmt.Sprintf("%s: «si_falla» cambia «%s», que no es un valor", donde, a.Cambia))
			}
		}
	}
	if p.Usa != "" {
		// Con «guarda», a la receta solo le llega lo renombrado.
		deLaPieza := v.usa(donde, p.Linea, p.Usa, p.Con, antes)
		if len(p.Guarda.Claves) == 0 {
			propios = append(propios, deLaPieza...)
		}
		for _, k := range p.Guarda.Claves {
			if deLaPieza != nil && !slices.Contains(deLaPieza, p.Guarda.Mapa[k]) {
				v.error(p.Linea, fmt.Sprintf("%s: la pieza «%s» no guarda «%s»", donde, p.Usa, p.Guarda.Mapa[k]))
			}
		}
	}
	if p.Calcula != nil {
		v.calcula(donde, p.Linea, p.Calcula, antes)
	}
	return propios
}

// usa valida la llamada a una pieza y devuelve lo que la pieza guarda.
func (v *validador) usa(donde string, linea int, ref string, con Ordenado[Dato], a ambito) []string {
	e, ok := v.n.BuscarPieza(ref)
	if !ok {
		v.error(linea, fmt.Sprintf("%s: no hay ninguna pieza «%s»", donde, ref))
		return nil
	}
	pz := e.Valor
	// GUARD -> El motor repite el paso de la receta, no los de dentro de una pieza.
	for _, sp := range pz.Pasos {
		if sp.Repite != "" {
			v.error(linea, fmt.Sprintf("%s: la pieza «%s» repite un paso; desde una receta, pon el «repite» en el paso que la usa", donde, e.Nombre))
			break
		}
	}
	for _, k := range con.Claves {
		if _, ok := pz.Valores.Mapa[k]; !ok {
			v.error(linea, fmt.Sprintf("%s: la pieza «%s» no tiene ningún valor «%s»", donde, e.Nombre, k))
		}
		for _, t := range textosDe(con.Mapa[k]) {
			v.textos(donde, linea, a, t)
		}
	}
	for _, k := range pz.Valores.Claves {
		// Uno con «cuando» solo hace falta si se pregunta (la ip fija, con ip_fija a sí).
		if _, dado := con.Mapa[k]; !dado && !pz.Valores.Mapa[k].Defecto.Hay && pz.Valores.Mapa[k].Cuando == "" {
			v.error(linea, fmt.Sprintf("%s: la pieza «%s» necesita «%s» y el paso no se lo da", donde, e.Nombre, k))
		}
	}
	var guarda []string
	for _, pp := range pz.Pasos {
		guarda = append(guarda, pp.GuardaSiExiste.Claves...)
		guarda = append(guarda, pp.Guarda.Claves...)
		if pp.Espera != nil {
			guarda = append(guarda, pp.Espera.Guarda.Claves...)
		}
	}
	return guarda
}

func (v *validador) calcula(donde string, linea int, c *Calcula, a ambito) {
	e, ok := v.n.BuscarTarifa(c.Tarifa)
	if !ok {
		v.error(linea, fmt.Sprintf("%s: no hay ninguna tarifa «%s»", donde, c.Tarifa))
	}
	v.textos(donde, linea, a, c.Escenarios)
	v.textos(donde, linea, a, c.CuentaPorGrupo)
	dentro := a.con()
	dentro.escenario = true
	for _, l := range c.Lineas {
		for _, c := range listaDe(l.Cuando) {
			if !v.esCondicion(c) {
				v.error(linea, fmt.Sprintf("%s: «cuando: %s» tiene que ser un valor de tipo si_no", donde, c))
			}
		}
		for _, t := range []string{l.Grupo, l.Region, l.Concepto, l.Cantidad} {
			v.textos(donde, linea, dentro, t)
		}
		if ok && !strings.Contains(l.Concepto, "{") {
			if _, hay := e.Valor.Conceptos[l.Concepto]; !hay {
				v.error(linea, fmt.Sprintf("%s: la tarifa «%s» no tiene el concepto «%s»", donde, e.Nombre, l.Concepto))
			}
		}
	}
}

func (v *validador) comprobacion(c Comprobacion, a ambito) {
	donde := "comprobación «" + c.Titulo + "»"
	n := 0
	for _, s := range []bool{c.Orden != "", c.Manual != "", c.Usa != "", c.Total != nil} {
		if s {
			n++
		}
	}
	switch {
	case n == 0:
		v.error(c.Linea, donde+": no tiene orden, ni manual, ni usa, ni total")
	case n > 1:
		v.error(c.Linea, donde+": tiene más de una de orden, manual, usa y total; es una sola")
	}
	v.cuando(donde, c.Linea, c.Cuando)
	if c.Pista != "" {
		v.textos(donde, c.Linea, a, c.Pista)
	}
	if _, ok := v.cab.Variantes.Mapa[c.Variante]; c.Variante != "" && !ok {
		v.error(c.Linea, fmt.Sprintf("%s: la receta no tiene ninguna variante «%s»", donde, c.Variante))
	}
	if c.Total != nil {
		v.textos(donde, c.Linea, a, c.Total.Grupo)
		v.textos(donde, c.Linea, a, c.Total.Escenario)
		if _, esNumero := c.Es.(float64); !esNumero {
			if _, esEntero := c.Es.(int); !esEntero {
				v.error(c.Linea, donde+": un «total» se compara con un número en «es»")
			}
		}
	}
	v.region(donde, c.Linea, c.Region)
	if c.Orden != "" {
		v.textos(donde, c.Linea, a, c.Orden)
		v.programa(donde, c.Linea, c.Orden)
	}
	v.textos(donde, c.Linea, a, c.Contiene)
	if c.Extrae != "" {
		v.expresion(donde, c.Linea, a, c.Extrae)
	}
	if c.Usa != "" {
		v.usa(donde, c.Linea, c.Usa, c.Con, a)
	}
}

// region valida la región de un paso: un valor de tipo region o una región
// que el proveedor conoce.
func (v *validador) region(donde string, linea int, region string) {
	if region == "" {
		return
	}
	if strings.Contains(region, "{") {
		ms, err := Marcas(region)
		if err != nil {
			v.error(linea, donde+": "+err.Error())
			return
		}
		for _, m := range ms {
			if m.Clase != "" || !v.esValorDeTipo(m.Nombre, "region") {
				v.error(linea, fmt.Sprintf("%s: «%s» no es un valor de tipo region", donde, m.Texto))
			}
		}
		return
	}
	if rs := v.n.Proveedor.Regiones; len(rs) > 0 && !slices.Contains(rs, region) {
		v.error(linea, fmt.Sprintf("%s: «%s» no es una región de %s", donde, region, v.n.Proveedor.Proveedor))
	}
}

// programa comprueba que la orden empieza por un programa declarado.
func (v *validador) programa(donde string, linea int, orden string) {
	campos := strings.Fields(orden)
	if len(campos) == 0 || strings.Contains(campos[0], "{") {
		return
	}
	if !slices.Contains(v.programas, campos[0]) {
		v.error(linea, fmt.Sprintf("%s: usa «%s» y la receta no lo declara en «programas»", donde, campos[0]))
	}
}

// textos comprueba las sustituciones de un texto.
func (v *validador) textos(donde string, linea int, a ambito, texto string) {
	ms, err := Marcas(texto)
	if err != nil {
		v.error(linea, donde+": "+err.Error())
		return
	}
	v.marcas(donde, linea, a, ms)
}

// marcas comprueba que cada sustitución se pueda hacer en ese sitio.
func (v *validador) marcas(donde string, linea int, a ambito, ms []Marca) {
	for _, m := range ms {
		switch m.Clase {
		case "patron":
			if !v.patrones[m.Nombre] {
				v.error(linea, fmt.Sprintf("%s: no hay ningún patrón «%s» en el perfil ni en la receta", donde, m.Nombre))
			}
		case "etiquetas":
			if m.Papel != "" && !a.nombres[m.Papel] {
				v.error(linea, fmt.Sprintf("%s: «{%s}» toma el nombre de «%s», que no es un valor ni algo guardado antes", donde, m.Texto, m.Papel))
			}
		case "fichero", "fichero64":
			v.ficheroUsado(donde, linea, a, m.Nombre)
		case "":
			switch {
			case m.Nombre == "perfil" && m.Campo != "":
			case m.Nombre == "elemento":
				if !a.repite {
					v.error(linea, fmt.Sprintf("%s: «{%s}» solo vale en un paso con «repite»", donde, m.Texto))
				}
			case m.Nombre == "escenario":
				if !a.escenario {
					v.error(linea, fmt.Sprintf("%s: «{escenario}» solo vale en las líneas de un cálculo", donde))
				}
			case slices.Contains(propias, m.Nombre):
			case a.nombres[m.Nombre]:
			default:
				v.error(linea, fmt.Sprintf("%s: «{%s}» no es un valor ni algo guardado antes", donde, m.Texto))
			}
		default:
			v.error(linea, fmt.Sprintf("%s: «{%s}» no es una sustitución que nubeiro conozca", donde, m.Texto))
		}
	}
}

// expresiones revisa las expresiones de un «guarda».
func (v *validador) expresiones(donde string, linea int, a ambito, g Ordenado[string]) {
	for _, k := range g.Claves {
		v.expresion(donde, linea, a, g.Mapa[k])
	}
}

// expresion revisa una expresión de JMESPath: que compile y que lo que lleva
// entre llaves («{subred_id}») se sepa en ese sitio.
func (v *validador) expresion(donde string, linea int, a ambito, x string) {
	v.marcas(donde, linea, a, MarcasLaxas(x))
	// MOTIVO -> «0» vale como texto entre comillas y como literal entre acentos graves.
	limpia, _ := ReemplazarLaxas(x, func(Marca) (string, error) { return "0", nil })
	if _, err := jmespath.Compile(limpia); err != nil {
		v.error(linea, fmt.Sprintf("%s: «%s» no es una expresión válida", donde, x))
	}
}

// ficheroUsado comprueba que el fichero existe y revisa sus sustituciones.
func (v *validador) ficheroUsado(donde string, linea int, a ambito, nombre string) {
	datos, err := v.fichero(nombre)
	if err != nil {
		v.error(linea, fmt.Sprintf("%s: no hay ningún fichero «%s» junto a la receta", donde, nombre))
		return
	}
	if v.vistos[nombre] {
		return
	}
	v.vistos[nombre] = true
	donde += ", fichero «" + nombre + "»"
	var ms []Marca
	for _, m := range MarcasLaxas(string(datos)) {
		// GUARD -> Un fichero no es una línea de órdenes: ni otra ruta ni
		// etiquetas tienen sentido dentro; otro fichero, solo en base64.
		if m.Clase == "fichero" || m.Clase == "etiquetas" {
			v.error(linea, fmt.Sprintf("%s: dentro de un fichero solo vale «{fichero64:…}», no «{%s}»", donde, m.Texto))
			continue
		}
		ms = append(ms, m)
	}
	v.marcas(donde, linea, a, ms)
}

func listaDe(d Dato) []string {
	if d.EsLista {
		return d.Lista
	}
	if d.Texto != "" {
		return []string{d.Texto}
	}
	return nil
}

func textosDe(d Dato) []string { return listaDe(d) }

// esCondicion dice si un «cuando» nombra un valor sí/no (con «no » delante o sin él).
// cuando revisa que cada sí/no de un cuando sea un valor de tipo si_no.
func (v *validador) cuando(donde string, linea int, c Cuando) {
	for _, x := range c {
		if !v.esCondicion(x) {
			v.error(linea, fmt.Sprintf("%s: «cuando: %s» tiene que ser un valor de tipo si_no", donde, x))
		}
	}
}

func (v *validador) esCondicion(cuando string) bool {
	valor, _ := Condicion(cuando)
	return v.esValorDeTipo(valor, "si_no")
}
