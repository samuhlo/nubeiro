package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// contexto lista los contextos, cambia al que se diga o quita uno temporal.
//
//	nubeiro contexto
//	nubeiro contexto <nombre> [--real sí|no] [--temporal sí|no] [--region <región>]
//	nubeiro contexto quitar <nombre>
func (a *app) contexto(args []string) int {
	fs := flag.NewFlagSet("contexto", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	real := fs.String("real", "", "sí o no")
	temporal := fs.String("temporal", "", "sí o no")
	region := fs.String("region", "", "región del contexto")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	var esReal, esTemporal *archivo.SiNo
	for _, o := range []struct {
		nombre, dicho string
		a             **archivo.SiNo
	}{{"--real", *real, &esReal}, {"--temporal", *temporal, &esTemporal}} {
		if o.dicho == "" {
			continue
		}
		v, err := archivo.LeerSiNo(o.dicho)
		if err != nil {
			return a.fallo(2, "OPCION_NO_VALE", "opción", o.nombre, "reason", err.Error())
		}
		*o.a = &v
	}
	conCambios := esReal != nil || esTemporal != nil || *region != ""
	if len(sueltos) == 0 && conCambios {
		return a.fallo(2, "OPCION_NO_VALE", "opción", "--real/--temporal/--region", "reason", "di qué contexto: nubeiro contexto <nombre> …")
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

	if len(sueltos) == 0 {
		return a.listarContextos(ctx, provs, arch, cs)
	}

	// «quitar» con un nombre detrás es la orden; solo, sería un contexto que
	// se llamara así.
	if sueltos[0] == "quitar" && !conCambios {
		_, hay := arch.ElActual(cs, "quitar")
		switch {
		case len(sueltos) == 2:
			filas, err := a.quitarContexto(provs, arch, ruta, cs, sueltos[1])
			if err != nil {
				return a.informar(err)
			}
			fmt.Fprintln(a.sal, "nubeiro · contexto · quitar")
			plano.Escribir(a.sal, filas)
			return 0
		case !hay:
			return a.fallo(2, "FALTA_CONTEXTO", "reason", "di cuál: nubeiro contexto quitar <nombre>")
		}
	}

	nombre := sueltos[0]
	if err := arch.Elegir(cs, nombre); err != nil {
		return a.fallo(1, "CONTEXTO_NO_EXISTE", "contexto", nombre, "reason", err.Error()+"; mira «nubeiro contexto»")
	}
	if conCambios {
		arch.Cambiar(cs, nombre, func(g *contexto.Guardado) {
			if esReal != nil {
				g.Real = *esReal
			}
			if esTemporal != nil {
				g.Temporal = esTemporal
			}
			if *region != "" {
				g.Region = *region
			}
		})
	}
	if err := arch.Escribir(ruta); err != nil {
		return a.fallo(1, "CONTEXTOS_ROTOS", "reason", err.Error())
	}
	elegido, _ := arch.ElActual(cs, "")
	if g, ok := arch.Contextos[nombre]; ok {
		elegido.Guardado = g
		if g.Temporal != nil {
			elegido.EsTemporal = bool(*g.Temporal)
		}
	}
	fmt.Fprintln(a.sal, "nubeiro · contexto · "+resumen(elegido, true))
	return 0
}

// listarContextos pinta un contexto por línea, con su sesión mirada a la vez.
func (a *app) listarContextos(ctx context.Context, provs []archivo.Proveedor, arch contexto.Archivo, cs []contexto.Contexto) int {
	actual, _ := arch.ElActual(cs, "")
	sesiones := make([]contexto.Sesion, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		p, err := proveedor(provs, c.Proveedor)
		if err != nil {
			sesiones[i] = contexto.Sesion{Motivo: err.Error()}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			sesiones[i] = contexto.MirarSesion(ctx, a.lanzador, p, c, a.ahora())
		}()
	}
	wg.Wait()

	fmt.Fprintln(a.sal, "nubeiro · contexto")
	// Los fijos y, aparte, los temporales (los labs): cada grupo con su rótulo.
	var filas [][]string
	for _, grupo := range []struct {
		rotulo   string
		temporal bool
	}{{"fijos", false}, {"temporales", true}} {
		rotulado := false
		for i, c := range cs {
			if c.EsTemporal != grupo.temporal {
				continue
			}
			if !rotulado {
				filas, rotulado = append(filas, []string{grupo.rotulo}), true
			}
			marca := ""
			if c.Nombre == actual.Nombre {
				marca = "▸"
			}
			estado := sesiones[i].Texto()
			if c.SinPerfil {
				estado = "el perfil «" + c.Perfil + "» ya no existe"
			}
			filas = append(filas, []string{marca, c.Nombre, resumen(c, false), estado, "[" + c.Origen + "]"})
		}
	}
	plano.Tabla(a.sal, filas)
	return 0
}

// quitarContexto quita un contexto temporal: borra su perfil del programa de
// la nube, que es donde están sus credenciales, y lo olvida. En la cuenta no
// se borra nada: lo que siga montado se dice. Devuelve las filas de lo hecho,
// para el modo plano y para la pantalla.
func (a *app) quitarContexto(provs []archivo.Proveedor, arch contexto.Archivo, ruta string, cs []contexto.Contexto, nombre string) ([]plano.Fila, error) {
	c, ok := arch.ElActual(cs, nombre)
	if !ok {
		return nil, &errorOrden{1, "CONTEXTO_NO_EXISTE", []string{"contexto", nombre, "reason", "no hay ningún contexto «" + nombre + "»; mira «nubeiro contexto»"}}
	}
	p, err := proveedor(provs, c.Proveedor)
	if err != nil {
		return nil, &errorOrden{1, "SIN_PROVEEDOR", []string{"reason", err.Error()}}
	}
	switch {
	case bool(p.Contextos.Clases[c.Clase].Emulador):
		return nil, &errorOrden{1, "CONTEXTO_FIJO", []string{"contexto", nombre, "reason", "es el emulador y no se quita: se para con nubeiro emulador parar"}}
	case !c.EsTemporal && !c.SinPerfil:
		return nil, &errorOrden{1, "CONTEXTO_FIJO", []string{"contexto", nombre, "reason", "es fijo (" + c.Clase + ") y no se quita; si es de usar y tirar, dilo antes: nubeiro contexto " + nombre + " --temporal sí"}}
	}
	eraActual, _ := arch.ElActual(cs, "")

	// El perfil se queda si lo usa otro contexto guardado.
	perfil := plano.Fila{Marca: plano.Nada, Clave: "perfil", Valor: c.Perfil + " · no estaba en " + p.Contextos.Donde}
	deOtro := ""
	for otro, g := range arch.Contextos {
		if otro != nombre && g.Proveedor == c.Proveedor && g.Perfil == c.Perfil {
			deOtro = otro
		}
	}
	if deOtro != "" {
		perfil.Valor = c.Perfil + " · se queda: lo usa «" + deOtro + "»"
	} else {
		entorno := a.entorno
		if entorno == nil {
			entorno = func(string) string { return "" }
		}
		tocados, err := contexto.QuitarPerfil(p.Contextos.Quitar, c.Perfil, a.home, entorno)
		if err != nil {
			return nil, &errorOrden{1, "PERFIL_NO_SE_BORRA", []string{"perfil", c.Perfil, "reason", err.Error()}}
		}
		if len(tocados) > 0 {
			perfil = plano.Fila{Marca: plano.Ok, Clave: "perfil", Valor: c.Perfil + " · borrado", Origen: strings.Join(tocados, ", ")}
		}
	}
	arch.Quitar(nombre)
	if err := arch.Escribir(ruta); err != nil {
		return nil, &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}

	filas := []plano.Fila{perfil, {Marca: plano.Ok, Clave: "contexto", Valor: nombre + " · quitado", Origen: "contextos"}}
	if sin := a.sinLimpiarEn(nombre); len(sin) > 0 {
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "sin limpiar", Valor: strings.Join(sin, ", ") + ": lo que crearon sigue en la cuenta"})
	}
	if eraActual.Nombre == nombre {
		ahora := "ninguno: conecta uno con nubeiro conectar <nombre>"
		for _, otro := range cs {
			if otro.Nombre != nombre {
				ahora = resumen(otro, true) + ": elige otro con nubeiro contexto <nombre>"
				break
			}
		}
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "ahora", Valor: ahora})
	}
	return filas, nil
}

// sinLimpiarEn son las ejecuciones lanzadas en ese contexto que dejaron algo
// montado: las que no están limpiadas ni sin empezar.
func (a *app) sinLimpiarEn(nombre string) []string {
	ejs, err := ejecucion.Ejecuciones(a.rutas.Ejecuciones)
	if err != nil {
		return nil
	}
	var sin []string
	for _, e := range ejs {
		if e.Contexto == nombre && e.Estado != ejecucion.Limpiada && e.Estado != ejecucion.SinEmpezar {
			sin = append(sin, e.Numero)
		}
	}
	slices.Sort(sin)
	return sin
}

// resumen es «clase · región · real»; con nombre, empieza por el nombre.
func resumen(c contexto.Contexto, conNombre bool) string {
	partes := []string{c.Clase, c.Region}
	if conNombre {
		partes = []string{c.Nombre, c.Region}
	}
	if c.Real {
		partes = append(partes, "real")
	}
	if conNombre && c.EsTemporal {
		partes = append(partes, "temporal")
	}
	return strings.Join(partes, " · ")
}

func proveedor(provs []archivo.Proveedor, nombre string) (archivo.Proveedor, error) {
	for _, p := range provs {
		if p.Proveedor == nombre {
			return p, nil
		}
	}
	return archivo.Proveedor{}, errors.New("no hay proveedor «" + nombre + "»")
}
