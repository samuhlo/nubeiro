package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/pantalla"
)

// =============================================================================
// [FLOW] VERSIÓN NUEVA
// La pantalla dice si hay una versión más nueva publicada en el canal y la
// pone en uso sin salir a escribir la orden. Preguntar es lo mismo que hace
// «nubeiro actualizar --en-seco», con poco tiempo de espera; lo que contesta
// queda apuntado unas horas para no salir a la red cada vez que se abre.
// =============================================================================

const (
	// cadaCuantoSeMira es lo que vale lo apuntado; tras un fallo se espera
	// menos para volver a probar.
	cadaCuantoSeMira   = 6 * time.Hour
	trasUnFalloSeMira  = 30 * time.Minute
	esperaAlMirar      = 4 * time.Second
	archivoDeLaNovedad = "novedad.json"
)

// novedad es lo último que se supo del canal, tal como se apunta.
type novedad struct {
	Mirado    time.Time `json:"mirado"`
	Instalada string    `json:"instalada"` // la versión en uso cuando se miró
	Canal     string    `json:"canal"`
	Ultima    string    `json:"ultima,omitempty"` // la más nueva del canal
	AlDia     bool      `json:"al_dia"`
	Fallo     string    `json:"fallo,omitempty"` // por qué no se pudo mirar
}

func (a *app) rutaNovedad() string { return filepath.Join(a.rutas.Estado, archivoDeLaNovedad) }

// novedadApuntada es lo apuntado, si es de la instalación de ahora.
// GUARD -> Lo apuntado con otra versión en uso (antes de actualizar o de
// volver) ya no dice nada: se trata como si no se hubiera mirado.
func (a *app) novedadApuntada(e entrega.Estado) (novedad, bool) {
	var n novedad
	datos, err := os.ReadFile(a.rutaNovedad())
	if err != nil || json.Unmarshal(datos, &n) != nil {
		return novedad{}, false
	}
	return n, n.Instalada == e.Version && n.Canal == string(e.Canal)
}

// mirarNovedad dice lo que se sabe de las versiones del canal. Según cómo se
// pida, pregunta o no: lo sabido nunca sale a la red.
func (a *app) mirarNovedad(como pantalla.Mirar) pantalla.Novedad {
	return a.mirarNovedadCon(como, true)
}

// mirarNovedadCon es mirarNovedad; sin apuntar, lo que se pregunta no se
// guarda: es como mira el doctor, que no escribe nada.
func (a *app) mirarNovedadCon(como pantalla.Mirar, apuntar bool) pantalla.Novedad {
	if a.entrega == nil {
		return pantalla.Novedad{}
	}
	e, hay, err := a.entrega.Estado()
	if err != nil || !hay {
		return pantalla.Novedad{}
	}
	n, apuntada := a.novedadApuntada(e)
	vale := cadaCuantoSeMira
	if n.Fallo != "" {
		vale = trasUnFalloSeMira
	}
	fresca := apuntada && a.ahora().Sub(n.Mirado) < vale
	if como == pantalla.LoSabido || (como == pantalla.SiHaceFalta && fresca) {
		if !apuntada {
			return pantalla.Novedad{Canal: string(e.Canal)}
		}
		return a.novedadParaVer(n)
	}
	if pr, err := hogar.LeerPreferencias(a.rutas); err == nil && !pr.MiraVersiones() && como != pantalla.Ahora {
		return pantalla.Novedad{Canal: string(e.Canal), Texto: "no se mira: mirar_versiones está en «no»"}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), esperaAlMirar)
	defer cancelar()
	n = novedad{Mirado: a.ahora(), Instalada: e.Version, Canal: string(e.Canal)}
	plan, err := a.entrega.Planear(ctx, entrega.Peticion{})
	if err != nil {
		n.Fallo = motivoCorto(err)
	} else {
		n.Ultima, n.AlDia = plan.Entrega.Version.String(), plan.AlDia
	}
	// GUARD -> Si no se puede apuntar se pregunta otra vez la próxima; no es
	// motivo para dejar de decir lo que se acaba de saber.
	if datos, err := json.Marshal(n); err == nil && apuntar {
		if os.MkdirAll(a.rutas.Estado, 0o700) == nil {
			_ = os.WriteFile(a.rutaNovedad(), append(datos, '\n'), 0o600)
		}
	}
	return a.novedadParaVer(n)
}

// novedadParaVer escribe lo apuntado como lo enseña la pantalla.
func (a *app) novedadParaVer(n novedad) pantalla.Novedad {
	v := pantalla.Novedad{Canal: n.Canal, Version: n.Ultima}
	switch {
	case n.Fallo != "":
		v.Texto = "no se pudo mirar · " + n.Fallo
	case n.AlDia:
		v.Sabe, v.Texto = true, "al día · mirado "+ejecucion.Cuando(n.Mirado, a.ahora())
	default:
		v.Sabe, v.Hay, v.Texto = true, true, n.Ultima+" disponible"
	}
	return v
}

// motivoCorto deja el fallo de mirar el canal en pocas palabras.
func motivoCorto(err error) string {
	var f entrega.Fallo
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "el canal no contesta"
	case errors.As(err, &f):
		return strings.ToLower(strings.ReplaceAll(f.Codigo, "_", " "))
	}
	return "sin red"
}

// Novedad dice a la pantalla si hay una versión más nueva en el canal.
func (f *fuente) Novedad(como pantalla.Mirar) pantalla.Novedad { return f.a.mirarNovedad(como) }

// Reabrir dice si, tras actualizar o volver desde la vista de sistema, la
// versión en uso ya no es la de este proceso.
// GUARD -> Solo si este proceso es el nubeiro instalado: uno lanzado desde
// otro sitio (el de desarrollo) no se cambia por el instalado a media sesión.
func (f *fuente) Reabrir() bool {
	a := f.a
	if a.entrega == nil || f.versionAlLanzar == "" {
		return false
	}
	e, hay, err := a.entrega.Estado()
	if err != nil || !hay || e.Version == f.versionAlLanzar {
		return false
	}
	yo, err := a.esteEjecutable()
	if err != nil {
		return false
	}
	dentro, err := filepath.Rel(a.entrega.Raiz, yo)
	return err == nil && !strings.HasPrefix(dentro, "..") && !filepath.IsAbs(dentro)
}

func (a *app) esteEjecutable() (string, error) {
	if a.ejecutable != nil {
		return a.ejecutable()
	}
	yo, err := os.Executable()
	if err != nil {
		return "", err
	}
	// El enlace de ~/.local/bin apunta a la versión en uso: se mira el
	// fichero de verdad.
	return filepath.EvalSymlinks(yo)
}

// reabrirse cambia este proceso por el nubeiro que está ahora en uso, en la
// vista de sistema: es lo que queda tras actualizar desde la pantalla.
func (a *app) reabrirse() error {
	enlace := filepath.Join(a.rutas.Enlaces, "nubeiro")
	args := []string{enlace, "-vista", "sistema"}
	if a.reabrir != nil {
		return a.reabrir(args)
	}
	return syscall.Exec(enlace, args, os.Environ())
}
