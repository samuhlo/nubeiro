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
	"nubeiro/internal/hogar"
	"nubeiro/internal/orden"
	"nubeiro/internal/plano"
)

// conectar conecta un contexto (el actual si no se dice): pegando las
// credenciales o iniciando la sesión, según su clase, y lo comprueba.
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
	nombre := ""
	if len(sueltos) > 0 {
		nombre = sueltos[0]
	}
	e, codigo := a.entornoConexion(nombre)
	if codigo != 0 {
		return codigo
	}
	if *region != "" {
		e.c.Region, e.c.RegionOrigen = *region, "tú"
	}
	conectado, hayMal, codigo := a.conectarContexto(context.Background(), e, *verOrdenes)
	switch {
	case codigo != 0:
		return codigo
	case !conectado || hayMal:
		return 1
	}
	return 0
}

// reconectador devuelve lo que el ejecutor llama cuando una orden falla por
// sesión caducada: conecta otra vez el contexto y dice si se puede repetir.
// Pegar necesita una terminal; sin ella, dice cómo seguir y no repite.
func (a *app) reconectador(nombre string) (func(context.Context, *orden.Fallo) bool, error) {
	return func(ctx context.Context, f *orden.Fallo) bool {
		e, codigo := a.entornoConexion(nombre)
		if codigo != 0 {
			return false
		}
		inicia := e.p.Contextos.Clases[e.c.Clase].Inicia != ""
		como := "pega las credenciales otra vez"
		if inicia {
			como = "inicia la sesión otra vez"
		}
		if !inicia && a.leerOculto == nil {
			fmt.Fprintf(a.sal, "[..]   sesión   %s en «%s» · conéctate con «nubeiro conectar %s» y sigue\n", f.Claro, nombre, nombre)
			return false
		}
		fmt.Fprintf(a.sal, "[..]   sesión   %s en «%s» · %s\n", f.Claro, nombre, como)
		conectado, _, _ := a.conectarContexto(ctx, e, false)
		return conectado
	}, nil
}

// entornoConexion es lo que hace falta para conectar un contexto.
type entornoConexion struct {
	h    *hogar.Hogar
	p    archivo.Proveedor
	c    contexto.Contexto
	arch contexto.Archivo
	ruta string
}

// entornoConexion busca el contexto por nombre (vacío: el actual). Un nombre
// que no existe es un contexto nuevo sobre un perfil con ese nombre, del
// primer proveedor que sabe conectar pegando.
func (a *app) entornoConexion(nombre string) (entornoConexion, int) {
	var e entornoConexion
	h, err := a.hogar()
	if err != nil {
		return e, a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	provs, err := a.proveedores()
	if err != nil {
		return e, a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
	e.h, e.ruta = h, h.Rutas.ArchivoContextos()
	if e.arch, err = contexto.LeerArchivo(e.ruta); err != nil {
		return e, a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	cs, err := contexto.Listar(context.Background(), a.lanzador, provs, e.arch, h.Perfil.Region)
	if err != nil {
		return e, a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}

	var ok bool
	switch {
	case nombre == "":
		if e.c, ok = e.arch.ElActual(cs, ""); !ok {
			return e, a.fallo(1, "SIN_CONTEXTO", "reason", "no hay contextos; di uno: nubeiro conectar <nombre>")
		}
	default:
		if e.c, ok = e.arch.ElActual(cs, nombre); !ok {
			p, ok := proveedorQuePega(provs)
			if !ok {
				return e, a.fallo(1, "SIN_PROVEEDOR", "reason", "ningún proveedor sabe conectar pegando credenciales")
			}
			e.c = contexto.Contexto{
				Nombre:       nombre,
				Guardado:     contexto.Guardado{Proveedor: p.Proveedor, Perfil: nombre, Region: h.Perfil.Region},
				Origen:       p.Contextos.Donde,
				RegionOrigen: "perfil",
			}
		}
	}
	if e.p, err = proveedor(provs, e.c.Proveedor); err != nil {
		return e, a.fallo(1, "SIN_PROVEEDOR", "reason", err.Error())
	}
	return e, 0
}

// conectarContexto conecta según la clase, pinta el resultado y guarda el
// contexto si quedó conectado.
func (a *app) conectarContexto(ctx context.Context, e entornoConexion, verOrdenes bool) (conectado, hayMal bool, codigo int) {
	var (
		pasos []contexto.Paso
		g     contexto.Guardado
	)
	if inicia := e.p.Contextos.Clases[e.c.Clase].Inicia; inicia != "" {
		fmt.Fprintf(a.sal, "nubeiro · conectar · %s · %s\n", e.c.Nombre, e.c.Clase)
		pasos, g = contexto.IniciarSesion(ctx, a.lanzador, e.p, e.c, e.c.Clase, e.c.RegionOrigen, a.ahora())
	} else {
		clase, ok := clasePegar(e.p, e.c.Clase)
		if !ok {
			return false, false, a.fallo(1, "NO_SE_CONECTA", "contexto", e.c.Nombre,
				"reason", "la clase «"+e.c.Clase+"» no se conecta pegando ni iniciando sesión")
		}
		cfg := e.p.Contextos.Conectar
		fmt.Fprintf(a.sal, "nubeiro · conectar · %s · %s\n", e.c.Nombre, clase)
		if como := e.p.Contextos.Clases[clase].Como; como != "" {
			fmt.Fprintln(a.sal, como)
		}
		texto, err := a.leerPegado(cfg.Claves)
		if err != nil {
			return false, false, a.fallo(1, "PEGADO_ILEGIBLE", "reason", err.Error())
		}
		pegado, err := contexto.LeerPegado(texto, cfg.Claves)
		if err != nil {
			return false, false, a.fallo(1, "PEGADO_INCOMPLETO", "reason", err.Error())
		}
		pasos, g = contexto.Conectar(ctx, a.lanzador, e.p, e.c, clase, pegado, e.c.RegionOrigen, a.ahora())
	}

	filas := make([]plano.Fila, len(pasos))
	for i, paso := range pasos {
		filas[i] = filaDePaso(paso, verOrdenes)
		hayMal = hayMal || paso.Estado == contexto.PasoMal
	}
	plano.Escribir(a.sal, filas)

	if g.Conectado.IsZero() {
		return false, hayMal, 0
	}
	if e.arch.Contextos == nil {
		e.arch.Contextos = map[string]contexto.Guardado{}
	}
	e.arch.Contextos[e.c.Nombre] = g
	e.arch.Actual = e.c.Nombre
	if err := e.arch.Escribir(e.ruta); err != nil {
		return true, hayMal, a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	return true, hayMal, 0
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
