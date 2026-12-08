// =============================================================================
// [FLOW] GUION
// Una receta con sus valores como bash que corre solo, con bash y el programa
// de la nube: valores arriba como variables, cada paso mira si ya existe y
// reutiliza, espera, «cuando» es un if y «repite» un for. Lo propio de cada
// nube (cómo sacar un dato de una respuesta) lo dice proveedor.yaml («guion»).
// =============================================================================

package guion

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// Opciones son los datos que van fijos arriba del guion.
type Opciones struct {
	Perfil  string
	Region  string
	Version string
	Fecha   string
}

type escritor struct {
	n         *archivo.Nube
	e         archivo.Entrada[archivo.Receta]
	f         *valores.Formulario
	op        Opciones
	b         strings.Builder
	sangria   string
	usaCuent  bool
	usaIP     bool
	guardados []string
	borrar    []string
	pre       []string // ficheros que escribir antes de la orden actual
	region    string   // la expresión de la región del paso actual
	enRepite  bool
	// campos son, por cada lista guardada sobre la que repite un paso, los
	// campos de sus elementos que se usan ({elemento.Key}), en orden.
	campos  map[string][]string
	leyendo []string                     // ficheros que se están escribiendo, para no entrar en bucle
	opcs    []string                     // las líneas que llenan OPCIONES antes de la orden actual
	leer    func(string) ([]byte, error) // los ficheros de quien escribe el paso: la receta o la pieza
	actual  *valores.Formulario          // el de la pieza mientras se escriben sus pasos; si no, nil
	etqPaso archivo.Ordenado[string]     // las etiquetas del paso de la receta que se escribe
	err     error
}

// Escribir hace el guion.
func Escribir(n *archivo.Nube, e archivo.Entrada[archivo.Receta], f *valores.Formulario, op Opciones) (string, error) {
	w := &escritor{n: n, e: e, f: f, op: op, leer: e.Fichero}
	r := e.Valor
	w.campos = camposRepetidos(r.Pasos, f)
	cuerpo := w.cuerpo(r.Pasos)
	if w.err != nil {
		return "", w.err
	}

	var b strings.Builder
	cab := r.Titulo
	if r.Origen != "" {
		cab += " · " + r.Origen
	}
	fmt.Fprintf(&b, "#!/usr/bin/env bash\n# %s\n", cab)
	fmt.Fprintf(&b, "# exportado por nubeiro %s el %s. Corre solo, con bash y %s.\n", op.Version, op.Fecha, n.Proveedor.Programa)
	b.WriteString("# Los valores están aquí arriba: cámbialos y vuelve a lanzarlo. Lo que ya\n# existe se reutiliza; nada se borra.\nset -euo pipefail\n\n")

	var calculados []string
	w.region = "\"${REGION}\""
	b.WriteString("# --- valores ---\n")
	fmt.Fprintf(&b, "PERFIL=%s\nREGION=%s\n", sq(op.Perfil), sq(op.Region))
	for _, v := range f.Valores() {
		nombre := variable(v.Nombre)
		if v.Dato.EsLista {
			var partes []string
			for _, x := range v.Dato.Lista {
				partes = append(partes, sq(x))
			}
			fmt.Fprintf(&b, "%s=(%s)\n%s_COMAS=%s\n", nombre, strings.Join(partes, " "), nombre, sq(strings.Join(v.Dato.Lista, ",")))
			continue
		}
		if usaContexto(v) {
			// MOTIVO -> La cuenta solo se sabe al correr: arriba queda vacío
			// para poder cambiarlo, y se calcula en la preparación.
			fmt.Fprintf(&b, "%s=''  # vacío: %s\n", nombre, v.Plantilla.Texto)
			calculados = append(calculados, fmt.Sprintf("[ -n \"$%s\" ] || %s=%s", nombre, nombre, w.convertir(v.Plantilla.Texto, dentroDobles, true)))
			continue
		}
		fmt.Fprintf(&b, "%s=%s\n", nombre, sq(v.Dato.Texto))
	}
	if ls := escondidos(f.Valores()); len(ls) > 0 {
		b.WriteString("# un sí/no que no se pregunta cuenta como no\n" + strings.Join(ls, "\n") + "\n")
	}
	b.WriteString("\n# --- preparación ---\n")
	programas := r.Programas
	if len(programas) == 0 {
		programas = []string{n.Proveedor.Programa}
	}
	for _, p := range programas {
		fmt.Fprintf(&b, "command -v %s >/dev/null || { echo 'falta %s' >&2; exit 1; }\n", p, p)
	}
	fmt.Fprintf(&b, "DIR_FICHEROS=\"$(dirname \"$0\")/%s-ficheros\"\n", e.Nombre)
	fmt.Fprintf(&b, "nulo() { [ -z \"$1\" ] || [ \"$1\" = %s ]; }\n", sq(nulo(n)))
	b.WriteString("ok() { printf '[ok]   %s   %s\\n' \"$1\" \"$2\"; }\n")
	if len(w.guardados) > 0 {
		var vs []string
		for _, g := range w.guardados {
			vs = append(vs, variable(g)+"=''")
		}
		b.WriteString(strings.Join(vs, " ") + "\n")
	}
	if w.usaCuent {
		q := n.Proveedor.QuienSoy
		fmt.Fprintf(&b, "CUENTA=\"$(%s)\"\nCUENTA_FIN=\"${CUENTA: -4}\"\n", w.extraer(q.Orden, []string{q.Cuenta}, "\"${REGION}\""))
	}
	if w.usaIP {
		fmt.Fprintf(&b, "MI_IP=\"$(%s)/32\"\n", n.Proveedor.MiIP)
	}
	for _, l := range calculados {
		b.WriteString(l + "\n")
	}
	// Las carpetas con «crea»: donde un paso a mano pide copiar ficheros.
	for _, v := range f.Valores() {
		if v.Def.Tipo == "carpeta" && bool(v.Def.Crea) && f.Visible(v.Nombre) {
			fmt.Fprintf(&b, "mkdir -p \"${%s}\"\n", variable(v.Nombre))
		}
	}
	b.WriteString("\n")
	b.WriteString(cuerpo)
	if len(w.borrar) > 0 {
		b.WriteString("# para borrar lo creado, en orden inverso:\n")
		for i := len(w.borrar) - 1; i >= 0; i-- {
			b.WriteString("# " + w.borrar[i] + "\n")
		}
	}
	return b.String(), nil
}

// -----------------------------------------------------------------------------
// PASOS
// -----------------------------------------------------------------------------

func (w *escritor) linea(s string) { w.b.WriteString(w.sangria + s + "\n") }

func (w *escritor) cuerpo(pasos []archivo.Paso) string {
	for i, p := range pasos {
		w.paso(i+1, p)
	}
	return w.b.String()
}

func (w *escritor) paso(n int, p archivo.Paso) {
	t := p.Titulo
	if t == "" {
		t = p.ID
	}
	w.linea(fmt.Sprintf("# --- %d · %s ---", n, t))
	for _, l := range partir(strings.ToLower(strings.TrimSpace(p.Explica)), 74) {
		w.linea("# " + l)
	}
	if p.Calcula != nil {
		w.linea("# este paso calcula con una tarifa; no hay orden que lo haga. Hazlo con:")
		w.linea("#   nubeiro receta " + w.e.Nombre)
		w.linea("")
		return
	}
	antes := w.sangria
	if len(p.Cuando) > 0 {
		w.linea("if " + prueba(p.Cuando...) + "; then")
		w.sangria += "  "
	}
	if p.Manual != "" {
		// Un paso a mano: el guion lo dice y espera a que la persona lo haga.
		w.linea("echo " + w.convertir("a mano: "+strings.Join(strings.Fields(p.Manual), " "), dentroDobles, true))
		if s := strings.Join(strings.Fields(p.Sugiere), " "); s != "" {
			w.linea("echo " + w.convertir("  "+s, dentroDobles, true))
		}
		w.linea("read -r -p 'enter cuando esté hecho: ' _")
		w.cerrar(p, antes)
		return
	}
	w.etqPaso = p.Etiquetas
	w.region = "\"${REGION}\""
	if p.Region != "" {
		w.region = w.convertir(p.Region, fueraComillas, true)
	}
	if p.Repite != "" {
		lista := variable(p.Repite)
		switch campos := w.campos[p.Repite]; {
		case w.f.Valor(p.Repite) != nil && w.f.Valor(p.Repite).Dato.EsLista:
			w.linea(fmt.Sprintf("for ELEMENTO in \"${%s[@]}\"; do", lista))
		case len(campos) == 0:
			// MOTIVO -> Lo guardado llega como texto con los ids separados
			// por tabuladores: se parte por palabras.
			w.linea("for ELEMENTO in ${" + lista + "}; do")
			w.linea("  nulo \"$ELEMENTO\" && continue")
		default:
			var vs []string
			for _, c := range campos {
				vs = append(vs, variable("el_"+c))
			}
			w.linea("while IFS=$'\\t' read -r " + strings.Join(vs, " ") + "; do")
			w.linea("  nulo \"$" + vs[0] + "\" && continue")
		}
		w.sangria += "  "
		w.enRepite = true
	}
	if p.Usa != "" {
		w.usa(t, p)
	} else {
		w.tramo(t, p)
	}
	if p.Repite != "" {
		w.enRepite = false
		w.sangria = strings.TrimSuffix(w.sangria, "  ")
		if len(w.campos[p.Repite]) > 0 && (w.f.Valor(p.Repite) == nil || !w.f.Valor(p.Repite).Dato.EsLista) {
			w.linea("done <<< \"${" + variable(p.Repite) + "}\"")
		} else {
			w.linea("done")
		}
	}
	w.cerrar(p, antes)
}

func (w *escritor) cerrar(p archivo.Paso, antes string) {
	if len(p.Cuando) > 0 {
		w.sangria = antes
		w.linea("fi")
	}
	w.sangria = antes
	w.linea("")
}

// usa escribe los pasos de una pieza con lo que le da el paso.
func (w *escritor) usa(t string, p archivo.Paso) {
	pz, ok := w.n.BuscarPieza(p.Usa)
	if !ok {
		w.err = fmt.Errorf("paso «%s»: no hay ninguna pieza «%s»", p.ID, p.Usa)
		return
	}
	pf, err := valores.Nuevo(&pz.Valor.Cabecera, w.f.Perfil(), w.n.Proveedor)
	if err != nil {
		w.err = err
		return
	}
	for _, v := range pf.Valores() {
		if d, dado := p.Con.Mapa[v.Nombre]; dado {
			w.linea(variable(v.Nombre) + "=" + w.convertir(d.Texto, dentroDobles, true))
		} else if usaContexto(v) {
			w.linea(variable(v.Nombre) + "=" + w.convertir(v.Plantilla.Texto, dentroDobles, true))
		} else if v.Dato.Texto != "" {
			w.linea(variable(v.Nombre) + "=" + sq(v.Texto()))
		}
	}
	for _, l := range escondidos(pf.Valores()) {
		w.linea(l)
	}
	w.leer, w.actual = pz.Fichero, pf
	for _, sp := range pz.Valor.Pasos {
		st := sp.Titulo
		if st == "" {
			st = t
		}
		region := w.region
		if sp.Region != "" {
			w.region = w.convertir(sp.Region, fueraComillas, true)
		}
		// El «cuando» de un paso de la pieza se decide al correr el guion,
		// con los valores de la pieza recién puestos.
		antes := w.sangria
		if len(sp.Cuando) > 0 {
			w.linea("if " + prueba(sp.Cuando...) + "; then")
			w.sangria += "  "
		}
		w.tramo(st, sp)
		if len(sp.Cuando) > 0 {
			w.sangria = antes
			w.linea("fi")
		}
		w.region = region
	}
	w.leer, w.actual = w.e.Fichero, nil
	// «guarda» en un paso con «usa» renombra lo que guardó la pieza.
	for _, k := range p.Guarda.Claves {
		if !slices.Contains(w.guardados, k) {
			w.guardados = append(w.guardados, k)
		}
		w.linea(variable(k) + "=\"${" + variable(p.Guarda.Mapa[k]) + "}\"")
	}
}

// tramo escribe existe, orden, espera y lo que se guarda de un paso.
func (w *escritor) tramo(t string, p archivo.Paso) {
	guarda := p.Guarda
	for _, k := range append(append([]string{}, p.GuardaSiExiste.Claves...), p.Guarda.Claves...) {
		if !slices.Contains(w.guardados, k) {
			w.guardados = append(w.guardados, k)
		}
	}
	if p.Espera != nil {
		for _, k := range p.Espera.Guarda.Claves {
			if !slices.Contains(w.guardados, k) {
				w.guardados = append(w.guardados, k)
			}
		}
	}
	crear := func() {
		if p.Orden == "" {
			return
		}
		if g := p.GuardaEnFichero; g != nil {
			ruta := w.convertir(g.Ruta, dentroDobles, false)
			ruta = strings.Replace(ruta, "~/", "${HOME}/", 1)
			orden := w.orden(p.Orden, []string{"secreto"}, archivo.Ordenado[string]{Claves: []string{"secreto"}, Mapa: map[string]string{"secreto": g.Extrae}}) + w.opciones(p)
			w.ficheros()
			w.ponerOpciones()
			w.linea("RUTA=\"" + ruta + "\"")
			w.linea("if [ -e \"$RUTA\" ]; then echo \"ya existe $RUTA; no se pisa\" >&2; exit 1; fi")
			w.linea("mkdir -p \"$(dirname \"$RUTA\")\"")
			w.linea("( umask 077; " + orden + " > \"$RUTA\" )")
			w.linea("ok " + sq(t) + " \"$RUTA\"")
			if len(guarda.Claves) > 0 {
				w.linea("# lo que guarda este paso (" + strings.Join(guarda.Claves, ", ") + ") no se saca en el guion: la respuesta solo va al fichero")
			}
			return
		}
		orden := w.orden(p.Orden, guarda.Claves, w.conCampos(guarda)) + w.opciones(p)
		if p.Entrada != "" {
			orden = w.orden(p.Entrada, nil, archivo.Ordenado[string]{}) + " | " + orden
		}
		w.ficheros()
		w.ponerOpciones()
		if len(guarda.Claves) > 0 {
			antes, despues := leerEn(guarda.Claves)
			w.linea(antes + orden + despues)
			w.linea("ok " + sq(t) + " \"$" + variable(guarda.Claves[0]) + "\"")
		} else {
			w.linea(orden + " >/dev/null")
			w.linea("ok " + sq(t) + " 'hecho'")
		}
	}
	switch {
	case p.SoloLee():
		crear()
	case p.Existe != "" && len(p.GuardaSiExiste.Claves) > 0:
		consulta := w.orden(p.Existe, p.GuardaSiExiste.Claves, p.GuardaSiExiste)
		w.ficheros()
		if len(p.GuardaSiExiste.Claves) == 1 {
			v := variable(p.GuardaSiExiste.Claves[0])
			w.linea(v + "=\"$(" + consulta + " 2>/dev/null)\" || " + v + "=''")
		} else {
			antes, despues := leerEn(p.GuardaSiExiste.Claves)
			w.linea(antes + consulta + " 2>/dev/null" + despues + " || true")
		}
		var nulos []string
		for _, k := range p.GuardaSiExiste.Claves {
			nulos = append(nulos, "nulo \"$"+variable(k)+"\"")
		}
		w.linea("if " + strings.Join(nulos, " || ") + "; then")
		w.sangria += "  "
		crear()
		w.sangria = strings.TrimSuffix(w.sangria, "  ")
		w.linea("else")
		w.linea("  ok " + sq(t) + " \"$" + variable(p.GuardaSiExiste.Claves[0]) + " · ya existía, se reutiliza\"")
		w.linea("fi")
	case p.Existe != "":
		w.linea("if " + w.orden(p.Existe, nil, archivo.Ordenado[string]{}) + " >/dev/null 2>&1; then")
		w.linea("  ok " + sq(t) + " 'ya existía, se reutiliza'")
		w.linea("else")
		w.sangria += "  "
		crear()
		w.sangria = strings.TrimSuffix(w.sangria, "  ")
		w.linea("fi")
	default:
		crear()
	}
	if p.Espera != nil {
		w.espera(t, p.Espera)
	}
	if len(p.Deshace) > 0 && !p.Deshace.No() {
		for i, d := range p.Deshace {
			b := w.orden(d, nil, archivo.Ordenado[string]{})
			if pr := p.DeshacePreguntas[i]; pr != nil {
				b += "   # se repite hasta que «" + pr.Extrae + "» sea «" + pr.Hasta + "»"
			}
			w.borrar = append(w.borrar, b)
		}
	}
}

// espera escribe la espera: el «wait» tal cual, o un bucle que pregunta.
func (w *escritor) espera(t string, e *archivo.Espera) {
	if e.EsWait {
		w.linea(w.orden(e.Orden, nil, archivo.Ordenado[string]{}) + " >/dev/null")
		return
	}
	cada, maximo := int(e.Cada.Seconds()), int(e.Maximo.Seconds())
	if cada <= 0 {
		cada = 15
	}
	if maximo <= 0 {
		maximo = 600
	}
	vueltas := maximo/cada + 1
	consulta := w.orden(e.Orden, []string{"estado"}, archivo.Ordenado[string]{Claves: []string{"estado"}, Mapa: map[string]string{"estado": e.Extrae}})
	w.linea("ESTADO=''")
	w.linea(fmt.Sprintf("for _ in $(seq 1 %d); do", vueltas))
	w.linea("  ESTADO=\"$(" + consulta + ")\"")
	// MOTIVO -> Con su salida de texto, aws escribe los sí/no como «True» y
	// «False»: buscando «true», la espera del guion no acababa nunca.
	g := w.n.Proveedor.Guion
	hasta := "\"" + w.convertir(g.EnTexto(e.Hasta), dentroDobles, false) + "\""
	w.linea("  [ \"$ESTADO\" = " + hasta + " ] && break")
	if e.FallaSi != "" {
		w.linea("  if [ \"$ESTADO\" = \"" + w.convertir(g.EnTexto(e.FallaSi), dentroDobles, false) + "\" ]; then echo \"" + t + ": la espera terminó en «$ESTADO»\" >&2; exit 1; fi")
	}
	w.linea(fmt.Sprintf("  sleep %d", cada))
	w.linea("done")
	w.linea("[ \"$ESTADO\" = " + hasta + " ] || { echo \"" + t + ": se acabó el tiempo y sigue en «$ESTADO»\" >&2; exit 1; }")
	if len(e.Guarda.Claves) > 0 {
		antes, despues := leerEn(e.Guarda.Claves)
		w.linea(antes + w.orden(e.Orden, e.Guarda.Claves, e.Guarda) + despues)
	}
}

// leerEn guarda la salida de una orden en variables: una con «X="$(…)"»,
// varias con «read -r X Y < <(…)». Da lo que va antes y después de la orden.
func leerEn(claves []string) (antes, despues string) {
	if len(claves) == 1 {
		return variable(claves[0]) + "=\"$(", ")\""
	}
	var vs []string
	for _, k := range claves {
		vs = append(vs, variable(k))
	}
	return "read -r " + strings.Join(vs, " ") + " < <(", ")"
}

// ficheros escribe antes de la orden los ficheros que usa.
func (w *escritor) ficheros() {
	for _, f := range w.pre {
		w.b.WriteString(f)
	}
	w.pre = nil
}

// -----------------------------------------------------------------------------
// ÓRDENES
// -----------------------------------------------------------------------------

// orden escribe una orden del guion: sustituciones como variables de bash,
// lo que añade el proveedor y, si se saca algo, la consulta.
func (w *escritor) orden(plantilla string, claves []string, guarda archivo.Ordenado[string]) string {
	linea := w.convertir(strings.Join(strings.Fields(plantilla), " "), fueraComillas, false)
	campos := strings.Fields(plantilla)
	if len(campos) == 0 || campos[0] != w.n.Proveedor.Programa {
		return linea
	}
	a := w.n.Proveedor.Anade
	var extra []string
	if len(a.Perfil) > 0 {
		extra = append(extra, reemplazar(a.Perfil, "{perfil}", "\"${PERFIL}\"")...)
	}
	if len(a.Region) > 0 {
		extra = append(extra, reemplazar(a.Region, "{region}", w.region)...)
	}
	siempre := a.Siempre
	if len(claves) > 0 {
		siempre = quitar(siempre, w.n.Proveedor.Guion.Quita)
	}
	extra = append(extra, siempre...)
	if len(claves) > 0 {
		var qs []string
		for _, k := range claves {
			qs = append(qs, guarda.Mapa[k])
		}
		consulta := qs[0]
		if len(qs) > 1 {
			consulta = "[" + strings.Join(qs, ",") + "]"
		}
		for _, x := range w.n.Proveedor.Guion.Extrae {
			extra = append(extra, strings.ReplaceAll(x, "{consulta}", w.consulta(consulta)))
		}
	}
	return linea + " " + strings.Join(extra, " ")
}

// extraer es una orden que saca unos campos de su respuesta.
func (w *escritor) extraer(orden string, consultas []string, region string) string {
	antes := w.region
	w.region = region
	o := w.orden(orden, []string{"x"}, archivo.Ordenado[string]{Claves: []string{"x"}, Mapa: map[string]string{"x": strings.Join(consultas, ",")}})
	w.region = antes
	return o
}

func reemplazar(l []string, marca, por string) []string {
	out := make([]string, len(l))
	for i, x := range l {
		out[i] = strings.ReplaceAll(x, marca, por)
	}
	return out
}

// quitar saca de l la secuencia q (por ejemplo, «--output json»).
func quitar(l, q []string) []string {
	if len(q) == 0 {
		return l
	}
	for i := 0; i+len(q) <= len(l); i++ {
		if slices.Equal(l[i:i+len(q)], q) {
			return append(append([]string{}, l[:i]...), l[i+len(q):]...)
		}
	}
	return l
}

type comillas int

const (
	fueraComillas comillas = iota
	dentroSimples
	dentroDobles
)

// convertir cambia las «{…}» por variables de bash según las comillas en las
// que caen. comoValor la cita entera (para una asignación).
func (w *escritor) convertir(texto string, inicio comillas, comoValor bool) string {
	if comoValor && inicio == dentroDobles {
		return "\"" + w.convertir(texto, dentroDobles, false) + "\""
	}
	var b strings.Builder
	estado := inicio
	for i := 0; i < len(texto); i++ {
		c := texto[i]
		if c == '{' {
			fin := strings.IndexByte(texto[i:], '}')
			if fin > 0 {
				ms, err := archivo.Marcas(texto[i : i+fin+1])
				if err == nil && len(ms) == 1 {
					b.WriteString(w.marca(ms[0], estado))
					i += fin
					continue
				}
			}
		}
		switch {
		case c == '\'' && estado == fueraComillas:
			estado = dentroSimples
		case c == '\'' && estado == dentroSimples:
			estado = fueraComillas
		case c == '"' && estado == fueraComillas:
			estado = dentroDobles
		case c == '"' && estado == dentroDobles:
			estado = fueraComillas
		}
		b.WriteByte(c)
	}
	return b.String()
}

// ref escribe una variable según dónde cae.
func ref(nombre string, estado comillas, lista bool) string {
	switch {
	case lista && estado == fueraComillas:
		return "\"${" + nombre + "[@]}\""
	case lista:
		nombre += "_COMAS"
	}
	switch estado {
	case dentroSimples:
		return "'\"${" + nombre + "}\"'"
	case dentroDobles:
		return "${" + nombre + "}"
	}
	return "\"${" + nombre + "}\""
}

// literal escribe un texto fijo según dónde cae.
func literal(s string, estado comillas) string {
	switch estado {
	case dentroSimples:
		return strings.ReplaceAll(s, "'", `'\''`)
	case dentroDobles:
		return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "$", `\$`, "`", "\\`").Replace(s)
	}
	return sq(s)
}

func (w *escritor) marca(m archivo.Marca, estado comillas) string {
	switch m.Clase {
	case "patron":
		v, err := w.f.Resolver("{" + m.Texto + "}")
		if err != nil {
			w.err = err
		}
		return literal(v, estado)
	case "etiquetas":
		return w.etiquetas(m.Nombre, m.Papel)
	case "fichero64":
		w.fichero(m.Nombre)
		b64 := "$(base64 -w0 \"${DIR_FICHEROS}/" + m.Nombre + "\")"
		switch estado {
		case dentroDobles:
			return b64
		case dentroSimples:
			return "'\"" + b64 + "\"'"
		}
		return "\"" + b64 + "\""
	case "fichero":
		w.fichero(m.Nombre)
		return ref("DIR_FICHEROS", estado, false)[:len(ref("DIR_FICHEROS", estado, false))-closeLen(estado)] + "/" + m.Nombre + closeStr(estado)
	}
	switch m.Nombre {
	case "perfil":
		d, _ := w.f.Perfil().Dato(m.Campo)
		return literal(d, estado)
	case "cuenta":
		w.usaCuent = true
		if m.Campo == "fin" {
			return ref("CUENTA_FIN", estado, false)
		}
		return ref("CUENTA", estado, false)
	case "mi_ip":
		w.usaIP = true
		return ref("MI_IP", estado, false)
	case "region":
		return strings.Trim(w.region, "\"")
	case "elemento":
		if m.Campo != "" {
			return ref(variable("el_"+m.Campo), estado, false)
		}
		return ref("ELEMENTO", estado, false)
	}
	if v := w.f.Valor(m.Nombre); v != nil {
		return ref(variable(m.Nombre), estado, v.Dato.EsLista)
	}
	return ref(variable(m.Nombre), estado, false)
}

func closeLen(e comillas) int {
	if e == fueraComillas || e == dentroSimples {
		return 1
	}
	return 0
}

func closeStr(e comillas) string {
	switch e {
	case fueraComillas:
		return "\""
	case dentroSimples:
		return "\"'"
	}
	return ""
}

// etiquetas escribe la opción de etiquetas: Name desde su variable, las del
// perfil y la receta ya resueltas.
func (w *escritor) etiquetas(tipo, valorNombre string) string {
	cfg := w.n.Proveedor.Etiquetas
	if valorNombre == "" {
		valorNombre = tipo + "_nombre"
	}
	type par struct{ k, v string }
	var pares []par
	poner := func(k, v string) {
		for i := range pares {
			if pares[i].k == k {
				pares[i].v = v
				return
			}
		}
		pares = append(pares, par{k, v})
	}
	form := w.f
	if w.actual != nil {
		form = w.actual
	}
	if form.Valor(valorNombre) != nil || slices.Contains(w.guardados, valorNombre) {
		poner("Name", "${"+variable(valorNombre)+"}")
	}
	for _, p := range w.f.Perfil().Etiquetas {
		v, _ := w.f.Resolver(p.Valor)
		poner(p.Clave, literal(v, dentroDobles))
	}
	cab := w.e.Valor.Etiquetas
	for _, k := range cab.Claves {
		poner(k, w.convertir(cab.Mapa[k], dentroDobles, false))
	}
	for _, k := range w.etqPaso.Claves {
		poner(k, w.convertir(w.etqPaso.Mapa[k], dentroDobles, false))
	}
	// MOTIVO -> Una etiqueta sin valor no se pone: aws no lee «Value=» y el
	// guion entero fallaba (visto en el lab con un «proyecto» sin dar). Las
	// que son un valor del guion solo van si ese valor tiene algo, con la
	// forma de bash «${VAR:+…}», y van detrás de las que van siempre para que
	// la coma de delante sea suya. «Name» va siempre.
	var fijas, siHay []string
	for _, p := range pares {
		if m := soloUnaVariable.FindStringSubmatch(p.v); m != nil && p.k != "Name" {
			// Dentro de «${VAR:+…}», las llaves de cierre que son texto van escapadas.
			una := strings.NewReplacer("{clave}", p.k, "{valor}", "\x00").Replace(cfg.Una)
			una = strings.ReplaceAll(strings.ReplaceAll(una, "}", `\}`), "\x00", p.v)
			siHay = append(siHay, "${"+m[1]+":+,"+una+"}")
			continue
		}
		fijas = append(fijas, strings.NewReplacer("{clave}", p.k, "{valor}", p.v).Replace(cfg.Una))
	}
	lista := strings.Join(fijas, ",")
	if len(fijas) == 0 && len(siHay) > 0 {
		// Sin ninguna que vaya siempre no hay a quién ponerle la coma: la
		// primera va tal cual, como antes.
		p := pares[0]
		lista = strings.NewReplacer("{clave}", p.k, "{valor}", p.v).Replace(cfg.Una)
		siHay = siHay[1:]
	}
	arg := strings.NewReplacer("{tipo}", tipo, "{lista}", lista+strings.Join(siHay, "")).Replace(cfg.Forma)
	return cfg.Opcion + " \"" + arg + "\""
}

// soloUnaVariable es un valor que es una variable del guion y nada más.
var soloUnaVariable = regexp.MustCompile(`^\$\{([A-Z_][A-Z0-9_]*)\}$`)

var reMarcaFichero = regexp.MustCompile(`\$?\{([A-Za-z_][A-Za-z0-9_]*(?:[.:][A-Za-z0-9_.:-]+)?)\}`)

// fichero apunta que hay que escribir un fichero antes de la orden: un
// heredoc en el que solo las sustituciones de nubeiro se expanden.
func (w *escritor) fichero(nombre string) {
	if slices.Contains(w.leyendo, nombre) {
		w.err = fmt.Errorf("el fichero «%s» se usa a sí mismo", nombre)
		return
	}
	w.leyendo = append(w.leyendo, nombre)
	defer func() { w.leyendo = w.leyendo[:len(w.leyendo)-1] }()
	datos, err := w.leer(nombre)
	if err != nil {
		w.err = fmt.Errorf("no hay ningún fichero «%s» junto a la receta", nombre)
		return
	}
	// GUARD -> El heredoc se expande; lo del fichero que parece bash ($, `,
	// \) se escapa para que llegue igual a la máquina.
	escapado := strings.NewReplacer(`\`, `\\`, "$", `\$`, "`", "\\`").Replace(string(datos))
	escapado = regexp.MustCompile(`\\\$\{`).ReplaceAllString(escapado, `\${`)
	cuerpo := reMarcaFichero.ReplaceAllStringFunc(escapado, func(s string) string {
		if strings.HasPrefix(s, "$") || strings.HasPrefix(s, `\$`) {
			return s
		}
		return w.marca(archivoMarca(s[1:len(s)-1]), dentroDobles)
	})
	marca := "NUBEIRO_" + variable(strings.TrimSuffix(nombre, ".sh"))
	var b strings.Builder
	b.WriteString(w.sangria + "mkdir -p \"$DIR_FICHEROS\"\n")
	b.WriteString(w.sangria + "cat > \"${DIR_FICHEROS}/" + nombre + "\" <<" + marca + "\n" + cuerpo)
	if !strings.HasSuffix(cuerpo, "\n") {
		b.WriteString("\n")
	}
	b.WriteString(marca + "\n")
	w.pre = append(w.pre, b.String())
}

func archivoMarca(dentro string) archivo.Marca {
	ms, err := archivo.Marcas("{" + dentro + "}")
	if err != nil || len(ms) == 0 {
		return archivo.Marca{Texto: dentro, Nombre: dentro}
	}
	return ms[0]
}

// -----------------------------------------------------------------------------
// UTILIDADES
// -----------------------------------------------------------------------------

var noAlnum = regexp.MustCompile(`[^A-Za-z0-9]+`)

// usaContexto dice si un valor sale de una plantilla con la cuenta o la
// región, que en el guion se calculan al correr. Uno que has fijado tú no.
func usaContexto(v *valores.Valor) bool {
	if v.Origen == valores.Tu || v.Plantilla.EsLista {
		return false
	}
	ms, err := archivo.Marcas(v.Plantilla.Texto)
	if err != nil {
		return false
	}
	for _, m := range ms {
		if m.Clase == "" && (m.Nombre == "cuenta" || m.Nombre == "region") {
			return true
		}
	}
	return false
}

// variable es el nombre de bash de un valor o guardado: «vpc_id» → VPC_ID.
// Los que chocarían con las del guion llevan V_ delante.
func variable(nombre string) string {
	v := strings.ToUpper(noAlnum.ReplaceAllString(nombre, "_"))
	if slices.Contains([]string{"PERFIL", "REGION", "CUENTA", "CUENTA_FIN", "MI_IP", "ELEMENTO", "ESTADO", "DIR_FICHEROS"}, v) {
		return "V_" + v
	}
	return v
}

// sq cita un texto entre comillas simples.
// escondidos pone a no, en bash, los sí/no cuyo «cuando» no se cumple: la
// misma regla que el formulario, también si se editan los valores a mano.
func escondidos(vs []*valores.Valor) []string {
	var ls []string
	for _, v := range vs {
		if v.Def.Tipo == "si_no" && strings.TrimSpace(v.Def.Cuando) != "" {
			ls = append(ls, prueba(v.Def.Cuando)+" || "+variable(v.Nombre)+"='no'")
		}
	}
	return ls
}

// prueba es la condición de bash de un «cuando»: [ "$NAT" = 'sí' ], unidas
// con && si son varias.
func prueba(cuando ...string) string {
	var ps []string
	for _, c := range cuando {
		valor, negada := archivo.Condicion(c)
		op := "="
		if negada {
			op = "!="
		}
		ps = append(ps, fmt.Sprintf("[ \"$%s\" %s 'sí' ]", variable(valor), op))
	}
	return strings.Join(ps, " && ")
}

// opciones prepara el array OPCIONES con las opciones de un paso según sus
// sí/no, y da cómo se añade a la orden. Va al final: a aws le da igual el
// orden de las opciones.
func (w *escritor) opciones(p archivo.Paso) string {
	if len(p.Opciones.Claves) == 0 {
		return ""
	}
	w.opcs = []string{"OPCIONES=()"}
	for _, c := range p.Opciones.Claves {
		texto := w.convertir(strings.Join(strings.Fields(p.Opciones.Mapa[c]), " "), fueraComillas, false)
		w.opcs = append(w.opcs, "if "+prueba(archivo.CuandoDeOpcion(c)...)+"; then OPCIONES+=("+texto+"); fi")
	}
	return " \"${OPCIONES[@]}\""
}

func (w *escritor) ponerOpciones() {
	for _, l := range w.opcs {
		w.linea(l)
	}
	w.opcs = nil
}

// consulta cita una expresión de JMESPath; lo que lleva entre llaves
// («{subred_id}») va como variable de bash, fuera de las comillas simples.
func (w *escritor) consulta(x string) string {
	if len(archivo.MarcasLaxas(x)) == 0 {
		return sq(x)
	}
	const corte = "\x00"
	partido, _ := archivo.ReemplazarLaxas(x, func(m archivo.Marca) (string, error) {
		return corte + w.marca(m, fueraComillas) + corte, nil
	})
	var b strings.Builder
	for i, trozo := range strings.Split(partido, corte) {
		if i%2 == 1 {
			b.WriteString(trozo)
			continue
		}
		// MOTIVO -> Las comillas de los bordes van sueltas (\') para no dejar
		// '' vacías junto a la variable.
		medio := strings.TrimRight(strings.TrimLeft(trozo, "'"), "'")
		izq := len(trozo) - len(strings.TrimLeft(trozo, "'"))
		der := len(trozo) - len(strings.TrimRight(trozo, "'"))
		if medio == "" {
			izq, der = len(trozo), 0
		}
		b.WriteString(strings.Repeat(`\'`, izq))
		if medio != "" {
			b.WriteString(sq(medio))
		}
		b.WriteString(strings.Repeat(`\'`, der))
	}
	return b.String()
}

func sq(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

func nulo(n *archivo.Nube) string {
	if n.Proveedor.Guion.Nulo != "" {
		return n.Proveedor.Guion.Nulo
	}
	return "null"
}

func partir(s string, n int) []string {
	var out []string
	actual := ""
	for _, p := range strings.Fields(s) {
		if actual != "" && len([]rune(actual))+1+len([]rune(p)) > n {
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

// camposRepetidos mira, por cada paso que repite sobre algo guardado, qué
// campos de sus elementos usa ({elemento.Key}), en el orden en que salen.
func camposRepetidos(pasos []archivo.Paso, f *valores.Formulario) map[string][]string {
	out := map[string][]string{}
	for _, p := range pasos {
		if p.Repite == "" || (f.Valor(p.Repite) != nil && f.Valor(p.Repite).Dato.EsLista) {
			continue
		}
		textos := append([]string{p.Orden, p.Existe}, p.Deshace...)
		for _, k := range p.Opciones.Claves {
			textos = append(textos, p.Opciones.Mapa[k])
		}
		for _, k := range p.Con.Claves {
			textos = append(textos, p.Con.Mapa[k].Texto)
			textos = append(textos, p.Con.Mapa[k].Lista...)
		}
		if p.Espera != nil {
			textos = append(textos, p.Espera.Orden)
		}
		for _, t := range textos {
			ms, _ := archivo.Marcas(t)
			for _, m := range ms {
				if m.Clase == "" && m.Nombre == "elemento" && m.Campo != "" && !slices.Contains(out[p.Repite], m.Campo) {
					out[p.Repite] = append(out[p.Repite], m.Campo)
				}
			}
		}
	}
	return out
}

// conCampos cambia la consulta de lo guardado sobre lo que luego se repite
// con campos: una fila por elemento, con sus campos en orden y separados por
// tabuladores, que el bucle lee con read.
func (w *escritor) conCampos(g archivo.Ordenado[string]) archivo.Ordenado[string] {
	out := archivo.Ordenado[string]{Claves: g.Claves, Mapa: map[string]string{}}
	for _, k := range g.Claves {
		out.Mapa[k] = g.Mapa[k]
		if cs := w.campos[k]; len(cs) > 0 {
			out.Mapa[k] = g.Mapa[k] + " | [].[" + strings.Join(cs, ", ") + "]"
		}
	}
	return out
}
