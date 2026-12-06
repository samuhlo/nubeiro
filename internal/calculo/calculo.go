// =============================================================================
// [CORE] CÁLCULO
// Cantidad × precio por tramos, sobre una tarifa en archivo. No hay fórmulas:
// cada línea es un concepto con su cantidad en GB; los tramos se gastan en
// orden; los «de la cuenta» se comparten entre todas las líneas (o entre las
// de cada grupo, si cada grupo es como una cuenta). Los escenarios son
// alternativas: cada uno se calcula aparte y nunca se suman entre sí.
// =============================================================================

package calculo

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// Linea es una cantidad de un concepto de la tarifa, ya resuelta para un
// escenario.
type Linea struct {
	Grupo    string
	Region   string
	Concepto string
	GB       float64
	Cantidad string // como se escribió («5 TB»), para enseñarla
}

// Celda es lo que cuesta una fila en un escenario, con sus cuentas.
type Celda struct {
	Coste   float64
	Cuentas []string // «5 TB = 5.120 GB», «5.120 × 0,023 = 117,76»
}

// Fila es un concepto de un grupo, con una celda por escenario.
type Fila struct {
	Concepto string // sin el escenario: «almacenamiento»
	GB       float64
	Cantidad string
	Celdas   map[string]Celda
}

// Grupo es un bucket (o lo que agrupe la receta).
type Grupo struct {
	Nombre  string
	Region  string
	Filas   []Fila
	Totales map[string]float64
}

// Resultado es la tabla entera.
type Resultado struct {
	Tarifa     string
	Moneda     string
	Fecha      string
	Escenarios []string
	Grupos     []Grupo
	Notas      []string
}

// Total da el total de un grupo en un escenario.
func (r Resultado) Total(grupo, escenario string) (float64, bool) {
	for _, g := range r.Grupos {
		if g.Nombre == grupo {
			v, ok := g.Totales[escenario]
			return v, ok
		}
	}
	return 0, false
}

// gasto es lo que llevan gastado los tramos de un concepto «de la cuenta».
type gasto struct {
	gb      float64
	primero string // el grupo que gastó el primer tramo
}

// Calcular hace la tabla. lineas da, por escenario, sus líneas en orden;
// porGrupo hace que cada grupo gaste sus propios tramos de la cuenta.
func Calcular(t archivo.Tarifa, escenarios []string, lineas map[string][]Linea, porGrupo bool) (Resultado, error) {
	r := Resultado{Tarifa: t.Nombre, Moneda: t.Moneda, Fecha: t.Fecha, Escenarios: escenarios}
	indice := map[string]int{}
	notas := map[string]bool{}
	for _, esc := range escenarios {
		gastos := map[string]*gasto{}
		for _, l := range lineas[esc] {
			if len(t.Regiones) > 0 && !slices.Contains(t.Regiones, l.Region) {
				return r, fmt.Errorf("la tarifa «%s» no tiene precios de %s (tiene %s)", t.Nombre, l.Region, strings.Join(t.Regiones, ", "))
			}
			c, ok := t.Conceptos[l.Concepto]
			if !ok {
				return r, fmt.Errorf("la tarifa «%s» no tiene el concepto «%s»", t.Nombre, l.Concepto)
			}
			gi, ok := indice[l.Grupo]
			if !ok {
				gi = len(r.Grupos)
				indice[l.Grupo] = gi
				r.Grupos = append(r.Grupos, Grupo{Nombre: l.Grupo, Region: l.Region, Totales: map[string]float64{}})
			}
			g := &r.Grupos[gi]

			var ya *gasto
			if c.DeLaCuenta {
				clave := l.Concepto
				if porGrupo {
					clave += "|" + l.Grupo
				}
				if gastos[clave] == nil {
					gastos[clave] = &gasto{}
				}
				ya = gastos[clave]
			}
			celda, err := costar(l, c, ya)
			if err != nil {
				return r, err
			}
			if ya != nil && len(c.Tramos) > 0 && c.Tramos[0].Precio == 0 {
				if ya.primero == "" {
					ya.primero = l.Grupo
				}
				if !porGrupo {
					nota := fmt.Sprintf("los %s gb gratis de %s son de la cuenta: se gastaron en %s", numero(c.Tramos[0].GB, 0), base(l.Concepto), ya.primero)
					if !notas[nota] {
						notas[nota] = true
						r.Notas = append(r.Notas, nota)
					}
				}
			}

			nombre := base(l.Concepto)
			fi := -1
			for i, f := range g.Filas {
				if f.Concepto == nombre {
					fi = i
				}
			}
			if fi < 0 {
				cantidad := l.Cantidad
				if cantidad == "" {
					cantidad = numero(l.GB, 0) + " GB"
				}
				g.Filas = append(g.Filas, Fila{Concepto: nombre, GB: l.GB, Cantidad: cantidad, Celdas: map[string]Celda{}})
				fi = len(g.Filas) - 1
			}
			g.Filas[fi].Celdas[esc] = celda
			g.Totales[esc] = redondear(g.Totales[esc] + celda.Coste)
		}
	}
	return r, nil
}

// costar calcula una línea: con precio fijo, o gastando los tramos en orden
// desde lo que ya se haya gastado (si son de la cuenta).
func costar(l Linea, c archivo.Concepto, ya *gasto) (Celda, error) {
	var cel Celda
	if l.Cantidad != "" && !strings.HasSuffix(strings.ToUpper(l.Cantidad), " GB") {
		cel.Cuentas = append(cel.Cuentas, l.Cantidad+" = "+numero(l.GB, 0)+" GB")
	}
	if c.Precio != nil {
		cel.Coste = redondear(l.GB * *c.Precio)
		cel.Cuentas = append(cel.Cuentas, fmt.Sprintf("%s × %s = %s", numero(l.GB, 0), precio(*c.Precio), numero(cel.Coste, 2)))
		return cel, nil
	}
	empezado := 0.0
	if ya != nil {
		empezado = ya.gb
	}
	falta := l.GB
	inicio := 0.0
	for _, tr := range c.Tramos {
		fin := inicio + tr.GB
		if tr.GB == 0 {
			fin = math.Inf(1) // el último tramo, sin límite
		}
		desde := math.Max(empezado, inicio)
		if desde < fin && falta > 0 {
			cabe := math.Min(fin-desde, falta)
			coste := redondear(cabe * tr.Precio)
			cel.Coste = redondear(cel.Coste + coste)
			cuenta := fmt.Sprintf("%s × %s = %s", numero(cabe, 0), precio(tr.Precio), numero(coste, 2))
			if ya != nil && tr.Precio == 0 {
				cuenta += " (franquicia de la cuenta)"
			}
			cel.Cuentas = append(cel.Cuentas, cuenta)
			falta -= cabe
			empezado += cabe
		}
		inicio = fin
	}
	if falta > 0.0000001 {
		return cel, fmt.Errorf("%s: %s GB se salen de los tramos de la tarifa (llegan a %s GB); nubeiro no inventa el precio", l.Concepto, numero(l.GB, 0), numero(inicio, 0))
	}
	if ya != nil {
		ya.gb = empezado
	}
	return cel, nil
}

// base es el concepto sin el escenario: «almacenamiento.standard» → «almacenamiento».
func base(concepto string) string {
	b, _, _ := strings.Cut(concepto, ".")
	return b
}

func redondear(v float64) float64 { return math.Round(v*100) / 100 }

// numero escribe un número a la española: «5.120», «117,76».
func numero(v float64, decimales int) string {
	s := strconv.FormatFloat(v, 'f', decimales, 64)
	entero, dec, _ := strings.Cut(s, ".")
	neg := strings.HasPrefix(entero, "-")
	entero = strings.TrimPrefix(entero, "-")
	var b strings.Builder
	for i, c := range entero {
		if i > 0 && (len(entero)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	out := b.String()
	if dec != "" {
		out += "," + dec
	}
	if neg {
		out = "-" + out
	}
	return out
}

// precio escribe un precio unitario sin ceros de más: «0,023», «0,09», «0».
func precio(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	return strings.Replace(s, ".", ",", 1)
}

// Dinero escribe un importe con dos decimales y la moneda: «1.039,36 $».
func Dinero(v float64, moneda string) string {
	simbolo := map[string]string{"USD": "$", "EUR": "€"}[moneda]
	if simbolo == "" {
		simbolo = moneda
	}
	return numero(v, 2) + " " + simbolo
}

// Numero escribe un número a la española con los decimales que se digan.
func Numero(v float64, decimales int) string { return numero(v, decimales) }
