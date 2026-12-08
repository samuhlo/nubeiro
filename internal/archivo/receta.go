// =============================================================================
// [DATA] RECETAS, PIEZAS, TIPOS DE RECURSO, LISTAS Y TARIFAS
// La forma de los archivos de docs/design/recetas.md. Aquí solo se leen; qué
// significa cada cosa lo deciden el validador y el motor.
// =============================================================================

package archivo

import (
	"fmt"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// -----------------------------------------------------------------------------
// TIPOS PEQUEÑOS
// -----------------------------------------------------------------------------

// Dato es un valor escrito en un archivo: un texto o una lista de textos.
type Dato struct {
	Texto   string   `json:"texto,omitempty"`
	Lista   []string `json:"lista,omitempty"`
	EsLista bool     `json:"es_lista,omitempty"`
	Hay     bool     `json:"hay,omitempty"` // estaba escrito (aunque fuera vacío)
}

func (d *Dato) UnmarshalYAML(n *yaml.Node) error {
	d.Hay = true
	switch n.Kind {
	case yaml.ScalarNode:
		d.Texto = n.Value
		return nil
	case yaml.SequenceNode:
		d.EsLista = true
		for _, e := range n.Content {
			if e.Kind != yaml.ScalarNode {
				return fmt.Errorf("línea %d: en esta lista solo van textos", e.Line)
			}
			d.Lista = append(d.Lista, e.Value)
		}
		return nil
	}
	return fmt.Errorf("línea %d: aquí va un texto o una lista", n.Line)
}

// Lineas es una orden o una lista de órdenes que se lanzan en orden
// (terminar una máquina y esperar a que termine).
type Lineas []string

func (l *Lineas) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		*l = Lineas{n.Value}
		return nil
	case yaml.SequenceNode:
		for _, e := range n.Content {
			if e.Kind != yaml.ScalarNode {
				return fmt.Errorf("línea %d: aquí va una orden por línea", e.Line)
			}
			*l = append(*l, e.Value)
		}
		return nil
	}
	return fmt.Errorf("línea %d: aquí va una orden o una lista de órdenes", n.Line)
}

// No dice si está escrito «no»: no hay nada que deshacer.
func (l Lineas) No() bool { return len(l) == 1 && l[0] == "no" }

// Ordenado es un mapa de YAML que conserva el orden en que está escrito.
type Ordenado[T any] struct {
	Claves []string
	Mapa   map[string]T
}

func (o *Ordenado[T]) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("línea %d: aquí van pares «clave: valor»", n.Line)
	}
	o.Mapa = map[string]T{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k := n.Content[i].Value
		var v T
		if err := DecodificarNodo(n.Content[i+1], &v); err != nil {
			return err
		}
		if _, repetida := o.Mapa[k]; repetida {
			return fmt.Errorf("línea %d: «%s» está dos veces", n.Content[i].Line, k)
		}
		o.Claves = append(o.Claves, k)
		o.Mapa[k] = v
	}
	return nil
}

// -----------------------------------------------------------------------------
// RECETA Y PIEZA
// -----------------------------------------------------------------------------

// Cabecera es lo común a recetas y piezas.
type Cabecera struct {
	Titulo    string   `yaml:"titulo"`
	Grupo     string   `yaml:"grupo"`
	Proveedor string   `yaml:"proveedor"`
	Origen    string   `yaml:"origen"`
	Programas []string `yaml:"programas"`
	Describe  string   `yaml:"describe"`
	Resumen   string   `yaml:"resumen"` // lo que lleva, en pocas palabras, para la lista
	// Esquema es el dibujo, en texto, de lo que monta la receta: se enseña
	// en su ficha, al leerla y en el informe. Hasta 44 columnas cabe en la
	// ficha de una terminal de 80.
	Esquema string `yaml:"esquema"`
	// Servicios son los servicios de la nube que usa («vpc», «ec2»), de los
	// que declara el proveedor. Una pieza con «sobre» que no los dice lleva
	// el del tipo de recurso sobre el que actúa.
	Servicios      []string           `yaml:"servicios"`
	Orden          int                `yaml:"orden"` // posición dentro de su grupo en la lista (el número del catálogo)
	Patrones       map[string]string  `yaml:"patrones"`
	Etiquetas      Ordenado[string]   `yaml:"etiquetas"`
	Valores        Ordenado[Valor]    `yaml:"valores"`
	Variantes      Ordenado[Variante] `yaml:"variantes"`
	Pasos          []Paso             `yaml:"pasos"`
	Comprobaciones []Comprobacion     `yaml:"comprobaciones"`
}

// Receta es una práctica entera.
type Receta struct {
	Nombre   string `yaml:"receta"`
	Cabecera `yaml:",inline"`
}

// Pieza es una operación suelta; Sobre dice a qué tipo de recurso se aplica
// como acción del explorador.
type Pieza struct {
	Nombre   string `yaml:"pieza"`
	Sobre    string `yaml:"sobre"`
	Cabecera `yaml:",inline"`
}

// Valor es un dato que la receta necesita.
type Valor struct {
	Titulo    string `yaml:"titulo"`
	Tipo      string `yaml:"tipo"`
	Defecto   Dato   `yaml:"defecto"`
	Avanzado  SiNo   `yaml:"avanzado"`
	Cuando    string `yaml:"cuando"`
	De        Dato   `yaml:"de"`
	DentroDe  string `yaml:"dentro_de"`
	SinSolape Dato   `yaml:"sin_solape"`
	Explica   string `yaml:"explica"`
	// Crea vale en una carpeta: puede no existir todavía, porque la receta
	// pide llenarla en un paso a mano. Se crea al empezar la ejecución.
	Crea  SiNo `yaml:"crea"`
	Linea int  `yaml:"-"`
}

func (v *Valor) UnmarshalYAML(n *yaml.Node) error {
	type alias Valor
	if err := DecodificarNodo(n, (*alias)(v)); err != nil {
		return err
	}
	v.Linea = n.Line
	return nil
}

// Variante es un juego de valores con nombre: describe y el resto de claves
// son valores de la receta.
type Variante struct {
	Describe string
	Valores  Ordenado[Dato]
	Linea    int
	Ruta     string // si está guardada aparte de la receta, en qué archivo
}

func (v *Variante) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("línea %d: una variante son pares «valor: dato»", n.Line)
	}
	v.Linea = n.Line
	resto := &yaml.Node{Kind: yaml.MappingNode, Line: n.Line}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "describe" {
			v.Describe = n.Content[i+1].Value
			continue
		}
		resto.Content = append(resto.Content, n.Content[i], n.Content[i+1])
	}
	return v.Valores.UnmarshalYAML(resto)
}

// Paso es una unidad de ejecución: una orden, una pieza o un cálculo.
type Paso struct {
	ID             string           `yaml:"id"`
	Titulo         string           `yaml:"titulo"`
	Explica        string           `yaml:"explica"`
	Cuando         Cuando           `yaml:"cuando"`
	Region         string           `yaml:"region"`
	Repite         string           `yaml:"repite"`
	Existe         string           `yaml:"existe"`
	GuardaSiExiste Ordenado[string] `yaml:"guarda_si_existe"`
	Orden          string           `yaml:"orden"`
	// Manual es lo que hace una persona en vez de una orden (entrar en la
	// máquina y montar un disco): la ejecución para aquí, lo dice y, al
	// seguir, lo da por hecho.
	Manual string `yaml:"manual"`
	// Sugiere es una orden que el paso a mano enseña para copiarla: no se
	// lanza. Lleva las mismas sustituciones que el texto.
	Sugiere string `yaml:"sugiere"`
	// Opciones se añaden a Orden según un sí/no: «ip_fija: --private-ip-address
	// {ip_privada}» (o «no ip_fija: …»).
	Opciones Ordenado[string] `yaml:"opciones"`
	// Entrada es otra orden cuya salida le llega a Orden por la entrada
	// estándar, sin enseñarse ni apuntarse (una contraseña para docker login).
	Entrada string `yaml:"entrada"`
	// Etiquetas de este paso, además de las del perfil y la receta
	// («funcion: web»).
	Etiquetas Ordenado[string] `yaml:"etiquetas"`
	Guarda    Ordenado[string] `yaml:"guarda"`
	Espera    *Espera          `yaml:"espera"`
	Deshace   Lineas           `yaml:"deshace"`
	// DeshacePreguntas son los elementos de «deshace» que no son una orden
	// sino una pregunta que se repite hasta una respuesta (por su índice);
	// en Deshace queda su orden.
	DeshacePreguntas map[int]*Espera    `yaml:"-"`
	Consola          string             `yaml:"consola"`
	Usa              string             `yaml:"usa"`
	Con              Ordenado[Dato]     `yaml:"con"`
	Calcula          *Calcula           `yaml:"calcula"`
	SiFalla          map[string]Arreglo `yaml:"si_falla"`
	// GuardaEnFichero escribe un dato secreto de la respuesta (una clave
	// privada) en un fichero 0600 en vez de guardarlo: solo queda la ruta.
	GuardaEnFichero *GuardaFichero `yaml:"guarda_en_fichero"`
	Linea           int            `yaml:"-"`
}

// GuardaFichero es dónde se escribe un dato secreto y cuál.
type GuardaFichero struct {
	Ruta   string `yaml:"ruta"`
	Extrae string `yaml:"extrae"`
}

// CuandoDeOpcion lee la clave de una opción: uno o varios sí/no separados por
// comas, que tienen que cumplirse todos («con_clave, no perfil_lab»).
func CuandoDeOpcion(clave string) Cuando {
	var c Cuando
	for _, x := range strings.Split(clave, ",") {
		if x = strings.TrimSpace(x); x != "" {
			c = append(c, x)
		}
	}
	return c
}

// SoloLee dice que el paso no crea nada: su «existe» es su misma orden (las
// ips de una máquina). Lo que encuentra no se reutiliza, se lee.
func (p *Paso) SoloLee() bool {
	return p.Existe != "" && strings.Join(strings.Fields(p.Existe), " ") == strings.Join(strings.Fields(p.Orden), " ")
}

// OrdenCon es la orden con las opciones cuyos sí/no se cumplen.
func (p *Paso) OrdenCon(cumple func(cuando string) bool) string {
	o := p.Orden
	for _, c := range p.Opciones.Claves {
		todos := true
		for _, x := range CuandoDeOpcion(c) {
			todos = todos && cumple(x)
		}
		if todos {
			o = strings.TrimRight(o, " \n") + " " + p.Opciones.Mapa[c]
		}
	}
	return o
}

func (p *Paso) UnmarshalYAML(n *yaml.Node) error {
	type alias Paso
	preguntas, err := sacarPreguntas(n)
	if err != nil {
		return err
	}
	if err := DecodificarNodo(n, (*alias)(p)); err != nil {
		return err
	}
	p.DeshacePreguntas = preguntas
	p.Linea = n.Line
	return nil
}

// sacarPreguntas cambia cada pregunta de «deshace» (un mapa con orden,
// extrae y hasta, como una espera) por su orden, y las devuelve por índice.
func sacarPreguntas(n *yaml.Node) (map[int]*Espera, error) {
	if n.Kind != yaml.MappingNode {
		return nil, nil
	}
	var out map[int]*Espera
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value != "deshace" || n.Content[i+1].Kind != yaml.SequenceNode {
			continue
		}
		for j, e := range n.Content[i+1].Content {
			if e.Kind != yaml.MappingNode {
				continue
			}
			var esp Espera
			if err := esp.UnmarshalYAML(e); err != nil {
				return nil, err
			}
			if esp.Hasta == "" {
				return nil, fmt.Errorf("línea %d: una pregunta de «deshace» dice «hasta» qué respuesta", e.Line)
			}
			if out == nil {
				out = map[int]*Espera{}
			}
			out[j] = &esp
			n.Content[i+1].Content[j] = &yaml.Node{Kind: yaml.ScalarNode, Value: esp.Orden, Line: e.Line}
		}
	}
	return out, nil
}

// Arreglo es lo que se propone cuando un paso falla con un código.
type Arreglo struct {
	Cambia string `yaml:"cambia" json:"cambia,omitempty"` // el valor que conviene cambiar
	Dice   string `yaml:"dice" json:"dice,omitempty"`     // qué pasó, en claro
}

// Espera es una orden que no vuelve hasta que el recurso está listo
// (EsWait, escrita como texto), o una pregunta que se repite hasta que
// Extrae da Hasta.
type Espera struct {
	EsWait  bool
	Orden   string
	Extrae  string
	Hasta   string
	FallaSi string
	// Dice saca de la respuesta qué pasó cuando la espera acaba en FallaSi
	// (lo que escribió una orden lanzada dentro de una máquina).
	Dice   string
	Cada   time.Duration
	Maximo time.Duration
	Guarda Ordenado[string]
	Linea  int
}

type esperaPregunta struct {
	Orden   string           `yaml:"orden"`
	Extrae  string           `yaml:"extrae"`
	Hasta   string           `yaml:"hasta"`
	FallaSi string           `yaml:"falla_si"`
	Dice    string           `yaml:"dice"`
	Cada    time.Duration    `yaml:"cada"`
	Maximo  time.Duration    `yaml:"maximo"`
	Guarda  Ordenado[string] `yaml:"guarda"`
}

func (e *Espera) UnmarshalYAML(n *yaml.Node) error {
	e.Linea = n.Line
	if n.Kind == yaml.ScalarNode {
		e.EsWait, e.Orden = true, n.Value
		return nil
	}
	var p esperaPregunta
	if err := DecodificarNodo(n, &p); err != nil {
		return err
	}
	*e = Espera{Orden: p.Orden, Extrae: p.Extrae, Hasta: p.Hasta, FallaSi: p.FallaSi, Dice: p.Dice,
		Cada: p.Cada, Maximo: p.Maximo, Guarda: p.Guarda, Linea: n.Line}
	return nil
}

// Calcula multiplica cantidades por una tarifa. No toca la nube.
type Calcula struct {
	Tarifa         string         `yaml:"tarifa"`
	Escenarios     string         `yaml:"escenarios"`
	CuentaPorGrupo string         `yaml:"cuenta_por_grupo"`
	Lineas         []LineaCalculo `yaml:"lineas"`
}

// LineaCalculo es una cantidad de un concepto de la tarifa.
type LineaCalculo struct {
	Grupo    string `yaml:"grupo"`
	Region   string `yaml:"region"`
	Concepto string `yaml:"concepto"`
	Cantidad string `yaml:"cantidad"`
	// Cuando es un sí/no o una lista de ellos que tienen que estar todos a
	// sí (el bucket 2 con recuperación). Solo en líneas de cálculo.
	Cuando Dato `yaml:"cuando"`
}

// Comprobacion es una pregunta a la nube con una respuesta esperada, o algo
// que se mira a mano.
type Comprobacion struct {
	Titulo   string         `yaml:"titulo"`
	Orden    string         `yaml:"orden"`
	Region   string         `yaml:"region"`
	Extrae   string         `yaml:"extrae"`
	Contiene string         `yaml:"contiene"`
	Manual   string         `yaml:"manual"`
	Usa      string         `yaml:"usa"`
	Con      Ordenado[Dato] `yaml:"con"`
	Cuando   Cuando         `yaml:"cuando"`
	Variante string         `yaml:"variante"` // solo se pasa con esa variante (las cifras de un ejercicio)
	// Pista es qué hacer si no cumple; se añade a su razón.
	Pista string        `yaml:"pista"`
	Total *TotalCalculo `yaml:"total"`
	Es    any           `yaml:"-"`
	HayEs bool          `yaml:"-"` // «es» estaba escrito, aunque fuera «null»
	Linea int           `yaml:"-"`
}

// TotalCalculo señala un total de un cálculo.
type TotalCalculo struct {
	Grupo     string `yaml:"grupo"`
	Escenario string `yaml:"escenario"`
}

func (c *Comprobacion) UnmarshalYAML(n *yaml.Node) error {
	type alias Comprobacion
	sinEs := *n
	sinEs.Content = nil
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == "es" {
			c.HayEs = true
			if err := n.Content[i+1].Decode(&c.Es); err != nil {
				return traducir(err)
			}
			continue
		}
		sinEs.Content = append(sinEs.Content, n.Content[i], n.Content[i+1])
	}
	es, hay := c.Es, c.HayEs
	if err := DecodificarNodo(&sinEs, (*alias)(c)); err != nil {
		return err
	}
	c.Es, c.HayEs, c.Linea = es, hay, n.Line
	return nil
}

// -----------------------------------------------------------------------------
// TIPO DE RECURSO Y LISTA
// -----------------------------------------------------------------------------

// Recurso es lo que el explorador necesita de una clase de recurso.
type Recurso struct {
	Nombre   string           `yaml:"recurso"`
	Titulo   string           `yaml:"titulo"`
	Plural   string           `yaml:"plural"`
	QueEs    string           `yaml:"que_es"` // qué es, en una frase, para su ficha
	Grupo    string           `yaml:"grupo"`
	Orden    int              `yaml:"orden"` // posición en la lista del explorador
	Servicio string           `yaml:"servicio"`
	Global   SiNo             `yaml:"global"` // no es de una región (buckets, mrap)
	Lista    ListaRecurso     `yaml:"lista"`
	Detalle  []DetalleRecurso `yaml:"detalle"`
	Ver      VerRecurso       `yaml:"ver"`
	Consola  string           `yaml:"consola"`
	Borrar   Lineas           `yaml:"borrar"`
	// Etiquetar y Desetiquetar ponen y quitan una etiqueta: «{id}»,
	// «{clave}» y «{valor}».
	Etiquetar    string `yaml:"etiquetar"`
	Desetiquetar string `yaml:"desetiquetar"`
	Explica      string `yaml:"explica"`
	// Entrar dice cómo se entra por ssh a un recurso de este tipo (una
	// máquina). Sin él, «nubeiro entrar» no lo ofrece.
	Entrar *EntrarRecurso `yaml:"entrar"`
	// Llega es la pieza que mira por qué no se llega a un recurso de este
	// tipo: solo lee y trae comprobaciones («nubeiro llega»).
	Llega string `yaml:"llega"`
}

// EntrarRecurso es de dónde salen los datos para entrar por ssh a un
// recurso: expresiones sobre su elemento de la lista.
type EntrarRecurso struct {
	Usuario   string `yaml:"usuario"`   // con quién se entra si no se dice otro
	Direccion string `yaml:"direccion"` // la dirección pública
	Privada   string `yaml:"privada"`   // la privada, para entrar a través de otra máquina
	Clave     string `yaml:"clave"`     // el nombre de su par de claves
	Estado    string `yaml:"estado"`
	Encendida string `yaml:"encendida"` // el estado en el que se puede entrar
	// Ficheros son los sitios donde buscar la clave privada; «{clave}» es el
	// nombre del par (o su alias).
	Ficheros []string `yaml:"ficheros"`
	// Alias: un par de claves cuyo fichero se llama de otra manera.
	Alias map[string]string `yaml:"alias"`
	// Huella dice cómo se pregunta la huella del par de claves, para saber si
	// un fichero es el suyo; en su orden, «{clave}» es el nombre del par.
	Huella HuellaClave `yaml:"huella"`
	// SiParada, SiNoConecta y SiOtraClave son la pista que se da en cada
	// caso; «{id}» es el recurso.
	SiParada    string `yaml:"si_parada"`
	SiNoConecta string `yaml:"si_no_conecta"`
	SiOtraClave string `yaml:"si_otra_clave"`
}

// HuellaClave es la orden que contesta la huella de un par de claves y la
// expresión que la saca de la respuesta.
type HuellaClave struct {
	Orden  string `yaml:"orden"`
	Extrae string `yaml:"extrae"`
}

// VerRecurso dice cómo traer un recurso y qué enseñar de él.
type VerRecurso struct {
	Orden    string          `yaml:"orden"`
	Elemento string          `yaml:"elemento"`
	Campos   []CampoRecurso  `yaml:"campos"`
	Listas   []ListaDeCampos `yaml:"listas"`
}

// CampoRecurso es un dato de un recurso; con Recurso, se puede saltar a él.
type CampoRecurso struct {
	Titulo  string `yaml:"titulo"`
	Valor   string `yaml:"valor"`
	Recurso string `yaml:"recurso"`
}

// ListaDeCampos es una lista dentro de un recurso (las reglas de un grupo):
// cada elemento se escribe con Texto.
type ListaDeCampos struct {
	Titulo    string `yaml:"titulo"`
	Elementos string `yaml:"elementos"`
	Texto     string `yaml:"texto"`
}

// ListaRecurso dice cómo listar los recursos de un tipo.
type ListaRecurso struct {
	Orden  string `yaml:"orden"`
	Region string `yaml:"region"`
	// Desde es el tipo dentro del que se listan (las tareas, por clúster):
	// sin filtro, se lista dentro de cada uno con el filtro de su detalle.
	Desde     string           `yaml:"desde"`
	Elementos string           `yaml:"elementos"`
	ID        string           `yaml:"id"`
	Nombre    string           `yaml:"nombre"`
	Columnas  Ordenado[string] `yaml:"columnas"`
}

// DetalleRecurso son los recursos de otro tipo relacionados con este: la
// orden de lista de ese tipo con lo que diga Filtro añadido («--filters
// Name=vpc-id,Values={id}»).
type DetalleRecurso struct {
	Titulo  string `yaml:"titulo"`
	Recurso string `yaml:"recurso"`
	Filtro  string `yaml:"filtro"`
}

// Lista es de dónde salen las opciones de un valor de tipo «eleccion»
// cuando no son fijas: una orden y qué sacar de cada elemento.
type Lista struct {
	Nombre    string `yaml:"lista"`
	Titulo    string `yaml:"titulo"`
	Orden     string `yaml:"orden"`
	Region    string `yaml:"region"`
	Elementos string `yaml:"elementos"`
	Valor     string `yaml:"valor"`
	Texto     string `yaml:"texto"`
}

// -----------------------------------------------------------------------------
// TARIFA
// -----------------------------------------------------------------------------

// Tarifa son los precios de lista de un servicio, con fecha y fuente.
type Tarifa struct {
	Nombre    string              `yaml:"tarifa"`
	Titulo    string              `yaml:"titulo"`
	Moneda    string              `yaml:"moneda"`
	Fecha     string              `yaml:"fecha"`
	Fuente    string              `yaml:"fuente"`
	TBenGB    float64             `yaml:"tb_en_gb"`
	Regiones  []string            `yaml:"regiones"`
	Actualiza *Actualiza          `yaml:"actualiza"`
	Conceptos map[string]Concepto `yaml:"conceptos"`
}

// Actualiza es cómo se piden los precios a la nube: una orden por concepto y
// región, y dónde están los tramos en lo que contesta.
type Actualiza struct {
	Orden  string `yaml:"orden"`  // con {servicio}; los filtros del concepto van detrás
	Region string `yaml:"region"` // la región a la que se pregunta, si no es la del contexto
	Fuente string `yaml:"fuente"` // lo que se escribe en «fuente» al actualizar
	// Productos lleva a la lista de productos; si cada uno es un texto con
	// JSON dentro, se abre.
	Productos string `yaml:"productos"`
	Tramos    string `yaml:"tramos"` // dentro de un producto, la lista de tramos
	Desde     string `yaml:"desde"`  // dentro de un tramo, dónde empieza (GB)
	Hasta     string `yaml:"hasta"`  // dónde acaba; «Inf» es sin límite
	Precio    string `yaml:"precio"`
}

// Concepto es una cosa que se paga: con un precio fijo o por tramos.
type Concepto struct {
	Unidad     string   `yaml:"unidad"`
	Precio     *float64 `yaml:"precio"`
	Tramos     []Tramo  `yaml:"tramos"`
	DeLaCuenta SiNo     `yaml:"de_la_cuenta"`
	Pide       *Pide    `yaml:"pide"`
}

// Pide es lo que se le pregunta a la nube por un concepto.
type Pide struct {
	Servicio string `yaml:"servicio"`
	// Filtros van detrás de la orden, uno por argumento; {region} es cada
	// región de la tarifa.
	Filtros []string `yaml:"filtros"`
	// Antes son tramos que la nube no da en el mismo producto y van delante
	// (los 100 GB gratis de salida, que son de toda la cuenta).
	Antes []Tramo `yaml:"antes"`
}

// Tramo son tantos GB a ese precio. El último puede no decir GB: no tiene
// límite.
type Tramo struct {
	GB     float64 `yaml:"gb"`
	Precio float64 `yaml:"precio"`
}

// -----------------------------------------------------------------------------
// LEER
// -----------------------------------------------------------------------------

// LeerReceta, LeerPieza, LeerRecurso, LeerLista y LeerTarifa leen un archivo
// de ese tipo.
func LeerReceta(datos []byte) (Receta, error)   { return leer[Receta](datos) }
func LeerPieza(datos []byte) (Pieza, error)     { return leer[Pieza](datos) }
func LeerRecurso(datos []byte) (Recurso, error) { return leer[Recurso](datos) }
func LeerLista(datos []byte) (Lista, error)     { return leer[Lista](datos) }
func LeerTarifa(datos []byte) (Tarifa, error)   { return leer[Tarifa](datos) }

func leer[T any](datos []byte) (T, error) {
	var v T
	err := Decodificar(datos, &v)
	return v, err
}

// AntesEnSuGrupo dice si una receta va antes que otra dentro de su grupo: por
// «orden», las que no lo tienen detrás, y luego por nombre.
func AntesEnSuGrupo(ordenA int, nombreA string, ordenB int, nombreB string) bool {
	if ordenA <= 0 {
		ordenA = 1 << 30
	}
	if ordenB <= 0 {
		ordenB = 1 << 30
	}
	if ordenA != ordenB {
		return ordenA < ordenB
	}
	return nombreA < nombreB
}
