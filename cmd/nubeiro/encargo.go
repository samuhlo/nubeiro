package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/encargo"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] ENCARGO
// nubeiro encargo [abrir <nombre>|cerrar|ver|comprobar|limpiar|guion]
// Junta las ejecuciones de un ejercicio que se resuelve con varias recetas y
// piezas: una sola orden lo comprueba, lo exporta o lo limpia entero.
// =============================================================================

func (a *app) encargos() encargo.Almacen { return encargo.Almacen{Dir: a.rutas.Encargos()} }

// encargoAbierto es el encargo abierto, si hay alguno.
func (a *app) encargoAbierto() (encargo.Encargo, bool) {
	al := a.encargos()
	nombre := al.Abierto()
	if nombre == "" {
		return encargo.Encargo{}, false
	}
	e, ok, err := al.Leer(nombre)
	return e, ok && err == nil
}

func (a *app) encargo(args []string) int {
	if len(args) == 0 {
		return a.encargoLista()
	}
	switch args[0] {
	case "abrir":
		return a.encargoAbrir(args[1:])
	case "cerrar":
		return a.encargoCerrar()
	case "ver":
		return a.encargoVer(args[1:])
	case "limpiar":
		return a.encargoLimpiar(args[1:])
	case "comprobar":
		return a.encargoComprobar(args[1:])
	case "guion":
		return a.encargoGuion(args[1:])
	}
	return a.fallo(2, "ORDEN_DESCONOCIDA", "orden", "encargo "+args[0], "reason", "nubeiro encargo [abrir <nombre>|cerrar|ver|comprobar|limpiar|guion]")
}

// ejecucionesDe son las ejecuciones de un encargo, de la primera a la última.
func (a *app) ejecucionesDe(nombre string) ([]*ejecucion.Ejecucion, error) {
	todas, err := ejecucion.Ejecuciones(a.rutas.Ejecuciones)
	if err != nil {
		return nil, err
	}
	var suyas []*ejecucion.Ejecucion
	for _, e := range todas {
		if e.Encargo == nombre {
			suyas = append(suyas, e)
		}
	}
	sort.Slice(suyas, func(i, j int) bool { return suyas[i].Numero < suyas[j].Numero })
	return suyas, nil
}

// proponerDelEncargo pone, en cada valor que pide un recurso y está vacío, lo
// último de ese tipo que creó el encargo abierto: la acción siguiente parte
// de lo recién hecho sin copiar ids. Lo que se diga después gana.
func (a *app) proponerDelEncargo(f *valores.Formulario, h *hogar.Hogar, forzado, region string) {
	e, ok := a.encargoAbierto()
	if !ok {
		return
	}
	var piden []*valores.Valor
	for _, v := range f.Valores() {
		if v.Def.Tipo == "recurso" && v.Def.De.Texto != "" && v.Texto() == "" {
			piden = append(piden, v)
		}
	}
	if len(piden) == 0 {
		return
	}
	suyas, err := a.ejecucionesDe(e.Nombre)
	if err != nil || len(suyas) == 0 {
		return
	}
	creados := explorar.Mias(suyas)
	if len(creados) == 0 {
		return
	}
	// GUARD -> Hace falta mirar la cuenta para saber de qué tipo es cada id;
	// sin sesión no se propone nada y se pregunta como siempre.
	x, _, err := a.explorador(h, forzado, region)
	if err != nil {
		return
	}
	for _, v := range piden {
		l, err := x.Lista(context.Background(), v.Def.De.Texto, "")
		if err != nil {
			continue
		}
		ultimo, de := "", ""
		for _, el := range l.Elementos {
			if n, mio := creados[el.ID]; mio && n >= de {
				ultimo, de = el.ID, n
			}
		}
		if ultimo != "" {
			f.Poner(v.Nombre, ultimo, valores.Encargo)
		}
	}
}

// encargoLista lista los encargos, con cuántas ejecuciones lleva cada uno.
func (a *app) encargoLista() int {
	al := a.encargos()
	es, err := al.Todos()
	if err != nil {
		return a.fallo(1, "ENCARGOS_ROTOS", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "nubeiro · encargos")
	if len(es) == 0 {
		fmt.Fprintln(a.sal, "  ninguno · abre uno con: nubeiro encargo abrir <nombre>")
		return 0
	}
	abierto := al.Abierto()
	var filas [][]string
	for _, e := range es {
		suyas, _ := a.ejecucionesDe(e.Nombre)
		marca, estado := "", []string{}
		if e.Nombre == abierto {
			marca, estado = "▸", append(estado, "abierto")
		}
		if len(suyas) > 0 && todasLimpiadas(suyas) {
			estado = append(estado, "limpiado")
		}
		if e.Identidad != "" {
			estado = append(estado, "identidad "+e.Identidad)
		}
		filas = append(filas, []string{marca, e.Nombre, contar(len(suyas), "ejecución", "ejecuciones"), strings.Join(estado, " · ")})
	}
	plano.Tabla(a.sal, filas)
	return 0
}

func todasLimpiadas(ejs []*ejecucion.Ejecucion) bool {
	for _, e := range ejs {
		if e.Estado != ejecucion.Limpiada {
			return false
		}
	}
	return true
}

// encargoAbrir abre un encargo, creándolo si es nuevo: lo que se lance desde
// ahora queda dentro y lleva sus etiquetas.
//
//	nubeiro encargo abrir <nombre> [--etiqueta clave=valor]… [--identidad <nombre>]
func (a *app) encargoAbrir(args []string) int {
	fs := flag.NewFlagSet("encargo abrir", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var etiquetas []encargo.Etiqueta
	var mala string
	fs.Func("etiqueta", "clave=valor", func(s string) error {
		k, v, ok := strings.Cut(s, "=")
		if !ok || strings.TrimSpace(k) == "" {
			mala = s
			return nil
		}
		etiquetas = append(etiquetas, encargo.Etiqueta{Clave: strings.TrimSpace(k), Valor: v})
		return nil
	})
	identidad := fs.String("identidad", "", "la identidad de lo que se lance dentro")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "FALTA_ENCARGO", "reason", "di cómo se llama: nubeiro encargo abrir <nombre> [--etiqueta clave=valor]")
	}
	nombre := sueltos[0]
	if !encargo.NombreVale(nombre) {
		return a.fallo(2, "NOMBRE_NO_VALE", "encargo", nombre, "reason", "el nombre va en minúsculas, con cifras y guiones: a1, examen-redes")
	}
	if mala != "" {
		return a.fallo(2, "OPCION_NO_VALE", "opción", "--etiqueta "+mala, "reason", "se escribe clave=valor")
	}
	// GUARD -> La identidad se mira antes de abrir: un encargo con una que no
	// existe dejaría sin poder lanzar nada dentro.
	if *identidad != "" {
		p, err := hogar.LeerPerfil(a.rutas)
		if os.IsNotExist(err) {
			var h *hogar.Hogar
			if h, err = a.hogar(); err == nil {
				p = h.Perfil
			}
		}
		if err != nil {
			return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
		}
		if _, err := p.Con(*identidad); err != nil {
			return a.fallo(2, "IDENTIDAD_DESCONOCIDA", "identidad", *identidad, "reason", err.Error())
		}
	}
	al := a.encargos()
	e, existe, err := al.Leer(nombre)
	if err != nil {
		return a.fallo(1, "ENCARGOS_ROTOS", "reason", err.Error())
	}
	if !existe {
		e = encargo.Encargo{Nombre: nombre, Creado: a.ahora()}
	}
	if *identidad != "" {
		e.Identidad = *identidad
	}
	// Una etiqueta que ya tenía cambia de valor; las demás se quedan.
	for _, nueva := range etiquetas {
		puesta := false
		for i := range e.Etiquetas {
			if e.Etiquetas[i].Clave == nueva.Clave {
				e.Etiquetas[i].Valor, puesta = nueva.Valor, true
			}
		}
		if !puesta {
			e.Etiquetas = append(e.Etiquetas, nueva)
		}
	}
	if err := al.Guardar(e); err != nil {
		return a.fallo(1, "ENCARGOS_ROTOS", "reason", err.Error())
	}
	if err := al.Abrir(nombre); err != nil {
		return a.fallo(1, "ENCARGOS_ROTOS", "reason", err.Error())
	}
	texto := nombre + " · abierto: lo que lances ahora queda dentro"
	if e.Identidad != "" {
		texto += " · identidad " + e.Identidad
	}
	if len(e.Etiquetas) > 0 {
		var es []string
		for _, et := range e.Etiquetas {
			es = append(es, et.Clave+"="+et.Valor)
		}
		texto += " · etiquetas " + strings.Join(es, ", ")
	}
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "encargo", Valor: texto}})
	return 0
}

func (a *app) encargoCerrar() int {
	al := a.encargos()
	nombre := al.Abierto()
	if nombre == "" {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: "encargo", Valor: "no hay ninguno abierto"}})
		return 0
	}
	if err := al.Cerrar(); err != nil {
		return a.fallo(1, "ENCARGOS_ROTOS", "reason", err.Error())
	}
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "encargo", Valor: nombre + " · cerrado: sus ejecuciones siguen juntas"}})
	return 0
}

// elegirEncargo es el encargo que se dice o, si no se dice, el abierto, con
// sus ejecuciones. Pinta el fallo si no hay.
func (a *app) elegirEncargo(sueltos []string) (nombre string, suyas []*ejecucion.Ejecucion, codigo int) {
	al := a.encargos()
	if len(sueltos) > 0 {
		nombre = sueltos[0]
	} else if nombre = al.Abierto(); nombre == "" {
		return "", nil, a.fallo(1, "FALTA_ENCARGO", "reason", "no hay ningún encargo abierto; di cuál o abre uno: nubeiro encargo abrir <nombre>")
	}
	if _, ok, err := al.Leer(nombre); err != nil || !ok {
		return "", nil, a.fallo(1, "NO_EXISTE", "encargo", nombre, "reason", "no hay ningún encargo «"+nombre+"»; mira «nubeiro encargo»")
	}
	suyas, err := a.ejecucionesDe(nombre)
	if err != nil {
		return "", nil, a.fallo(1, "EJECUCIONES_ROTAS", "reason", err.Error())
	}
	return nombre, suyas, 0
}

// encargoVer lista las ejecuciones de un encargo, de la primera a la última.
func (a *app) encargoVer(args []string) int {
	nombre, suyas, codigo := a.elegirEncargo(args)
	if codigo != 0 {
		return codigo
	}
	cab := "nubeiro · encargo " + nombre
	if nombre == a.encargos().Abierto() {
		cab += " · abierto"
	}
	fmt.Fprintln(a.sal, cab)
	if len(suyas) == 0 {
		fmt.Fprintln(a.sal, "  sin ejecuciones todavía")
		return 0
	}
	var filas [][]string
	for _, e := range suyas {
		filas = append(filas, a.filaEjecucion(e))
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// encargoLimpiar limpia todas las ejecuciones de un encargo, de la última a
// la primera, tras escribir su nombre.
//
//	nubeiro encargo limpiar [nombre] [--confirmar <nombre>]
func (a *app) encargoLimpiar(args []string) int {
	fs := flag.NewFlagSet("encargo limpiar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	confirmar := fs.String("confirmar", "", "el nombre del encargo")
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro encargo limpiar [nombre] [--confirmar <nombre>]")
	}
	nombre, suyas, codigo := a.elegirEncargo(sueltos)
	if codigo != 0 {
		return codigo
	}
	var pendientes []*ejecucion.Ejecucion
	for i := len(suyas) - 1; i >= 0; i-- {
		if suyas[i].Estado != ejecucion.Limpiada {
			pendientes = append(pendientes, suyas[i])
		}
	}
	fmt.Fprintf(a.sal, "nubeiro · limpiar encargo %s · %s\n", nombre, contar(len(pendientes), "ejecución", "ejecuciones"))
	if len(pendientes) == 0 {
		fmt.Fprintln(a.sal, "nada que borrar: todo lo suyo está limpiado")
		return 0
	}
	for _, e := range pendientes {
		fmt.Fprintf(a.sal, "    %s  %s\n", e.Numero, e.Titulo)
	}
	conf := *confirmar
	if conf == "" {
		fmt.Fprintf(a.sal, "escribe %s para borrar todo lo que crearon: ", nombre)
		conf, _ = a.leerLinea()
	}
	if strings.TrimSpace(conf) != nombre {
		return a.fallo(1, "SIN_CONFIRMAR", "encargo", nombre, "reason", "no se ha escrito "+nombre+"; no se borra nada")
	}
	for _, e := range pendientes {
		uno := []string{e.Numero, "--confirmar", e.Numero}
		if *ordenes {
			uno = append(uno, "--ordenes")
		}
		if codigo := a.limpiar(uno); codigo != 0 {
			fmt.Fprintln(a.sal, "el encargo queda a medio limpiar · sigue con: nubeiro encargo limpiar "+nombre)
			return codigo
		}
	}
	fmt.Fprintln(a.sal, "[ok]   limpiado · encargo "+nombre)
	return 0
}

// encargoComprobar pasa las comprobaciones de cada ejecución del encargo que
// no esté limpiada.
func (a *app) encargoComprobar(args []string) int {
	sueltos, opciones := []string{}, []string{}
	for _, x := range args {
		if strings.HasPrefix(x, "-") {
			opciones = append(opciones, x)
		} else {
			sueltos = append(sueltos, x)
		}
	}
	_, suyas, codigo := a.elegirEncargo(sueltos)
	if codigo != 0 {
		return codigo
	}
	comoJSON := slices.Contains(opciones, "--json") || slices.Contains(opciones, "-json")
	peor := 0
	for _, e := range suyas {
		if e.Estado == ejecucion.Limpiada {
			continue
		}
		// Con --json, antes de las líneas de cada ejecución va cuál es: las
		// de «comprobar» no lo dicen.
		if comoJSON {
			a.escribirJSON(map[string]any{"tipo": "ejecucion", "numero": e.Numero, "receta": e.Receta, "titulo": e.Titulo,
				"comprobaciones": e.Receta != ordenLibre})
		}
		if e.Receta == ordenLibre {
			// Una orden libre no sale de ninguna receta: no hay qué comprobar.
			if !comoJSON {
				plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: "ejecución " + e.Numero, Valor: e.Titulo + " · no trae comprobaciones"}})
			}
			continue
		}
		peor = max(peor, a.comprobar(append([]string{e.Numero}, opciones...)))
	}
	return peor
}

// encargoGuion junta las órdenes lanzadas por todas las ejecuciones del
// encargo, en orden: lo que se hizo, repetible.
//
//	nubeiro encargo guion [nombre] [-o fichero]
func (a *app) encargoGuion(args []string) int {
	fs := flag.NewFlagSet("encargo guion", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	salida := fs.String("o", "", "fichero donde escribirlo")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro encargo guion [nombre] [-o fichero]")
	}
	nombre, suyas, codigo := a.elegirEncargo(sueltos)
	if codigo != 0 {
		return codigo
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#!/usr/bin/env bash\n# nubeiro · encargo %s · %s\n# las órdenes lanzadas, en orden; se pueden copiar a la terminal.\n", nombre, contar(len(suyas), "ejecución", "ejecuciones"))
	for _, e := range suyas {
		fmt.Fprintf(&b, "\n# --- ejecución %s · %s · %s ---\n", e.Numero, e.Titulo, e.Estado)
		datos, err := os.ReadFile(filepath.Join(e.Dir(), "ordenes.sh"))
		if err != nil {
			b.WriteString("# sin órdenes apuntadas\n")
			continue
		}
		// La cabecera de cada ordenes.sh (hasta su primera línea en blanco)
		// ya está dicha arriba.
		_, cuerpo, hay := strings.Cut(string(datos), "\n\n")
		if !hay {
			cuerpo = ""
		}
		b.WriteString(strings.TrimLeft(cuerpo, "\n"))
	}
	if *salida == "" {
		fmt.Fprint(a.sal, b.String())
		return 0
	}
	if err := os.WriteFile(*salida, []byte(b.String()), 0o755); err != nil {
		return a.fallo(1, "GUION_NO_SE_ESCRIBE", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "guion: "+a.conTilde(*salida))
	return 0
}
