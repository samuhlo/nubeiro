// =============================================================================
// [DATA] EJECUCIÓN EN DISCO
// Una pasada de una receta, con número. ejecucion.json guarda los valores, el
// estado de cada paso y de cada uno de sus tramos, lo guardado, las órdenes
// lanzadas y cómo se borra cada cosa creada, con sus ids reales. Se escribe
// tras cada cambio: si nubeiro se corta, la ejecución sigue donde estaba.
// =============================================================================

package ejecucion

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
)

// EstadoEjecucion de una ejecución entera.
type EstadoEjecucion string

const (
	SinEmpezar EstadoEjecucion = "sin empezar"
	EnMarcha   EstadoEjecucion = "en marcha"
	AMedias    EstadoEjecucion = "a medias"
	Hecha      EstadoEjecucion = "hecha"
	Limpiada   EstadoEjecucion = "limpiada"
)

// EstadoPaso de un paso o de un tramo.
type EstadoPaso string

const (
	Pendiente   EstadoPaso = "pendiente"
	Hecho       EstadoPaso = "hecho"
	Reutilizado EstadoPaso = "reutilizado"
	Saltado     EstadoPaso = "saltado"
	Fallado     EstadoPaso = "fallado"
	// AMano es un paso que hace una persona, ya dicho y a la espera de que
	// lo haga: al seguir se da por hecho.
	AMano EstadoPaso = "a mano"
)

// Terminado dice si el paso o tramo no hay que volver a hacerlo.
func (e EstadoPaso) Terminado() bool { return e == Hecho || e == Reutilizado || e == Saltado }

// Ejecucion es lo que se guarda en ejecucion.json.
type Ejecucion struct {
	Numero    string `json:"numero"`
	Receta    string `json:"receta"`
	Titulo    string `json:"titulo"`
	Proveedor string `json:"proveedor"`
	Contexto  string `json:"contexto"`
	Perfil    string `json:"perfil"`
	Region    string `json:"region"`
	Cuenta    string `json:"cuenta,omitempty"`
	Variante  string `json:"variante,omitempty"`
	Encargo   string `json:"encargo,omitempty"` // el encargo abierto cuando se lanzó
	// Identidad es la identidad con la que se lanzó: seguirla usa esa, aunque
	// después se haya puesto otra.
	Identidad string          `json:"identidad,omitempty"`
	Valores   []ValorGuardado `json:"valores"`
	Estado    EstadoEjecucion `json:"estado"`
	Inicio    time.Time       `json:"inicio"`
	Fin       time.Time       `json:"fin,omitzero"`
	Pasos     []*Paso         `json:"pasos"`
	Guardados map[string]any  `json:"guardados"`
	dir       string
}

// ValorGuardado es un valor tal como estaba al ejecutar.
type ValorGuardado struct {
	Nombre string       `json:"nombre"`
	Dato   archivo.Dato `json:"dato"`
	Origen string       `json:"origen"`
}

// Paso es el estado de un paso de la receta.
type Paso struct {
	ID     string     `json:"id"`
	Titulo string     `json:"titulo"`
	Region string     `json:"region,omitempty"`
	Estado EstadoPaso `json:"estado"`
	// PorCuando: se saltó porque su «cuando» no se cumplía, no porque lo
	// saltara una persona. Al seguir con otros valores, si ya toca, se hace.
	PorCuando bool        `json:"por_cuando,omitempty"`
	Tramos    []*Tramo    `json:"tramos,omitempty"`
	Error     *ErrorTramo `json:"error,omitempty"` // un fallo antes de llegar a los tramos
	Inicio    time.Time   `json:"inicio,omitzero"`
	Fin       time.Time   `json:"fin,omitzero"`
}

// Tramo es una unidad de un paso: el paso entero, un elemento de «repite» o
// un paso de la pieza que usa (o las dos cosas: «1/nat»).
type Tramo struct {
	Clave     string             `json:"clave"`
	Titulo    string             `json:"titulo"`
	Estado    EstadoPaso         `json:"estado"`
	Guardados map[string]any     `json:"guardados,omitempty"`
	Resumen   string             `json:"resumen,omitempty"`  // lo primero que guardó (su id, casi siempre)
	Ficheros  []string           `json:"ficheros,omitempty"` // donde escribió datos secretos (guarda_en_fichero)
	Ordenes   []string           `json:"ordenes,omitempty"`
	Deshacer  []Deshacer         `json:"deshacer,omitempty"`
	Esperando bool               `json:"esperando,omitempty"` // la orden ya se lanzó y falta la espera
	Calculo   *calculo.Resultado `json:"calculo,omitempty"`   // la tabla de un paso «calcula»
	Error     *ErrorTramo        `json:"error,omitempty"`
}

// Deshacer es cómo se borra una cosa creada: sus órdenes ya con los ids, en
// el orden en que se lanzan, y dónde. Hechas cuenta las ya lanzadas, para
// que un «limpiar» cortado siga donde se quedó.
type Deshacer struct {
	Paso    string   `json:"paso"`
	Titulo  string   `json:"titulo"`
	Ordenes []string `json:"ordenes"`
	Region  string   `json:"region"`
	Hechas  int      `json:"hechas,omitempty"`
	// Preguntas son las órdenes (por su índice) que se repiten hasta una
	// respuesta: deshabilitar y esperar antes de borrar.
	Preguntas map[int]Pregunta `json:"preguntas,omitempty"`
}

// Pregunta es cómo se repite una orden de borrado hasta que responde Hasta.
type Pregunta struct {
	Extrae  string        `json:"extrae"`
	Hasta   string        `json:"hasta"`
	FallaSi string        `json:"falla_si,omitempty"`
	Cada    time.Duration `json:"cada,omitempty"`
	Maximo  time.Duration `json:"maximo,omitempty"`
}

// Hecho dice si ya se borró.
func (d Deshacer) Hecho() bool { return d.Hechas >= len(d.Ordenes) }

// ErrorTramo es cómo falló un tramo.
type ErrorTramo struct {
	Codigo   string           `json:"codigo"`
	Claro    string           `json:"claro"`
	Mensaje  string           `json:"mensaje,omitempty"`
	Orden    string           `json:"orden,omitempty"`
	Caducada bool             `json:"caducada,omitempty"`
	Arreglo  *archivo.Arreglo `json:"arreglo,omitempty"`
}

// Dir es la carpeta de la ejecución.
func (e *Ejecucion) Dir() string { return e.dir }

// Paso busca un paso por id.
func (e *Ejecucion) Paso(id string) *Paso {
	for _, p := range e.Pasos {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Deshacer son las órdenes de borrado de lo creado, en orden inverso al de
// creación: lo último que se hizo es lo primero que se borra.
func (e *Ejecucion) Deshacer() []Deshacer {
	var ds []Deshacer
	for _, d := range e.aDeshacer() {
		ds = append(ds, *d)
	}
	return ds
}

func (e *Ejecucion) aDeshacer() []*Deshacer {
	var ds []*Deshacer
	for i := len(e.Pasos) - 1; i >= 0; i-- {
		p := e.Pasos[i]
		for j := len(p.Tramos) - 1; j >= 0; j-- {
			t := p.Tramos[j]
			for k := len(t.Deshacer) - 1; k >= 0; k-- {
				ds = append(ds, &t.Deshacer[k])
			}
		}
	}
	return ds
}

// FicherosABorrar son los ficheros secretos que escribió la ejecución (claves
// privadas, la contraseña de windows): limpiar los borra al acabar.
func (e *Ejecucion) FicherosABorrar() []string {
	var fs []string
	for _, p := range e.Pasos {
		for _, t := range p.Tramos {
			if t.Estado != Reutilizado {
				fs = append(fs, t.Ficheros...)
			}
		}
	}
	return fs
}

// Guardar escribe ejecucion.json de una vez.
// GUARD -> Temporal y renombrar: un corte no deja el estado a medio escribir.
func (e *Ejecucion) Guardar() error {
	if e.dir == "" {
		return nil // en memoria: una pieza suelta o una comprobación
	}
	datos, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(e.dir, ".ejecucion-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(datos, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(e.dir, "ejecucion.json"))
}

// Leer lee una ejecución de su carpeta.
func Leer(dir string) (*Ejecucion, error) {
	datos, err := os.ReadFile(filepath.Join(dir, "ejecucion.json"))
	if err != nil {
		return nil, err
	}
	var e Ejecucion
	if err := json.Unmarshal(datos, &e); err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	e.dir = dir
	if e.Guardados == nil {
		e.Guardados = map[string]any{}
	}
	return &e, nil
}

// NuevaEn monta una ejecución en una carpeta ya creada, sin motor (para
// pruebas de quien la enseña).
func NuevaEn(dir, numero string, pasos []*Paso) *Ejecucion {
	return &Ejecucion{Numero: numero, Pasos: pasos, Guardados: map[string]any{}, Estado: SinEmpezar, dir: dir}
}

// Cuando escribe una hora como «hoy 10:42», «ayer 18:03» o con su fecha.
func Cuando(t, ahora time.Time) string {
	t = t.In(ahora.Location())
	dia := func(x time.Time) time.Time { return time.Date(x.Year(), x.Month(), x.Day(), 0, 0, 0, 0, x.Location()) }
	switch dia(ahora).Sub(dia(t)) {
	case 0:
		return "hoy " + t.Format("15:04")
	case 24 * time.Hour:
		return "ayer " + t.Format("15:04")
	}
	return t.Format("2006-01-02 15:04")
}

// Hechos cuenta los pasos terminados.
func (e *Ejecucion) Hechos() int {
	n := 0
	for _, p := range e.Pasos {
		if p.Estado.Terminado() {
			n++
		}
	}
	return n
}
