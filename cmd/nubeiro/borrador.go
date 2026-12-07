package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] BORRADORES: QUITAR Y FIJAR
// Lo que se crea desde nubeiro, a mano o con la ia, nace borrador: está en
// ~/.config/nubeiro/<proveedor>/borradores/ y se usa como cualquier receta.
// Fijarlo lo pasa a recetas/, con las demás; quitarlo borra su carpeta. Ser
// borrador es estar en ese sitio, no una clave del archivo: el formato de
// receta no sabe nada de esto (ADR 0009).
// =============================================================================

// esUnBorrador es la línea que dice qué hacer con una receta recién creada.
func esUnBorrador(nombre string) string {
	return "es un borrador: si te convence, «nubeiro receta fijar " + nombre + "»; si no, «nubeiro receta quitar " + nombre + "»"
}

// esDeLaReceta dice si una ruta del catálogo es de la carpeta de esa receta,
// fijada o sin fijar.
func esDeLaReceta(ruta, nombre string) bool {
	return strings.Contains(ruta, "/recetas/"+nombre+"/") || strings.Contains(ruta, "/"+archivo.CarpetaBorradores+"/"+nombre+"/")
}

// recetaPropia busca una receta (no una pieza) y exige que sea del usuario:
// las de serie van dentro del binario y ni se quitan ni se fijan.
func (a *app) recetaPropia(nombre, paraQue string) (*archivo.Nube, archivo.Entrada[archivo.Receta], error) {
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		e, ok := n.Recetas[nombre]
		if !ok {
			continue
		}
		if e.Fuente != "propia" {
			return nil, e, &errorOrden{1, "DE_SERIE", []string{"receta", nombre, "reason", "es de serie: " + paraQue}}
		}
		return n, e, nil
	}
	return nil, archivo.Entrada[archivo.Receta]{}, &errorOrden{1, "NO_EXISTE", []string{"receta", nombre, "reason", "no hay ninguna receta «" + nombre + "»; mira «nubeiro recetas»"}}
}

// quitarReceta borra la carpeta de una receta propia y dice qué ha quitado y
// con qué consecuencia. No toca nada de la cuenta.
func (a *app) quitarReceta(nombre string) (quitada, nota string, err error) {
	n, e, err := a.recetaPropia(nombre, "solo se quitan las tuyas")
	if err != nil {
		// Lo que no está en el catálogo puede seguir ocupando su carpeta.
		if dir, hay := a.carpetaSinUso(nombre); hay {
			if errBorrar := os.RemoveAll(dir); errBorrar != nil {
				return "", "", &errorOrden{1, "NO_SE_QUITA", []string{"receta", nombre, "reason", errBorrar.Error()}}
			}
			return a.conTilde(dir), "no se usaba", nil
		}
		return "", "", err
	}
	prov := n.Proveedor.Proveedor
	_, errSerie := fs.Stat(catalogo.FS, prov+"/recetas/"+nombre+"/receta.yaml")
	deSerieDebajo := errSerie == nil
	// GUARD -> Seguir y limpiar una ejecución necesitan su receta. Si debajo
	// queda la de serie, o solo calcula, no hay nada que perder.
	if !deSerieDebajo && !ejecucion.SoloCalcula(e.Valor) {
		ejs, _ := ejecucion.Ejecuciones(a.rutas.Ejecuciones)
		for _, ej := range ejs {
			if ej.Receta != nombre || ej.Proveedor != prov {
				continue
			}
			switch ej.Estado {
			case ejecucion.EnMarcha, ejecucion.AMedias, ejecucion.Hecha:
				return "", "", &errorOrden{1, "TIENE_EJECUCIONES", []string{"receta", nombre, "reason",
					"la ejecución " + ej.Numero + " está «" + string(ej.Estado) + "» y sin su receta no se sigue ni se limpia; antes: nubeiro limpiar " + ej.Numero}}
			}
		}
	}
	dir := filepath.Join(a.rutas.Config, filepath.FromSlash(e.Dir()))
	// BLINDAJE -> Solo se borra la carpeta de esa receta, dentro de la
	// configuración: nunca una ruta que salga de otro sitio.
	dentro, errRel := filepath.Rel(a.rutas.Config, dir)
	if errRel != nil || strings.HasPrefix(dentro, "..") || filepath.Base(dir) != nombre || len(strings.Split(filepath.ToSlash(dentro), "/")) != 3 {
		return "", "", &errorOrden{1, "NO_SE_QUITA", []string{"receta", nombre, "reason", "su carpeta no es la de una receta propia: " + a.conTilde(dir)}}
	}
	if err := os.RemoveAll(dir); err != nil {
		return "", "", &errorOrden{1, "NO_SE_QUITA", []string{"receta", nombre, "reason", err.Error()}}
	}
	if deSerieDebajo {
		// Sus variantes guardadas valen también para la de serie: se quedan.
		return a.conTilde(dir), "tu copia: vuelve la de serie", nil
	}
	variantes := filepath.Join(a.rutas.Config, prov, "variantes", nombre+".yaml")
	if err := os.Remove(variantes); err == nil {
		nota = "con sus variantes guardadas"
	}
	return a.conTilde(dir), nota, nil
}

// carpetaSinUso busca la carpeta de una receta del usuario que el catálogo
// no usa: un borrador que no se lee (el yaml que devolvió la ia no se
// entiende) o al que tapa otra receta con su nombre, o una fijada que se
// rompió. Sin receta en el catálogo no hay ejecución que seguir con ella.
// BLINDAJE -> El nombre tiene que ser de receta (sin barras ni puntos): con
// él se arma una ruta que se borra entera.
func (a *app) carpetaSinUso(nombre string) (string, bool) {
	if !reNombre.MatchString(nombre) {
		return "", false
	}
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		usada := ""
		if e, ok := cat.Nubes[prov].Recetas[nombre]; ok && e.Fuente == "propia" {
			usada = filepath.Join(a.rutas.Config, filepath.FromSlash(e.Dir()))
		}
		for _, carpeta := range []string{archivo.CarpetaBorradores, "recetas"} {
			dir := filepath.Join(a.rutas.Config, prov, carpeta, nombre)
			if _, err := os.Stat(filepath.Join(dir, "receta.yaml")); err == nil && dir != usada {
				return dir, true
			}
		}
	}
	return "", false
}

// fijarReceta pasa un borrador a recetas/, con sus ficheros, y dice dónde queda.
func (a *app) fijarReceta(nombre string) (string, error) {
	n, e, err := a.recetaPropia(nombre, "ya está en el catálogo")
	if err != nil {
		return "", err
	}
	if !e.Borrador {
		return "", &errorOrden{1, "YA_FIJADA", []string{"receta", nombre, "reason", "ya está fijada, con las demás"}}
	}
	recetas := filepath.Join(a.rutas.Config, n.Proveedor.Proveedor, "recetas")
	if err := os.MkdirAll(recetas, 0o700); err != nil {
		return "", &errorOrden{1, "NO_SE_FIJA", []string{"receta", nombre, "reason", err.Error()}}
	}
	destino := filepath.Join(recetas, nombre)
	if err := os.Rename(filepath.Join(a.rutas.Config, filepath.FromSlash(e.Dir())), destino); err != nil {
		return "", &errorOrden{1, "NO_SE_FIJA", []string{"receta", nombre, "reason", err.Error()}}
	}
	return a.conTilde(destino), nil
}

// recetaQuitarOFijar son las dos órdenes del modo plano.
//
//	nubeiro receta quitar <nombre>
//	nubeiro receta fijar <nombre>
func (a *app) recetaQuitarOFijar(que string, args []string) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return a.fallo(2, "FALTA_RECETA", "reason", "di cuál: nubeiro receta "+que+" <nombre>")
	}
	nombre := args[0]
	var fila plano.Fila
	if que == "fijar" {
		ruta, err := a.fijarReceta(nombre)
		if err != nil {
			return a.informar(err)
		}
		fila = plano.Fila{Marca: plano.Ok, Clave: "fijada", Valor: ruta + " · ya está con las demás"}
	} else {
		ruta, nota, err := a.quitarReceta(nombre)
		if err != nil {
			return a.informar(err)
		}
		fila = plano.Fila{Marca: plano.Ok, Clave: "quitada", Valor: strings.TrimSuffix(ruta+" · "+nota, " · ")}
	}
	fmt.Fprintln(a.sal, "nubeiro · receta "+que+" · "+nombre)
	plano.Escribir(a.sal, []plano.Fila{fila})
	return 0
}
