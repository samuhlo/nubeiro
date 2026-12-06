// =============================================================================
// [FLOW] DOCTOR
// Mira si el equipo está listo: el programa de cada proveedor y su versión, el
// reloj (las nubes rechazan peticiones firmadas con la hora desfasada) y las
// carpetas de nubeiro. Solo mira; no crea ni arregla nada.
// =============================================================================

package doctor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Estado de una fila.
type Estado int

const (
	Bien Estado = iota
	Desconocido
	Mal
)

// Fila es una cosa mirada. Codigo y Razon solo se rellenan cuando está Mal.
type Fila struct {
	Estado Estado
	Clave  string
	Valor  string
	Origen string
	Codigo string
	Razon  string
}

// Entorno es lo que el doctor necesita para mirar.
type Entorno struct {
	Lanzador    orden.Lanzador
	Proveedores []archivo.Proveedor
	Rutas       hogar.Rutas
	Home        string // para escribir las rutas con ~
	Ahora       time.Time
}

// Comprobar devuelve una fila por cosa mirada, en este orden: proveedores,
// reloj, configuración, estado, perfil y preferencias.
func Comprobar(ctx context.Context, e Entorno) []Fila {
	var filas []Fila
	for _, p := range e.Proveedores {
		filas = append(filas, Programa(ctx, e.Lanzador, p))
	}
	filas = append(filas, reloj(ctx, e.Lanzador, e.Ahora))
	filas = append(filas, carpeta("configuración", e.Rutas.Config, e.Home))
	filas = append(filas, carpeta("estado", e.Rutas.Estado, e.Home))
	filas = append(filas, perfil(e.Rutas, e.Home), preferencias(e.Rutas, e.Home))
	return filas
}

// HayFallos dice si alguna fila está Mal.
func HayFallos(filas []Fila) bool {
	for _, f := range filas {
		if f.Estado == Mal {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// PROGRAMA DEL PROVEEDOR
// -----------------------------------------------------------------------------

// Programa mira si el programa de un proveedor está y qué versión tiene.
func Programa(ctx context.Context, l orden.Lanzador, p archivo.Proveedor) Fila {
	f := Fila{Clave: p.Programa, Origen: p.Version.Orden}
	args, err := orden.Partir(p.Version.Orden)
	if err != nil {
		f.Estado, f.Valor = Desconocido, "versión desconocida"
		return f
	}
	r, err := l.Lanzar(ctx, orden.Peticion{Args: args})
	if errors.Is(err, orden.ErrNoEncontrado) {
		f.Estado, f.Codigo = Mal, "PROGRAMA_NO_ENCONTRADO"
		f.Valor = "no instalado"
		f.Razon = p.Programa + " no está instalado o no está en PATH; instálalo con: nubeiro instalar " + p.Programa
		return f
	}
	version := ""
	if err == nil {
		version = leerVersion(p.Version.Patron, string(r.Salida)+string(r.Error))
	}
	if version == "" {
		f.Estado, f.Valor = Desconocido, "versión desconocida"
		return f
	}
	if p.VersionMinima == "" {
		f.Valor = version
		return f
	}
	f.Valor = version + " · mínima " + p.VersionMinima
	if compararVersiones(version, p.VersionMinima) < 0 {
		f.Estado, f.Codigo = Mal, "VERSION_ANTIGUA"
		f.Razon = version + " es anterior a " + p.VersionMinima
	}
	return f
}

// leerVersion saca el primer grupo del patrón; vacío si no casa.
func leerVersion(patron, texto string) string {
	re, err := regexp.Compile(patron)
	if err != nil {
		return ""
	}
	m := re.FindStringSubmatch(texto)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSuffix(m[1], ".")
}

// compararVersiones compara versiones de números con puntos: «2.9» < «2.15».
// Lo que falta cuenta como cero, así que «2.15» == «2.15.0».
func compararVersiones(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(pa), len(pb)); i++ {
		na, nb := numero(pa, i), numero(pb, i)
		if na != nb {
			if na < nb {
				return -1
			}
			return 1
		}
	}
	return 0
}

func numero(partes []string, i int) int {
	if i >= len(partes) {
		return 0
	}
	n, _ := strconv.Atoi(partes[i])
	return n
}

// -----------------------------------------------------------------------------
// RELOJ
// -----------------------------------------------------------------------------

const relojOrden = "timedatectl show --property=NTPSynchronized --value"

func reloj(ctx context.Context, l orden.Lanzador, ahora time.Time) Fila {
	hora := ahora.Format("15:04")
	f := Fila{Clave: "reloj", Origen: "timedatectl"}
	args, _ := orden.Partir(relojOrden)
	r, err := l.Lanzar(ctx, orden.Peticion{Args: args})
	switch {
	case err != nil || r.Codigo != 0:
		f.Estado, f.Valor = Desconocido, "desconocido · "+hora
	case strings.TrimSpace(string(r.Salida)) == "yes":
		f.Valor = "sincronizado · " + hora
	default:
		f.Estado, f.Codigo = Mal, "RELOJ_SIN_SINCRONIZAR"
		f.Valor = "sin sincronizar · " + hora
		f.Razon = "con la hora desfasada la nube rechaza las peticiones; activa ntp con timedatectl set-ntp true"
	}
	return f
}

// -----------------------------------------------------------------------------
// CARPETAS
// -----------------------------------------------------------------------------

func carpeta(clave, ruta, home string) Fila {
	f := Fila{Clave: clave, Origen: "hogar", Valor: conTilde(ruta, home)}
	info, err := os.Stat(ruta)
	switch {
	case errors.Is(err, os.ErrNotExist):
		f.Valor += " · se crea al usarla"
	case err != nil:
		f.Estado, f.Codigo, f.Razon = Mal, "CARPETA_NO_VALE", err.Error()
	case !info.IsDir():
		f.Estado, f.Codigo, f.Razon = Mal, "CARPETA_NO_VALE", f.Valor+" existe y no es una carpeta"
	default:
		if err := escribible(ruta); err != nil {
			f.Estado, f.Codigo, f.Razon = Mal, "CARPETA_NO_VALE", f.Valor+" no deja escribir"
		}
	}
	return f
}

// escribible prueba a crear y borrar un fichero vacío en la carpeta.
func escribible(dir string) error {
	tmp, err := os.CreateTemp(dir, ".doctor-*")
	if err != nil {
		return err
	}
	tmp.Close()
	return os.Remove(tmp.Name())
}

// conTilde escribe la ruta con ~ si está dentro del home.
func conTilde(ruta, home string) string {
	if home == "" {
		return ruta
	}
	rel, err := filepath.Rel(home, ruta)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ruta
	}
	return fmt.Sprintf("~/%s", filepath.ToSlash(rel))
}

// -----------------------------------------------------------------------------
// PERFIL Y PREFERENCIAS
// -----------------------------------------------------------------------------

func perfil(r hogar.Rutas, home string) Fila {
	f := Fila{Clave: "perfil", Origen: "perfil"}
	p, err := hogar.LeerPerfil(r)
	switch {
	case os.IsNotExist(err):
		f.Origen, f.Valor = "hogar", conTilde(r.ArchivoPerfil(), home)+" · se crea al usarlo"
	case err != nil:
		f.Estado, f.Codigo = Mal, "PERFIL_ROTO"
		f.Razon = conTildeEn(err.Error(), r.Config, home)
	default:
		f.Valor = "alumno " + p.Alumno
		if p.Region != "" {
			f.Valor += " · región " + p.Region
		}
	}
	return f
}

func preferencias(r hogar.Rutas, home string) Fila {
	f := Fila{Clave: "preferencias", Origen: "hogar"}
	p, err := hogar.LeerPreferencias(r)
	if err != nil {
		f.Estado, f.Codigo = Mal, "PREFERENCIAS_ROTAS"
		f.Razon = conTildeEn(err.Error(), r.Config, home)
		return f
	}
	f.Valor = "ver órdenes " + string(p.VerOrdenes)
	return f
}

// conTildeEn cambia la ruta por su forma con ~ dentro de un texto.
func conTildeEn(texto, ruta, home string) string {
	return strings.ReplaceAll(texto, ruta, conTilde(ruta, home))
}
