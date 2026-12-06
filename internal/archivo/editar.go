package archivo

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// =============================================================================
// [DATA] CAMBIAR UN DATO DE UN YAML
// Las opciones se guardan en archivos que también se editan a mano, con sus
// comentarios. Aquí se cambia, se quita o se renombra una clave tocando solo
// sus líneas: el resto del archivo sale byte a byte como entró.
// =============================================================================

// Poner deja dato en la clave de esa ruta («defecto», «disco», «gib»). Si la
// clave no está, la añade donde le toca, creando los grupos que falten.
func Poner(datos []byte, ruta []string, dato string) ([]byte, error) {
	if strings.ContainsAny(dato, "\n\r") {
		return nil, errors.New("el dato tiene que caber en una sola línea")
	}
	t, err := abrirTexto(datos, ruta)
	if err != nil {
		return nil, err
	}
	escrito, valor := datoYAML(dato, false)
	h := t.buscar(ruta)
	var fuera []byte
	switch {
	case len(h.faltan) == 0:
		if fuera, valor, err = t.cambiar(h, dato); err != nil {
			return nil, err
		}
	default:
		if fuera, err = t.añadir(h, escrito); err != nil {
			return nil, err
		}
	}
	return t.comprobar(fuera, func(arbol map[string]any) { ponerEnArbol(arbol, ruta, valor) })
}

// Quitar borra la clave de esa ruta con todo lo que cuelga de ella. Si no
// está, devuelve el archivo como entró.
func Quitar(datos []byte, ruta []string) ([]byte, error) {
	t, err := abrirTexto(datos, ruta)
	if err != nil {
		return nil, err
	}
	h := t.buscar(ruta)
	if len(h.faltan) > 0 {
		return datos, nil
	}
	var fuera []byte
	if h.enLlaves {
		fuera, err = t.quitarEntreLlaves(h)
	} else {
		desde, hasta := t.lineasDe(h.clave)
		fuera = t.sinLineas(desde, hasta)
	}
	if err != nil {
		return nil, err
	}
	return t.comprobar(fuera, func(arbol map[string]any) { quitarDeArbol(arbol, ruta) })
}

// Renombrar cambia el nombre de la última clave de la ruta y deja su dato.
func Renombrar(datos []byte, ruta []string, nueva string) ([]byte, error) {
	t, err := abrirTexto(datos, ruta)
	if err != nil {
		return nil, err
	}
	h := t.buscar(ruta)
	if len(h.faltan) > 0 {
		return nil, fmt.Errorf("no hay «%s»", strings.Join(ruta, "."))
	}
	hermana := append(append([]string{}, ruta[:len(ruta)-1]...), nueva)
	if len(t.buscar(hermana).faltan) == 0 {
		return nil, fmt.Errorf("ya hay «%s»", strings.Join(hermana, "."))
	}
	escrito, _ := datoYAML(nueva, false)
	ini := t.posicion(h.clave)
	fin, err := t.finEscalar(ini, h.clave, true)
	if err != nil {
		return nil, err
	}
	fuera := t.reemplazar(ini, fin, escrito)
	return t.comprobar(fuera, func(arbol map[string]any) {
		if padre, ok := grupoDeArbol(arbol, ruta[:len(ruta)-1]); ok {
			padre[nueva] = padre[ruta[len(ruta)-1]]
			delete(padre, ruta[len(ruta)-1])
		}
	})
}

// -----------------------------------------------------------------------------
// EL TEXTO Y SUS NODOS
// -----------------------------------------------------------------------------

// texto es un YAML con sus líneas y su árbol de nodos, que dicen en qué línea
// y columna está cada cosa.
type texto struct {
	datos  []byte
	lineas []int // dónde empieza cada línea, en bytes
	raiz   *yaml.Node
	antes  map[string]any
}

// hallazgo es hasta dónde se encontró una ruta.
type hallazgo struct {
	clave, valor *yaml.Node // la última clave encontrada y su valor; nil si no se pasó de la raíz
	grupo        *yaml.Node // el grupo donde se dejó de encontrar: ahí se añade lo que falta
	faltan       []string   // las claves que no están, en orden
	enLlaves     bool       // la última clave encontrada está en un grupo entre llaves
	noGrupo      bool       // se llegó a algo que no es un grupo y la ruta seguía
}

func abrirTexto(datos []byte, ruta []string) (*texto, error) {
	if len(ruta) == 0 {
		return nil, errors.New("falta la clave")
	}
	for _, r := range ruta {
		if r == "" {
			return nil, errors.New("una clave no puede estar vacía")
		}
	}
	t := &texto{datos: datos, lineas: []int{0}}
	for i, b := range datos {
		if b == '\n' && i+1 < len(datos) {
			t.lineas = append(t.lineas, i+1)
		}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(datos, &doc); err != nil {
		return nil, traducir(err)
	}
	if err := yaml.Unmarshal(datos, &t.antes); err != nil {
		return nil, traducir(err)
	}
	if t.antes == nil {
		t.antes = map[string]any{}
	}
	if doc.Kind == yaml.DocumentNode && len(doc.Content) == 1 {
		t.raiz = doc.Content[0]
		if t.raiz.Kind != yaml.MappingNode {
			return nil, errors.New("el archivo no es un grupo de claves")
		}
	}
	return t, nil
}

func (t *texto) buscar(ruta []string) hallazgo {
	h := hallazgo{grupo: t.raiz, faltan: ruta}
	for len(h.faltan) > 0 && h.grupo != nil {
		g := h.grupo
		if g.Kind != yaml.MappingNode {
			// Un grupo sin nada dentro («etiquetas:») se puede llenar; otra
			// cosa (un dato, una lista) no tiene claves.
			h.noGrupo = !vacio(g)
			return h
		}
		var k, v *yaml.Node
		for i := 0; i+1 < len(g.Content); i += 2 {
			if g.Content[i].Value == h.faltan[0] {
				k, v = g.Content[i], g.Content[i+1]
			}
		}
		if k == nil {
			return h
		}
		h.clave, h.valor, h.grupo = k, v, v
		h.enLlaves = g.Style&yaml.FlowStyle != 0
		h.faltan = h.faltan[1:]
	}
	return h
}

func vacio(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.Tag == "!!null" && n.Value == ""
}

// posicion es dónde empieza un nodo, en bytes.
// MOTIVO -> yaml cuenta las columnas en letras, no en bytes, y aquí hay tildes.
func (t *texto) posicion(n *yaml.Node) int {
	p := t.lineas[n.Line-1]
	for c := 1; c < n.Column && p < len(t.datos); c++ {
		_, ancho := utf8.DecodeRune(t.datos[p:])
		p += ancho
	}
	return p
}

func (t *texto) finLinea(p int) int {
	for p < len(t.datos) && t.datos[p] != '\n' {
		p++
	}
	return p
}

func (t *texto) reemplazar(ini, fin int, nuevo string) []byte {
	fuera := make([]byte, 0, len(t.datos)+len(nuevo))
	fuera = append(fuera, t.datos[:ini]...)
	fuera = append(fuera, nuevo...)
	return append(fuera, t.datos[fin:]...)
}

// finEscalar es dónde acaba un texto suelto que empieza en ini.
func (t *texto) finEscalar(ini int, n *yaml.Node, esClave bool) (int, error) {
	if n.Kind != yaml.ScalarNode {
		return 0, errors.New("es un grupo, no un dato")
	}
	if n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 || strings.Contains(n.Value, "\n") {
		return 0, errors.New("es un texto de varias líneas; cámbialo a mano")
	}
	d, fin := t.datos, t.finLinea(ini)
	switch {
	case ini < len(d) && d[ini] == '"':
		for p := ini + 1; p < fin; p++ {
			switch d[p] {
			case '\\':
				p++
			case '"':
				return p + 1, nil
			}
		}
	case ini < len(d) && d[ini] == '\'':
		for p := ini + 1; p < fin; p++ {
			if d[p] == '\'' {
				if p+1 < fin && d[p+1] == '\'' {
					p++
					continue
				}
				return p + 1, nil
			}
		}
	default:
		// Sin comillas, lo escrito es el valor tal cual.
		if p := ini + len(n.Value); p <= fin && string(d[ini:p]) == n.Value {
			return p, nil
		}
	}
	if esClave {
		return 0, errors.New("la clave está escrita de una forma que no sé cambiar; cámbiala a mano")
	}
	return 0, errors.New("el dato está escrito de una forma que no sé cambiar; cámbialo a mano")
}

// -----------------------------------------------------------------------------
// CAMBIAR Y AÑADIR
// -----------------------------------------------------------------------------

// cambiar pone el dato en una clave que ya está. Si estaba entre comillas,
// sigue entre comillas.
func (t *texto) cambiar(h hallazgo, dato string) ([]byte, any, error) {
	if h.valor.Kind != yaml.ScalarNode {
		return nil, nil, errors.New("es un grupo, no un dato: di cuál de sus claves")
	}
	if vacio(h.valor) {
		// «clave:» sin nada: el dato va detrás de los dos puntos.
		ini := t.posicion(h.clave)
		fin, err := t.finEscalar(ini, h.clave, true)
		if err != nil {
			return nil, nil, err
		}
		if fin >= len(t.datos) || t.datos[fin] != ':' {
			return nil, nil, errors.New("la clave está escrita de una forma que no sé cambiar; cámbiala a mano")
		}
		escrito, valor := datoYAML(dato, false)
		return t.reemplazar(fin+1, fin+1, " "+escrito), valor, nil
	}
	ini := t.posicion(h.valor)
	fin, err := t.finEscalar(ini, h.valor, false)
	if err != nil {
		return nil, nil, err
	}
	escrito, valor := datoYAML(dato, h.valor.Style&(yaml.DoubleQuotedStyle|yaml.SingleQuotedStyle) != 0)
	return t.reemplazar(ini, fin, escrito), valor, nil
}

// añadir escribe las claves que faltan, con el dato en la última.
func (t *texto) añadir(h hallazgo, escrito string) ([]byte, error) {
	if h.noGrupo {
		return nil, errors.New("«" + h.clave.Value + "» no es un grupo: no puede tener claves dentro")
	}
	switch {
	case h.grupo == nil:
		// Un archivo sin ninguna clave: va al final.
		return t.alFinal(len(t.datos), bloque(h.faltan, escrito, 0), len(strings.TrimSpace(string(t.datos))) > 0), nil
	case vacio(h.grupo):
		// Un grupo vacío: debajo de su clave, con una sangría más.
		_, hasta := t.lineasDe(h.clave)
		return t.alFinal(t.finDeLineas(hasta), bloque(h.faltan, escrito, h.clave.Column-1+2), false), nil
	case h.grupo.Style&yaml.FlowStyle != 0:
		return t.añadirEntreLlaves(h, escrito)
	case len(h.grupo.Content) == 0:
		return nil, errors.New("el grupo está escrito de una forma que no sé cambiar; cámbialo a mano")
	}
	ultima := h.grupo.Content[len(h.grupo.Content)-2]
	_, hasta := t.lineasDe(ultima)
	// MOTIVO -> Un grupo nuevo en lo más alto se separa con una línea en
	// blanco, como los que ya trae el archivo.
	return t.alFinal(t.finDeLineas(hasta), bloque(h.faltan, escrito, ultima.Column-1), h.grupo == t.raiz), nil
}

// bloque escribe «a:\n  b:\n    c: dato» con la sangría dada.
func bloque(claves []string, escrito string, sangria int) string {
	var b strings.Builder
	for i, c := range claves {
		k, _ := datoYAML(c, false)
		b.WriteString(strings.Repeat(" ", sangria+2*i) + k + ":")
		if i == len(claves)-1 {
			b.WriteString(" " + escrito)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// alFinal mete un bloque de líneas en p, que es un principio de línea o el
// final del archivo.
func (t *texto) alFinal(p int, lineas string, separado bool) []byte {
	antes := ""
	if p > 0 && t.datos[p-1] != '\n' {
		antes = "\n"
	}
	if separado {
		antes += "\n"
	}
	return t.reemplazar(p, p, antes+lineas)
}

// lineasDe son las líneas de una clave con todo lo suyo: la suya y las de
// debajo con más sangría. Los comentarios y blancos del final no son suyos.
func (t *texto) lineasDe(clave *yaml.Node) (desde, hasta int) {
	desde, hasta = clave.Line-1, clave.Line-1
	for i := desde + 1; i < len(t.lineas); i++ {
		l := t.linea(i)
		limpia := strings.TrimLeft(l, " ")
		if limpia == "" || strings.HasPrefix(limpia, "#") {
			continue
		}
		if len(l)-len(limpia) <= clave.Column-1 {
			break
		}
		hasta = i
	}
	return desde, hasta
}

func (t *texto) linea(i int) string {
	return strings.TrimRight(string(t.datos[t.lineas[i]:t.finLinea(t.lineas[i])]), "\r")
}

// finDeLineas es dónde empieza la línea siguiente a esa.
func (t *texto) finDeLineas(i int) int {
	if i+1 < len(t.lineas) {
		return t.lineas[i+1]
	}
	return len(t.datos)
}

// sinLineas quita unas líneas. Si iban separadas por una línea en blanco de
// lo de arriba y lo de abajo, se va también una de las dos: no quedan dos
// seguidas donde había un grupo, ni una suelta al final del archivo.
func (t *texto) sinLineas(desde, hasta int) []byte {
	enBlanco := func(i int) bool { return i >= len(t.lineas) || strings.TrimSpace(t.linea(i)) == "" }
	if desde > 0 && enBlanco(desde-1) && enBlanco(hasta+1) {
		desde--
	}
	return t.reemplazar(t.lineas[desde], t.finDeLineas(hasta), "")
}

// -----------------------------------------------------------------------------
// GRUPOS ENTRE LLAVES
// -----------------------------------------------------------------------------

// cierreDe es dónde está la llave que cierra el grupo que empieza en ini.
func (t *texto) cierreDe(ini int) (int, error) {
	d, hondo := t.datos, 0
	for p := ini; p < len(d); p++ {
		switch d[p] {
		case '"':
			for p++; p < len(d) && d[p] != '"'; p++ {
				if d[p] == '\\' {
					p++
				}
			}
		case '\'':
			for p++; p < len(d) && d[p] != '\''; p++ {
			}
		case '{', '[':
			hondo++
		case '}', ']':
			if hondo--; hondo == 0 {
				return p, nil
			}
		}
	}
	return 0, errors.New("el grupo entre llaves está escrito de una forma que no sé cambiar; cámbialo a mano")
}

func (t *texto) añadirEntreLlaves(h hallazgo, escrito string) ([]byte, error) {
	cierre, err := t.cierreDe(t.posicion(h.grupo))
	if err != nil {
		return nil, err
	}
	nuevo := ""
	for i, c := range h.faltan {
		k, _ := datoYAML(c, false)
		if nuevo += k + ": "; i < len(h.faltan)-1 {
			nuevo += "{ "
		}
	}
	nuevo += escrito + strings.Repeat(" }", len(h.faltan)-1)
	// Lo nuevo va pegado a lo último que hay; el hueco de antes de la llave
	// se conserva.
	p := cierre
	for p > 0 && t.datos[p-1] == ' ' {
		p--
	}
	hueco := string(t.datos[p:cierre])
	if len(h.grupo.Content) == 0 {
		return t.reemplazar(p, cierre, " "+nuevo+" "), nil
	}
	return t.reemplazar(p, cierre, ", "+nuevo+hueco), nil
}

func (t *texto) quitarEntreLlaves(h hallazgo) ([]byte, error) {
	ini := t.posicion(h.clave)
	var fin int
	var err error
	switch h.valor.Kind {
	case yaml.ScalarNode:
		if vacio(h.valor) {
			return nil, errors.New("la clave está escrita de una forma que no sé quitar; quítala a mano")
		}
		fin, err = t.finEscalar(t.posicion(h.valor), h.valor, false)
	default:
		if fin, err = t.cierreDe(t.posicion(h.valor)); err == nil {
			fin++
		}
	}
	if err != nil {
		return nil, err
	}
	d := t.datos
	// Se va con su coma: la de detrás o, si es la última, la de delante.
	p := fin
	for p < len(d) && d[p] == ' ' {
		p++
	}
	if p < len(d) && d[p] == ',' {
		for p++; p < len(d) && d[p] == ' '; p++ {
		}
		return t.reemplazar(ini, p, ""), nil
	}
	q := ini
	for q > 0 && d[q-1] == ' ' {
		q--
	}
	if q > 0 && d[q-1] == ',' {
		return t.reemplazar(q-1, fin, ""), nil
	}
	return t.reemplazar(ini, fin, ""), nil
}

// -----------------------------------------------------------------------------
// ESCRIBIR UN DATO Y COMPROBAR EL RESULTADO
// -----------------------------------------------------------------------------

var sinComillas = regexp.MustCompile(`^[\p{L}\p{N}_@%+=./]([\p{L}\p{N} _@%+=./-]*[\p{L}\p{N}_@%+=./-])?$`)

// datoYAML escribe un dato como texto de YAML y dice qué leerá yaml de él.
// Va sin comillas solo si así se lee igual que se escribió.
func datoYAML(dato string, comillas bool) (string, any) {
	if !comillas && sinComillas.MatchString(dato) {
		var leido any
		if err := yaml.Unmarshal([]byte(dato), &leido); err == nil && leido != nil && fmt.Sprint(leido) == dato {
			return dato, leido
		}
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(dato) + `"`, dato
}

// comprobar relee el resultado y mira que solo haya cambiado lo pedido.
// BLINDAJE -> Estos archivos son de quien los escribe: si el cambio toca
// cualquier otra cosa, o deja algo que no se lee, no se guarda.
func (t *texto) comprobar(fuera []byte, esperado func(map[string]any)) ([]byte, error) {
	var ahora map[string]any
	if err := yaml.Unmarshal(fuera, &ahora); err != nil {
		return nil, errors.New("el cambio dejaría el archivo sin poder leerse; cámbialo a mano")
	}
	if ahora == nil {
		ahora = map[string]any{}
	}
	esperado(t.antes)
	// Un grupo que se queda sin claves («patrones:») se lee como nada.
	if !reflect.DeepEqual(sinGruposVacios(ahora), sinGruposVacios(t.antes)) {
		return nil, errors.New("el archivo está escrito de una forma que no sé cambiar sin tocar otras cosas; cámbialo a mano")
	}
	return fuera, nil
}

func sinGruposVacios(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	if len(m) == 0 {
		return nil
	}
	fuera := make(map[string]any, len(m))
	for k, d := range m {
		fuera[k] = sinGruposVacios(d)
	}
	return fuera
}

func grupoDeArbol(arbol map[string]any, ruta []string) (map[string]any, bool) {
	for _, r := range ruta {
		dentro, ok := arbol[r].(map[string]any)
		if !ok {
			return nil, false
		}
		arbol = dentro
	}
	return arbol, true
}

func ponerEnArbol(arbol map[string]any, ruta []string, valor any) {
	for _, r := range ruta[:len(ruta)-1] {
		dentro, ok := arbol[r].(map[string]any)
		if !ok {
			dentro = map[string]any{}
			arbol[r] = dentro
		}
		arbol = dentro
	}
	arbol[ruta[len(ruta)-1]] = valor
}

func quitarDeArbol(arbol map[string]any, ruta []string) {
	if padre, ok := grupoDeArbol(arbol, ruta[:len(ruta)-1]); ok {
		delete(padre, ruta[len(ruta)-1])
	}
}
