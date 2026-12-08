package main

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/skills"
)

// =============================================================================
// [FLOW] IA DENTRO DE NUBEIRO
// nubeiro llama a una ia como llama a aws: un proceso al que le entra una
// petición de texto y del que sale una respuesta de texto, sin herramientas.
// Es el motor elegido (ia.go) o la orden de «agente» en preferencias.yaml.
// La ia propone; nubeiro mira que lo propuesto valga y lo lanza quien
// confirma (ADR 0007).
// =============================================================================

// preguntarAgente manda una petición a la ia y devuelve lo que contesta: al
// agente escrito a mano si lo hay y, si no, al motor elegido con su modelo y
// su esfuerzo.
// BLINDAJE -> Lo que se manda lo arma nubeiro línea a línea con lo que cada
// orden decide enseñar; nunca credenciales ni ficheros de ~/.aws.
func (a *app) preguntarAgente(peticion string) (string, error) {
	return a.preguntarAgenteCon(context.Background(), peticion)
}

// preguntarAgenteCon es preguntarAgente con un contexto: cancelarlo corta la
// pregunta, que puede tardar minutos.
func (a *app) preguntarAgenteCon(ctx context.Context, peticion string) (string, error) {
	h, err := a.hogar()
	if err != nil {
		return "", &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	args, motor, err := a.lineaDeLaIA(h.Preferencias)
	if err != nil {
		return "", err
	}
	if !a.tiene(args[0]) {
		return "", &errorOrden{1, "SIN_AGENTE", []string{"agente", args[0], "reason", "no está instalado"}}
	}
	r, err := a.lanzador.Lanzar(ctx, orden.Peticion{Args: args, Entrada: []byte(peticion)})
	if ctx.Err() != nil {
		return "", &errorOrden{1, "CANCELADO", []string{"reason", "se dejó de esperar a la ia"}}
	}
	if err != nil {
		return "", &errorOrden{1, "AGENTE_FALLA", []string{"agente", args[0], "reason", err.Error()}}
	}
	respuesta := strings.TrimSpace(string(r.Salida))
	if r.Codigo == 0 && (respuesta != "" || motor == nil) {
		return respuesta, nil
	}
	// MOTIVO -> La sesión se mira solo cuando algo falla: preguntar bien no
	// cuesta un proceso más, y un fallo por no haber entrado dice cómo entrar.
	if motor != nil && !a.sitioIA().Mirar(ctx, *motor).Sesion {
		return "", &errorOrden{1, "SIN_SESION", []string{"motor", motor.Nombre, "reason", "no has entrado o la sesión se acabó; " + comoSeEntra(*motor)}}
	}
	razon := "no contestó nada"
	if r.Codigo != 0 {
		// Hay programas que dicen el fallo por la salida y no por la de errores.
		dijo := enUnaLinea(string(r.Error))
		if dijo == "" {
			dijo = enUnaLinea(respuesta)
		}
		razon = "terminó con salida " + strconv.Itoa(r.Codigo) + ": " + dijo
	}
	return "", &errorOrden{1, "AGENTE_FALLA", []string{"agente", args[0], "reason", razon}}
}

// lineaDeLaIA es la orden con la que se pregunta: la de «agente:» si está
// escrita (motor nil) o la del motor elegido.
func (a *app) lineaDeLaIA(pr hogar.Preferencias) ([]string, *ia.Motor, error) {
	deEstaVez := a.eleccion != ia.Eleccion{}
	if linea := strings.TrimSpace(pr.Agente); linea != "" {
		if deEstaVez {
			return nil, nil, &errorOrden{2, "OPCION_NO_VALE", []string{"reason", "con «agente:» escrito a mano, el modelo y el esfuerzo van en esa línea; quítala para usar el motor (nubeiro opciones agente --quitar)"}}
		}
		args, err := orden.Partir(linea)
		if err != nil || len(args) == 0 {
			return nil, nil, &errorOrden{1, "SIN_AGENTE", []string{"reason", "«agente: " + linea + "» no se entiende como una orden"}}
		}
		return args, nil, nil
	}
	ms, err := a.motoresIA()
	if err != nil {
		return nil, nil, err
	}
	if pr.IA.Motor == "" {
		return nil, nil, &errorOrden{1, "SIN_AGENTE", []string{"reason", "no hay ninguna ia elegida" + comoEntrar(ms, a.tiene)}}
	}
	m, ok := ms.Motor(pr.IA.Motor)
	if !ok {
		return nil, nil, motorDesconocido(ms, pr.IA.Motor)
	}
	// Lo pedido para esta orden gana a lo guardado, y lo guardado a lo de
	// serie del motor.
	e := m.Con(a.eleccion, ia.Eleccion{Modelo: pr.IA.Modelo, Esfuerzo: pr.IA.Esfuerzo})
	if a.eleccion.Esfuerzo != "" {
		if err := esfuerzoVale(m, e.Esfuerzo); err != nil {
			return nil, nil, err
		}
	}
	return a.sitioIA().LineaPregunta(m, e), &m, nil
}

// comoEntrar dice por dónde empezar sin ia elegida: el primer motor que tiene
// su programa instalado, y dónde ver los demás.
func comoEntrar(ms ia.Motores, tiene func(string) bool) string {
	var programas []string
	for _, nombre := range ms.Nombres {
		m, _ := ms.Motor(nombre)
		if tiene(m.Programa) {
			return "; elige una con «nubeiro ia entrar " + nombre + "», o mira las que hay con «nubeiro ia»"
		}
		if !slices.Contains(programas, m.Programa) {
			programas = append(programas, m.Programa)
		}
	}
	return " ni programa con el que entrar (" + strings.Join(programas, ", ") + "); mira «nubeiro ia»"
}

// enUnaLinea deja lo que dijo un programa en una línea, sin sus avisos: el
// fallo va en una línea [ERR] y no puede partirla.
func enUnaLinea(texto string) string {
	var lineas []string
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "[WARN]") {
			lineas = append(lineas, l)
		}
	}
	return strings.Join(lineas, " · ")
}

// catalogoParaAgente resume lo que hay: cada receta con sus variantes y qué
// monta, y cada pieza con sobre qué actúa.
func (a *app) catalogoParaAgente() string {
	var b strings.Builder
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		b.WriteString("## Recetas\n")
		for _, k := range ordenadas(n.Recetas) {
			r := n.Recetas[k].Valor
			linea := "- " + k + " · " + r.Titulo
			if vs := r.Variantes.Claves; len(vs) > 0 {
				linea += " · variantes: " + strings.Join(vs, ", ")
			}
			if d := strings.Join(strings.Fields(r.Describe), " "); d != "" {
				linea += " · " + d
			}
			b.WriteString(linea + "\n")
		}
		b.WriteString("\n## Piezas\n")
		for _, k := range ordenadas(n.Piezas) {
			pz := n.Piezas[k].Valor
			linea := "- " + k + " · " + pz.Titulo
			if pz.Sobre != "" {
				linea += " · sobre " + pz.Sobre
			}
			if d := strings.Join(strings.Fields(pz.Describe), " "); d != "" {
				linea += " · " + d
			}
			b.WriteString(linea + "\n")
		}
	}
	return b.String()
}

// piezaParaAgente cuenta una pieza a quien va a escribir una receta con ella:
// qué hace, qué valores recibe en «con» y qué guarda.
func piezaParaAgente(nombre string, pz archivo.Pieza) string {
	var b strings.Builder
	b.WriteString("- " + nombre + " · " + pz.Titulo + "\n")
	if d := strings.Join(strings.Fields(pz.Describe), " "); d != "" {
		b.WriteString("  qué hace: " + d + "\n")
	}
	var vs, gs []string
	for _, k := range pz.Valores.Claves {
		vs = append(vs, valorParaAgente(k, pz.Valores.Mapa[k]))
	}
	for _, p := range pz.Pasos {
		for _, g := range append(append([]string{}, p.Guarda.Claves...), p.GuardaSiExiste.Claves...) {
			if !contieneTexto(gs, g) {
				gs = append(gs, g)
			}
		}
	}
	b.WriteString("  con: " + strings.Join(vs, ", ") + "\n")
	b.WriteString("  guarda: " + strings.Join(gs, ", ") + "\n")
	return b.String()
}

// valorParaAgente es un valor de una pieza con lo que hace falta para darle
// un dato que valga: «vcpu (eleccion: 0.25, 0.5, 1 · defecto 0.25)».
func valorParaAgente(nombre string, v archivo.Valor) string {
	var partes []string
	tipo := v.Tipo
	switch {
	case v.De.EsLista:
		tipo += ": " + strings.Join(v.De.Lista, ", ")
	case v.De.Texto != "":
		tipo += ": " + v.De.Texto
	}
	if tipo != "" {
		partes = append(partes, tipo)
	}
	switch {
	case v.Defecto.EsLista:
		partes = append(partes, "defecto "+strings.Join(v.Defecto.Lista, ", "))
	case v.Defecto.Hay && v.Defecto.Texto != "":
		partes = append(partes, "defecto "+v.Defecto.Texto)
	}
	if v.Cuando != "" {
		partes = append(partes, "solo si "+v.Cuando)
	}
	if len(partes) == 0 {
		return nombre
	}
	return nombre + " (" + strings.Join(partes, " · ") + ")"
}

// comoSeUsa es la skill sin su ficha: lo que un agente tiene que saber de
// nubeiro para contestar con sus órdenes.
func comoSeUsa() string {
	texto := string(skills.Nubeiro)
	if partes := strings.SplitN(texto, "---\n", 3); len(partes) == 3 {
		texto = partes[2]
	}
	return strings.TrimSpace(texto)
}

// pregunta contesta una pregunta sobre cómo hacer algo con nubeiro.
//
//	nubeiro pregunta <texto…>
func (a *app) pregunta(args []string) int {
	if len(args) == 0 {
		return a.fallo(2, "FALTA_TEXTO", "reason", "di qué: nubeiro pregunta cómo monto un bucket con versiones")
	}
	peticion := "Eres la ayuda de nubeiro, una herramienta de terminal que monta y revisa infraestructura en la nube lanzando AWS CLI. " +
		"Contesta en castellano, corto, con las órdenes de nubeiro exactas para copiar. " +
		"Usa solo recetas, piezas y opciones que salgan abajo; si nubeiro no tiene con qué hacer algo, dilo y da la orden libre (nubeiro orden -- aws …).\n\n" +
		"# Cómo se usa nubeiro\n" + comoSeUsa() + "\n\n# Lo que hay en su catálogo\n" + a.catalogoParaAgente() +
		"\n# Pregunta\n" + strings.Join(args, " ") + "\n"
	respuesta, err := a.preguntarAgente(peticion)
	if err != nil {
		return a.informar(err)
	}
	fmt.Fprintln(a.sal, respuesta)
	return 0
}

// arreglo pregunta al agente por qué falló una ejecución y cómo seguir. Si
// propone cambiar un valor, nubeiro mira que valga para la receta; seguir lo
// decide quien lee.
//
//	nubeiro arreglo <n>
func (a *app) arreglo(args []string) int {
	if len(args) != 1 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué ejecución: nubeiro arreglo <n>")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ej, codigo := a.leerEjecucion(args[0])
	if codigo != 0 {
		return codigo
	}
	paso, fallo := pasoFallado(ej)
	if fallo == nil {
		return a.fallo(1, "NADA_QUE_ARREGLAR", "ejecución", ej.Numero, "reason", "está «"+string(ej.Estado)+"»: no tiene ningún paso que haya fallado")
	}
	nube := a.catalogo().Nubes[ej.Proveedor]
	if nube == nil {
		return a.fallo(1, "SIN_PROVEEDOR", "reason", "no hay proveedor «"+ej.Proveedor+"»")
	}
	f, err := ejecucion.Restaurar(ej, nube, a.perfilDe(h, ej))
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "reason", err.Error())
	}
	entrada, _ := nube.Ejecutable(ej.Receta)

	var b strings.Builder
	b.WriteString("Una receta de nubeiro (una herramienta que monta infraestructura lanzando AWS CLI) ha fallado en un paso. " +
		"Di por qué y cómo se arregla. Contesta solo con estas tres líneas, en castellano:\n" +
		"CAUSA: <una frase>\nARREGLO: <qué hacer, en una o dos frases>\n" +
		"VALOR: <clave>=<dato>   (solo si cambiando uno de los valores de la receta se arregla; si no, «VALOR: ninguno»)\n\n")
	fmt.Fprintf(&b, "# Receta\n%s · paso «%s»\n", ej.Titulo, paso.Titulo)
	for _, p := range entrada.Valor.Pasos {
		if p.ID == paso.ID && p.Explica != "" {
			b.WriteString(strings.Join(strings.Fields(p.Explica), " ") + "\n")
		}
	}
	fmt.Fprintf(&b, "\n# Orden que falló\n%s\n\n# Error\n%s · %s\n%s\n", fallo.Orden, fallo.Codigo, fallo.Claro, fallo.Mensaje)
	b.WriteString("\n# Valores de la receta (clave · qué es · dato)\n")
	for _, v := range f.Valores() {
		if f.Visible(v.Nombre) {
			fmt.Fprintf(&b, "%s · %s · %s\n", v.Nombre, v.Titulo(), v.Texto())
		}
	}
	respuesta, err := a.preguntarAgente(b.String())
	if err != nil {
		return a.informar(err)
	}

	causa, arreglo, valor := "", "", ""
	for _, l := range strings.Split(respuesta, "\n") {
		l = strings.TrimSpace(l)
		switch {
		case conPrefijo(l, "CAUSA:"):
			causa = strings.TrimSpace(l[len("CAUSA:"):])
		case conPrefijo(l, "ARREGLO:"):
			arreglo = strings.TrimSpace(l[len("ARREGLO:"):])
		case conPrefijo(l, "VALOR:"):
			valor = strings.TrimSpace(l[len("VALOR:"):])
		}
	}
	fmt.Fprintf(a.sal, "nubeiro · arreglo · ejecución %s · paso «%s»\n", ej.Numero, paso.Titulo)
	if causa == "" && arreglo == "" {
		// No ha seguido la forma pedida: se enseña lo que dijo, sin más.
		fmt.Fprintln(a.sal, respuesta)
		return 0
	}
	fmt.Fprintln(a.sal, "causa: "+causa)
	fmt.Fprintln(a.sal, "arreglo: "+arreglo)
	clave, dato, hay := strings.Cut(valor, "=")
	clave = strings.TrimSpace(clave)
	if !hay || clave == "" || archivo.Llano(valor) == "ninguno" {
		return 0
	}
	// GUARD -> Lo que propone el agente pasa por lo mismo que un --valor:
	// que la receta tenga ese valor y que el dato valga para su tipo.
	if err := f.Cambiar(clave, dato); err != nil {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: "valor", Valor: valor + " · no vale: " + err.Error()}})
		return 0
	}
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "valor", Valor: valor + " · vale para la receta"}})
	fmt.Fprintln(a.sal, "si te convence: nubeiro seguir "+ej.Numero+" --valor "+strings.Join(citarTodos([]string{clave + "=" + dato}), " "))
	return 0
}

func conPrefijo(l, prefijo string) bool {
	return len(l) >= len(prefijo) && strings.EqualFold(l[:len(prefijo)], prefijo)
}

// pasoFallado es el paso que falló en una ejecución a medias, con su error.
func pasoFallado(ej *ejecucion.Ejecucion) (*ejecucion.Paso, *ejecucion.ErrorTramo) {
	for _, p := range ej.Pasos {
		if p.Error != nil {
			return p, p.Error
		}
		for _, t := range p.Tramos {
			if t.Error != nil {
				return p, t.Error
			}
		}
	}
	return nil, nil
}
