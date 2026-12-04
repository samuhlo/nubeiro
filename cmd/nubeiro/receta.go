package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"nubeiro/internal/contexto"
	"nubeiro/internal/documento"
	"nubeiro/internal/guion"
	"nubeiro/internal/valores"

	"nubeiro/internal/archivo"
	"nubeiro/internal/plano"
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
	case "editar", "nueva":
		return a.fallo(2, "ORDEN_DESCONOCIDA", "orden", "receta "+args[0], "reason", "todavía no está; mira «nubeiro ayuda»")
	}
	if strings.HasPrefix(args[0], "-") {
		return a.fallo(2, "FALTA_RECETA", "reason", "di qué receta: nubeiro receta <nombre> [opciones]")
	}
	return a.recetaEjecutar(args)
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
	if o.variante != "" {
		if err := f.ElegirVariante(o.variante); err != nil {
			return a.fallo(2, "VARIANTE_NO_EXISTE", "variante", o.variante, "reason", err.Error())
		}
	}
	if codigo := a.ponerValores(f, o.valores); codigo != 0 {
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
