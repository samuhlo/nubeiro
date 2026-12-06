package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/skills"
)

// =============================================================================
// [FLOW] IA DENTRO DE NUBEIRO
// nubeiro llama a un agente (el programa de «agente» en preferencias.yaml)
// como llama a aws: un proceso al que le entra una petición de texto y del
// que sale una respuesta de texto, sin herramientas. El agente propone;
// nubeiro mira que lo propuesto valga y lo lanza quien confirma (ADR 0007).
// =============================================================================

// agentesConocidos son los programas que se sabe cómo lanzar así, para decir
// qué línea poner cuando no hay ninguno.
var agentesConocidos = []struct{ programa, orden string }{
	{"claude", `claude -p --tools ""`},
}

// preguntarAgente manda una petición al agente y devuelve lo que contesta.
// BLINDAJE -> Lo que se manda lo arma nubeiro línea a línea con lo que cada
// orden decide enseñar; nunca credenciales ni ficheros de ~/.aws.
func (a *app) preguntarAgente(peticion string) (string, error) {
	h, err := a.hogar()
	if err != nil {
		return "", &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	linea := strings.TrimSpace(h.Preferencias.Agente)
	if linea == "" {
		pista := "pon en " + a.conTilde(a.rutas.ArchivoPreferencias()) + " la línea «agente: <programa que lee la petición por la entrada y contesta por la salida>»"
		for _, c := range agentesConocidos {
			if a.tiene(c.programa) {
				pista = "tienes " + c.programa + ": añade a " + a.conTilde(a.rutas.ArchivoPreferencias()) + " la línea «agente: " + c.orden + "»"
				break
			}
		}
		return "", &errorOrden{1, "SIN_AGENTE", []string{"reason", "no hay ningún agente puesto; " + pista}}
	}
	args, err := orden.Partir(linea)
	if err != nil || len(args) == 0 {
		return "", &errorOrden{1, "SIN_AGENTE", []string{"reason", "«agente: " + linea + "» no se entiende como una orden"}}
	}
	if !a.tiene(args[0]) {
		return "", &errorOrden{1, "SIN_AGENTE", []string{"agente", args[0], "reason", "no está instalado"}}
	}
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: args, Entrada: []byte(peticion)})
	if err != nil {
		return "", &errorOrden{1, "AGENTE_FALLA", []string{"agente", args[0], "reason", err.Error()}}
	}
	if r.Codigo != 0 {
		return "", &errorOrden{1, "AGENTE_FALLA", []string{"agente", args[0], "reason", "terminó con salida " + strconv.Itoa(r.Codigo) + ": " + strings.TrimSpace(string(r.Error))}}
	}
	return strings.TrimSpace(string(r.Salida)), nil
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
			b.WriteString(linea + "\n")
		}
	}
	return b.String()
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
