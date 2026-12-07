package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] ENUNCIADO
// nubeiro enunciado <fichero> pasa un enunciado a las palabras de nubeiro
// con ayuda del agente: qué receta lo cubre, qué queda para piezas o a mano,
// y una hoja de valores con sus nombres y números. No lanza nada: deja la
// hoja para mirarla y lanzarla como siempre (ADR 0007).
// =============================================================================

// enunciado lee un enunciado y propone receta y hoja de valores.
//
//	nubeiro enunciado <fichero|-> [--receta r] [--variante v] [-o hoja.yaml]
func (a *app) enunciado(args []string) int {
	fs := flag.NewFlagSet("enunciado", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	receta := fs.String("receta", "", "la receta, si ya se sabe")
	variante := fs.String("variante", "", "de qué variante parte")
	salida := fs.String("o", "", "dónde dejar la hoja")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "FALTA_ENUNCIADO", "reason", "di cuál: nubeiro enunciado <fichero de texto o pdf, o - para la entrada> [--receta r] [-o hoja.yaml]")
	}
	texto, codigo := a.leerEnunciado(sueltos[0])
	if codigo != 0 {
		return codigo
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	nombre := filepath.Base(sueltos[0])
	if sueltos[0] == "-" {
		nombre = "entrada"
	}

	var filas []plano.Fila
	var requisitos [][2]string
	if *receta == "" {
		// Primera petición: qué receta lo cubre y qué pasa con cada requisito.
		peticion := "Vas a ayudar a resolver un enunciado de prácticas de nube con nubeiro, una herramienta que monta infraestructura lanzando AWS CLI. " +
			"Elige la receta del catálogo que cubre la mayor parte del enunciado y di qué pasa con cada requisito. " +
			"Contesta solo con esta forma, en castellano:\n" +
			"RECETA: <nombre de una receta de la lista, o ninguna>\n" +
			"VARIANTE: <una de sus variantes, solo si el enunciado es esa misma práctica; si no, ninguna>\n" +
			"REQUISITOS:\n" +
			"- <requisito, en pocas palabras> => <receta | pieza <nombre> | orden libre | dentro de la máquina | a mano>\n\n" +
			"# Catálogo\n" + a.catalogoParaAgente() + "\n# Enunciado\n" + texto + "\n"
		respuesta, err := a.preguntarAgente(peticion)
		if err != nil {
			return a.informar(err)
		}
		for _, l := range strings.Split(respuesta, "\n") {
			l = strings.TrimSpace(l)
			switch {
			case conPrefijo(l, "RECETA:"):
				*receta = strings.TrimSpace(l[len("RECETA:"):])
			case conPrefijo(l, "VARIANTE:"):
				*variante = strings.TrimSpace(l[len("VARIANTE:"):])
			}
		}
		_, requisitos = cortarRequisitos(respuesta)
		if archivo.Llano(*variante) == "ninguna" {
			*variante = ""
		}
	}

	fmt.Fprintln(a.sal, "nubeiro · enunciado · "+nombre)
	pintarRequisitos := func() {
		if len(requisitos) == 0 {
			return
		}
		ancho := 0
		for _, r := range requisitos {
			ancho = max(ancho, len([]rune(r[0])))
		}
		fmt.Fprintln(a.sal, "requisitos")
		for _, r := range requisitos {
			fmt.Fprintf(a.sal, "  %s%s    %s\n", r[0], strings.Repeat(" ", ancho-len([]rune(r[0]))), r[1])
		}
	}
	nube, e, ok := buscarReceta(a.catalogo(), *receta)
	if _, esReceta := nubeRecetas(nube)[*receta]; !ok || !esReceta {
		// GUARD -> Una receta que el agente se inventa no se usa.
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: "receta", Valor: "ninguna cubre este enunciado: se hace con piezas y órdenes libres"}})
		pintarRequisitos()
		fmt.Fprintln(a.sal, "busca cada cosa con: nubeiro buscar <texto>")
		return 0
	}
	if _, hay := e.Valor.Variantes.Mapa[*variante]; !hay {
		*variante = ""
	}

	f, err := valores.Nuevo(&e.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "receta", e.Nombre, "reason", err.Error())
	}
	if t, err := a.buscarTrabajo(h, nube.Proveedor, "", "", false); err == nil {
		f.PonerContexto(t.s.Cuenta, t.c.Region)
	}
	if codigo := a.elegirVariante(f, *variante); codigo != 0 {
		return codigo
	}
	hoja, err := a.textoHoja(nube, e, f)
	if err != nil {
		return a.fallo(1, "HOJA_NO_SALE", "receta", e.Nombre, "reason", err.Error())
	}

	// Segunda petición: la hoja de esa receta, con los datos del enunciado.
	peticion := "Vas a rellenar la hoja de valores de una receta de nubeiro (una herramienta que monta infraestructura lanzando AWS CLI) con lo que pide un enunciado. " +
		"La hoja de abajo trae todos los valores de la receta: «clave: dato # qué es [de dónde sale] · solo si <otro valor>». " +
		"Devuelve solo las líneas que cambian, como «clave: dato», dentro de un bloque ```yaml. " +
		"Pon a «sí» los sí/no de lo que el enunciado pide y a «no» los de lo que no pide; un valor «solo si X» solo cuenta con X a sí. " +
		"Usa los nombres y los números exactos del enunciado. No añadas claves que no estén en la hoja ni comentarios.\n\n" +
		"# Hoja de valores de la receta «" + e.Nombre + "»\n" + string(hoja) + "\n# Enunciado\n" + texto + "\n"
	// MOTIVO -> El reparto se hizo antes de ver la hoja, sin saber qué monta
	// la receta con sus sí/no: mandaba a una pieza lo que la hoja deja hecho
	// (visto en el lab). Con la hoja delante se corrige, en la misma petición.
	if len(requisitos) > 0 {
		var b strings.Builder
		b.WriteString(peticion + "\n# Reparto de los requisitos, hecho antes de ver la hoja\n")
		for _, r := range requisitos {
			fmt.Fprintf(&b, "- %s => %s\n", r[0], r[1])
		}
		b.WriteString("Después del bloque de yaml, escribe «REQUISITOS:» y ese reparto otra vez, con las mismas líneas y la misma forma, corregido: " +
			"lo que la receta deja hecho con la hoja que devuelves es «receta»; lo demás se queda como estaba.\n")
		peticion = b.String()
	}
	respuesta, err := a.preguntarAgente(peticion)
	if err != nil {
		return a.informar(err)
	}
	respuesta, corregidos := cortarRequisitos(respuesta)
	if len(corregidos) > 0 {
		requisitos = corregidos
	}
	buenas, malas := aplicarPropuesta(f, respuesta)
	if len(malas) > 0 {
		// Una sola vuelta: se le dice qué no valía y por qué.
		var b strings.Builder
		b.WriteString(peticion + "\n# Tu respuesta anterior tenía líneas que no valen\n")
		for _, m := range malas {
			fmt.Fprintf(&b, "- %s: %s → %s\n", m.clave, m.dato, m.porque)
		}
		b.WriteString("Devuelve otra vez todas las líneas que cambian, ya corregidas.\n")
		if otra, err := a.preguntarAgente(b.String()); err == nil {
			otra, corregidos := cortarRequisitos(otra)
			if len(corregidos) > 0 {
				requisitos = corregidos
			}
			// Se parte otra vez de la hoja limpia: la segunda respuesta la trae entera.
			f2, _ := valores.Nuevo(&e.Valor.Cabecera, h.Perfil, nube.Proveedor)
			if t, err := a.buscarTrabajo(h, nube.Proveedor, "", "", false); err == nil {
				f2.PonerContexto(t.s.Cuenta, t.c.Region)
			}
			if *variante != "" {
				f2.ElegirVariante(*variante)
			}
			buenas, malas = aplicarPropuesta(f2, otra)
		}
	}

	filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "receta", Valor: e.Nombre + " · " + e.Valor.Titulo})
	if *variante != "" {
		filas[0].Valor += " · variante " + *variante
	}
	ruta := *salida
	if ruta == "" {
		ruta = strings.TrimSuffix(nombre, filepath.Ext(nombre)) + ".hoja.yaml"
	}
	cabecera := []string{
		"hoja de valores · " + e.Valor.Titulo + " · del enunciado " + nombre,
		"propuesta por el agente: mírala antes de lanzarla",
	}
	datos, err := archivo.EscribirHoja(cabecera, buenas)
	if err == nil {
		err = os.WriteFile(ruta, datos, 0o600)
	}
	if err != nil {
		return a.fallo(1, "HOJA_NO_SE_ESCRIBE", "reason", err.Error())
	}
	plano.Escribir(a.sal, filas)
	pintarRequisitos()
	var despues []plano.Fila
	for _, m := range malas {
		despues = append(despues, plano.Fila{Marca: plano.Nada, Clave: m.clave, Valor: m.dato + " · no vale y se queda fuera: " + m.porque})
	}
	despues = append(despues, plano.Fila{Marca: plano.Ok, Clave: "hoja", Valor: a.conTilde(ruta) + " · " + contar(len(buenas), "valor", "valores") + " del enunciado"})
	// Las filas de después se alinean con la de la receta.
	ancho := len("receta")
	for _, d := range despues {
		ancho = max(ancho, len([]rune(d.Clave)))
	}
	for _, d := range despues {
		fmt.Fprintf(a.sal, "%-7s%s%s%s\n", d.Marca, d.Clave, strings.Repeat(" ", ancho-len([]rune(d.Clave))+3), d.Valor)
	}
	orden := "nubeiro receta " + e.Nombre
	if *variante != "" {
		orden += " --variante " + *variante
	}
	fmt.Fprintln(a.sal, "mírala y cámbiala; después, en seco: "+orden+" --hoja "+a.conTilde(ruta)+" --en-seco")
	return 0
}

// cortarRequisitos separa de lo que contesta el agente el reparto de los
// requisitos: las líneas «- requisito => quién lo hace» que van tras
// «REQUISITOS:». Devuelve lo de antes, que es lo demás de la respuesta.
func cortarRequisitos(respuesta string) (antes string, requisitos [][2]string) {
	lineas := strings.Split(respuesta, "\n")
	for i, l := range lineas {
		if !conPrefijo(strings.TrimSpace(l), "REQUISITOS:") {
			continue
		}
		for _, r := range lineas[i+1:] {
			r = strings.TrimSpace(r)
			if !strings.HasPrefix(r, "-") {
				continue
			}
			que, como, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(r, "-")), "=>")
			requisitos = append(requisitos, [2]string{strings.TrimSpace(que), strings.TrimSpace(como)})
		}
		return strings.Join(lineas[:i], "\n"), requisitos
	}
	return respuesta, nil
}

// nubeRecetas son las recetas de una nube; vacío si no hay nube.
func nubeRecetas(n *archivo.Nube) map[string]archivo.Entrada[archivo.Receta] {
	if n == nil {
		return nil
	}
	return n.Recetas
}

// bloqueYAML saca el yaml de lo que contesta el agente: lo de dentro de su
// bloque de código si lo trae, o todo si contestó sin él.
func bloqueYAML(respuesta string) string {
	if _, tras, hay := strings.Cut(respuesta, "```yaml"); hay {
		cuerpo, _, _ := strings.Cut(tras, "```")
		return cuerpo
	}
	if _, tras, hay := strings.Cut(respuesta, "```"); hay {
		cuerpo, _, _ := strings.Cut(tras, "```")
		return cuerpo
	}
	return respuesta
}

// lineaMala es una línea propuesta que no vale, con su porqué.
type lineaMala struct{ clave, dato, porque string }

// aplicarPropuesta lee las líneas «clave: dato» que propone el agente (dentro
// de su bloque de yaml, si lo trae) y las pone en el formulario como si las
// escribiera una persona. Devuelve las que valen y las que no.
func aplicarPropuesta(f *valores.Formulario, respuesta string) (buenas []archivo.LineaHoja, malas []lineaMala) {
	lineas, err := archivo.LeerHoja([]byte(bloqueYAML(respuesta)))
	if err != nil {
		return nil, []lineaMala{{"(toda la respuesta)", "", "no es una hoja: " + err.Error()}}
	}
	for _, l := range lineas {
		dato := (&valores.Valor{Dato: l.Dato}).Texto()
		if f.Valor(l.Clave) == nil {
			malas = append(malas, lineaMala{l.Clave, dato, "la receta no tiene ese valor"})
			continue
		}
		if err := f.Cambiar(l.Clave, dato); err != nil {
			malas = append(malas, lineaMala{l.Clave, dato, err.Error()})
			continue
		}
		buenas = append(buenas, archivo.LineaHoja{Clave: l.Clave, Dato: l.Dato, Comentario: f.Valor(l.Clave).Titulo()})
	}
	return buenas, malas
}

// leerEnunciado lee el enunciado de un fichero de texto, de un pdf (con
// pdftotext) o de la entrada, y escribe el fallo si no puede.
func (a *app) leerEnunciado(ruta string) (string, int) {
	texto, err := a.leerEnunciadoDe(ruta)
	if err != nil {
		return "", a.informar(err)
	}
	return texto, 0
}

// leerEnunciadoDe es leerEnunciado sin escribir nada: el fallo vuelve, para
// quien lo cuenta de otra manera (la pantalla).
func (a *app) leerEnunciadoDe(ruta string) (string, error) {
	noSeLee := func(pares ...string) error {
		return &errorOrden{2, "ENUNCIADO_NO_SE_LEE", pares}
	}
	if ruta == "-" {
		datos, err := io.ReadAll(a.ent)
		if err != nil || strings.TrimSpace(string(datos)) == "" {
			return "", noSeLee("reason", "no ha llegado nada por la entrada")
		}
		return string(datos), nil
	}
	if _, err := os.Stat(ruta); err != nil {
		return "", noSeLee("enunciado", ruta, "reason", err.Error())
	}
	if strings.EqualFold(filepath.Ext(ruta), ".pdf") {
		if !a.tiene("pdftotext") {
			return "", noSeLee("enunciado", ruta, "reason", "para leer un pdf hace falta pdftotext (poppler); o pásalo a texto y dame el .txt")
		}
		r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: []string{"pdftotext", "-layout", ruta, "-"}})
		if err != nil || r.Codigo != 0 {
			return "", noSeLee("enunciado", ruta, "reason", "pdftotext no ha podido leerlo")
		}
		return string(r.Salida), nil
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return "", noSeLee("enunciado", ruta, "reason", err.Error())
	}
	return string(datos), nil
}
