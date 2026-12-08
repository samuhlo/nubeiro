// =============================================================================
// [CORE] VALORES
// El formulario de una receta: cada valor con su dato y su origen. Los que no
// has tocado se calculan de su plantilla (defecto, variante, patrón, perfil) y
// se recalculan cuando cambia algo de lo que dependen; los tuyos y los
// detectados se quedan como están.
// =============================================================================

package valores

import (
	"fmt"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
)

// Origen de un valor, tal como se enseña entre corchetes.
type Origen string

const (
	Perfil    Origen = "perfil"
	Receta    Origen = "receta"
	Variante  Origen = "variante"
	Patron    Origen = "patrón"
	Detectado Origen = "detectado"
	Tu        Origen = "tú"
	// Encargo: lo último que el encargo abierto creó del tipo que se pide.
	Encargo Origen = "encargo"
)

// Valor es un valor del formulario.
type Valor struct {
	Nombre    string
	Def       archivo.Valor
	Plantilla archivo.Dato // de dónde sale el dato
	Dato      archivo.Dato // ya calculado
	Origen    Origen
	fijo      bool // tuyo o detectado: no se recalcula
}

// Texto es el dato para enseñarlo; una lista va separada por comas.
func (v *Valor) Texto() string {
	if v.Dato.EsLista {
		return strings.Join(v.Dato.Lista, ", ")
	}
	return v.Dato.Texto
}

// Titulo es el título del valor, o su nombre si no tiene.
func (v *Valor) Titulo() string {
	if v.Def.Titulo != "" {
		return v.Def.Titulo
	}
	return v.Nombre
}

// Formulario son los valores de una receta o pieza.
type Formulario struct {
	Variante string
	cab      *archivo.Cabecera
	perfil   hogar.Perfil
	prov     archivo.Proveedor
	orden    []*Valor
	por      map[string]*Valor
	cuenta   string
	region   string
	mirando  map[string]bool // los «cuando» que se están mirando, para no entrar en bucle
}

// Nuevo monta el formulario con los valores por defecto.
func Nuevo(cab *archivo.Cabecera, perfil hogar.Perfil, prov archivo.Proveedor) (*Formulario, error) {
	f := &Formulario{cab: cab, perfil: perfil, prov: prov, por: map[string]*Valor{}}
	for _, k := range cab.Valores.Claves {
		def := cab.Valores.Mapa[k]
		v := &Valor{Nombre: k, Def: def}
		f.porDefecto(v)
		f.orden = append(f.orden, v)
		f.por[k] = v
	}
	if err := f.recalcular(); err != nil {
		return nil, err
	}
	return f, nil
}

// Perfil es el perfil con el que se montó el formulario.
func (f *Formulario) Perfil() hogar.Perfil { return f.perfil }

// Poner fija un valor con el origen que se diga, si vale para su tipo (por
// ejemplo, lo que un paso le da a una pieza).
func (f *Formulario) Poner(nombre, texto string, origen Origen) error {
	v := f.por[nombre]
	if v == nil {
		return fmt.Errorf("no hay ningún valor «%s»", nombre)
	}
	dato, err := leer(v, texto, f.prov)
	if err != nil {
		return err
	}
	v.Plantilla, v.Dato, v.Origen, v.fijo = dato, dato, origen, true
	return f.recalcular()
}

// Valores devuelve los valores en el orden de la receta.
func (f *Formulario) Valores() []*Valor { return f.orden }

// Valor devuelve un valor por nombre, o nil.
func (f *Formulario) Valor(nombre string) *Valor { return f.por[nombre] }

// Texto es el dato de un valor como texto; vacío si no existe.
func (f *Formulario) Texto(nombre string) string {
	if v := f.por[nombre]; v != nil {
		return v.Texto()
	}
	return ""
}

// Si dice si un valor sí/no está a sí.
func (f *Formulario) Si(nombre string) bool {
	v := f.por[nombre]
	if v == nil {
		return false
	}
	// MOTIVO -> Un sí/no que no se pregunta (su «cuando» no se cumple) no
	// activa nada: el nat sin subred privada no está a sí.
	if !f.Visible(nombre) {
		return false
	}
	s, err := archivo.LeerSiNo(v.Dato.Texto)
	return err == nil && bool(s)
}

// Visible dice si un valor se pregunta: los que tienen «cuando» solo si ese
// otro valor está a sí.
func (f *Formulario) Visible(nombre string) bool {
	v := f.por[nombre]
	if v == nil {
		return false
	}
	// GUARD -> «a cuando b, b cuando a» no se cumple nunca, y no cuelga.
	if f.mirando[nombre] {
		return false
	}
	if f.mirando == nil {
		f.mirando = map[string]bool{}
	}
	f.mirando[nombre] = true
	defer delete(f.mirando, nombre)
	return f.Cumple(v.Def.Cuando)
}

// Cumple dice si se cumple un «cuando»: vacío siempre; «nat» si nat está a
// sí; «no nat» si está a no.
func (f *Formulario) Cumple(cuando string) bool {
	if strings.TrimSpace(cuando) == "" {
		return true
	}
	valor, negada := archivo.Condicion(cuando)
	return f.Si(valor) != negada
}

// CumpleTodo dice si se cumplen todos los sí/no de un cuando.
func (f *Formulario) CumpleTodo(c archivo.Cuando) bool {
	for _, x := range c {
		if !f.Cumple(x) {
			return false
		}
	}
	return true
}

// PonerContexto da la cuenta y la región del contexto, para los valores que
// las usan («proba-{cuenta}-{region}»).
func (f *Formulario) PonerContexto(cuenta, region string) error {
	f.cuenta, f.region = cuenta, region
	return f.recalcular()
}

func (f *Formulario) porDefecto(v *Valor) {
	v.Plantilla, v.fijo = v.Def.Defecto, false
	v.Origen = origenDe(v.Def.Defecto)
}

// origenDe dice de dónde sale una plantilla: de un patrón si es solo eso, del
// perfil si solo usa el perfil, y si no, de la receta.
func origenDe(d archivo.Dato) Origen {
	if d.EsLista || d.Texto == "" {
		return Receta
	}
	ms, err := archivo.Marcas(d.Texto)
	if err != nil || len(ms) == 0 {
		return Receta
	}
	if len(ms) == 1 && ms[0].Clase == "patron" && d.Texto == "{"+ms[0].Texto+"}" {
		return Patron
	}
	for _, m := range ms {
		if m.Clase != "" || m.Nombre != "perfil" {
			return Receta
		}
	}
	return Perfil
}

// ElegirVariante pone los valores de una variante. Los que la variante no
// dice vuelven a su valor por defecto, salvo los tuyos y los detectados.
func (f *Formulario) ElegirVariante(nombre string) error {
	va, ok := f.cab.Variantes.Mapa[nombre]
	if !ok {
		return fmt.Errorf("la receta no tiene ninguna variante «%s»", nombre)
	}
	for _, v := range f.orden {
		if v.Origen == Variante {
			f.porDefecto(v)
		}
	}
	for _, k := range va.Valores.Claves {
		if v := f.por[k]; v != nil {
			v.Plantilla, v.Origen, v.fijo = va.Valores.Mapa[k], Variante, false
		}
	}
	f.Variante = nombre
	return f.recalcular()
}

// Cambiar pone un valor escrito por ti, si vale para su tipo y sus relaciones.
func (f *Formulario) Cambiar(nombre, texto string) error {
	v := f.por[nombre]
	if v == nil {
		return fmt.Errorf("la receta no tiene ningún valor «%s»", nombre)
	}
	dato, err := leer(v, texto, f.prov)
	if err != nil {
		return err
	}
	if err := f.validarRelaciones(v, dato); err != nil {
		return err
	}
	v.Plantilla, v.Dato, v.Origen, v.fijo = dato, dato, Tu, true
	return f.recalcular()
}

// Detectar pone un valor que nubeiro ha averiguado (la zona, la última AMI).
// No pisa lo que has escrito tú.
func (f *Formulario) Detectar(nombre, texto string) error {
	v := f.por[nombre]
	if v == nil || v.Origen == Tu {
		return nil
	}
	dato, err := leer(v, texto, f.prov)
	if err != nil {
		return err
	}
	v.Plantilla, v.Dato, v.Origen, v.fijo = dato, dato, Detectado, true
	return f.recalcular()
}

// Validar revisa todos los valores que se preguntan.
func (f *Formulario) Validar() []error {
	var errs []error
	for _, v := range f.orden {
		if !f.Visible(v.Nombre) {
			continue
		}
		if _, err := leer(v, v.Texto(), f.prov); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := f.validarRelaciones(v, v.Dato); err != nil {
			errs = append(errs, err)
		}
	}
	return errs
}

// CarpetasPorCrear son las carpetas con «crea» que se preguntan: las que
// tienen que existir antes del primer paso.
func (f *Formulario) CarpetasPorCrear() []string {
	var cs []string
	for _, v := range f.orden {
		if v.Def.Tipo == "carpeta" && bool(v.Def.Crea) && f.Visible(v.Nombre) && v.Texto() != "" {
			cs = append(cs, v.Texto())
		}
	}
	return cs
}

// ParaVariante son los valores que se guardarían como variante: los de la
// variante elegida y los tuyos, en el orden de la receta.
func (f *Formulario) ParaVariante() archivo.Ordenado[archivo.Dato] {
	o := archivo.Ordenado[archivo.Dato]{Mapa: map[string]archivo.Dato{}}
	for _, v := range f.orden {
		if v.Origen == Variante || v.Origen == Tu {
			o.Claves = append(o.Claves, v.Nombre)
			o.Mapa[v.Nombre] = v.Plantilla
		}
	}
	return o
}

// CuantosCambiados cuenta los valores que has escrito tú.
func (f *Formulario) CuantosCambiados() int {
	n := 0
	for _, v := range f.orden {
		if v.Origen == Tu {
			n++
		}
	}
	return n
}

// -----------------------------------------------------------------------------
// CALCULAR
// -----------------------------------------------------------------------------

// recalcular vuelve a calcular los valores que salen de una plantilla.
func (f *Formulario) recalcular() error {
	hechos := map[string]bool{}
	for _, v := range f.orden {
		if v.fijo {
			hechos[v.Nombre] = true
		}
	}
	for _, v := range f.orden {
		if err := f.calcular(v, hechos, map[string]bool{}); err != nil {
			return err
		}
	}
	// MOTIVO -> Un valor que no se pregunta vale su defecto, no lo que diga la
	// variante: con «claves propias» a no, la máquina usa vockey y no la
	// clave con nombre de lab-9-pasos. Se mira después, cuando los sí/no ya
	// están calculados; la plantilla de la variante se queda para guardarla.
	for _, v := range f.orden {
		if v.Origen != Variante || v.Def.Cuando == "" || f.Visible(v.Nombre) {
			continue
		}
		deVariante := v.Plantilla
		v.Plantilla = v.Def.Defecto
		delete(hechos, v.Nombre)
		err := f.calcular(v, hechos, map[string]bool{})
		v.Plantilla = deVariante
		if err != nil {
			return err
		}
	}
	return nil
}

func (f *Formulario) calcular(v *Valor, hechos, visitando map[string]bool) error {
	if hechos[v.Nombre] {
		return nil
	}
	if visitando[v.Nombre] {
		return fmt.Errorf("el valor «%s» depende de sí mismo", v.Nombre)
	}
	visitando[v.Nombre] = true
	defer delete(visitando, v.Nombre)

	resolver := func(texto string) (string, error) {
		return reemplazar(texto, func(m archivo.Marca) (string, error) {
			return f.marcaDeValor(m, hechos, visitando)
		})
	}
	d := archivo.Dato{Hay: v.Plantilla.Hay, EsLista: v.Plantilla.EsLista}
	if v.Plantilla.EsLista {
		for _, e := range v.Plantilla.Lista {
			r, err := resolver(e)
			if err != nil {
				return err
			}
			d.Lista = append(d.Lista, r)
		}
	} else {
		r, err := resolver(v.Plantilla.Texto)
		if err != nil {
			return err
		}
		d.Texto = r
	}
	if v.Def.Tipo == "lista" && !d.EsLista {
		d = partirLista(d.Texto)
	}
	if v.Def.Tipo == "carpeta" {
		d.Texto = ConHome(d.Texto)
	}
	if v.Def.Tipo == "si_no" && d.Texto != "" {
		if s, err := archivo.LeerSiNo(d.Texto); err == nil {
			d.Texto = s.String()
		}
	}
	v.Dato = d
	hechos[v.Nombre] = true
	return nil
}

// marcaDeValor resuelve una sustitución dentro de la plantilla de un valor.
// Lo que todavía no se sabe (la cuenta sin conectar) sale como «<cuenta>».
func (f *Formulario) marcaDeValor(m archivo.Marca, hechos, visitando map[string]bool) (string, error) {
	switch m.Clase {
	case "patron":
		return f.patron(m.Nombre, m.Papel, hechos, visitando)
	case "":
	default:
		return "{" + m.Texto + "}", nil
	}
	switch m.Nombre {
	case "perfil":
		if d, ok := f.perfil.Dato(m.Campo); ok {
			return d, nil
		}
		return "", fmt.Errorf("el perfil no tiene «%s»", m.Campo)
	case "cuenta":
		if f.cuenta == "" {
			return "<" + m.Texto + ">", nil
		}
		if m.Campo == "fin" && len(f.cuenta) >= 4 {
			return f.cuenta[len(f.cuenta)-4:], nil
		}
		return f.cuenta, nil
	case "region":
		if f.region == "" {
			return "<region>", nil
		}
		return f.region, nil
	}
	otro := f.por[m.Nombre]
	if otro == nil {
		return "{" + m.Texto + "}", nil
	}
	if err := f.calcular(otro, hechos, visitando); err != nil {
		return "", err
	}
	return otro.Texto(), nil
}

// patron da el nombre que sale del patrón de un tipo de recurso: el de la
// receta si lo tiene, si no el del perfil. Dentro, {alumno} es el valor
// alumno de la receta (o el del perfil) y {papel} el que se diga.
func (f *Formulario) patron(tipo, papel string, hechos, visitando map[string]bool) (string, error) {
	plantilla, ok := f.cab.Patrones[tipo]
	if !ok {
		plantilla, ok = f.perfil.Patrones[tipo]
	}
	if !ok {
		return "", fmt.Errorf("no hay ningún patrón «%s» en el perfil ni en la receta", tipo)
	}
	return reemplazar(plantilla, func(m archivo.Marca) (string, error) {
		switch {
		case m.Clase == "" && m.Nombre == "papel":
			return papel, nil
		case m.Clase == "" && m.Nombre == "alumno" && f.por["alumno"] == nil:
			return f.perfil.Alumno, nil
		}
		return f.marcaDeValor(m, hechos, visitando)
	})
}

// reemplazar cambia cada «{…}» por lo que diga cambiar.
func reemplazar(texto string, cambiar func(archivo.Marca) (string, error)) (string, error) {
	if !strings.Contains(texto, "{") {
		return texto, nil
	}
	var b strings.Builder
	for {
		ini := strings.IndexByte(texto, '{')
		if ini < 0 {
			b.WriteString(texto)
			return b.String(), nil
		}
		fin := strings.IndexByte(texto[ini:], '}')
		if fin < 0 {
			return "", fmt.Errorf("llave «{» sin cerrar en «%s»", texto)
		}
		ms, err := archivo.Marcas(texto[ini : ini+fin+1])
		if err != nil {
			return "", err
		}
		r, err := cambiar(ms[0])
		if err != nil {
			return "", err
		}
		b.WriteString(texto[:ini] + r)
		texto = texto[ini+fin+1:]
	}
}
