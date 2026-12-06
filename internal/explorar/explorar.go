// =============================================================================
// [FLOW] EXPLORAR
// Lo que hay en la cuenta, por tipo de recurso: cuántos y cuáles, uno con sus
// campos y listas, con qué está relacionado, y qué se le puede hacer
// (etiquetar, borrar). Cómo se lista y se ve cada tipo lo dicen los archivos
// de recursos/; aquí no hay nada de ninguna nube.
// =============================================================================

package explorar

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Explorador mira una cuenta en una región.
type Explorador struct {
	Nube     *archivo.Nube
	Lanzador orden.Lanzador
	Perfil   string
	Region   string
	Cuenta   string
	Mias     map[string]string // id → ejecución que lo creó
}

// TipoResumen es un tipo de recurso en la lista de tipos.
type TipoResumen struct {
	Nombre   string
	Titulo   string
	Plural   string
	Grupo    string
	Servicio string // quién contesta: «EC2»
	De       string // el servicio como lo enseña la consola: «VPC»
	QueEs    string // qué es este tipo de recurso
	Cuenta   int
	Resumen  string
	Err      string
}

// Elemento es un recurso en una lista.
type Elemento struct {
	ID       string
	Nombre   string
	Columnas []string
	Mia      string
	datos    any
}

// Lista son los recursos de un tipo.
type Lista struct {
	Tipo      string
	Columnas  []string
	Elementos []Elemento
	Orden     string
}

// Campo es un dato de un recurso.
type Campo struct {
	Titulo  string
	Valor   string
	Recurso string // si se puede saltar: el tipo; Valor es su id
}

// ListaCampos es una lista dentro de un recurso.
type ListaCampos struct {
	Titulo    string
	Elementos []string
}

// Relacion son los recursos de otro tipo relacionados con uno.
type Relacion struct {
	Titulo    string
	Recurso   string
	Elementos []Elemento
}

// Detalle es un recurso entero.
type Detalle struct {
	Tipo         string
	ID           string
	Nombre       string
	Mia          string
	Campos       []Campo
	Listas       []ListaCampos
	Relacionados []Relacion
	Enlace       string // la página de la consola
	Ordenes      []string
}

// Tipos lista cada tipo con su recuento, preguntando a la vez.
func (x *Explorador) Tipos(ctx context.Context) []TipoResumen {
	nombres := x.ordenados()
	ts := make([]TipoResumen, len(nombres))
	var wg sync.WaitGroup
	for i, n := range nombres {
		r := x.Nube.Recursos[n].Valor
		ts[i] = TipoResumen{Nombre: n, Titulo: r.Titulo, Plural: r.Plural, Grupo: r.Grupo, Servicio: r.Servicio, QueEs: r.QueEs}
		if s := x.Nube.ServicioDeRecurso(n); s != "" {
			ts[i].De = x.Nube.TitulosDeServicios([]string{s})[0]
		}
		if ts[i].Plural == "" {
			ts[i].Plural = r.Titulo
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			l, err := x.Lista(ctx, n, "")
			if err != nil {
				ts[i].Err = err.Error()
				return
			}
			ts[i].Cuenta = len(l.Elementos)
			ts[i].Resumen = resumen(l.Elementos)
		}()
	}
	wg.Wait()
	return ts
}

// ordenados son los tipos por grupo (en el orden del proveedor) y por su orden.
func (x *Explorador) ordenados() []string {
	grupos := x.Nube.Proveedor.Grupos
	pos := func(g string) int {
		for i, x := range grupos {
			if x == g {
				return i
			}
		}
		return len(grupos)
	}
	var ns []string
	for n := range x.Nube.Recursos {
		ns = append(ns, n)
	}
	sort.Slice(ns, func(i, j int) bool {
		a, b := x.Nube.Recursos[ns[i]].Valor, x.Nube.Recursos[ns[j]].Valor
		if pa, pb := pos(a.Grupo), pos(b.Grupo); pa != pb {
			return pa < pb
		}
		if a.Orden != b.Orden {
			return a.Orden < b.Orden
		}
		return ns[i] < ns[j]
	})
	return ns
}

func resumen(es []Elemento) string {
	if len(es) == 0 {
		return "ninguno"
	}
	mias := 0
	var nombres []string
	for _, e := range es {
		if e.Mia != "" {
			mias++
		}
		if len(nombres) < 2 {
			n := e.Nombre
			if n == "" {
				n = e.ID
			}
			nombres = append(nombres, n)
		}
	}
	s := strings.Join(nombres, " · ")
	if len(es) > 2 {
		s += " · …"
	}
	switch mias {
	case 0:
		return s
	case 1:
		return "1 mía · " + s
	}
	return fmt.Sprintf("%d mías · %s", mias, s)
}

// ejecutor lanza las órdenes con el perfil y la región del explorador.
func (x *Explorador) ejecutor() *orden.Ejecutor {
	return &orden.Ejecutor{Lanzador: x.Lanzador, Proveedor: x.Nube.Proveedor, Perfil: x.Perfil, Region: x.Region}
}

var seguro = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]*$`)

// poner cambia {id}, {region}… en una orden, citando lo que haga falta.
func (x *Explorador) poner(plantilla string, datos map[string]string) string {
	datos["region"], datos["cuenta"] = x.Region, x.Cuenta
	return regexp.MustCompile(`\{([a-z]+)\}`).ReplaceAllStringFunc(plantilla, func(m string) string {
		v, ok := datos[m[1:len(m)-1]]
		if !ok {
			return m
		}
		return v
	})
}

// lanzar lanza una orden y devuelve su JSON y la orden enseñada.
func (x *Explorador) lanzar(ctx context.Context, linea string) (any, string, error) {
	return x.lanzarEn(ctx, linea, "")
}

// lanzarEn es lanzar en una región fija (la de un tipo que solo vive en una).
func (x *Explorador) lanzarEn(ctx context.Context, linea, region string) (any, string, error) {
	e := x.ejecutor()
	o := orden.Orden{Titulo: "explorar", Linea: linea, Region: region}
	mostrada := linea
	if args, err := e.Preparar(o); err == nil {
		mostrada = orden.Mostrar(args, nil)
	}
	r, err := e.Lanzar(ctx, o)
	var f *orden.Fallo
	if errors.As(err, &f) {
		return nil, mostrada, errors.New(f.Error())
	}
	return r.JSON, mostrada, err
}

// Lista trae los recursos de un tipo; filtro se añade a su orden de lista.
func (x *Explorador) Lista(ctx context.Context, tipo, filtro string) (Lista, error) {
	e, ok := x.Nube.BuscarRecurso(tipo)
	if !ok {
		return Lista{}, fmt.Errorf("no hay ningún tipo de recurso «%s»", tipo)
	}
	r := e.Valor
	if filtro == "" && r.Lista.Desde != "" {
		return x.listaDesde(ctx, e.Nombre, r.Lista.Desde)
	}
	l := Lista{Tipo: e.Nombre, Columnas: r.Lista.Columnas.Claves}
	linea := x.poner(strings.TrimSpace(r.Lista.Orden+" "+filtro), map[string]string{})
	datos, mostrada, err := x.lanzarEn(ctx, linea, r.Lista.Region)
	l.Orden = mostrada
	if err != nil {
		return l, err
	}
	v, err := orden.Extraer(datos, r.Lista.Elementos)
	if err != nil {
		return l, err
	}
	items, _ := v.([]any)
	for _, it := range items {
		el := Elemento{datos: it}
		el.ID = texto(it, r.Lista.ID)
		el.Nombre = texto(it, r.Lista.Nombre)
		for _, c := range r.Lista.Columnas.Claves {
			el.Columnas = append(el.Columnas, texto(it, r.Lista.Columnas.Mapa[c]))
		}
		el.Mia = x.Mias[el.ID]
		l.Elementos = append(l.Elementos, el)
	}
	return l, nil
}

// listaDesde junta los recursos de un tipo que AWS solo lista dentro de otro
// (tareas por clúster, trabajos por cola): los de cada padre, con el filtro
// que el padre pone en su detalle.
func (x *Explorador) listaDesde(ctx context.Context, tipo, desde string) (Lista, error) {
	p, ok := x.Nube.BuscarRecurso(desde)
	if !ok {
		return Lista{}, fmt.Errorf("«%s» se lista desde «%s», que no es un tipo de recurso", tipo, desde)
	}
	filtro, ok := "", false
	for _, d := range p.Valor.Detalle {
		if d.Recurso == tipo {
			filtro, ok = d.Filtro, true
		}
	}
	if !ok {
		return Lista{}, fmt.Errorf("«%s» no tiene en su detalle cómo listar «%s»", desde, tipo)
	}
	padres, err := x.Lista(ctx, desde, "")
	todo := Lista{Tipo: tipo, Columnas: x.Nube.Recursos[tipo].Valor.Lista.Columnas.Claves, Orden: padres.Orden}
	if err != nil {
		return todo, err
	}
	for _, padre := range padres.Elementos {
		l, err := x.Lista(ctx, tipo, x.poner(filtro, map[string]string{"id": padre.ID}))
		todo.Orden += "\n" + l.Orden
		if err != nil {
			return todo, err
		}
		todo.Elementos = append(todo.Elementos, l.Elementos...)
	}
	return todo, nil
}

// texto saca un dato de un elemento con una expresión; vacío si no hay.
func texto(datos any, expresion string) string {
	if expresion == "" {
		return ""
	}
	v, err := orden.Extraer(datos, expresion)
	if err != nil || v == nil {
		return ""
	}
	return orden.Texto(v)
}

// Ver trae un recurso entero: sus campos, sus listas y lo relacionado.
func (x *Explorador) Ver(ctx context.Context, tipo, id string) (Detalle, error) {
	e, ok := x.Nube.BuscarRecurso(tipo)
	if !ok {
		return Detalle{}, fmt.Errorf("no hay ningún tipo de recurso «%s»", tipo)
	}
	r := e.Valor
	d := Detalle{Tipo: e.Nombre, ID: id, Mia: x.Mias[id]}
	var item any
	if r.Ver.Orden != "" {
		datos, mostrada, err := x.lanzar(ctx, x.poner(r.Ver.Orden, map[string]string{"id": id}))
		d.Ordenes = append(d.Ordenes, mostrada)
		if err != nil {
			return d, err
		}
		item = datos
		if r.Ver.Elemento != "" {
			item, _ = orden.Extraer(datos, r.Ver.Elemento)
		}
	} else {
		l, err := x.Lista(ctx, tipo, "")
		d.Ordenes = append(d.Ordenes, l.Orden)
		if err != nil {
			return d, err
		}
		for _, el := range l.Elementos {
			if el.ID == id {
				item = el.datos
			}
		}
	}
	if item == nil {
		return d, fmt.Errorf("no hay ningún %s «%s»", r.Titulo, id)
	}
	d.Nombre = texto(item, r.Lista.Nombre)
	for _, c := range r.Ver.Campos {
		d.Campos = append(d.Campos, Campo{Titulo: c.Titulo, Valor: texto(item, c.Valor), Recurso: c.Recurso})
	}
	for _, lc := range r.Ver.Listas {
		v, _ := orden.Extraer(item, lc.Elementos)
		lista := ListaCampos{Titulo: lc.Titulo}
		if es, ok := v.([]any); ok {
			for _, el := range es {
				lista.Elementos = append(lista.Elementos, texto(el, lc.Texto))
			}
		}
		d.Listas = append(d.Listas, lista)
	}
	for _, det := range r.Detalle {
		l, err := x.Lista(ctx, det.Recurso, x.poner(det.Filtro, map[string]string{"id": id}))
		d.Ordenes = append(d.Ordenes, l.Orden)
		if err != nil {
			continue
		}
		d.Relacionados = append(d.Relacionados, Relacion{Titulo: det.Titulo, Recurso: det.Recurso, Elementos: l.Elementos})
	}
	if r.Consola != "" {
		base := strings.ReplaceAll(x.Nube.Proveedor.Consola, "{region}", x.Region)
		d.Enlace = base + x.poner(r.Consola, map[string]string{"id": id, "nombre": d.Nombre})
	}
	return d, nil
}

// QuienLoUsa dice qué recursos relacionados tiene uno («subred
// cloud-publica»), para avisar antes de borrarlo.
func (x *Explorador) QuienLoUsa(ctx context.Context, tipo, id string) []string {
	d, err := x.Ver(ctx, tipo, id)
	if err != nil {
		return nil
	}
	var out []string
	for _, rel := range d.Relacionados {
		t := rel.Recurso
		if e, ok := x.Nube.BuscarRecurso(rel.Recurso); ok {
			t = e.Valor.Titulo
		}
		for _, el := range rel.Elementos {
			n := el.Nombre
			if n == "" {
				n = el.ID
			}
			out = append(out, t+" "+n)
		}
	}
	return out
}

// Borrar lanza las órdenes de borrado del tipo, en orden.
func (x *Explorador) Borrar(ctx context.Context, tipo, id string) error {
	e, ok := x.Nube.BuscarRecurso(tipo)
	if !ok {
		return fmt.Errorf("no hay ningún tipo de recurso «%s»", tipo)
	}
	if len(e.Valor.Borrar) == 0 {
		return fmt.Errorf("el tipo «%s» no dice cómo se borra", tipo)
	}
	for _, b := range e.Valor.Borrar {
		if _, _, err := x.lanzar(ctx, x.poner(b, map[string]string{"id": id})); err != nil {
			return err
		}
	}
	return nil
}

// Etiquetar pone una etiqueta a un recurso.
func (x *Explorador) Etiquetar(ctx context.Context, tipo, id, clave, valor string) error {
	return x.etiqueta(ctx, tipo, id, clave, valor, true)
}

// Desetiquetar quita una etiqueta.
func (x *Explorador) Desetiquetar(ctx context.Context, tipo, id, clave string) error {
	return x.etiqueta(ctx, tipo, id, clave, "", false)
}

func (x *Explorador) etiqueta(ctx context.Context, tipo, id, clave, valor string, poner bool) error {
	e, ok := x.Nube.BuscarRecurso(tipo)
	if !ok {
		return fmt.Errorf("no hay ningún tipo de recurso «%s»", tipo)
	}
	plantilla := e.Valor.Etiquetar
	if !poner {
		plantilla = e.Valor.Desetiquetar
	}
	if plantilla == "" {
		return fmt.Errorf("el tipo «%s» no dice cómo se etiqueta", tipo)
	}
	// MOTIVO -> La clave y el valor los escribe uno a mano: el argumento que
	// los lleva se cita entero para que un espacio no lo parta.
	args, err := orden.Partir(plantilla)
	if err != nil {
		return err
	}
	for i, a := range args {
		a = x.poner(a, map[string]string{"id": id, "clave": clave, "valor": valor})
		if !seguro.MatchString(a) {
			a = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
		args[i] = a
	}
	_, _, err = x.lanzar(ctx, strings.Join(args, " "))
	return err
}

// Mias son los ids de lo que crearon las ejecuciones que no se han limpiado:
// lo que guardó cada tramo, con el número de la ejecución.
func Mias(ejs []*ejecucion.Ejecucion) map[string]string {
	m := map[string]string{}
	var anotar func(v any, n string)
	anotar = func(v any, n string) {
		switch t := v.(type) {
		case string:
			if t != "" {
				m[t] = n
			}
		case []any:
			for _, x := range t {
				anotar(x, n)
			}
		}
	}
	for _, e := range ejs {
		if e.Estado == ejecucion.Limpiada {
			continue
		}
		for _, p := range e.Pasos {
			for _, tr := range p.Tramos {
				// MOTIVO -> Mío es lo que la ejecución creó y borrará al limpiar;
				// lo reutilizado o solo consultado (la vpc por defecto) no.
				if len(tr.Deshacer) == 0 {
					continue
				}
				anotar(tr.Resumen, e.Numero)
				for _, v := range tr.Guardados {
					anotar(v, e.Numero)
				}
			}
		}
	}
	return m
}
