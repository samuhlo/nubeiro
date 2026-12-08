package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] RECETAS EN MODO PLANO
// nubeiro recetas · receta <nombre> · seguir <n> · limpiar <n> · ejecuciones
// =============================================================================

// opcionesEjecutar son las opciones comunes de receta y seguir.
type opcionesEjecutar struct {
	variante, contexto, region, confirmar string
	hoja                                  string // fichero con valores, antes de los --valor
	hasta                                 string // id del paso tras el que para
	valores                               []string
	si, ordenes, explica, enSeco, json    bool
	informe                               bool
}

func (o *opcionesEjecutar) flags(fs *flag.FlagSet) {
	fs.StringVar(&o.variante, "variante", "", "variante")
	fs.StringVar(&o.contexto, "contexto", "", "contexto")
	fs.StringVar(&o.region, "region", "", "región")
	fs.StringVar(&o.confirmar, "confirmar", "", "confirmación escrita")
	fs.StringVar(&o.hoja, "hoja", "", "hoja de valores")
	fs.StringVar(&o.hasta, "hasta", "", "para tras ese paso")
	fs.Func("valor", "clave=dato", func(s string) error { o.valores = append(o.valores, s); return nil })
	fs.BoolVar(&o.si, "si", false, "sin preguntar")
	fs.BoolVar(&o.ordenes, "ordenes", false, "enseña las órdenes")
	fs.BoolVar(&o.explica, "explica", false, "enseña el porqué")
	fs.BoolVar(&o.enSeco, "en-seco", false, "no lanza nada")
	fs.BoolVar(&o.json, "json", false, "una línea json por evento")
	fs.BoolVar(&o.informe, "informe", false, "escribe informe.md en la ejecución")
}

// -----------------------------------------------------------------------------
// RECETAS
// -----------------------------------------------------------------------------

// recetas lista las recetas agrupadas: por tema (lo de siempre), por módulo
// o por servicio. Cada receta sale una vez; por servicio, bajo el primero de
// los suyos.
//
//	nubeiro recetas [--por tema|modulo|servicio]
func (a *app) recetas(args []string) int {
	fs := flag.NewFlagSet("recetas", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	pedido := fs.String("por", "tema", "tema, modulo o servicio")
	comoJSON := fs.Bool("json", false, "una línea json por receta")
	sueltos, err := leerOpciones(fs, args)
	por, vale := hogar.LeerRecetasPor(*pedido)
	if err != nil || len(sueltos) != 0 || !vale {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro recetas [--por tema|modulo|servicio] [--json]")
	}
	cat := a.catalogo()
	type fila struct {
		grupo, nombre, titulo, servicios, variantes, origen, fuente string
		orden, posicion                                             int
		json                                                        map[string]any
	}
	var filas []fila
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		temas := n.Proveedor.Grupos
		for nombre, e := range n.Recetas {
			r := e.Valor
			// Lo que solo calcula es de la calculadora («nubeiro coste»).
			if ejecucion.SoloCalcula(r) {
				continue
			}
			servicios := n.ServiciosDe(&r.Cabecera, "")
			f := fila{nombre: nombre, titulo: r.Titulo, servicios: strings.Join(n.TitulosDeServicios(servicios), " · "),
				variantes: contar(len(r.Variantes.Claves), "variante", "variantes"), origen: r.Origen, fuente: e.Fuente, orden: r.Orden}
			if e.Borrador {
				f.fuente = "borrador"
			}
			// posicion ordena los grupos: los temas y los servicios, como
			// los lista el proveedor; lo que no dice el suyo, al final.
			switch por {
			case "módulo":
				f.grupo = moduloDe(r.Origen)
				if f.grupo == "" {
					f.grupo, f.posicion = "sin módulo", 1
				}
			case "servicio":
				f.grupo, f.posicion = "sin servicio", len(n.Proveedor.Servicios)
				if len(servicios) > 0 {
					f.grupo = n.TitulosDeServicios(servicios[:1])[0]
					f.posicion = slices.IndexFunc(n.Proveedor.Servicios, func(s archivo.Servicio) bool { return s.Nombre == servicios[0] })
				}
			default:
				f.grupo, f.posicion = r.Grupo, len(temas)
				if f.grupo == "" {
					f.grupo = "sin grupo"
				}
				if i := slices.Index(temas, f.grupo); i >= 0 {
					f.posicion = i
				}
			}
			if *comoJSON {
				f.json = recetaJSON(n, nombre, e)
			}
			filas = append(filas, f)
		}
	}
	sort.Slice(filas, func(i, j int) bool {
		if filas[i].posicion != filas[j].posicion {
			return filas[i].posicion < filas[j].posicion
		}
		if filas[i].grupo != filas[j].grupo {
			return filas[i].grupo < filas[j].grupo
		}
		return archivo.AntesEnSuGrupo(filas[i].orden, filas[i].nombre, filas[j].orden, filas[j].nombre)
	})
	if *comoJSON {
		for _, f := range filas {
			a.escribirJSON(f.json)
		}
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · recetas")
	if len(filas) == 0 {
		fmt.Fprintln(a.sal, "  ninguna")
		return 0
	}
	var anchos [5]int
	for _, f := range filas {
		for i, c := range []string{f.nombre, f.titulo, f.servicios, f.variantes, f.origen} {
			anchos[i] = max(anchos[i], utf8.RuneCountInString(c))
		}
	}
	grupo := ""
	for _, f := range filas {
		if f.grupo != grupo {
			grupo = f.grupo
			fmt.Fprintln(a.sal, "  "+grupo)
		}
		var b strings.Builder
		b.WriteString("  ")
		for i, c := range []string{f.nombre, f.titulo, f.servicios, f.variantes, f.origen} {
			b.WriteString(c + strings.Repeat(" ", anchos[i]-utf8.RuneCountInString(c)+3))
		}
		b.WriteString("[" + f.fuente + "]")
		fmt.Fprintln(a.sal, b.String())
	}
	return 0
}

// recetaJSON es una receta en la lista con --json: lo que hace falta para
// elegirla sin abrirla.
func recetaJSON(n *archivo.Nube, nombre string, e archivo.Entrada[archivo.Receta]) map[string]any {
	r := e.Valor
	variantes := []map[string]string{}
	for _, k := range r.Variantes.Claves {
		variantes = append(variantes, map[string]string{"nombre": k, "describe": r.Variantes.Mapa[k].Describe})
	}
	servicios := n.TitulosDeServicios(n.ServiciosDe(&r.Cabecera, ""))
	if servicios == nil {
		servicios = []string{}
	}
	m := map[string]any{"tipo": "receta", "nombre": nombre, "titulo": r.Titulo, "grupo": r.Grupo, "modulo": moduloDe(r.Origen),
		"origen": r.Origen, "fuente": e.Fuente, "servicios": servicios, "variantes": variantes}
	if d := strings.Join(strings.Fields(r.Describe), " "); d != "" {
		m["describe"] = d
	}
	if e.Borrador {
		m["borrador"] = true
	}
	return m
}

// buscarReceta busca una receta por nombre en todas las nubes.
func buscarReceta(cat *archivo.Catalogo, nombre string) (*archivo.Nube, archivo.Entrada[archivo.Receta], bool) {
	for _, prov := range cat.Nombres() {
		if e, ok := cat.Nubes[prov].Ejecutable(nombre); ok {
			return cat.Nubes[prov], e, true
		}
	}
	return nil, archivo.Entrada[archivo.Receta]{}, false
}

// -----------------------------------------------------------------------------
// CONTEXTO DE TRABAJO
// -----------------------------------------------------------------------------

// trabajo es dónde va a caer una ejecución.
type trabajo struct {
	c       contexto.Contexto
	s       contexto.Sesion
	p       archivo.Proveedor
	calculo bool // solo calcula: la nube da igual
}

// linea es la línea de cabecera de una ejecución.
func (t trabajo) linea() string {
	if t.calculo {
		return "cálculo"
	}
	return contexto.Linea(t.c, t.s)
}

// contextoDeTrabajo elige el contexto (el forzado o el actual), mira que sea
// de esa nube y que esté conectado. Lo pinta si falla.
func (a *app) contextoDeTrabajo(h *hogar.Hogar, p archivo.Proveedor, forzado, region string) (trabajo, int) {
	return a.contextoDeTrabajoSi(h, p, forzado, region, true)
}

// contextoDeTrabajoSi es contextoDeTrabajo; sin exigir sesión, un contexto
// sin conectar también vale (para enseñar lo que se haría).
func (a *app) contextoDeTrabajoSi(h *hogar.Hogar, p archivo.Proveedor, forzado, region string, exigirSesion bool) (trabajo, int) {
	t, err := a.buscarTrabajo(h, p, forzado, region, exigirSesion)
	if err != nil {
		return t, a.informar(err)
	}
	return t, 0
}

// buscarTrabajo es contextoDeTrabajoSi sin pintar nada.
func (a *app) buscarTrabajo(h *hogar.Hogar, p archivo.Proveedor, forzado, region string, exigirSesion bool) (trabajo, error) {
	var t trabajo
	provs, err := a.proveedores()
	if err != nil {
		return t, &errorOrden{1, "CATALOGO_ROTO", []string{"reason", err.Error()}}
	}
	arch, err := contexto.LeerArchivo(h.Rutas.ArchivoContextos())
	if err != nil {
		return t, &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	ctx := context.Background()
	cs, err := contexto.Listar(ctx, a.lanzador, provs, arch, h.Perfil.Region)
	if err != nil {
		return t, &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	c, ok := arch.ElActual(cs, forzado)
	if !ok {
		return t, &errorOrden{1, "CONTEXTO_NO_EXISTE", []string{"contexto", forzado, "reason", "no hay ningún contexto «" + forzado + "»; mira «nubeiro contexto»"}}
	}
	if c.Proveedor != p.Proveedor {
		return t, &errorOrden{1, "CONTEXTO_DE_OTRA_NUBE", []string{"contexto", c.Nombre, "reason", "es de " + c.Proveedor + " y la receta de " + p.Proveedor}}
	}
	if region != "" {
		c.Region = region
	}
	s := contexto.MirarSesion(ctx, a.lanzador, p, c, a.ahora())
	if s.Estado != contexto.Conectado && exigirSesion {
		return t, sinSesion(c, s)
	}
	return trabajo{c: c, s: s, p: p}, nil
}

// sinSesion es el fallo de un contexto en el que no se puede trabajar. Un
// emulador no se conecta: se arranca, y eso es lo que arregla sus tres casos.
func sinSesion(c contexto.Contexto, s contexto.Sesion) *errorOrden {
	const arrancar = "«nubeiro emulador arrancar»"
	switch {
	case s.Emulador && s.Estado == contexto.Parado:
		return &errorOrden{1, "EMULADOR_PARADO", []string{"contexto", c.Nombre, "reason", s.Texto() + " · arráncalo con " + arrancar}}
	case s.Emulador && s.Estado == contexto.SinConectar:
		return &errorOrden{1, "EMULADOR_SIN_PERFIL", []string{"contexto", c.Nombre, "reason", s.Texto() + " · ponlo al día con " + arrancar}}
	case s.Emulador && s.Estado == contexto.SinEndpoint:
		return &errorOrden{1, "EMULADOR_SIN_PERFIL", []string{"contexto", c.Nombre, "reason", s.Motivo + " · rehazlo con " + arrancar}}
	}
	return &errorOrden{1, "SIN_SESION", []string{"contexto", c.Nombre, "reason", s.Texto() + " · conéctate con «nubeiro conectar " + c.Nombre + "»"}}
}

// noLanza son los programas que no se lanzan en el contexto del trabajo.
func (t trabajo) noLanza() map[string]string {
	return t.p.Contextos.Clases[t.c.Clase].NoLanza
}

// motor monta el motor de ejecución para un trabajo.
func (a *app) motor(n *archivo.Nube, t trabajo, avisar func(ejecucion.Evento)) *ejecucion.Motor {
	reconectar, _ := a.reconectador(t.c.Nombre)
	dir := a.rutas.Ejecuciones
	if t.calculo {
		// MOTIVO -> Un cálculo no es una ejecución: no crea nada, no se sigue
		// ni se limpia. El motor trabaja en una carpeta aparte que se vacía
		// en cada cálculo, y la lista de ejecuciones no lo ve.
		dir = filepath.Join(a.rutas.Calculos(), ".trabajo")
		os.RemoveAll(dir)
	}
	return &ejecucion.Motor{
		Nube: n, Lanzador: a.lanzador,
		Contexto:   ejecucion.Contexto{Nombre: t.c.Nombre, Perfil: t.c.Perfil, Region: t.c.Region, Cuenta: t.s.Cuenta},
		Dir:        dir,
		Ahora:      a.ahora,
		Dormir:     a.dormir,
		Hay:        a.hay,
		Avisar:     avisar,
		Encargo:    a.encargos().Abierto(),
		Reconectar: reconectar,
		NoLanza:    t.noLanza(),
		MiIP: func() (string, error) {
			args, err := orden.Partir(n.Proveedor.MiIP)
			if err != nil {
				return "", err
			}
			r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: args})
			if err != nil {
				return "", err
			}
			if r.Codigo != 0 {
				return "", fmt.Errorf("«%s» terminó con salida %d", n.Proveedor.MiIP, r.Codigo)
			}
			return strings.TrimSpace(string(r.Salida)), nil
		},
	}
}

// -----------------------------------------------------------------------------
// RECETA <NOMBRE>
// -----------------------------------------------------------------------------

func (a *app) recetaEjecutar(args []string) int {
	fs := flag.NewFlagSet("receta", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEjecutar
	o.flags(fs)
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	nombre := sueltos[0]

	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	nube, entrada, ok := buscarReceta(a.catalogo(), nombre)
	if !ok {
		return a.fallo(1, "NO_EXISTE", "receta", nombre, "reason", "no hay ninguna receta «"+nombre+"»; mira «nubeiro recetas»")
	}
	o.ordenes = o.ordenes || h.Preferencias.VerOrdenes == hogar.Siempre
	solo := ejecucion.SoloCalcula(entrada.Valor)
	t, err := a.buscarTrabajo(h, nube.Proveedor, o.contexto, o.region, !o.enSeco && !solo)
	switch {
	case err != nil && solo:
		// MOTIVO -> Un cálculo no toca la nube: vale sin conectar y hasta sin
		// ningún perfil de aws.
		t = trabajo{c: contexto.Contexto{Nombre: "sin contexto", Guardado: contexto.Guardado{Region: h.Perfil.Region}}, p: nube.Proveedor}
	case err != nil:
		return a.informar(err)
	}
	t.calculo = solo

	f, err := valores.Nuevo(&entrada.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "receta", nombre, "reason", err.Error())
	}
	f.PonerContexto(t.s.Cuenta, t.c.Region)
	if codigo := a.elegirVariante(f, o.variante); codigo != 0 {
		return codigo
	}
	a.proponerDelEncargo(f, h, o.contexto, o.region)
	if codigo := a.ponerValores(f, o); codigo != 0 {
		return codigo
	}
	if !o.si && !o.enSeco && !o.json {
		a.preguntar(f)
	}
	if errs := f.Validar(); len(errs) > 0 {
		for _, err := range errs {
			a.fallo(2, "VALOR_NO_VALE", "reason", err.Error())
		}
		return 2
	}

	// GUARD -> Un recurso que no se ha dicho y que el encargo no ha creado no
	// se lanza con el hueco: sería la nube quien contestara «Invalid id: ""»
	// (visto en el lab con una pieza suelta). En seco sí se enseña.
	if !o.enSeco {
		falta := false
		for _, v := range f.Valores() {
			if v.Def.Tipo == "recurso" && f.Visible(v.Nombre) && v.Texto() == "" {
				razon := "falta «" + v.Def.Titulo + "»: no se ha dicho y el encargo abierto no lo trae; dilo con --valor " + v.Nombre + "=<id>"
				if de := v.Def.De.Texto; de != "" {
					razon += " (nubeiro ver " + de + ")"
				}
				a.fallo(2, "FALTA_VALOR", "valor", v.Nombre, "reason", razon)
				falta = true
			}
		}
		if falta {
			return 2
		}
	}

	if codigo := a.mirarHasta(entrada.Valor.Pasos, o.hasta); codigo != 0 {
		return codigo
	}
	m := a.motor(nube, t, nil)
	m.Hasta = o.hasta
	plan, err := m.Plan(nombre, f)
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "reason", err.Error())
	}
	if o.enSeco && o.json {
		for _, p := range plan {
			l := map[string]any{"tipo": "plan", "numero": p.Numero, "paso": p.ID, "titulo": p.Titulo, "hace": p.Hace}
			if e := strings.Join(strings.Fields(p.Explica), " "); e != "" {
				l["explica"] = e
			}
			switch {
			case p.Manual != "":
				l["manual"] = p.Manual
				if p.Sugiere != "" {
					l["sugiere"] = p.Sugiere
				}
			case p.Hace:
				l["ordenes"] = p.Ordenes
			}
			a.escribirJSON(l)
		}
		a.escribirJSON(map[string]any{"tipo": "fin", "estado": "en seco", "receta": nombre, "contexto": t.c.Nombre, "region": t.c.Region, "pasos": len(plan)})
		return 0
	}
	if o.enSeco {
		fmt.Fprintln(a.sal, "nubeiro · "+contexto.Linea(t.c, t.s)+" · "+nombre)
		fmt.Fprintln(a.sal, "en seco · no se lanza nada")
		a.pintarPlan(plan, true, o.explica)
		return 0
	}
	if !o.si && !solo {
		fmt.Fprintf(a.sal, "va a crear en %s · cuenta %s · %s\n", t.c.Nombre, contexto.CuentaCorta(t.s.Cuenta), contar(len(plan), "paso", "pasos"))
		a.pintarPlan(plan, o.ordenes, o.explica)
		fmt.Fprint(a.sal, "¿crear? [s/N]: ")
		r, _ := a.leerLinea()
		if si, err := archivo.LeerSiNo(r); err != nil || !bool(si) {
			fmt.Fprintln(a.sal, "no se crea nada")
			return 1
		}
	}
	if !solo && bool(t.c.Real) && !a.confirmarReal(t.c.Nombre, o.confirmar) {
		fmt.Fprintln(a.sal, "no se crea nada")
		return 1
	}

	im := nuevaImpresora(a.sal, entrada.Valor.Pasos, o.ordenes, o.explica, o.json)
	m.Avisar = im.evento
	ej, err := m.Nueva(nombre, f)
	if err != nil {
		return a.fallo(1, "EJECUCION_ROTA", "reason", err.Error())
	}
	return a.correrEjecucionCon(m, ej, f, t, im, o)
}

// mirarHasta comprueba que el paso de --hasta es de la receta, antes de crear
// una ejecución que no iba a saber dónde parar.
func (a *app) mirarHasta(pasos []archivo.Paso, hasta string) int {
	if hasta == "" {
		return 0
	}
	var ids []string
	for _, p := range pasos {
		if p.ID == hasta {
			return 0
		}
		ids = append(ids, p.ID)
	}
	return a.fallo(2, "PASO_NO_EXISTE", "paso", hasta, "reason", "la receta no tiene ningún paso «"+hasta+"»; tiene: "+strings.Join(ids, ", "))
}

// elegirVariante pone los valores de una variante, si se pide alguna.
func (a *app) elegirVariante(f *valores.Formulario, variante string) int {
	if variante == "" {
		return 0
	}
	if err := f.ElegirVariante(variante); err != nil {
		return a.fallo(2, "VARIANTE_NO_EXISTE", "variante", variante, "reason", err.Error())
	}
	return 0
}

// ponerValores aplica la hoja (--hoja) y después los --valor clave=dato, que
// ganan.
func (a *app) ponerValores(f *valores.Formulario, o opcionesEjecutar) int {
	if o.hoja != "" {
		if codigo := a.ponerHoja(f, o.hoja); codigo != 0 {
			return codigo
		}
	}
	for _, par := range o.valores {
		k, v, ok := strings.Cut(par, "=")
		if !ok {
			return a.fallo(2, "OPCION_NO_VALE", "opción", "--valor "+par, "reason", "se escribe clave=dato")
		}
		if err := f.Cambiar(strings.TrimSpace(k), v); err != nil {
			return a.fallo(2, "VALOR_NO_VALE", "valor", k, "reason", err.Error())
		}
	}
	return 0
}

// preguntar pide uno a uno los valores que se ven y no son avanzados, con el
// actual entre corchetes; enter lo deja.
func (a *app) preguntar(f *valores.Formulario) {
	for _, v := range f.Valores() {
		if !f.Visible(v.Nombre) || bool(v.Def.Avanzado) {
			continue
		}
		for intento := 0; intento < 5; intento++ {
			fmt.Fprintf(a.sal, "%s [%s]: ", v.Titulo(), v.Texto())
			r, ok := a.leerLinea()
			if !ok {
				fmt.Fprintln(a.sal)
				return
			}
			if strings.TrimSpace(r) == "" {
				break
			}
			if err := f.Cambiar(v.Nombre, r); err != nil {
				fmt.Fprintln(a.sal, plano.LineaError(plano.Error{Codigo: "VALOR_NO_VALE", Campos: [][2]string{{"valor", v.Nombre}, {"reason", err.Error()}}}))
				continue
			}
			break
		}
	}
}

// pintarPlan escribe los pasos numerados y, si se pide, su porqué y sus órdenes.
func (a *app) pintarPlan(plan []ejecucion.PasoPlan, conOrdenes, conExplica bool) {
	for _, p := range plan {
		linea := fmt.Sprintf("%5d  %s", p.Numero, p.Titulo)
		if !p.Hace {
			linea += " · no se hace"
		}
		fmt.Fprintln(a.sal, linea)
		if conExplica && p.Explica != "" {
			for _, l := range partirTexto(strings.ToLower(strings.TrimSpace(p.Explica)), 70) {
				fmt.Fprintln(a.sal, "       "+l)
			}
		}
		if p.Manual != "" && p.Hace {
			fmt.Fprintln(a.sal, "       a mano: "+p.Manual)
			if p.Sugiere != "" {
				fmt.Fprintln(a.sal, "       $ "+p.Sugiere)
			}
		}
		if conOrdenes && p.Hace {
			for _, o := range p.Ordenes {
				fmt.Fprintln(a.sal, "       $ "+o)
			}
		}
	}
}

// confirmarReal pide escribir el nombre del contexto antes de crear en una
// cuenta real. --si no se lo salta; --confirmar <contexto> sí.
func (a *app) confirmarReal(nombre, confirmar string) bool {
	if confirmar == nombre {
		return true
	}
	fmt.Fprintf(a.sal, "%s es una cuenta real · escribe %s para crear: ", nombre, nombre)
	r, _ := a.leerLinea()
	return strings.TrimSpace(r) == nombre
}

// correrEjecucionCon es correrEjecucion y, si la receta calcula, la tabla
// (con sus cuentas si se piden las órdenes) y el informe si se pide.
func (a *app) correrEjecucionCon(m *ejecucion.Motor, ej *ejecucion.Ejecucion, f *valores.Formulario, t trabajo, im *impresora, o opcionesEjecutar) int {
	codigo := a.correrEjecucion(m, ej, f, t, im)
	if im.json {
		return codigo
	}
	for _, p := range ej.Pasos {
		for _, tr := range p.Tramos {
			r := tr.Calculo
			if r == nil {
				continue
			}
			fmt.Fprintf(a.sal, "\n%s · al mes · tarifas del %s\n", ej.Titulo, r.Fecha)
			for _, l := range calculo.Tabla(*r, o.ordenes) {
				fmt.Fprintln(a.sal, l)
			}
			for _, n := range r.Notas {
				fmt.Fprintln(a.sal, n)
			}
		}
	}
	if o.informe {
		var cab *archivo.Cabecera
		if e, ok := m.Nube.Ejecutable(ej.Receta); ok {
			cab = &e.Valor.Cabecera
		}
		ruta, err := a.escribirInforme(ej, cab)
		if err != nil {
			return a.fallo(1, "INFORME_FALLA", "reason", err.Error())
		}
		fmt.Fprintln(a.sal, "informe: "+a.conTilde(ruta))
	}
	return codigo
}

// escribirInforme deja informe.md en la carpeta de la ejecución: las tablas
// de sus cálculos o, si no calcula, qué monta la receta, su esquema y cómo
// quedó. cab es la receta; nil si ya no está en el catálogo.
func (a *app) escribirInforme(ej *ejecucion.Ejecucion, cab *archivo.Cabecera) (string, error) {
	var md strings.Builder
	for _, p := range ej.Pasos {
		for _, tr := range p.Tramos {
			if tr.Calculo != nil {
				md.WriteString(calculo.Markdown(*tr.Calculo, ej.Titulo+" · "+p.Titulo))
			}
		}
	}
	texto := md.String()
	if texto == "" {
		texto = "# " + ej.Titulo + "\n\n"
		if cab != nil {
			if d := strings.Join(strings.Fields(cab.Describe), " "); d != "" {
				texto += d + "\n\n"
			}
			if e := strings.Trim(cab.Esquema, "\n"); strings.TrimSpace(e) != "" {
				texto += "```\n" + e + "\n```\n\n"
			}
		}
		texto += "Ejecución " + ej.Numero + ": " + string(ej.Estado) + ".\n"
	}
	ruta := filepath.Join(ej.Dir(), "informe.md")
	if md.Len() > 0 {
		// El informe de un cálculo va con los de la calculadora, por su
		// nombre: el siguiente del mismo cálculo lo pisa.
		ruta = filepath.Join(a.rutas.Calculos(), ej.Receta+".md")
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			return ruta, err
		}
	}
	return ruta, os.WriteFile(ruta, []byte(texto), 0o600)
}

// correrEjecucion ejecuta y pinta el final: hecha, o el fallo con su arreglo.
func (a *app) correrEjecucion(m *ejecucion.Motor, ej *ejecucion.Ejecucion, f *valores.Formulario, t trabajo, im *impresora) int {
	if im.json {
		im.escribirJSON(map[string]any{"tipo": "inicio", "ejecucion": ej.Numero, "receta": ej.Receta, "contexto": t.c.Nombre, "region": t.c.Region})
	} else {
		if t.calculo {
			fmt.Fprintln(a.sal, "nubeiro · calculadora · "+ej.Titulo)
		} else {
			cab := "nubeiro · " + t.linea() + " · ejecución " + ej.Numero
			if ej.Encargo != "" {
				cab += " · encargo " + ej.Encargo
			}
			fmt.Fprintln(a.sal, cab)
		}
	}
	err := m.Ejecutar(context.Background(), ej, f)
	hechos := 0
	for _, p := range ej.Pasos {
		if p.Estado.Terminado() {
			hechos++
		}
	}
	// Parar donde se pidió, o en un paso a mano, no es un fallo.
	var parada *ejecucion.Parada
	if errors.As(err, &parada) {
		err = nil
	}
	if im.json {
		fin := map[string]any{"tipo": "fin", "ejecucion": ej.Numero, "estado": ej.Estado, "hechos": hechos, "pasos": len(ej.Pasos)}
		if parada != nil {
			p := map[string]string{"paso": parada.Paso, "sigue": "nubeiro seguir " + ej.Numero}
			if parada.Manual != "" {
				p["manual"] = parada.Manual
				if parada.Sugiere != "" {
					p["sugiere"] = parada.Sugiere
				}
			}
			fin["parada"] = p
		}
		if err != nil {
			fin["error"] = err.Error()
			// El paso que falló y, si la receta trae uno, su arreglo: lo que
			// un agente necesita para corregir el valor y seguir.
			var ep *ejecucion.ErrorPaso
			if errors.As(err, &ep) {
				fin["paso"] = ep.Paso
				if ar := ep.Fallo.Arreglo; ar != nil && ar.Cambia != "" {
					fin["arreglo"] = map[string]string{"cambia": ar.Cambia, "dice": ar.Dice,
						"sigue": "nubeiro seguir " + ej.Numero + " --valor " + ar.Cambia + "=…"}
				}
			}
		}
		im.escribirJSON(fin)
		if err != nil {
			return 1
		}
		return 0
	}
	switch {
	case parada != nil && parada.Manual != "":
		fmt.Fprintf(a.sal, "parada en «%s» · hazlo y sigue con: nubeiro seguir %s\n", parada.Titulo, ej.Numero)
		return 0
	case parada != nil:
		fmt.Fprintf(a.sal, "parada tras «%s» · %d de %d · sigue con: nubeiro seguir %s\n", parada.Titulo, hechos, len(ej.Pasos), ej.Numero)
		return 0
	case err == nil:
		if !t.calculo {
			fmt.Fprintf(a.sal, "hecha · %d de %d · ejecución %s\n", hechos, len(ej.Pasos), ej.Numero)
		}
		return 0
	}
	var ep *ejecucion.ErrorPaso
	if !errors.As(err, &ep) {
		fmt.Fprintln(a.sal, plano.LineaError(plano.Error{Codigo: "EJECUCION_FALLA", Campos: [][2]string{{"ejecución", ej.Numero}, {"reason", err.Error()}}}))
		return 1
	}
	razon := ep.Fallo.Claro
	detalle := ordenCorta(ep.Fallo.Orden)
	if ep.Fallo.Codigo != "" && detalle != "" {
		detalle = ep.Fallo.Codigo + " · " + detalle
	} else if ep.Fallo.Codigo != "" {
		detalle = ep.Fallo.Codigo
	}
	if detalle != "" {
		razon += " (" + detalle + ")"
	}
	fmt.Fprintln(a.sal, plano.LineaError(plano.Error{Codigo: "PASO_FALLO", Campos: [][2]string{{"paso", im.titulos[ep.Paso]}, {"reason", razon}}}))
	im.vaciarPaso(ep.Paso)
	if ar := ep.Fallo.Arreglo; ar != nil && ar.Cambia != "" {
		dice := ar.Dice
		if dice == "" {
			dice = "prueba otro valor"
		}
		fmt.Fprintf(a.sal, "arreglo: %s · cambia «%s»: nubeiro seguir %s --valor %s=…\n", dice, ar.Cambia, ej.Numero, ar.Cambia)
	}
	if ar := ep.Fallo.Arreglo; (ar == nil || ar.Cambia == "") && !ep.Fallo.Caducada && ej.Receta != ordenLibre {
		fmt.Fprintln(a.sal, "la receta no trae arreglo para esto · pregunta: nubeiro arreglo "+ej.Numero)
	}
	fmt.Fprintln(a.sal, "lo creado se queda como está · sigue con: nubeiro seguir "+ej.Numero)
	return 1
}

// ordenCorta deja el programa y la subórden: «aws ec2 run-instances».
func ordenCorta(o string) string {
	campos := strings.Fields(o)
	if len(campos) > 3 {
		campos = campos[:3]
	}
	return strings.Join(campos, " ")
}

// -----------------------------------------------------------------------------
// SEGUIR, LIMPIAR, EJECUCIONES
// -----------------------------------------------------------------------------

// leerEjecucion lee una ejecución por número («7» o «0007»).
func (a *app) leerEjecucion(numero string) (*ejecucion.Ejecucion, int) {
	n, err := strconv.Atoi(numero)
	if err != nil {
		return nil, a.fallo(2, "OPCION_NO_VALE", "ejecución", numero, "reason", "una ejecución es un número")
	}
	ej, err := ejecucion.Leer(filepath.Join(a.rutas.Ejecuciones, fmt.Sprintf("%04d", n)))
	if err != nil {
		return nil, a.fallo(1, "NO_EXISTE", "ejecución", numero, "reason", "no hay ninguna ejecución "+fmt.Sprintf("%04d", n)+"; mira «nubeiro ejecuciones»")
	}
	return ej, 0
}

// seguir retoma una ejecución a medias.
func (a *app) seguir(args []string) int {
	fs := flag.NewFlagSet("seguir", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEjecutar
	o.flags(fs)
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) == 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué ejecución: nubeiro seguir <n>")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ej, codigo := a.leerEjecucion(sueltos[0])
	if codigo != 0 {
		return codigo
	}
	o.ordenes = o.ordenes || h.Preferencias.VerOrdenes == hogar.Siempre
	switch ej.Estado {
	case ejecucion.Hecha:
		fmt.Fprintln(a.sal, "[ok]   la ejecución "+ej.Numero+" ya está hecha")
		return 0
	case ejecucion.Limpiada:
		return a.fallo(1, "LIMPIADA", "ejecución", ej.Numero, "reason", "está limpiada; para volver a montarla, lanza la receta otra vez")
	}
	if ej.Receta == ordenLibre {
		return a.fallo(1, "NO_SE_SIGUE", "ejecución", ej.Numero, "reason", "es una orden libre que falló: no creó nada; corrígela y vuelve a lanzarla")
	}
	nube := a.catalogo().Nubes[ej.Proveedor]
	if nube == nil {
		return a.fallo(1, "SIN_PROVEEDOR", "reason", "no hay proveedor «"+ej.Proveedor+"»")
	}
	t, codigo := a.contextoDeTrabajo(h, nube.Proveedor, ej.Contexto, ej.Region)
	if codigo != 0 {
		return codigo
	}
	f, err := ejecucion.Restaurar(ej, nube, a.perfilDe(h, ej))
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "reason", err.Error())
	}
	f.PonerContexto(t.s.Cuenta, t.c.Region)
	if codigo := a.ponerValores(f, o); codigo != 0 {
		return codigo
	}
	ej.ApuntarValores(f)
	entrada, _ := nube.Ejecutable(ej.Receta)
	if codigo := a.mirarHasta(entrada.Valor.Pasos, o.hasta); codigo != 0 {
		return codigo
	}
	im := nuevaImpresora(a.sal, entrada.Valor.Pasos, o.ordenes, o.explica, o.json)
	m := a.motor(nube, t, im.evento)
	m.Hasta = o.hasta
	return a.correrEjecucionCon(m, ej, f, t, im, o)
}

// limpiar borra lo que creó una ejecución, tras escribir su número.
func (a *app) limpiar(args []string) int {
	fs := flag.NewFlagSet("limpiar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	confirmar := fs.String("confirmar", "", "el número de la ejecución")
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) == 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué ejecución: nubeiro limpiar <n>")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ej, codigo := a.leerEjecucion(sueltos[0])
	if codigo != 0 {
		return codigo
	}
	if ej.Estado == ejecucion.Limpiada {
		fmt.Fprintln(a.sal, "[ok]   la ejecución "+ej.Numero+" ya está limpiada")
		return 0
	}
	nube := a.catalogo().Nubes[ej.Proveedor]
	if nube == nil {
		return a.fallo(1, "SIN_PROVEEDOR", "reason", "no hay proveedor «"+ej.Proveedor+"»")
	}
	t, codigo := a.contextoDeTrabajo(h, nube.Proveedor, ej.Contexto, ej.Region)
	if codigo != 0 {
		return codigo
	}

	fmt.Fprintf(a.sal, "nubeiro · %s · limpiar ejecución %s · %s\n", contexto.Linea(t.c, t.s), ej.Numero, ej.Titulo)
	var pendientes []ejecucion.Deshacer
	ancho := 0
	for _, d := range ej.Deshacer() {
		if !d.Hecho() {
			pendientes = append(pendientes, d)
			ancho = max(ancho, utf8.RuneCountInString(d.Titulo))
		}
	}
	if len(pendientes) == 0 {
		fmt.Fprintln(a.sal, "nada que borrar: esta ejecución no creó nada")
	} else {
		fmt.Fprintln(a.sal, "se borra, en este orden")
		for i, d := range pendientes {
			fmt.Fprintf(a.sal, "%5d  %s%s%s\n", i+1, d.Titulo, strings.Repeat(" ", ancho-utf8.RuneCountInString(d.Titulo)+3), strings.Join(d.Ordenes, " · "))
		}
		if fs := ej.FicherosABorrar(); len(fs) > 0 {
			for i := range fs {
				fs[i] = ejecucion.Abreviar(fs[i])
			}
			fmt.Fprintln(a.sal, "y sus ficheros: "+strings.Join(fs, " · "))
		}
		fmt.Fprintln(a.sal, "no se toca: nada que esta ejecución no haya creado")
	}
	conf := *confirmar
	if conf == "" {
		fmt.Fprintf(a.sal, "escribe %s para borrar: ", ej.Numero)
		conf, _ = a.leerLinea()
	}
	if strings.TrimSpace(conf) != ej.Numero {
		return a.fallo(1, "SIN_CONFIRMAR", "ejecución", ej.Numero, "reason", "no se ha escrito "+ej.Numero+"; no se borra nada")
	}

	im := &impresora{sal: a.sal, ordenes: *ordenes, ancho: ancho, titulos: map[string]string{}, colas: map[string][]string{}, dichos: map[string]bool{}}
	m := a.motor(nube, t, im.evento)
	if err := m.Limpiar(context.Background(), ej, conf); err != nil {
		fmt.Fprintln(a.sal, plano.LineaError(plano.Error{Codigo: "LIMPIAR_FALLA", Campos: [][2]string{{"ejecución", ej.Numero}, {"reason", err.Error()}}}))
		fmt.Fprintln(a.sal, "lo borrado queda apuntado · sigue con: nubeiro limpiar "+ej.Numero)
		return 1
	}
	fmt.Fprintln(a.sal, "[ok]   limpiada · ejecución "+ej.Numero)
	return 0
}

// ejecuciones lista las ejecuciones, de la más nueva a la más vieja.
//
//	nubeiro ejecuciones [--json]
func (a *app) ejecuciones(args []string) int {
	comoJSON, codigo := a.soloJSON("ejecuciones", args)
	if codigo != 0 {
		return codigo
	}
	ejs, err := ejecucion.Ejecuciones(a.rutas.Ejecuciones)
	if err != nil {
		return a.fallo(1, "EJECUCIONES_ROTAS", "reason", err.Error())
	}
	if comoJSON {
		for _, e := range ejs {
			hechos := 0
			for _, p := range e.Pasos {
				if p.Estado.Terminado() {
					hechos++
				}
			}
			l := map[string]any{"tipo": "ejecucion", "numero": e.Numero, "receta": e.Receta, "titulo": e.Titulo,
				"estado": e.Estado, "hechos": hechos, "pasos": len(e.Pasos), "contexto": e.Contexto, "region": e.Region,
				"inicio": e.Inicio.UTC().Format(time.RFC3339)}
			if e.Encargo != "" {
				l["encargo"] = e.Encargo
			}
			a.escribirJSON(l)
		}
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · ejecuciones")
	if len(ejs) == 0 {
		fmt.Fprintln(a.sal, "  ninguna")
		return 0
	}
	var filas [][]string
	for _, e := range ejs {
		fila := a.filaEjecucion(e)
		if e.Encargo != "" {
			fila[len(fila)-1] += " · encargo " + e.Encargo
		}
		filas = append(filas, fila)
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// filaEjecucion es una ejecución en una lista: número, qué, cuándo, cómo
// quedó y dónde.
func (a *app) filaEjecucion(e *ejecucion.Ejecucion) []string {
	hechos := 0
	for _, p := range e.Pasos {
		if p.Estado.Terminado() {
			hechos++
		}
	}
	estado := fmt.Sprintf("%s · %d de %d", e.Estado, hechos, len(e.Pasos))
	if e.Estado == ejecucion.Limpiada {
		estado = string(e.Estado)
	}
	return []string{"", e.Numero, e.Titulo, ejecucion.Cuando(e.Inicio, a.ahora()), estado, e.Contexto}
}

// leerLinea lee una línea de la entrada; false si se acabó.
func (a *app) leerLinea() (string, bool) {
	if a.lector == nil || a.lectorDe != a.ent {
		a.lector, a.lectorDe = bufio.NewReader(a.ent), a.ent
	}
	l, err := a.lector.ReadString('\n')
	if err != nil && l == "" {
		return "", false
	}
	return strings.TrimRight(l, "\r\n"), true
}
