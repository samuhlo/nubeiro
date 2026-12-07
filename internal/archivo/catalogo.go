package archivo

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// =============================================================================
// [DATA] CATÁLOGO
// Junta los archivos de varias fuentes: los de serie (dentro del ejecutable) y
// los propios (~/.config/nubeiro). Uno con el mismo nombre en una fuente
// posterior gana (ADR 0003). Un archivo que no se lee no tumba el resto: queda
// apuntado en Errores y no se ofrece.
// =============================================================================

// Fuente es una carpeta con una subcarpeta por proveedor.
type Fuente struct {
	Nombre string // «serie», «propia»
	FS     fs.FS
	Raiz   string // cómo se escribe su ruta al enseñarla
}

// Entrada es un archivo leído con su origen.
type Entrada[T any] struct {
	Valor  T
	Nombre string
	Ruta   string // para enseñar
	Fuente string
	// Borrador: una receta creada desde nubeiro y aún sin fijar; está en
	// «borradores», no en «recetas».
	Borrador bool
	fsys     fs.FS
	dir      string // carpeta de la que cuelgan sus ficheros
	camino   string // ruta dentro de fsys
}

// Fichero lee un fichero de la carpeta de la entrada (por ejemplo, el
// user-data de una receta). No deja salir de esa carpeta.
func (e Entrada[T]) Fichero(nombre string) ([]byte, error) {
	limpio := path.Clean(nombre)
	if path.IsAbs(limpio) || limpio == ".." || strings.HasPrefix(limpio, "../") {
		return nil, fmt.Errorf("«%s» está fuera de la carpeta", nombre)
	}
	if e.fsys == nil {
		return nil, fs.ErrNotExist
	}
	return fs.ReadFile(e.fsys, path.Join(e.dir, limpio))
}

// Dir es la carpeta de la entrada dentro de su fuente («aws/recetas/red»).
func (e Entrada[T]) Dir() string { return e.dir }

// Datos lee el archivo tal cual está, para enseñarlo o copiarlo.
func (e Entrada[T]) Datos() ([]byte, error) {
	if e.fsys == nil {
		return nil, fs.ErrNotExist
	}
	return fs.ReadFile(e.fsys, e.camino)
}

// ErrorArchivo es un archivo que no se pudo leer.
type ErrorArchivo struct {
	Ruta string
	Err  error
}

func (e ErrorArchivo) Error() string { return e.Ruta + ": " + e.Err.Error() }

// Nube es todo lo que nubeiro sabe de un proveedor.
type Nube struct {
	Proveedor Proveedor
	Recetas   map[string]Entrada[Receta]
	Piezas    map[string]Entrada[Pieza]
	Recursos  map[string]Entrada[Recurso]
	Listas    map[string]Entrada[Lista]
	Tarifas   map[string]Entrada[Tarifa]
	// Simulacros son los enunciados para practicar.
	Simulacros map[string]Entrada[Simulacro]
	// Emulador es cómo corre el emulador de esta nube, si lo tiene.
	Emulador *Entrada[Emulador]
	Errores  []ErrorArchivo
}

// Catalogo son las nubes por nombre de proveedor.
type Catalogo struct {
	Nubes map[string]*Nube
}

// Nombres da los proveedores en orden.
func (c *Catalogo) Nombres() []string {
	var ns []string
	for n := range c.Nubes {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	return ns
}

// Cargar lee las fuentes en orden. Una carpeta es un proveedor si alguna
// fuente tiene su proveedor.yaml.
func Cargar(fuentes ...Fuente) *Catalogo {
	c := &Catalogo{Nubes: map[string]*Nube{}}
	for _, f := range fuentes {
		entradas, err := fs.ReadDir(f.FS, ".")
		if err != nil {
			continue
		}
		for _, e := range entradas {
			if !e.IsDir() {
				continue
			}
			camino := path.Join(e.Name(), "proveedor.yaml")
			datos, err := fs.ReadFile(f.FS, camino)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			n := c.nube(e.Name())
			if err != nil {
				n.Errores = append(n.Errores, ErrorArchivo{Ruta: ruta(f, camino), Err: err})
				continue
			}
			var p Proveedor
			if err := Decodificar(datos, &p); err != nil {
				n.Errores = append(n.Errores, ErrorArchivo{Ruta: ruta(f, camino), Err: err})
				continue
			}
			n.Proveedor = p
		}
	}
	for nombre, n := range c.Nubes {
		for _, f := range fuentes {
			leerRecetas(n, f, nombre)
			leerSueltos(n.Piezas, n, f, nombre, "piezas", LeerPieza)
			leerSueltos(n.Recursos, n, f, nombre, "recursos", LeerRecurso)
			leerSueltos(n.Listas, n, f, nombre, "listas", LeerLista)
			leerSueltos(n.Tarifas, n, f, nombre, "tarifas", LeerTarifa)
			leerSueltos(n.Simulacros, n, f, nombre, "simulacros", LeerSimulacro)
			leerEmulador(n, f, nombre)
		}
		// GUARD -> Las variantes, cuando ya están todas las recetas: una
		// guardada vale también para la receta de serie.
		for _, f := range fuentes {
			leerVariantes(n, f, nombre)
		}
	}
	return c
}

func (c *Catalogo) nube(nombre string) *Nube {
	if n, ok := c.Nubes[nombre]; ok {
		return n
	}
	n := &Nube{
		Recetas:  map[string]Entrada[Receta]{},
		Piezas:   map[string]Entrada[Pieza]{},
		Recursos: map[string]Entrada[Recurso]{},
		Listas:   map[string]Entrada[Lista]{},
		Tarifas:  map[string]Entrada[Tarifa]{},

		Simulacros: map[string]Entrada[Simulacro]{},
	}
	c.Nubes[nombre] = n
	return n
}

func ruta(f Fuente, camino string) string {
	if f.Raiz == "" {
		return camino
	}
	return f.Raiz + "/" + camino
}

// CarpetaBorradores es donde están, en una fuente, las recetas sin fijar.
const CarpetaBorradores = "borradores"

// leerRecetas lee <proveedor>/recetas/<nombre>/receta.yaml y, después, los
// borradores: <proveedor>/borradores/<nombre>/receta.yaml.
func leerRecetas(n *Nube, f Fuente, prov string) {
	for _, carpeta := range []string{"recetas", CarpetaBorradores} {
		base := path.Join(prov, carpeta)
		dirs, err := fs.ReadDir(f.FS, base)
		if err != nil {
			continue
		}
		for _, d := range dirs {
			if !d.IsDir() {
				continue
			}
			dir := path.Join(base, d.Name())
			camino := path.Join(dir, "receta.yaml")
			datos, err := fs.ReadFile(f.FS, camino)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			e := Entrada[Receta]{Nombre: d.Name(), Ruta: ruta(f, camino), Fuente: f.Nombre, Borrador: carpeta == CarpetaBorradores, fsys: f.FS, dir: dir, camino: camino}
			// GUARD -> Un borrador no tapa a una receta que ya está: ni a una
			// de serie ni a una fijada.
			if _, hay := n.Recetas[d.Name()]; hay && e.Borrador {
				n.Errores = append(n.Errores, ErrorArchivo{Ruta: e.Ruta, Err: fmt.Errorf("ya hay una receta «%s»: este borrador no se usa", d.Name())})
				continue
			}
			if err == nil {
				e.Valor, err = LeerReceta(datos)
			}
			if err != nil {
				delete(n.Recetas, d.Name())
				n.Errores = append(n.Errores, ErrorArchivo{Ruta: e.Ruta, Err: err})
				continue
			}
			n.Recetas[d.Name()] = e
		}
	}
}

// leerEmulador lee <proveedor>/emulador.yaml; el de una fuente posterior
// sustituye entero al anterior.
func leerEmulador(n *Nube, f Fuente, prov string) {
	camino := path.Join(prov, "emulador.yaml")
	datos, err := fs.ReadFile(f.FS, camino)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	e := Entrada[Emulador]{Nombre: "emulador", Ruta: ruta(f, camino), Fuente: f.Nombre, fsys: f.FS, dir: prov, camino: camino}
	if err == nil {
		e.Valor, err = LeerEmulador(datos)
	}
	if err != nil {
		n.Emulador = nil
		n.Errores = append(n.Errores, ErrorArchivo{Ruta: e.Ruta, Err: err})
		return
	}
	n.Emulador = &e
}

// leerSueltos lee <proveedor>/<carpeta>/<nombre>.yaml.
func leerSueltos[T any](destino map[string]Entrada[T], n *Nube, f Fuente, prov, carpeta string, leer func([]byte) (T, error)) {
	dir := path.Join(prov, carpeta)
	archivos, err := fs.ReadDir(f.FS, dir)
	if err != nil {
		return
	}
	for _, a := range archivos {
		nombre, esYAML := strings.CutSuffix(a.Name(), ".yaml")
		if a.IsDir() || !esYAML {
			continue
		}
		camino := path.Join(dir, a.Name())
		e := Entrada[T]{Nombre: nombre, Ruta: ruta(f, camino), Fuente: f.Nombre, fsys: f.FS, dir: dir, camino: camino}
		datos, err := fs.ReadFile(f.FS, camino)
		if err == nil {
			e.Valor, err = leer(datos)
		}
		if err != nil {
			delete(destino, nombre)
			n.Errores = append(n.Errores, ErrorArchivo{Ruta: e.Ruta, Err: err})
			continue
		}
		destino[nombre] = e
	}
}

// -----------------------------------------------------------------------------
// REFERENCIAS
// Dentro de un archivo, otro se nombra como «aws/piezas/nat-crear» o solo
// «nat-crear»: el proveedor y la carpeta se pueden dejar fuera.
// -----------------------------------------------------------------------------

func (n *Nube) nombreDe(ref, carpeta string) string {
	ref = strings.TrimPrefix(ref, n.Proveedor.Proveedor+"/")
	return strings.TrimPrefix(ref, carpeta+"/")
}

// BuscarPieza resuelve una referencia a una pieza.
func (n *Nube) BuscarPieza(ref string) (Entrada[Pieza], bool) {
	e, ok := n.Piezas[n.nombreDe(ref, "piezas")]
	return e, ok
}

// BuscarTarifa resuelve una referencia a una tarifa.
func (n *Nube) BuscarTarifa(ref string) (Entrada[Tarifa], bool) {
	e, ok := n.Tarifas[n.nombreDe(ref, "tarifas")]
	return e, ok
}

// BuscarRecurso resuelve una referencia a un tipo de recurso.
func (n *Nube) BuscarRecurso(ref string) (Entrada[Recurso], bool) {
	e, ok := n.Recursos[n.nombreDe(ref, "recursos")]
	return e, ok
}

// BuscarLista resuelve una referencia a una lista.
func (n *Nube) BuscarLista(ref string) (Entrada[Lista], bool) {
	e, ok := n.Listas[n.nombreDe(ref, "listas")]
	return e, ok
}

// HayOrigenDeOpciones dice si «de» nombra una lista o un tipo de recurso.
func (n *Nube) HayOrigenDeOpciones(ref string) bool {
	if _, ok := n.BuscarLista(ref); ok {
		return true
	}
	_, ok := n.BuscarRecurso(ref)
	return ok
}

// CopiarA copia el archivo de la entrada y los ficheros de su carpeta (la
// de una receta) a destino, para tener una copia propia que editar.
func (e Entrada[T]) CopiarA(destino string) error {
	if e.fsys == nil {
		return fs.ErrNotExist
	}
	return fs.WalkDir(e.fsys, e.dir, func(camino string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(camino, e.dir), "/")
		if rel == "" {
			return os.MkdirAll(destino, 0o700)
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(destino, rel), 0o700)
		}
		datos, err := fs.ReadFile(e.fsys, camino)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(destino, rel), datos, 0o600)
	})
}

// Ejecutable busca una receta y, si no hay, una pieza con ese nombre, vista
// como una receta de su mismo formato: una pieza suelta se ejecuta, se sigue
// y se limpia igual que una receta.
func (n *Nube) Ejecutable(nombre string) (Entrada[Receta], bool) {
	if e, ok := n.Recetas[nombre]; ok {
		return e, true
	}
	p, ok := n.BuscarPieza(nombre)
	if !ok {
		return Entrada[Receta]{}, false
	}
	return Entrada[Receta]{
		Valor:  Receta{Nombre: p.Valor.Nombre, Cabecera: p.Valor.Cabecera},
		Nombre: p.Nombre, Ruta: p.Ruta, Fuente: p.Fuente,
		fsys: p.fsys, dir: p.dir, camino: p.camino,
	}, true
}

// Acciones son las piezas que se aplican a un tipo de recurso, por título.
func (n *Nube) Acciones(tipo string) []Entrada[Pieza] {
	var out []Entrada[Pieza]
	for _, p := range n.Piezas {
		if p.Valor.Sobre == tipo {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Valor.Titulo < out[j].Valor.Titulo })
	return out
}
