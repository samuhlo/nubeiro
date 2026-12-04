package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"

	"nubeiro/internal/archivo"
	"nubeiro/internal/contexto"
	"nubeiro/internal/plano"
)

// conectar pega las credenciales de un contexto (el actual si no se dice) y
// las comprueba.
//
//	nubeiro conectar [contexto] [--region r] [--ordenes]
func (a *app) conectar(args []string) int {
	fs := flag.NewFlagSet("conectar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	region := fs.String("region", "", "región del contexto")
	verOrdenes := fs.Bool("ordenes", false, "enseña las órdenes")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}

	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	provs, err := a.proveedores()
	if err != nil {
		return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
	ruta := h.Rutas.ArchivoContextos()
	arch, err := contexto.LeerArchivo(ruta)
	if err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	ctx := context.Background()
	cs, err := contexto.Listar(ctx, a.lanzador, provs, arch, h.Perfil.Region)
	if err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}

	// Qué contexto: el dicho, que puede ser nuevo, o el actual.
	var c contexto.Contexto
	if len(sueltos) > 0 {
		var ok bool
		if c, ok = arch.ElActual(cs, sueltos[0]); !ok {
			p, ok := proveedorQuePega(provs)
			if !ok {
				return a.fallo(1, "SIN_PROVEEDOR", "reason", "ningún proveedor sabe conectar pegando credenciales")
			}
			c = contexto.Contexto{
				Nombre:       sueltos[0],
				Guardado:     contexto.Guardado{Proveedor: p.Proveedor, Perfil: sueltos[0], Region: h.Perfil.Region},
				Origen:       p.Contextos.Donde,
				RegionOrigen: "perfil",
			}
		}
	} else if c, err = a.contextoActual(cs, arch); err != nil {
		return a.fallo(1, "SIN_CONTEXTO", "reason", err.Error())
	}
	if *region != "" {
		c.Region, c.RegionOrigen = *region, "tú"
	}
	p, err := proveedor(provs, c.Proveedor)
	if err != nil {
		return a.fallo(1, "SIN_PROVEEDOR", "reason", err.Error())
	}

	clase, ok := clasePegar(p, c.Clase)
	if !ok {
		return a.fallo(1, "NO_SE_PEGA", "contexto", c.Nombre, "reason", "la clase «"+c.Clase+"» no se conecta pegando credenciales")
	}
	cfg := p.Contextos.Conectar

	fmt.Fprintf(a.sal, "nubeiro · conectar · %s · %s\n", c.Nombre, clase)
	if como := p.Contextos.Clases[clase].Como; como != "" {
		fmt.Fprintln(a.sal, como)
	}
	texto, err := a.leerPegado(cfg.Claves)
	if err != nil {
		return a.fallo(1, "PEGADO_ILEGIBLE", "reason", err.Error())
	}
	pegado, err := contexto.LeerPegado(texto, cfg.Claves)
	if err != nil {
		return a.fallo(1, "PEGADO_INCOMPLETO", "reason", err.Error())
	}

	pasos, g := contexto.Conectar(ctx, a.lanzador, p, c, clase, pegado, c.RegionOrigen, a.ahora())
	filas := make([]plano.Fila, len(pasos))
	hayMal := false
	for i, paso := range pasos {
		filas[i] = filaDePaso(paso, *verOrdenes)
		hayMal = hayMal || paso.Estado == contexto.PasoMal
	}
	plano.Escribir(a.sal, filas)

	if !g.Conectado.IsZero() {
		if arch.Contextos == nil {
			arch.Contextos = map[string]contexto.Guardado{}
		}
		arch.Contextos[c.Nombre] = g
		arch.Actual = c.Nombre
		if err := arch.Escribir(ruta); err != nil {
			return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
		}
	}
	if hayMal {
		return 1
	}
	return 0
}

// contextoActual es el elegido, o el primero; sin contextos no hay nada que hacer.
func (a *app) contextoActual(cs []contexto.Contexto, arch contexto.Archivo) (contexto.Contexto, error) {
	c, ok := arch.ElActual(cs, "")
	if !ok {
		return c, fmt.Errorf("no hay contextos; di uno: nubeiro conectar <nombre>")
	}
	return c, nil
}

// leerPegado lee el bloque de credenciales. En una terminal lo lee sin eco,
// línea a línea, enseñando cada una enmascarada, hasta una línea vacía; si no,
// lee la entrada entera.
func (a *app) leerPegado(claves []archivo.ClaveCredencial) (string, error) {
	if a.leerOculto == nil {
		var b strings.Builder
		sc := bufio.NewScanner(a.ent)
		for sc.Scan() {
			b.WriteString(sc.Text() + "\n")
		}
		return b.String(), sc.Err()
	}
	var lineas []string
	for {
		linea, err := a.leerOculto()
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(linea) == "" {
			if len(lineas) > 0 {
				break
			}
			continue
		}
		lineas = append(lineas, linea)
		fmt.Fprintln(a.sal, "│ "+contexto.Enmascarar(linea, claves))
	}
	return strings.Join(lineas, "\n"), nil
}

func filaDePaso(p contexto.Paso, verOrdenes bool) plano.Fila {
	f := plano.Fila{Marca: plano.Ok, Clave: p.Clave, Valor: p.Valor, Origen: p.Origen}
	if p.Estado == contexto.PasoMal {
		codigo := p.Codigo
		if codigo == "" {
			codigo = "COMPROBACION_FALLA"
		}
		f.Error = &plano.Error{Codigo: codigo, Campos: [][2]string{{"comprobación", p.Clave}, {"reason", p.Razon}}}
	}
	if verOrdenes && p.Orden != "" {
		f.Ordenes = strings.Split(p.Orden, "\n")
	}
	return f
}

// proveedorQuePega es el primer proveedor con alguna clase que se conecta pegando.
func proveedorQuePega(provs []archivo.Proveedor) (archivo.Proveedor, bool) {
	for _, p := range provs {
		if _, ok := clasePegar(p, ""); ok {
			return p, true
		}
	}
	return archivo.Proveedor{}, false
}

// clasePegar es la clase con la que se conecta pegando: la del contexto si
// pega; si el contexto no tiene una clase propia, la primera que pega.
func clasePegar(p archivo.Proveedor, actual string) (string, bool) {
	if cl, ok := p.Contextos.Clases[actual]; ok {
		return actual, bool(cl.Pega)
	}
	if actual == contexto.ClaseSSO {
		return "", false
	}
	var nombres []string
	for n, cl := range p.Contextos.Clases {
		if cl.Pega {
			nombres = append(nombres, n)
		}
	}
	sort.Strings(nombres)
	if len(nombres) == 0 {
		return "", false
	}
	return nombres[0], true
}
