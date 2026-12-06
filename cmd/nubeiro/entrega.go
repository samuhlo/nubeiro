package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// repositorio es donde se publican las versiones de nubeiro.
const repositorio = "samuhlo/nubeiro"

// instaladorDelSistema consulta las releases de GitHub e instala en las
// carpetas del usuario.
// MOTIVO -> NUBEIRO_RELEASES_API existe para probar el instalador contra un
// servidor de este equipo; fuera de HTTPS solo se acepta 127.0.0.1.
func instaladorDelSistema(r hogar.Rutas) *entrega.Instalador {
	api := os.Getenv("NUBEIRO_RELEASES_API")
	if api == "" {
		api = "https://api.github.com"
	}
	return &entrega.Instalador{
		Cliente: &http.Client{
			Timeout: 5 * time.Minute,
			// GUARD -> GitHub redirige las descargas a otro servidor: tampoco
			// ahí se sale de HTTPS.
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return errors.New("demasiadas redirecciones")
				}
				return entrega.URLSegura(req.URL.String())
			},
		},
		API:        api,
		Repo:       repositorio,
		Plataforma: runtime.GOOS + "-" + runtime.GOARCH,
		Raiz:       r.Programa,
		Enlaces:    r.Enlaces,
		Agente:     "nubeiro/" + version,
		Arranca:    entrega.ArrancaDeVerdad,
	}
}

// falloEntrega escribe un fallo del instalador con su código.
func (a *app) falloEntrega(err error) int {
	var f entrega.Fallo
	if errors.As(err, &f) {
		return a.fallo(1, f.Codigo, "reason", f.Motivo)
	}
	return a.fallo(1, "NO_SE_INSTALA", "reason", err.Error())
}

// instalar baja una versión publicada y la pone en uso. Es también
// «actualizar», que exige una instalación y no hace nada si ya está al día.
//
//	nubeiro instalar|actualizar [--canal preview|estable] [--version v] [--en-seco]
func (a *app) instalar(orden string, args []string) int {
	uso := "nubeiro " + orden + " [--canal preview|estable] [--version 0.1.0] [--en-seco]"
	fs := flag.NewFlagSet(orden, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	canal := fs.String("canal", "", "preview o estable")
	pedida := fs.String("version", "", "una versión concreta")
	enSeco := fs.Bool("en-seco", false, "enseña lo que haría")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", uso)
	}
	if *canal != "" && *pedida != "" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "--canal y --version no van juntos: una versión concreta no se elige por canal")
	}
	p := entrega.Peticion{Version: *pedida}
	if *canal != "" {
		if p.Canal, err = entrega.LeerCanal(*canal); err != nil {
			return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
		}
	}
	if orden == "actualizar" {
		if _, hay, err := a.entrega.Estado(); err != nil {
			return a.falloEntrega(err)
		} else if !hay {
			return a.fallo(1, "SIN_INSTALACION", "reason", "este nubeiro no viene del instalador; instálalo con: curl -fsSL https://samuhlo.github.io/nubeiro/install.sh | bash")
		}
	}

	ctx := context.Background()
	plan, err := a.entrega.Planear(ctx, p)
	if err != nil {
		return a.falloEntrega(err)
	}
	nueva := plan.Entrega.Version.String()
	sufijoCanal := "canal " + string(plan.Canal)
	if orden == "actualizar" && plan.AlDia {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "al día", Valor: nueva, Origen: sufijoCanal}})
		return 0
	}

	titulo := nueva
	if plan.Instalada != "" && plan.Instalada != nueva {
		titulo = plan.Instalada + " → " + nueva
	}
	fmt.Fprintf(a.sal, "nubeiro · %s · %s\n", orden, titulo)
	marca := plano.Ok
	if *enSeco {
		marca = plano.Esperando
	}
	var filas []plano.Fila
	if plan.SinEstable {
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "canal", Valor: "aún no hay ninguna versión estable: se instala la preview"})
	}
	filas = append(filas, plano.Fila{Marca: marca, Clave: "versión", Valor: nueva, Origen: sufijoCanal})
	if !*enSeco {
		if err := a.entrega.Aplicar(ctx, plan); err != nil {
			return a.falloEntrega(err)
		}
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "suma", Valor: "SHA-256 comprobado", Origen: plan.Entrega.Binario.Nombre})
	}
	filas = append(filas, plano.Fila{Marca: marca, Clave: "en uso", Valor: a.conTilde(plan.Enlace), Origen: a.conTilde(filepath.Dir(plan.Destino))})
	if plan.Instalada != "" && plan.Instalada != nueva {
		filas = append(filas, plano.Fila{Marca: marca, Clave: "anterior", Valor: plan.Instalada, Origen: "nubeiro volver"})
	}
	if !enElPath(a.rutas.Enlaces) {
		filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "PATH", Valor: a.conTilde(a.rutas.Enlaces) + " no está en tu PATH: añádela para escribir solo «nubeiro»"})
	}
	plano.Escribir(a.sal, filas)
	if *enSeco {
		fmt.Fprintln(a.sal, "en seco: no se ha descargado ni escrito nada")
	}
	return 0
}

// enElPath dice si la carpeta está entre las del PATH.
func enElPath(carpeta string) bool {
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if d != "" && filepath.Clean(d) == filepath.Clean(carpeta) {
			return true
		}
	}
	return false
}

// volver pone en uso la versión anterior.
func (a *app) volver(args []string) int {
	if len(args) != 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro volver")
	}
	e, err := a.entrega.Volver()
	if err != nil {
		return a.falloEntrega(err)
	}
	plano.Escribir(a.sal, []plano.Fila{
		{Marca: plano.Ok, Clave: "en uso", Valor: e.Version, Origen: a.conTilde(filepath.Join(a.rutas.Enlaces, "nubeiro"))},
		{Marca: plano.Nada, Clave: "anterior", Valor: e.Anterior, Origen: "nubeiro volver"},
	})
	return 0
}

// desinstalar quita el programa. La configuración y las ejecuciones son del
// usuario y se quedan, salvo con --todo.
func (a *app) desinstalar(args []string) int {
	fs := flag.NewFlagSet("desinstalar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	todo := fs.Bool("todo", false, "quita también configuración y ejecuciones")
	confirmar := fs.String("confirmar", "", "la palabra nubeiro")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 0 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro desinstalar [--todo [--confirmar nubeiro]]")
	}
	// GUARD -> Lo del usuario solo se borra tras escribirlo, como en borrar y
	// limpiar; sin confirmar no se quita nada, tampoco el programa.
	if *todo {
		conf := *confirmar
		if conf == "" {
			fmt.Fprint(a.sal, "escribe nubeiro para borrar también tu configuración y tus ejecuciones: ")
			conf, _ = a.leerLinea()
			fmt.Fprintln(a.sal)
		}
		if strings.TrimSpace(conf) != "nubeiro" {
			return a.fallo(1, "SIN_CONFIRMAR", "reason", "no se ha escrito nubeiro; no se quita nada")
		}
	}
	quitado, err := a.entrega.Desinstalar()
	var filas []plano.Fila
	for _, ruta := range quitado {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "quitado", Valor: a.conTilde(ruta)})
	}
	if err == nil {
		for _, ruta := range []string{a.rutas.Config, a.rutas.Estado} {
			if _, e := os.Stat(ruta); e != nil {
				continue
			}
			if !*todo {
				filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "se queda", Valor: a.conTilde(ruta), Origen: "--todo lo quita"})
				continue
			}
			if err = os.RemoveAll(ruta); err != nil {
				break
			}
			filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "quitado", Valor: a.conTilde(ruta)})
		}
	}
	plano.Escribir(a.sal, filas)
	if err != nil {
		return a.falloEntrega(err)
	}
	if len(filas) == 0 {
		fmt.Fprintln(a.sal, "no había nada instalado")
	}
	return 0
}
