package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"

	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/documento"
	"github.com/samuhlo/nubeiro/internal/guion"
	"github.com/samuhlo/nubeiro/internal/valores"

	"github.com/samuhlo/nubeiro/internal/plano"
)

// receta reparte las subórdenes de una receta.
//
//	nubeiro receta comprobar [nombre]
func (a *app) receta(args []string) int {
	if len(args) == 0 {
		return a.fallo(2, "FALTA_RECETA", "reason", "di qué receta: nubeiro receta <nombre>, o nubeiro receta comprobar")
	}
	switch args[0] {
	case "comprobar":
		return a.recetaComprobar(args[1:])
	case "leer":
		return a.recetaLeer(args[1:])
	case "guion":
		return a.recetaGuion(args[1:])
	case "hoja":
		return a.recetaHoja(args[1:])
	case "editar":
		return a.recetaEditar(args[1:])
	case "nueva":
		return a.recetaNueva(args[1:])
	case "quitar", "fijar":
		return a.recetaQuitarOFijar(args[0], args[1:])
	}
	if strings.HasPrefix(args[0], "-") {
		return a.fallo(2, "FALTA_RECETA", "reason", "di qué receta: nubeiro receta <nombre> [opciones]")
	}
	// MOTIVO -> Lo que solo calcula pasó a ser la calculadora. La orden de la
	// versión publicada sigue valiendo una versión más y dice cuál es la nueva.
	if _, e, ok := buscarReceta(a.catalogo(), args[0]); ok && ejecucion.SoloCalcula(e.Valor) {
		fmt.Fprintf(a.errs, "aviso: «nubeiro receta %s» ahora es «nubeiro coste %s»; esta forma se quitará\n", args[0], nombreCorto(args[0]))
	}
	return a.recetaEjecutar(args)
}

// =============================================================================
// [FLOW] CALCULADORA
// Lo que solo calcula (cantidades por una tarifa) no es una receta para quien
// usa nubeiro: es la calculadora. En el catálogo sigue siendo un archivo de
// receta cuyos pasos son todos «calcula», con sus valores y sus variantes.
// =============================================================================

// prefijoCalculo es con lo que empiezan los nombres de los cálculos de serie;
// en la calculadora se escriben sin él («nubeiro coste s3»).
const prefijoCalculo = "coste-"

func nombreCorto(nombre string) string { return strings.TrimPrefix(nombre, prefijoCalculo) }

// buscarCalculo busca un cálculo por su nombre, corto o entero.
func (a *app) buscarCalculo(nombre string) (string, bool) {
	cat := a.catalogo()
	for _, candidato := range []string{nombre, prefijoCalculo + nombre} {
		if _, e, ok := buscarReceta(cat, candidato); ok && ejecucion.SoloCalcula(e.Valor) {
			return candidato, true
		}
	}
	return "", false
}

// coste es la calculadora: sin nombre lista los cálculos; con nombre, pide
// las cantidades y calcula, con las mismas opciones que una receta.
//
//	nubeiro coste [nombre] [--variante v] [--valor k=v] [--si] [--ordenes] [--informe]
func (a *app) coste(args []string) int {
	if len(args) == 0 {
		return a.calculos()
	}
	if strings.HasPrefix(args[0], "-") {
		return a.fallo(2, "FALTA_CALCULO", "reason", "di qué cálculo: nubeiro coste <nombre> [opciones]; mira «nubeiro coste»")
	}
	nombre, ok := a.buscarCalculo(args[0])
	if !ok {
		return a.fallo(1, "NO_EXISTE", "cálculo", args[0], "reason", "no hay ningún cálculo «"+args[0]+"»; mira «nubeiro coste»")
	}
	return a.recetaEjecutar(append([]string{nombre}, args[1:]...))
}

// calculos lista los cálculos de la calculadora.
func (a *app) calculos() int {
	cat := a.catalogo()
	fmt.Fprintln(a.sal, "nubeiro · calculadora")
	var filas [][]string
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, k := range ordenadas(n.Recetas) {
			e := n.Recetas[k]
			if !ejecucion.SoloCalcula(e.Valor) {
				continue
			}
			r := e.Valor
			filas = append(filas, []string{"", nombreCorto(k), r.Titulo, strings.Join(n.TitulosDeServicios(n.ServiciosDe(&r.Cabecera, "")), " · "),
				contar(len(r.Variantes.Claves), "variante", "variantes"), "[" + e.Fuente + "]"})
		}
	}
	if len(filas) == 0 {
		fmt.Fprintln(a.sal, "  ninguno")
		return 0
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// recetaComprobar valida una receta o pieza, o todo el catálogo si no se dice
// cuál. No llama a la nube.
func (a *app) recetaComprobar(args []string) int {
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	cat := a.catalogo()
	op := archivo.OpcionesValidar{}
	for patron := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, patron)
	}

	var avisos []archivo.Aviso
	if len(args) == 0 {
		fmt.Fprintln(a.sal, "nubeiro · receta comprobar")
		var filas []plano.Fila
		for _, nombre := range cat.Nombres() {
			n := cat.Nubes[nombre]
			filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: nombre, Valor: strings.Join([]string{
				contar(len(n.Recetas), "receta", "recetas"),
				contar(len(n.Piezas), "pieza", "piezas"),
				contar(len(n.Recursos), "tipo de recurso", "tipos de recurso"),
				contar(len(n.Listas), "lista", "listas"),
				contar(len(n.Tarifas), "tarifa", "tarifas"),
				contar(len(n.Simulacros), "simulacro", "simulacros"),
			}, " · ")})
			avisos = append(avisos, n.ValidarTodo(op)...)
		}
		plano.Escribir(a.sal, filas)
	} else {
		nombre := args[0]
		encontrada := false
		for _, prov := range cat.Nombres() {
			n := cat.Nubes[prov]
			if _, ok := n.Recetas[nombre]; ok {
				avisos, encontrada = append(avisos, n.ValidarReceta(nombre, op)...), true
			} else if _, ok := n.Piezas[nombre]; ok {
				avisos, encontrada = append(avisos, n.ValidarPieza(nombre, op)...), true
			}
		}
		if !encontrada {
			return a.fallo(1, "NO_EXISTE", "receta", nombre, "reason", "no hay ninguna receta ni pieza «"+nombre+"»")
		}
		fmt.Fprintln(a.sal, "nubeiro · receta comprobar · "+nombre)
	}

	errores, solo := 0, 0
	var filas []plano.Fila
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError {
			errores++
			campos := [][2]string{{"archivo", av.Ruta}}
			if av.Linea > 0 {
				campos = append(campos, [2]string{"línea", fmt.Sprint(av.Linea)})
			}
			filas = append(filas, plano.Fila{Error: &plano.Error{Codigo: "ARCHIVO_MAL", Campos: append(campos, [2]string{"reason", av.Texto})}})
			continue
		}
		solo++
		donde := av.Ruta
		if av.Linea > 0 {
			donde = fmt.Sprintf("%s:%d", av.Ruta, av.Linea)
		}
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: donde, Valor: av.Texto})
	}
	plano.Escribir(a.sal, filas)
	fmt.Fprintln(a.sal, cuenta(errores, "error", "errores")+" · "+cuenta(solo, "aviso", "avisos"))
	if errores > 0 {
		return 1
	}
	return 0
}

// cuenta escribe «sin errores», «1 error» o «3 errores».
func cuenta(n int, uno, varios string) string {
	if n == 0 {
		return "sin " + varios
	}
	return contar(n, uno, varios)
}

// contar escribe «0 recetas», «1 receta» o «3 recetas».
func contar(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, varios)
}

// conTilde escribe la ruta con ~ si está dentro del home.
func (a *app) conTilde(ruta string) string {
	if a.home != "" && strings.HasPrefix(ruta, a.home+"/") {
		return "~" + strings.TrimPrefix(ruta, a.home)
	}
	return ruta
}

// recetaLeer escribe una receta como documento, para estudiarla.
func (a *app) recetaLeer(args []string) int {
	if len(args) == 0 {
		return a.fallo(2, "FALTA_RECETA", "reason", "di qué receta: nubeiro receta leer <nombre>")
	}
	nube, e, ok := buscarReceta(a.catalogo(), args[0])
	if !ok {
		return a.fallo(1, "NO_EXISTE", "receta", args[0], "reason", "no hay ninguna receta «"+args[0]+"»; mira «nubeiro recetas»")
	}
	cab := "nubeiro · receta · " + e.Valor.Titulo
	if e.Valor.Origen != "" {
		cab += " · " + e.Valor.Origen
	}
	fmt.Fprintln(a.sal, cab)
	fmt.Fprintln(a.sal)
	fmt.Fprint(a.sal, documento.Texto(documento.Receta(nube, e)))
	return 0
}

// recetaGuion escribe la receta con sus valores como guion de bash.
//
//	nubeiro receta guion <nombre> [--variante v] [--valor k=v] [-o fichero]
func (a *app) recetaGuion(args []string) int {
	fs := flag.NewFlagSet("guion", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEjecutar
	o.flags(fs)
	salida := fs.String("o", "", "fichero donde escribirlo")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) == 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué receta: nubeiro receta guion <nombre> [-o fichero]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	nube, e, ok := buscarReceta(a.catalogo(), sueltos[0])
	if !ok {
		return a.fallo(1, "NO_EXISTE", "receta", sueltos[0], "reason", "no hay ninguna receta «"+sueltos[0]+"»; mira «nubeiro recetas»")
	}
	t, err := a.buscarTrabajo(h, nube.Proveedor, o.contexto, o.region, false)
	if err != nil {
		t = trabajo{c: contexto.Contexto{Nombre: "sin contexto", Guardado: contexto.Guardado{Perfil: "default", Region: h.Perfil.Region}}}
	}
	f, err := valores.Nuevo(&e.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "reason", err.Error())
	}
	if codigo := a.elegirVariante(f, o.variante); codigo != 0 {
		return codigo
	}
	if codigo := a.ponerValores(f, o); codigo != 0 {
		return codigo
	}
	g, err := guion.Escribir(nube, e, f, guion.Opciones{Perfil: t.c.Perfil, Region: t.c.Region, Version: version, Fecha: a.ahora().Format("2006-01-02")})
	if err != nil {
		return a.fallo(1, "GUION_NO_SALE", "receta", e.Nombre, "reason", err.Error())
	}
	if *salida == "" {
		fmt.Fprint(a.sal, g)
		return 0
	}
	if err := os.WriteFile(*salida, []byte(g), 0o755); err != nil {
		return a.fallo(1, "GUION_NO_SE_ESCRIBE", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "guion: "+a.conTilde(*salida))
	return 0
}

// recetaEditar abre una receta en el editor. Si es de serie, primero hace
// una copia propia en ~/.config/nubeiro, que gana a la de serie. Al cerrar
// el editor, la comprueba.
func (a *app) recetaEditar(args []string) int {
	if len(args) == 0 {
		return a.fallo(2, "FALTA_RECETA", "reason", "di qué receta: nubeiro receta editar <nombre>")
	}
	ruta, copia, err := a.prepararEdicion(args[0])
	if err != nil {
		return a.informar(err)
	}
	if copia != "" {
		fmt.Fprintf(a.sal, "copia propia de «%s» en %s; gana a la de serie\n", args[0], copia)
	}
	return a.editarYComprobar(args[0], ruta)
}

// prepararEdicion da la ruta del archivo propio de una receta; si es de
// serie, hace antes la copia y dice dónde (copia vacía si ya era propia).
func (a *app) prepararEdicion(nombre string) (ruta, copia string, err error) {
	nube, e, ok := buscarReceta(a.catalogo(), nombre)
	if !ok {
		return "", "", &errorOrden{1, "NO_EXISTE", []string{"receta", nombre, "reason", "no hay ninguna receta «" + nombre + "»; para una nueva: nubeiro receta nueva " + nombre}}
	}
	dir := filepath.Join(a.rutas.Config, nube.Proveedor.Proveedor, "recetas", nombre)
	if e.Borrador {
		// Un borrador se edita donde está, sin fijarlo.
		dir = filepath.Join(a.rutas.Config, filepath.FromSlash(e.Dir()))
	}
	if e.Fuente != "propia" {
		if err := e.CopiarA(dir); err != nil {
			return "", "", &errorOrden{1, "COPIA_FALLA", []string{"reason", err.Error()}}
		}
		copia = a.conTilde(dir)
	}
	return filepath.Join(dir, "receta.yaml"), copia, nil
}

// estadoReceta resume en una línea cómo está una receta tras editarla.
func (a *app) estadoReceta(nombre string) string {
	h, err := a.hogar()
	if err != nil {
		return err.Error()
	}
	var op archivo.OpcionesValidar
	for p := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, p)
	}
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, e := range n.Errores {
			if esDeLaReceta(e.Ruta, nombre) {
				return "«" + nombre + "» no se lee: " + e.Err.Error()
			}
		}
		if _, ok := n.Recetas[nombre]; !ok {
			continue
		}
		avisos := n.ValidarReceta(nombre, op)
		errores := 0
		for _, av := range avisos {
			if av.Nivel == archivo.NivelError {
				errores++
			}
		}
		for _, av := range avisos {
			if av.Nivel == archivo.NivelError {
				return fmt.Sprintf("«%s»: %s · línea %d: %s", nombre, cuenta(errores, "error", "errores"), av.Linea, av.Texto)
			}
		}
		return "«" + nombre + "»: sin errores · " + cuenta(len(avisos), "aviso", "avisos")
	}
	return "«" + nombre + "» ya no está"
}

var reNombre = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// recetaNueva crea una receta desde la plantilla del proveedor y la abre.
func (a *app) recetaNueva(args []string) int {
	if len(args) == 0 {
		return a.fallo(2, "FALTA_RECETA", "reason", "di cómo se llama: nubeiro receta nueva <nombre> [--desde <descripción o fichero>]")
	}
	if len(args) > 1 {
		if args[1] != "--desde" || len(args) < 3 {
			return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro receta nueva <nombre> [--desde <descripción o fichero>]")
		}
		return a.recetaNuevaDesde(args[0], args[2:])
	}
	ruta, err := a.crearReceta(args[0])
	if err != nil {
		return a.informar(err)
	}
	codigo := a.editarYComprobar(args[0], ruta)
	fmt.Fprintln(a.sal, esUnBorrador(args[0]))
	return codigo
}

// crearReceta escribe una receta nueva desde la plantilla y da su ruta.
func (a *app) crearReceta(nombre string) (string, error) {
	if !reNombre.MatchString(nombre) {
		return "", &errorOrden{2, "NOMBRE_NO_VALE", []string{"receta", nombre, "reason", "el nombre va en minúsculas, con cifras y guiones: red-publica"}}
	}
	cat := a.catalogo()
	if _, _, ok := buscarReceta(cat, nombre); ok {
		return "", &errorOrden{1, "YA_EXISTE", []string{"receta", nombre, "reason", "ya hay una receta «" + nombre + "»; para cambiarla: nubeiro receta editar " + nombre}}
	}
	prov := "aws"
	if ns := cat.Nombres(); len(ns) > 0 {
		prov = ns[0]
	}
	plantilla, err := fs.ReadFile(catalogo.FS, prov+"/plantilla-receta.yaml")
	if err != nil {
		return "", &errorOrden{1, "SIN_PLANTILLA", []string{"reason", "el proveedor «" + prov + "» no trae plantilla de receta"}}
	}
	// Lo creado nace borrador (borrador.go).
	dir := filepath.Join(a.rutas.Config, prov, archivo.CarpetaBorradores, nombre)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, "receta.yaml")
	texto := strings.ReplaceAll(string(plantilla), "__NOMBRE__", nombre)
	return ruta, os.WriteFile(ruta, []byte(texto), 0o600)
}

// editarYComprobar abre el editor y, al cerrarlo, comprueba la receta.
func (a *app) editarYComprobar(nombre, ruta string) int {
	if err := a.abrirEditor(ruta); err != nil {
		return a.fallo(1, "EDITOR_FALLA", "reason", err.Error())
	}
	return a.recetaComprobar([]string{nombre})
}

// abrirEditor lanza el editor conectado a la terminal.
func (a *app) abrirEditor(ruta string) error {
	args, err := orden.Partir(a.editorElegido())
	if err != nil {
		return err
	}
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: append(args, ruta), Interactiva: true})
	if err != nil {
		return err
	}
	if r.Codigo != 0 {
		return fmt.Errorf("el editor terminó con salida %d", r.Codigo)
	}
	return nil
}

// editorElegido es $VISUAL, $EDITOR o nvim.
func (a *app) editorElegido() string {
	if a.editor != "" {
		return a.editor
	}
	for _, v := range []string{"VISUAL", "EDITOR"} {
		if e := os.Getenv(v); e != "" {
			return e
		}
	}
	return "nvim"
}
