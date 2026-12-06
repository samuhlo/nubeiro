package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// ver explora lo que hay en la cuenta.
//
//	nubeiro ver                  los tipos, con cuántos hay
//	nubeiro ver <tipo>           los recursos de ese tipo
//	nubeiro ver <tipo> <id>      uno, con sus campos y lo relacionado
func (a *app) ver(args []string) int {
	fs := flag.NewFlagSet("ver", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región")
	contextoF := fs.String("contexto", "", "contexto")
	mias := fs.Bool("mias", false, "solo las creadas en una ejecución")
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	comoJSON := fs.Bool("json", false, "una línea json por recurso")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	*ordenes = *ordenes || h.Preferencias.VerOrdenes == hogar.Siempre
	x, t, err := a.explorador(h, *contextoF, *region)
	if err != nil {
		return a.informar(err)
	}
	ctx := context.Background()
	cab := "nubeiro · " + t.linea() + " · ver"

	switch len(sueltos) {
	case 0:
		if *comoJSON {
			for _, tr := range x.Tipos(ctx) {
				m := map[string]any{"tipo": "tipo_recurso", "nombre": tr.Nombre, "titulo": tr.Titulo, "plural": tr.Plural,
					"grupo": tr.Grupo, "servicio": tr.Servicio, "cuenta": tr.Cuenta}
				if tr.Err != "" {
					m["error"] = tr.Err
				}
				a.escribirJSON(m)
			}
			return 0
		}
		fmt.Fprintln(a.sal, cab)
		var filas [][]string
		grupo := ""
		for _, tr := range x.Tipos(ctx) {
			if tr.Grupo != grupo {
				grupo = tr.Grupo
				filas = append(filas, []string{"", grupo})
			}
			cuenta, resumen := fmt.Sprint(tr.Cuenta), tr.Resumen
			if tr.Err != "" {
				cuenta, resumen = "·", "no se puede mirar: "+tr.Err
			}
			filas = append(filas, []string{"", "  " + tr.Plural, cuenta, resumen, "[" + tr.Servicio + "]"})
		}
		plano.Tabla(a.sal, filas)
		fmt.Fprintln(a.sal, "mías = creadas en una ejecución de nubeiro")
		return 0
	case 1:
		tipo, err := a.tipoDe(x.Nube, sueltos[0])
		if err != nil {
			return a.informar(err)
		}
		l, err := x.Lista(ctx, tipo, "")
		if *comoJSON {
			if err != nil {
				return a.fallo(1, "NO_SE_PUEDE_MIRAR", "tipo", tipo, "reason", err.Error())
			}
			for _, e := range l.Elementos {
				if *mias && e.Mia == "" {
					continue
				}
				columnas := map[string]string{}
				for i, c := range l.Columnas {
					if i < len(e.Columnas) {
						columnas[c] = e.Columnas[i]
					}
				}
				m := map[string]any{"tipo": "recurso", "recurso": tipo, "id": e.ID, "nombre": e.Nombre, "columnas": columnas}
				if e.Mia != "" {
					m["ejecucion"] = e.Mia
				}
				a.escribirJSON(m)
			}
			return 0
		}
		fmt.Fprintln(a.sal, cab+" · "+tipo)
		if *ordenes {
			fmt.Fprintln(a.sal, "       $ "+l.Orden)
		}
		if err != nil {
			return a.fallo(1, "NO_SE_PUEDE_MIRAR", "tipo", tipo, "reason", err.Error())
		}
		var filas [][]string
		for _, e := range l.Elementos {
			if *mias && e.Mia == "" {
				continue
			}
			fila := append([]string{"", e.ID, e.Nombre}, e.Columnas...)
			if e.Mia != "" {
				fila = append(fila, "mía · ejecución "+e.Mia)
			} else {
				fila = append(fila, "")
			}
			filas = append(filas, fila)
		}
		if len(filas) == 0 {
			fmt.Fprintln(a.sal, "  ninguno")
		}
		plano.Tabla(a.sal, filas)
		return 0
	}
	tipo, err := a.tipoDe(x.Nube, sueltos[0])
	if err != nil {
		return a.informar(err)
	}
	d, err := x.Ver(ctx, tipo, sueltos[1])
	if err != nil {
		return a.fallo(1, "NO_SE_PUEDE_MIRAR", "tipo", tipo, "id", sueltos[1], "reason", err.Error())
	}
	if *comoJSON {
		a.escribirJSON(detalleJSON(tipo, d))
		return 0
	}
	nombre := d.Nombre
	if nombre == "" {
		nombre = d.ID
	}
	fmt.Fprintln(a.sal, cab+" · "+tipo+" · "+nombre)
	servicio := x.Nube.Recursos[tipo].Valor.Servicio
	filas := []plano.Fila{{Marca: plano.Ok, Clave: "id", Valor: d.ID, Origen: servicio}}
	if d.Mia != "" {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "creado por", Valor: "ejecución " + d.Mia, Origen: "nubeiro"})
	}
	for _, c := range d.Campos {
		if c.Valor == "" {
			continue
		}
		v := c.Valor
		if c.Recurso != "" {
			v += "  →"
		}
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: c.Titulo, Valor: v, Origen: servicio})
	}
	if *ordenes && len(d.Ordenes) > 0 {
		filas[0].Ordenes = d.Ordenes
	}
	plano.Escribir(a.sal, filas)
	for _, l := range d.Listas {
		if len(l.Elementos) == 0 {
			continue
		}
		fmt.Fprintln(a.sal, l.Titulo)
		for _, e := range l.Elementos {
			fmt.Fprintln(a.sal, "  "+e)
		}
	}
	for _, r := range d.Relacionados {
		if len(r.Elementos) == 0 {
			continue
		}
		fmt.Fprintln(a.sal, r.Titulo)
		var fs [][]string
		for _, e := range r.Elementos {
			fs = append(fs, []string{"", e.ID, e.Nombre})
		}
		plano.Tabla(a.sal, fs)
	}
	if d.Enlace != "" {
		fmt.Fprintln(a.sal, "consola: "+d.Enlace)
	}
	return 0
}

// detalleJSON es un recurso entero con --json: sus campos en orden, sus
// listas y lo relacionado que no está vacío.
func detalleJSON(tipo string, d explorar.Detalle) map[string]any {
	campos := []map[string]string{}
	for _, c := range d.Campos {
		if c.Valor == "" {
			continue
		}
		m := map[string]string{"titulo": c.Titulo, "valor": c.Valor}
		if c.Recurso != "" {
			m["recurso"] = c.Recurso
		}
		campos = append(campos, m)
	}
	m := map[string]any{"tipo": "recurso", "recurso": tipo, "id": d.ID, "nombre": d.Nombre, "campos": campos}
	if d.Mia != "" {
		m["ejecucion"] = d.Mia
	}
	var listas []map[string]any
	for _, l := range d.Listas {
		if len(l.Elementos) > 0 {
			listas = append(listas, map[string]any{"titulo": l.Titulo, "elementos": l.Elementos})
		}
	}
	if listas != nil {
		m["listas"] = listas
	}
	var relacionados []map[string]any
	for _, r := range d.Relacionados {
		if len(r.Elementos) == 0 {
			continue
		}
		var es []map[string]string
		for _, e := range r.Elementos {
			es = append(es, map[string]string{"id": e.ID, "nombre": e.Nombre})
		}
		relacionados = append(relacionados, map[string]any{"titulo": r.Titulo, "recurso": r.Recurso, "elementos": es})
	}
	if relacionados != nil {
		m["relacionados"] = relacionados
	}
	if d.Enlace != "" {
		m["consola"] = d.Enlace
	}
	return m
}

// explorador monta el explorador en el contexto (el dicho o el actual) y la
// región (la dicha o la del contexto), con lo creado por las ejecuciones.
func (a *app) explorador(h *hogar.Hogar, forzado, region string) (*explorar.Explorador, trabajo, error) {
	cat := a.catalogo()
	nombres := cat.Nombres()
	if len(nombres) == 0 {
		return nil, trabajo{}, &errorOrden{1, "SIN_PROVEEDOR", []string{"reason", "el catálogo no tiene ninguna nube"}}
	}
	nube := cat.Nubes[nombres[0]]
	t, err := a.buscarTrabajo(h, nube.Proveedor, forzado, region, true)
	if err != nil {
		return nil, t, err
	}
	ejs, _ := ejecucion.Ejecuciones(a.rutas.Ejecuciones)
	return &explorar.Explorador{Nube: nube, Lanzador: a.lanzador, Perfil: t.c.Perfil, Region: t.c.Region, Cuenta: t.s.Cuenta, Mias: explorar.Mias(ejs)}, t, nil
}

// tipoDe acepta el nombre del archivo, el título o el plural de un tipo.
func (a *app) tipoDe(n *archivo.Nube, que string) (string, error) {
	if _, ok := n.Recursos[que]; ok {
		return que, nil
	}
	for nombre, e := range n.Recursos {
		if e.Valor.Titulo == que || e.Valor.Plural == que {
			return nombre, nil
		}
	}
	return "", &errorOrden{1, "NO_EXISTE", []string{"tipo", que, "reason", "no hay ningún tipo de recurso «" + que + "»; mira «nubeiro ver»"}}
}
