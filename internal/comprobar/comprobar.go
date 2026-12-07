// =============================================================================
// [FLOW] COMPROBAR
// Qué cumple una infraestructura de lo que dice una receta. Primero se mira
// cada paso con su «existe» (solo lee) y se recogen sus ids; después se pasan
// las comprobaciones con esos ids. Solo sale «bien» lo que se ha mirado: lo
// que depende de algo que no se encontró sale «no se puede», y lo que nubeiro
// no puede mirar, «a mano».
// =============================================================================

package comprobar

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// Estado de una línea.
type Estado string

const (
	Bien      Estado = "bien"
	Mal       Estado = "mal"
	AMano     Estado = "a mano"
	NoSePuede Estado = "no se puede"
)

// Linea es una cosa comprobada.
type Linea struct {
	Estado  Estado
	Titulo  string
	Detalle string
	Ordenes []string
	Paso    string // el paso de la receta, si es la línea de un paso
	ID      string // lo que encontró, para ir a verlo
}

// Comprobador mira con el motor de un contexto.
type Comprobador struct {
	Motor *ejecucion.Motor
}

// Cuenta dice cuántas hay de cada.
func Cuenta(ls []Linea) (bien, mal, aMano, noSePuede int) {
	for _, l := range ls {
		switch l.Estado {
		case Bien:
			bien++
		case Mal:
			mal++
		case AMano:
			aMano++
		case NoSePuede:
			noSePuede++
		}
	}
	return
}

// Receta comprueba una receta con los valores del formulario. guardados son
// los de una ejecución (o nada, contra una infraestructura hecha a mano);
// calculos, los resultados de sus pasos «calcula».
func (c *Comprobador) Receta(ctx context.Context, e archivo.Entrada[archivo.Receta], f *valores.Formulario, guardados map[string]any, calculos []*calculo.Resultado) []Linea {
	g := map[string]any{}
	for k, v := range guardados {
		g[k] = v
	}
	var ls []Linea
	for _, p := range e.Valor.Pasos {
		if p.Repite != "" || p.Calcula != nil || !f.CumpleTodo(p.Cuando) {
			continue
		}
		switch {
		case p.Manual != "":
			ls = append(ls, c.aMano(p, f, g))
		case p.Usa != "":
			ls = append(ls, c.pieza(ctx, p, f, g)...)
		case p.Existe != "":
			ls = append(ls, c.paso(ctx, e.Fichero, p, f, g, ""))
		case c.soloLee(p, g):
			if l := c.paso(ctx, e.Fichero, comoBusqueda(p), f, g, ""); l.Estado != Bien {
				ls = append(ls, l)
			}
		}
	}
	for _, cp := range e.Valor.Comprobaciones {
		if cp.Variante != "" && f.Variante != cp.Variante {
			continue
		}
		if !f.CumpleTodo(cp.Cuando) {
			continue
		}
		ls = append(ls, c.comprobacion(ctx, e, cp, f, g, calculos))
	}
	return ls
}

// soloLee dice si un paso sin «existe» se puede repetir para encontrar lo que
// guarda: no crea nada, el proveedor dice que su orden solo pregunta y algo
// de lo que guarda no se sabe todavía (con una ejecución ya se sabe).
// MOTIVO -> Sin esto, contra algo montado a mano no se encuentra ni la vpc
// por defecto, y todo lo que cuelga de ella sale «no se puede».
func (c *Comprobador) soloLee(p archivo.Paso, g map[string]any) bool {
	if p.Existe != "" || p.Orden == "" || p.Repite != "" || !p.Deshace.No() || !c.Motor.Nube.Proveedor.OrdenSoloLee(p.Orden) {
		return false
	}
	for _, k := range p.Guarda.Claves {
		if _, ok := g[k]; !ok {
			return true
		}
	}
	return false
}

// comoBusqueda es un paso que solo lee, visto como una búsqueda: su orden es
// su «existe». Recoge datos y no es algo montado: bien, no sale como línea.
func comoBusqueda(p archivo.Paso) archivo.Paso {
	p.Existe, p.GuardaSiExiste = p.Orden, p.Guarda
	return p
}

// aMano es un paso de la receta que hace una persona: nubeiro no puede
// mirarlo, así que sale «a mano» con su texto y los datos que se saben.
func (c *Comprobador) aMano(p archivo.Paso, f *valores.Formulario, g map[string]any) Linea {
	l := Linea{Titulo: p.Titulo, Paso: p.ID, Estado: AMano}
	if l.Titulo == "" {
		l.Titulo = p.ID
	}
	ent := c.entorno(nil, f, g, c.Motor.Contexto.Region)
	ent.Pendiente = true
	texto, err := ent.Texto(strings.Join(strings.Fields(p.Manual), " "))
	if err != nil {
		texto = strings.Join(strings.Fields(p.Manual), " ")
	}
	l.Detalle = texto
	return l
}

// pieza mira lo que crea un paso con «usa»: los pasos de la pieza con su
// formulario, y lo que guardan pasa a la receta con los nombres de «guarda».
// Los pasos de la pieza que no crean nada (deshace: "no", como leer las ips)
// solo recogen datos: no salen como línea.
func (c *Comprobador) pieza(ctx context.Context, p archivo.Paso, f *valores.Formulario, g map[string]any) []Linea {
	titulo := p.Titulo
	if titulo == "" {
		titulo = p.ID
	}
	pz, ok := c.Motor.Nube.BuscarPieza(p.Usa)
	if !ok {
		return []Linea{{Titulo: titulo, Paso: p.ID, Estado: NoSePuede, Detalle: "no hay ninguna pieza «" + p.Usa + "»"}}
	}
	var falta []string
	for _, k := range p.Con.Claves {
		for _, x := range faltan(p.Con.Mapa[k].Texto, f, g) {
			if !slices.Contains(falta, x) {
				falta = append(falta, x)
			}
		}
	}
	if len(falta) > 0 {
		return []Linea{noSePuede(Linea{Titulo: titulo, Paso: p.ID}, falta)}
	}
	// MOTIVO -> La región del paso de la receta vale para toda la pieza (la
	// vpc de la región b); un paso de la pieza con la suya la sigue ganando.
	region, err := c.region(c.entorno(nil, f, g, ""), p.Region)
	if err != nil {
		return []Linea{{Titulo: titulo, Paso: p.ID, Estado: NoSePuede, Detalle: err.Error()}}
	}
	pf, err := c.Motor.FormDePieza(pz.Valor, p.Con, f, g, region)
	if err != nil {
		return []Linea{{Titulo: titulo, Paso: p.ID, Estado: NoSePuede, Detalle: err.Error()}}
	}
	var crean int
	for _, sp := range pz.Valor.Pasos {
		if sp.Existe != "" && !sp.Deshace.No() {
			crean++
		}
	}
	local := map[string]any{}
	var ls []Linea
	for _, sp := range pz.Valor.Pasos {
		if sp.Existe == "" || sp.Repite != "" || !pf.CumpleTodo(sp.Cuando) {
			continue
		}
		l := c.paso(ctx, pz.Fichero, sp, pf, local, region)
		if sp.Deshace.No() {
			continue
		}
		l.Paso, l.Titulo = p.ID, titulo
		if crean > 1 && sp.Titulo != "" {
			l.Titulo = titulo + " · " + sp.Titulo
		}
		ls = append(ls, l)
	}
	if len(p.Guarda.Claves) == 0 {
		for k, v := range local {
			g[k] = v
		}
	}
	for _, k := range p.Guarda.Claves {
		if v, ok := local[p.Guarda.Mapa[k]]; ok {
			g[k] = v
		}
	}
	return ls
}

func (c *Comprobador) entorno(leer func(string) ([]byte, error), f *valores.Formulario, g map[string]any, region string) *valores.Entorno {
	return &valores.Entorno{Form: f, Guardados: g, Cuenta: c.Motor.Contexto.Cuenta, Region: region, MiIP: c.Motor.MiIP,
		LeerFichero: leer,
		EscribirFichero: func(string, []byte) (string, error) {
			return "", errors.New("una comprobación no escribe ficheros")
		}}
}

// region es la de un paso o comprobación, o la del contexto.
func (c *Comprobador) region(ent *valores.Entorno, r string) (string, error) {
	if r == "" {
		return c.Motor.Contexto.Region, nil
	}
	return ent.Texto(r)
}

// faltan son los guardados que usa un texto y no se han encontrado.
func faltan(texto string, f *valores.Formulario, g map[string]any) []string {
	ms, err := archivo.Marcas(texto)
	if err != nil {
		return nil
	}
	var out []string
	for _, m := range ms {
		if m.Clase != "" || slices.Contains([]string{"perfil", "cuenta", "region", "mi_ip", "elemento", "escenario"}, m.Nombre) {
			continue
		}
		if _, ok := g[m.Nombre]; ok || f.Valor(m.Nombre) != nil {
			continue
		}
		if !slices.Contains(out, m.Nombre) {
			out = append(out, m.Nombre)
		}
	}
	return out
}

func noSePuede(l Linea, falta []string) Linea {
	l.Estado = NoSePuede
	l.Detalle = "depende de «" + strings.Join(falta, "», «") + "», que no se ha encontrado"
	return l
}

// lanzar sustituye y lanza una orden; devuelve el resultado, la orden enseñada
// y, si falla, el detalle.
func (c *Comprobador) lanzar(ctx context.Context, ent *valores.Entorno, plantilla, region string) (orden.Resultado, string, string) {
	linea, err := ent.Sustituir(plantilla)
	if err != nil {
		return orden.Resultado{}, "", err.Error()
	}
	e := &orden.Ejecutor{Lanzador: c.Motor.Lanzador, Proveedor: c.Motor.Nube.Proveedor, Perfil: c.Motor.Contexto.Perfil, Region: region}
	o := orden.Orden{Titulo: "comprobar", Linea: linea}
	mostrada := linea
	if args, err := e.Preparar(o); err == nil {
		mostrada = orden.Mostrar(args, nil)
	}
	r, err := e.Lanzar(ctx, o)
	var fl *orden.Fallo
	switch {
	case errors.As(err, &fl):
		d := fl.Claro
		if fl.Codigo != "" {
			d += " · " + fl.Codigo
		}
		return r, mostrada, d
	case err != nil:
		return r, mostrada, err.Error()
	}
	return r, mostrada, ""
}

// paso mira si lo que crea un paso está, y recoge sus ids. porDefecto es la
// región si el paso no dice la suya: la del paso de la receta que usa la pieza.
func (c *Comprobador) paso(ctx context.Context, leer func(string) ([]byte, error), p archivo.Paso, f *valores.Formulario, g map[string]any, porDefecto string) Linea {
	l := Linea{Titulo: p.Titulo, Paso: p.ID}
	if l.Titulo == "" {
		l.Titulo = p.ID
	}
	if falta := faltan(p.Existe, f, g); len(falta) > 0 {
		return noSePuede(l, falta)
	}
	ent := c.entorno(leer, f, g, "")
	region, err := c.region(ent, p.Region)
	if err != nil {
		l.Estado, l.Detalle = NoSePuede, err.Error()
		return l
	}
	if p.Region == "" && porDefecto != "" {
		region = porDefecto
	}
	ent.Region = region
	r, mostrada, fallo := c.lanzar(ctx, ent, p.Existe, region)
	l.Ordenes = []string{mostrada}
	if fallo != "" {
		l.Estado, l.Detalle = Mal, "no está · "+fallo
		return l
	}
	encontrado := map[string]any{}
	for _, k := range p.GuardaSiExiste.Claves {
		x, err := ejecucion.Expresion(p.GuardaSiExiste.Mapa[k], ent)
		if err != nil {
			l.Estado, l.Detalle = NoSePuede, err.Error()
			return l
		}
		v, err := orden.Extraer(r.JSON, x)
		if err != nil || v == nil || v == "" {
			l.Estado, l.Detalle = Mal, "no está"
			return l
		}
		encontrado[k] = v
	}
	if len(p.GuardaSiExiste.Claves) == 0 && (r.JSON == nil || vacio(r.JSON)) {
		l.Estado, l.Detalle = Mal, "no está"
		return l
	}
	for k, v := range encontrado {
		g[k] = v
	}
	l.Estado, l.ID = Bien, resumen(p.GuardaSiExiste.Claves, encontrado)
	l.Detalle = l.ID
	return l
}

// vacio dice si una respuesta JSON no trae nada (todas sus listas vacías).
func vacio(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	for _, x := range m {
		if l, ok := x.([]any); !ok || len(l) > 0 {
			return false
		}
	}
	return true
}

// resumen es lo que se enseña de un paso encontrado: su id si guarda uno
// («…_id»), si no lo primero que guarda.
func resumen(claves []string, g map[string]any) string {
	for _, k := range claves {
		if strings.HasSuffix(k, "_id") {
			return orden.Texto(g[k])
		}
	}
	if len(claves) > 0 {
		return orden.Texto(g[claves[0]])
	}
	return "está"
}

// comprobacion pasa una comprobación de la receta; si no cumple y trae una
// pista de qué hacer, la añade a la razón.
func (c *Comprobador) comprobacion(ctx context.Context, e archivo.Entrada[archivo.Receta], cp archivo.Comprobacion, f *valores.Formulario, g map[string]any, calculos []*calculo.Resultado) Linea {
	l := c.pasar(ctx, e, cp, f, g, calculos)
	if l.Estado == Mal && cp.Pista != "" {
		ent := c.entorno(e.Fichero, f, g, "")
		ent.Pendiente = true
		pista := strings.Join(strings.Fields(cp.Pista), " ")
		if t, err := ent.Texto(pista); err == nil {
			pista = t
		}
		l.Detalle += " · " + pista
	}
	return l
}

func (c *Comprobador) pasar(ctx context.Context, e archivo.Entrada[archivo.Receta], cp archivo.Comprobacion, f *valores.Formulario, g map[string]any, calculos []*calculo.Resultado) Linea {
	l := Linea{Titulo: cp.Titulo}
	switch {
	case cp.Manual != "":
		// Con los datos que se saben (la ip a la que entrar); lo que no, como «<nombre>».
		texto := strings.Join(strings.Fields(cp.Manual), " ")
		ent := c.entorno(e.Fichero, f, g, "")
		ent.Pendiente = true
		if t, err := ent.Texto(texto); err == nil {
			texto = t
		}
		l.Estado, l.Detalle = AMano, texto
		return l
	case cp.Total != nil:
		return c.total(e, cp, f, g, calculos, l)
	}

	ent := c.entorno(e.Fichero, f, g, "")
	region, err := c.region(ent, cp.Region)
	if err != nil {
		l.Estado, l.Detalle = NoSePuede, err.Error()
		return l
	}
	ent.Region = region

	var valor any
	var textoSalida string
	if cp.Usa != "" {
		for _, k := range cp.Con.Claves {
			if falta := faltan(cp.Con.Mapa[k].Texto, f, g); len(falta) > 0 {
				return noSePuede(l, falta)
			}
		}
		res, err := c.Motor.EjecutarPieza(ctx, cp.Usa, cp.Con, f, g, region)
		var et *ejecucion.ErrorTramo
		if errors.As(err, &et) && et.Codigo == ejecucion.CodigoNoSeLanza {
			l.Estado, l.Detalle = AMano, et.Claro
			return l
		}
		if err != nil {
			l.Estado, l.Detalle = Mal, err.Error()
			return l
		}
		valor = map[string]any(res)
	} else {
		if falta := faltan(cp.Orden, f, g); len(falta) > 0 {
			return noSePuede(l, falta)
		}
		// GUARD -> Lo que aquí no se lanza no está mal: queda para mirarlo a mano.
		if claro, no := c.Motor.NoSeLanza(cp.Orden); no {
			l.Estado, l.Detalle = AMano, claro
			return l
		}
		r, mostrada, fallo := c.lanzar(ctx, ent, cp.Orden, region)
		l.Ordenes = []string{mostrada}
		if fallo != "" {
			l.Estado, l.Detalle = Mal, fallo
			return l
		}
		valor, textoSalida = r.JSON, string(r.Salida)
	}

	texto := textoSalida
	if cp.Extrae != "" {
		x, err := ejecucion.Expresion(cp.Extrae, ent)
		if err != nil {
			l.Estado, l.Detalle = NoSePuede, err.Error()
			return l
		}
		v, err := orden.Extraer(valor, x)
		if err != nil {
			l.Estado, l.Detalle = NoSePuede, err.Error()
			return l
		}
		valor, texto = v, orden.Texto(v)
	}
	switch {
	case cp.Contiene != "":
		quiero, err := ent.Texto(cp.Contiene)
		if err != nil {
			l.Estado, l.Detalle = NoSePuede, err.Error()
			return l
		}
		if strings.Contains(texto, quiero) {
			l.Estado, l.Detalle = Bien, "contiene «"+quiero+"»"
		} else {
			l.Estado, l.Detalle = Mal, "no contiene «"+quiero+"»"
		}
	case cp.HayEs && cp.Es == nil:
		if valor == nil || texto == "" {
			l.Estado, l.Detalle = Bien, "no hay nada"
		} else {
			l.Estado, l.Detalle = Mal, "es «"+texto+"» y se esperaba que no hubiera nada"
		}
	case cp.HayEs:
		quiero, err := ent.Texto(fmt.Sprint(cp.Es))
		if err != nil {
			l.Estado, l.Detalle = NoSePuede, err.Error()
			return l
		}
		if texto == quiero {
			l.Estado, l.Detalle = Bien, texto
		} else {
			l.Estado, l.Detalle = Mal, "es «"+texto+"» y se esperaba «"+quiero+"»"
		}
	default:
		l.Estado, l.Detalle = Bien, "responde"
		if cp.Extrae != "" {
			l.Detalle = texto
		}
	}
	return l
}

// total compara un total de un cálculo con la cifra esperada.
func (c *Comprobador) total(e archivo.Entrada[archivo.Receta], cp archivo.Comprobacion, f *valores.Formulario, g map[string]any, calculos []*calculo.Resultado, l Linea) Linea {
	if len(calculos) == 0 {
		l.Estado, l.Detalle = NoSePuede, "no hay ningún cálculo"
		return l
	}
	ent := c.entorno(e.Fichero, f, g, "")
	grupo, err1 := ent.Texto(cp.Total.Grupo)
	escenario, err2 := ent.Texto(cp.Total.Escenario)
	if err := errors.Join(err1, err2); err != nil {
		l.Estado, l.Detalle = NoSePuede, err.Error()
		return l
	}
	quiero, err := strconv.ParseFloat(fmt.Sprint(cp.Es), 64)
	if err != nil {
		l.Estado, l.Detalle = NoSePuede, "«es» no es un número"
		return l
	}
	for _, r := range calculos {
		if v, ok := r.Total(grupo, escenario); ok {
			if math.Abs(v-quiero) < 0.005 {
				l.Estado, l.Detalle = Bien, calculo.Dinero(v, r.Moneda)
			} else {
				l.Estado, l.Detalle = Mal, calculo.Dinero(v, r.Moneda)+" y se esperaba "+calculo.Dinero(quiero, r.Moneda)
			}
			return l
		}
	}
	l.Estado, l.Detalle = NoSePuede, "el cálculo no tiene «"+grupo+"» en «"+escenario+"»"
	return l
}

// Marca es el signo de una línea: ✓, ✗ o ·.
func (l Linea) Marca() string {
	switch l.Estado {
	case Bien:
		return "✓"
	case Mal:
		return "✗"
	}
	return "·"
}

// Resumen es «6 bien · 1 mal · 1 a mano · 1 no se puede», sin los ceros.
func Resumen(ls []Linea) string {
	b, m, am, ns := Cuenta(ls)
	var partes []string
	for _, x := range []struct {
		n int
		t string
	}{{b, "bien"}, {m, "mal"}, {am, "a mano"}, {ns, "no se puede"}} {
		if x.n > 0 {
			partes = append(partes, fmt.Sprintf("%d %s", x.n, x.t))
		}
	}
	if len(partes) == 0 {
		return "nada que comprobar"
	}
	return strings.Join(partes, " · ")
}

// Markdown escribe las líneas como informe.
func Markdown(titulo, donde, cuando string, ls []Linea) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Comprobar · %s\n\n", titulo)
	fmt.Fprintf(&b, "%s · %s · %s\n\n", donde, cuando, Resumen(ls))
	b.WriteString("| | comprobación | resultado |\n|---|---|---|\n")
	for _, l := range ls {
		fmt.Fprintf(&b, "| %s | %s | %s |\n", l.Marca(), l.Titulo, strings.ReplaceAll(l.Detalle, "|", "\\|"))
	}
	var ordenes []string
	for _, l := range ls {
		for _, o := range l.Ordenes {
			ordenes = append(ordenes, "# "+l.Titulo+"\n"+o)
		}
	}
	if len(ordenes) > 0 {
		b.WriteString("\n## Órdenes\n\n```bash\n" + strings.Join(ordenes, "\n\n") + "\n```\n")
	}
	return b.String()
}
