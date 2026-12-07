package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// piezas lista las piezas por servicio: cada una es una operación suelta y,
// si dice «sobre», una acción del explorador sobre ese tipo de recurso. Cada
// pieza sale una vez, bajo el primero de sus servicios; la columna los dice
// todos.
//
//	nubeiro piezas [--json]
func (a *app) piezas(args []string) int {
	comoJSON, codigo := a.soloJSON("piezas", args)
	if codigo != 0 {
		return codigo
	}
	cat := a.catalogo()
	if comoJSON {
		for _, prov := range cat.Nombres() {
			n := cat.Nubes[prov]
			for _, k := range ordenadas(n.Piezas) {
				p := n.Piezas[k]
				servicios := n.TitulosDeServicios(n.ServiciosDe(&p.Valor.Cabecera, p.Valor.Sobre))
				if servicios == nil {
					servicios = []string{}
				}
				m := map[string]any{"tipo": "pieza", "nombre": k, "titulo": p.Valor.Titulo, "servicios": servicios, "fuente": p.Fuente}
				if p.Valor.Sobre != "" {
					m["sobre"] = p.Valor.Sobre
				}
				if d := strings.Join(strings.Fields(p.Valor.Describe), " "); d != "" {
					m["describe"] = d
				}
				a.escribirJSON(m)
			}
		}
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · piezas")
	hay := false
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		porServicio := map[string][][]string{}
		for _, k := range ordenadas(n.Piezas) {
			p := n.Piezas[k]
			servicios := n.ServiciosDe(&p.Valor.Cabecera, p.Valor.Sobre)
			primero, sobre := "", ""
			if len(servicios) > 0 {
				primero = servicios[0]
			}
			if p.Valor.Sobre != "" {
				sobre = "sobre " + p.Valor.Sobre
			}
			porServicio[primero] = append(porServicio[primero], []string{"", k, p.Valor.Titulo,
				strings.Join(n.TitulosDeServicios(servicios), " · "), sobre, "[" + p.Fuente + "]"})
		}
		// Una sola tabla, para que las columnas casen de un servicio a otro;
		// los títulos de servicio son filas de una sola celda.
		var filas [][]string
		for _, s := range append(n.Proveedor.Servicios, archivo.Servicio{Titulo: "sin servicio"}) {
			if len(porServicio[s.Nombre]) == 0 {
				continue
			}
			filas = append(filas, []string{"", s.Titulo})
			filas = append(filas, porServicio[s.Nombre]...)
		}
		if len(filas) > 0 {
			hay = true
			plano.Tabla(a.sal, filas)
		}
	}
	if !hay {
		fmt.Fprintln(a.sal, "  ninguna")
	}
	return 0
}

// ordenadas son las claves de un mapa, en orden.
func ordenadas[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// etiquetar pone o quita una etiqueta a un recurso.
//
//	nubeiro etiquetar <tipo> <id> clave=valor
//	nubeiro etiquetar <tipo> <id> -clave
func (a *app) etiquetar(args []string) int {
	fs := flag.NewFlagSet("etiquetar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 3 {
		// MOTIVO -> «-clave» se parece a una opción: si flag se la come, se
		// mira en los argumentos tal cual.
		if len(args) == 3 && strings.HasPrefix(args[2], "-") {
			sueltos = args
		} else {
			return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro etiquetar <tipo> <id> clave=valor  (o -clave para quitarla)")
		}
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	x, _, err := a.explorador(h, "", *region)
	if err != nil {
		return a.informar(err)
	}
	tipo, err := a.tipoDe(x.Nube, sueltos[0])
	if err != nil {
		return a.informar(err)
	}
	id, etiqueta := sueltos[1], sueltos[2]
	if strings.TrimSpace(id) == "" {
		return a.fallo(2, "FALTA_RECURSO", "tipo", tipo, "reason", "falta el id: nubeiro etiquetar "+tipo+" <id> clave=valor (nubeiro ver "+tipo+")")
	}
	ctx := context.Background()
	if clave, ok := strings.CutPrefix(etiqueta, "-"); ok {
		if err := x.Desetiquetar(ctx, tipo, id, clave); err != nil {
			return a.fallo(1, "ETIQUETA_FALLA", "reason", err.Error())
		}
		fmt.Fprintln(a.sal, "[ok]   etiqueta   quitada «"+clave+"» · "+id)
		return 0
	}
	clave, valor, ok := strings.Cut(etiqueta, "=")
	if !ok || clave == "" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "la etiqueta se escribe clave=valor")
	}
	if err := x.Etiquetar(ctx, tipo, id, clave, valor); err != nil {
		return a.fallo(1, "ETIQUETA_FALLA", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "[ok]   etiqueta   "+clave+"="+valor+" · "+id)
	return 0
}

// borrar borra un recurso tras escribir su nombre (o su id si no tiene),
// avisando antes de lo que lo usa.
//
//	nubeiro borrar <tipo> <id> [--confirmar <nombre>]
func (a *app) borrar(args []string) int {
	fs := flag.NewFlagSet("borrar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región")
	confirmar := fs.String("confirmar", "", "el nombre del recurso")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 2 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro borrar <tipo> <id> [--confirmar <nombre>]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	x, _, err := a.explorador(h, "", *region)
	if err != nil {
		return a.informar(err)
	}
	tipo, err := a.tipoDe(x.Nube, sueltos[0])
	if err != nil {
		return a.informar(err)
	}
	id := sueltos[1]
	// GUARD -> Sin id, la orden de ver uno los trae todos y se preguntaría
	// por el primero (visto en el lab, con un id que un guion dejó vacío).
	if strings.TrimSpace(id) == "" {
		return a.fallo(2, "FALTA_RECURSO", "tipo", tipo, "reason", "falta el id: nubeiro borrar "+tipo+" <id> (nubeiro ver "+tipo+")")
	}
	ctx := context.Background()
	d, err := x.Ver(ctx, tipo, id)
	if err != nil {
		return a.fallo(1, "NO_SE_PUEDE_MIRAR", "tipo", tipo, "id", id, "reason", err.Error())
	}
	nombre := d.Nombre
	if nombre == "" {
		nombre = id
	}
	if usan := x.QuienLoUsa(ctx, tipo, id); len(usan) > 0 {
		fmt.Fprintln(a.sal, "lo usan: "+strings.Join(usan, " · "))
	}
	conf := *confirmar
	if conf == "" {
		fmt.Fprintf(a.sal, "escribe %s para borrar: ", nombre)
		conf, _ = a.leerLinea()
	}
	if strings.TrimSpace(conf) != nombre {
		return a.fallo(1, "SIN_CONFIRMAR", "recurso", nombre, "reason", "no se ha escrito «"+nombre+"»; no se borra nada")
	}
	if err := x.Borrar(ctx, tipo, id); err != nil {
		return a.fallo(1, "BORRAR_FALLA", "recurso", nombre, "reason", err.Error())
	}
	titulo := tipo
	if e, ok := x.Nube.BuscarRecurso(tipo); ok {
		titulo = e.Valor.Titulo
	}
	fmt.Fprintln(a.sal, "[ok]   borrado   "+titulo+" "+nombre)
	return 0
}
