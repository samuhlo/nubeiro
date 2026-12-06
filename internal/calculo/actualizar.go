package calculo

// =============================================================================
// [FLOW] ACTUALIZAR TARIFAS
// Pide a la nube los precios de cada concepto que dice «pide», con la orden
// y las expresiones de «actualiza» de la tarifa, y dice qué cambia. No
// escribe nada: lo nuevo se escribe con archivo.EscribirTarifa cuando se
// confirma. Lo propio de cada nube está en la tarifa; aquí no hay nada de
// ninguna.
// =============================================================================

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// EstadoCambio es lo que pasa con un concepto al actualizar.
type EstadoCambio int

const (
	Igual   EstadoCambio = iota // la nube da los mismos precios
	Cambia                      // la nube da otros
	SeQueda                     // no se pide a la nube
	Falla                       // no se pudo saber: se queda como está
)

// Cambio es un concepto antes y después de preguntar.
type Cambio struct {
	Concepto string
	Estado   EstadoCambio
	Antes    string
	Despues  string
	Razon    string // por qué falla
}

// Actualizacion es lo que contestó la nube.
type Actualizacion struct {
	// Conceptos son los que se pidieron bien, ya con sus precios nuevos y lo
	// demás del concepto como estaba.
	Conceptos map[string]archivo.Concepto
	Cambios   []Cambio
	Ordenes   []string // lo lanzado, como se escribiría en la terminal
}

// HayCambios dice si algo cambia.
func (a Actualizacion) HayCambios() bool {
	for _, c := range a.Cambios {
		if c.Estado == Cambia {
			return true
		}
	}
	return false
}

// Actualizar pregunta los precios de la tarifa en cada una de sus regiones.
// Un concepto que no da los mismos tramos en todas, o cuyos filtros no dan un
// solo producto, falla y se queda como está.
func Actualizar(ctx context.Context, e *orden.Ejecutor, t archivo.Tarifa) (Actualizacion, error) {
	a := Actualizacion{Conceptos: map[string]archivo.Concepto{}}
	if t.Actualiza == nil {
		return a, fmt.Errorf("la tarifa «%s» no dice cómo se actualiza («actualiza»)", t.Nombre)
	}
	if len(t.Regiones) == 0 {
		return a, fmt.Errorf("la tarifa «%s» no dice de qué regiones es", t.Nombre)
	}
	nombres := make([]string, 0, len(t.Conceptos))
	for k := range t.Conceptos {
		nombres = append(nombres, k)
	}
	sort.Strings(nombres)

	for _, nombre := range nombres {
		viejo := t.Conceptos[nombre]
		c := Cambio{Concepto: nombre, Antes: Describir(viejo)}
		if viejo.Pide == nil {
			c.Estado, c.Despues = SeQueda, c.Antes
			a.Cambios = append(a.Cambios, c)
			continue
		}
		tramos, err := pedirEnTodas(ctx, e, t, viejo.Pide, &a.Ordenes)
		if err != nil {
			c.Estado, c.Razon = Falla, err.Error()
			a.Cambios = append(a.Cambios, c)
			continue
		}
		nuevo := viejo
		nuevo.Precio, nuevo.Tramos = nil, append(append([]archivo.Tramo{}, viejo.Pide.Antes...), tramos...)
		if len(nuevo.Tramos) == 1 && nuevo.Tramos[0].GB == 0 {
			p := nuevo.Tramos[0].Precio
			nuevo.Precio, nuevo.Tramos = &p, nil
		}
		c.Despues = Describir(nuevo)
		c.Estado = Cambia
		if c.Despues == c.Antes {
			c.Estado = Igual
		}
		a.Conceptos[nombre] = nuevo
		a.Cambios = append(a.Cambios, c)
	}
	return a, nil
}

// pedirEnTodas pide un concepto en cada región y exige que todas den lo mismo:
// la tarifa tiene un precio para todas sus regiones.
func pedirEnTodas(ctx context.Context, e *orden.Ejecutor, t archivo.Tarifa, p *archivo.Pide, ordenes *[]string) ([]archivo.Tramo, error) {
	var primero []archivo.Tramo
	for i, region := range t.Regiones {
		tramos, err := pedir(ctx, e, *t.Actualiza, p, region, ordenes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", region, err)
		}
		if i == 0 {
			primero = tramos
			continue
		}
		if Describir(archivo.Concepto{Tramos: tramos}) != Describir(archivo.Concepto{Tramos: primero}) {
			return nil, fmt.Errorf("%s y %s no cuestan igual (%s · %s); la tarifa tiene un precio para todas sus regiones",
				t.Regiones[0], region, Describir(archivo.Concepto{Tramos: primero}), Describir(archivo.Concepto{Tramos: tramos}))
		}
	}
	return primero, nil
}

// pedir lanza la orden de un concepto en una región y lee sus tramos.
func pedir(ctx context.Context, e *orden.Ejecutor, act archivo.Actualiza, p *archivo.Pide, region string, ordenes *[]string) ([]archivo.Tramo, error) {
	r := strings.NewReplacer("{servicio}", p.Servicio, "{region}", region)
	base := r.Replace(act.Orden)
	args, err := orden.Partir(base)
	if err != nil {
		return nil, fmt.Errorf("la orden «%s» está mal escrita: %w", base, err)
	}
	for _, f := range p.Filtros {
		args = append(args, r.Replace(f))
	}
	linea := orden.Mostrar(args, nil)
	if preparados, err := e.Preparar(orden.Orden{Linea: linea, Region: act.Region}); err == nil {
		*ordenes = append(*ordenes, orden.Mostrar(preparados, nil))
	}
	res, err := e.Lanzar(ctx, orden.Orden{Titulo: "actualizar tarifa", Linea: linea, Region: act.Region})
	if err != nil {
		return nil, err
	}
	productos, err := abrirProductos(res.JSON, act.Productos)
	if err != nil {
		return nil, err
	}
	switch len(productos) {
	case 0:
		return nil, fmt.Errorf("los filtros no dan ningún producto")
	case 1:
	default:
		return nil, fmt.Errorf("los filtros dan %d productos y tienen que dar uno: falta un filtro", len(productos))
	}
	return leerTramos(productos[0], act)
}

// abrirProductos saca la lista de productos; un producto que es un texto con
// JSON dentro (como lo da la API de precios de AWS) se abre.
func abrirProductos(datos any, expresion string) ([]any, error) {
	v, err := orden.Extraer(datos, expresion)
	if err != nil {
		return nil, err
	}
	lista, _ := v.([]any)
	out := make([]any, 0, len(lista))
	for _, p := range lista {
		if s, ok := p.(string); ok {
			var abierto any
			if err := json.Unmarshal([]byte(s), &abierto); err != nil {
				return nil, fmt.Errorf("un producto no es JSON: %w", err)
			}
			p = abierto
		}
		out = append(out, p)
	}
	return out, nil
}

// leerTramos pasa los tramos de un producto a tramos de la tarifa: en orden,
// seguidos, y el último sin límite si acaba en «Inf».
func leerTramos(producto any, act archivo.Actualiza) ([]archivo.Tramo, error) {
	v, err := orden.Extraer(producto, act.Tramos)
	if err != nil {
		return nil, err
	}
	lista, _ := v.([]any)
	if len(lista) == 0 {
		return nil, fmt.Errorf("el producto no tiene tramos en «%s»", act.Tramos)
	}
	type dim struct{ desde, hasta, precio float64 }
	dims := make([]dim, 0, len(lista))
	for _, d := range lista {
		var x [3]float64
		for i, expr := range []string{act.Desde, act.Hasta, act.Precio} {
			campo, err := orden.Extraer(d, expr)
			if err != nil {
				return nil, err
			}
			if x[i], err = numeroDe(orden.Texto(campo)); err != nil {
				return nil, fmt.Errorf("«%s»: %w", expr, err)
			}
		}
		dims = append(dims, dim{x[0], x[1], x[2]})
	}
	sort.Slice(dims, func(i, j int) bool { return dims[i].desde < dims[j].desde })
	tramos := make([]archivo.Tramo, 0, len(dims))
	for i, d := range dims {
		if i > 0 && d.desde != dims[i-1].hasta {
			return nil, fmt.Errorf("los tramos no van seguidos: uno acaba en %s GB y el siguiente empieza en %s", numero(dims[i-1].hasta, 0), numero(d.desde, 0))
		}
		gb := d.hasta - d.desde
		if math.IsInf(d.hasta, 1) {
			if i < len(dims)-1 {
				return nil, fmt.Errorf("un tramo sin límite no es el último")
			}
			gb = 0
		}
		tramos = append(tramos, archivo.Tramo{GB: gb, Precio: d.precio})
	}
	return tramos, nil
}

func numeroDe(s string) (float64, error) {
	if s == "Inf" {
		return math.Inf(1), nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("«%s» no es un número", s)
	}
	return v, nil
}

// Describir escribe los precios de un concepto en una línea:
// «0,0125» o «100 GB a 0 · 10.240 GB a 0,09 · el resto a 0,085».
func Describir(c archivo.Concepto) string {
	if c.Precio != nil {
		return precio(*c.Precio)
	}
	partes := make([]string, len(c.Tramos))
	for i, tr := range c.Tramos {
		if tr.GB == 0 {
			partes[i] = "el resto a " + precio(tr.Precio)
		} else {
			partes[i] = numero(tr.GB, 0) + " GB a " + precio(tr.Precio)
		}
	}
	return strings.Join(partes, " · ")
}
