package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/docs/design"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] RECETA NUEVA DESDE UNA DESCRIPCIÓN
// nubeiro receta nueva <nombre> --desde <descripción o fichero> le pide la
// receta al agente, con el formato y las piezas delante, y la pasa por el
// validador. Si sale con errores se los devuelve una vez. Queda como receta
// propia, sin lanzar nada (ADR 0007).
// =============================================================================

var reNombreReceta = regexp.MustCompile(`(?m)^receta:.*$`)

func (a *app) recetaNuevaDesde(nombre string, que []string) int {
	if !reNombre.MatchString(nombre) {
		return a.fallo(2, "NOMBRE_NO_VALE", "receta", nombre, "reason", "el nombre va en minúsculas, con cifras y guiones: red-publica")
	}
	cat := a.catalogo()
	if _, _, ok := buscarReceta(cat, nombre); ok {
		return a.fallo(1, "YA_EXISTE", "receta", nombre, "reason", "ya hay una receta «"+nombre+"»; para cambiarla: nubeiro receta editar "+nombre)
	}
	descripcion := strings.Join(que, " ")
	if len(que) == 1 {
		// Un solo argumento que es un fichero: la descripción está dentro.
		if texto, codigo := a.leerEnunciadoSiEs(que[0]); codigo != 0 {
			return codigo
		} else if texto != "" {
			descripcion = texto
		}
	}
	prov := "aws"
	if ns := cat.Nombres(); len(ns) > 0 {
		prov = ns[0]
	}
	n := cat.Nubes[prov]
	plantilla, _ := fs.ReadFile(catalogo.FS, prov+"/plantilla-receta.yaml")

	var b strings.Builder
	b.WriteString("Escribe una receta de nubeiro, una herramienta que monta infraestructura en la nube lanzando AWS CLI. " +
		"Una receta es un archivo YAML con los pasos de una práctica entera. Sigue el formato de abajo al pie de la letra: las claves que no existen son un error. " +
		"Usa las piezas del catálogo («usa:» y «con:») siempre que haya una para lo que toca; una orden de aws escrita a mano, solo para lo que ninguna pieza hace, con su «existe», su «guarda» y su «deshace». " +
		"Cada paso lleva «explica». Todo valor lleva «defecto». Escribe en castellano. " +
		"Devuelve solo el archivo, dentro de un bloque ```yaml, sin nada más.\n\n")
	fmt.Fprintf(&b, "# La receta se llama\n%s\n\n# Qué tiene que montar\n%s\n\n", nombre, descripcion)
	b.WriteString("# Piezas del catálogo (nombre · qué hace · valores que recibe en «con» · lo que guarda)\n")
	for _, k := range ordenadas(n.Piezas) {
		pz := n.Piezas[k].Valor
		var vs, gs []string
		for _, v := range pz.Valores.Claves {
			vs = append(vs, v)
		}
		for _, p := range pz.Pasos {
			for _, g := range append(append([]string{}, p.Guarda.Claves...), p.GuardaSiExiste.Claves...) {
				if !contieneTexto(gs, g) {
					gs = append(gs, g)
				}
			}
		}
		fmt.Fprintf(&b, "- %s · %s · con: %s · guarda: %s\n", k, pz.Titulo, strings.Join(vs, ", "), strings.Join(gs, ", "))
	}
	b.WriteString("\n# Plantilla de una receta\n" + strings.ReplaceAll(string(plantilla), "__NOMBRE__", nombre) + "\n")
	if e, ok := n.Recetas["bucket"]; ok {
		if datos, err := e.Fichero("receta.yaml"); err == nil {
			b.WriteString("\n# Una receta de ejemplo\n" + string(datos) + "\n")
		}
	}
	b.WriteString("\n# El formato\n" + design.Recetas + "\n")
	peticion := b.String()

	dir := filepath.Join(a.rutas.Config, prov, "recetas", nombre)
	ruta := filepath.Join(dir, "receta.yaml")
	escribir := func(respuesta string) error {
		cuerpo := respuesta
		if _, tras, hay := strings.Cut(respuesta, "```yaml"); hay {
			cuerpo, _, _ = strings.Cut(tras, "```")
		} else if _, tras, hay := strings.Cut(respuesta, "```"); hay {
			cuerpo, _, _ = strings.Cut(tras, "```")
		}
		cuerpo = strings.TrimLeft(cuerpo, "\n")
		// GUARD -> La receta se llama como se pidió, diga lo que diga el agente.
		if reNombreReceta.MatchString(cuerpo) {
			cuerpo = reNombreReceta.ReplaceAllString(cuerpo, "receta: "+nombre)
		} else {
			cuerpo = "receta: " + nombre + "\n" + cuerpo
		}
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		return os.WriteFile(ruta, []byte(strings.TrimRight(cuerpo, "\n")+"\n"), 0o600)
	}
	respuesta, err := a.preguntarAgente(peticion)
	if err != nil {
		return a.informar(err)
	}
	if err := escribir(respuesta); err != nil {
		return a.fallo(1, "RECETA_NO_SE_ESCRIBE", "reason", err.Error())
	}
	avisos := a.avisosDeReceta(nombre)
	corregida := ""
	if errores(avisos) > 0 {
		// Una sola vuelta: se le dice qué ha encontrado el validador.
		var c strings.Builder
		c.WriteString(peticion + "\n# Tu respuesta anterior\n" + respuesta + "\n\n# Lo que el validador de nubeiro ha encontrado en ella\n")
		for _, av := range avisos {
			if av.Nivel == archivo.NivelError {
				fmt.Fprintf(&c, "- línea %d: %s\n", av.Linea, av.Texto)
			}
		}
		c.WriteString("Devuelve el archivo entero otra vez, corregido.\n")
		if otra, err := a.preguntarAgente(c.String()); err == nil {
			if err := escribir(otra); err != nil {
				return a.fallo(1, "RECETA_NO_SE_ESCRIBE", "reason", err.Error())
			}
			avisos, corregida = a.avisosDeReceta(nombre), " · corregida una vez"
		}
	}

	fmt.Fprintln(a.sal, "nubeiro · receta nueva · "+nombre)
	filas := []plano.Fila{{Marca: plano.Ok, Clave: "receta", Valor: a.conTilde(ruta) + corregida}}
	nErrores := errores(avisos)
	if nErrores == 0 {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "revisión", Valor: "sin errores · " + cuenta(len(avisos), "aviso", "avisos")})
	}
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError {
			filas = append(filas, plano.Fila{Error: &plano.Error{Codigo: "ARCHIVO_MAL", Campos: [][2]string{{"línea", fmt.Sprint(av.Linea)}, {"reason", av.Texto}}}})
		}
	}
	plano.Escribir(a.sal, filas)
	if nErrores > 0 {
		fmt.Fprintln(a.sal, "queda con errores: arréglala con «nubeiro receta editar "+nombre+"» o bórrala ("+a.conTilde(dir)+")")
		return 1
	}
	fmt.Fprintln(a.sal, "mírala y, si te convence, en seco: nubeiro receta "+nombre+" --en-seco")
	return 0
}

// avisosDeReceta pasa el validador a una receta recién escrita; si ni se
// lee, eso es su error.
func (a *app) avisosDeReceta(nombre string) []archivo.Aviso {
	h, err := a.hogar()
	if err != nil {
		return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: err.Error()}}
	}
	var op archivo.OpcionesValidar
	for p := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, p)
	}
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, e := range n.Errores {
			if strings.Contains(e.Ruta, "/recetas/"+nombre+"/") {
				return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: "no se lee: " + e.Err.Error()}}
			}
		}
		if _, ok := n.Recetas[nombre]; ok {
			return n.ValidarReceta(nombre, op)
		}
	}
	return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: "la receta no ha quedado escrita"}}
}

func errores(avisos []archivo.Aviso) int {
	n := 0
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError {
			n++
		}
	}
	return n
}

func contieneTexto(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// leerEnunciadoSiEs lee un argumento si es un fichero que existe (o «-»);
// si no lo es, devuelve vacío y el argumento vale como texto.
func (a *app) leerEnunciadoSiEs(que string) (string, int) {
	if que != "-" {
		if info, err := os.Stat(que); err != nil || info.IsDir() {
			return "", 0
		}
	}
	return a.leerEnunciado(que)
}
