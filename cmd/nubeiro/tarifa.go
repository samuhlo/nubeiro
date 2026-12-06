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
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// tarifa reparte las subórdenes de las tarifas.
//
//	nubeiro tarifa actualizar <nombre> [--contexto c] [--si] [--ordenes]
func (a *app) tarifa(args []string) int {
	if len(args) == 0 || args[0] != "actualizar" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro tarifa actualizar <nombre>")
	}
	return a.actualizarTarifa(args[1:])
}

// actualizarTarifa pide los precios a la nube, enseña qué cambia y, si se
// confirma, escribe la tarifa propia en ~/.config/nubeiro (la de serie no se
// toca: la propia gana al cargar).
func (a *app) actualizarTarifa(args []string) int {
	fs := flag.NewFlagSet("tarifa", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	forzado := fs.String("contexto", "", "contexto")
	si := fs.Bool("si", false, "escribe sin preguntar")
	verOrdenes := fs.Bool("ordenes", false, "enseña las órdenes")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro tarifa actualizar <nombre> [--contexto c] [--si] [--ordenes]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	cat := a.catalogo()
	nombres := cat.Nombres()
	if len(nombres) == 0 {
		return a.fallo(1, "SIN_PROVEEDOR", "reason", "el catálogo no tiene ninguna nube")
	}
	nube := cat.Nubes[nombres[0]]
	e, ok := nube.BuscarTarifa(sueltos[0])
	if !ok {
		return a.fallo(1, "NO_EXISTE", "tarifa", sueltos[0], "reason", "no hay ninguna tarifa «"+sueltos[0]+"»")
	}
	t, codigo := a.contextoDeTrabajo(h, nube.Proveedor, *forzado, "")
	if codigo != 0 {
		return codigo
	}
	reconectar, _ := a.reconectador(t.c.Nombre)
	ej := &orden.Ejecutor{Lanzador: a.lanzador, Proveedor: nube.Proveedor, Perfil: t.c.Perfil, Region: t.c.Region, Reconectar: reconectar}

	tf := e.Valor
	fmt.Fprintf(a.sal, "nubeiro · tarifa %s · %s · precios del %s\n\n", e.Nombre, tf.Titulo, tf.Fecha)
	act, err := calculo.Actualizar(context.Background(), ej, tf)
	if err != nil {
		return a.fallo(1, "TARIFA_NO_SE_ACTUALIZA", "tarifa", e.Nombre, "reason", err.Error())
	}
	plano.Escribir(a.sal, filasCambios(act))
	if *verOrdenes {
		fmt.Fprintln(a.sal)
		for _, o := range act.Ordenes {
			fmt.Fprintln(a.sal, "  $ "+o)
		}
	}
	if len(act.Conceptos) == 0 {
		fmt.Fprintln(a.sal, "\nno se pudo preguntar ningún precio; la tarifa se queda como está")
		return 1
	}

	ruta := filepath.Join(a.rutas.Config, nube.Proveedor.Proveedor, "tarifas", e.Nombre+".yaml")
	que := "apunto la fecha de hoy"
	if act.HayCambios() {
		que = "escribo los precios nuevos"
	}
	if !*si {
		fmt.Fprintf(a.sal, "\n%s en %s · escribe sí para guardarlo: ", que, a.conTilde(ruta))
		resp, _ := a.leerLinea()
		if r := strings.ToLower(strings.TrimSpace(resp)); r != "sí" && r != "si" && r != "s" {
			fmt.Fprintln(a.sal, "no se guarda nada")
			return 0
		}
	}
	datos, err := e.Datos()
	if err != nil {
		return a.fallo(1, "TARIFA_ROTA", "tarifa", e.Ruta, "reason", err.Error())
	}
	nuevo, err := archivo.EscribirTarifa(datos, a.ahora().Format("2006-01-02"), fuenteTarifa(tf), act.Conceptos)
	if err != nil {
		return a.fallo(1, "TARIFA_ROTA", "tarifa", e.Ruta, "reason", err.Error())
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return a.fallo(1, "NO_SE_ESCRIBE", "ruta", ruta, "reason", err.Error())
	}
	if err := os.WriteFile(ruta, nuevo, 0o644); err != nil {
		return a.fallo(1, "NO_SE_ESCRIBE", "ruta", ruta, "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "[ok]   guardada   "+a.conTilde(ruta))
	return 0
}

func fuenteTarifa(t archivo.Tarifa) string {
	if t.Actualiza == nil {
		return ""
	}
	return t.Actualiza.Fuente
}

// filasCambios es una fila por concepto: igual, cambia (con antes y ahora),
// no se pide o falla.
func filasCambios(act calculo.Actualizacion) []plano.Fila {
	var filas []plano.Fila
	for _, c := range act.Cambios {
		switch c.Estado {
		case calculo.Igual:
			filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: c.Concepto, Valor: "igual · " + c.Despues})
		case calculo.Cambia:
			filas = append(filas,
				plano.Fila{Marca: "[!!]", Clave: c.Concepto, Valor: "antes · " + c.Antes},
				plano.Fila{Valor: "ahora · " + c.Despues})
		case calculo.SeQueda:
			filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: c.Concepto, Valor: "no se pide a la nube · " + c.Antes})
		case calculo.Falla:
			filas = append(filas, plano.Fila{Marca: "[ERR]", Clave: c.Concepto, Valor: c.Razon})
		}
	}
	return filas
}
