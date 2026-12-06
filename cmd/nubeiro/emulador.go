package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/emulador"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] EMULADOR
// nubeiro emulador [estado|arrancar|parar|vaciar]: el emulador de la nube,
// en el equipo que se diga con --en (el del homelab, por ssh) o, si se pide,
// en este. Arrancar deja además su contexto al día (ADR 0008).
// =============================================================================

// emulador mira, arranca, para o vacía el emulador.
//
//	nubeiro emulador [estado]
//	nubeiro emulador arrancar [--en <equipo>|aqui] [--reconstruir] [--ordenes] [--en-seco]
//	nubeiro emulador parar|vaciar [--ordenes] [--en-seco]
func (a *app) emulador(args []string) int {
	fs := flag.NewFlagSet("emulador", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	ordenes := fs.Bool("ordenes", false, "enseña las órdenes")
	enSeco := fs.Bool("en-seco", false, "enseña lo que haría")
	reconstruir := fs.Bool("reconstruir", false, "construye la imagen otra vez")
	en := fs.String("en", "", "el equipo donde corre, o aqui")
	sueltos, err := leerOpciones(fs, args)
	if err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error())
	}
	que := "estado"
	if len(sueltos) > 0 {
		que = sueltos[0]
	}
	if len(sueltos) > 1 || (que != "estado" && que != "arrancar" && que != "parar" && que != "vaciar") {
		return a.fallo(2, "ORDEN_NO_VALE", "reason", "nubeiro emulador [estado|arrancar|parar|vaciar]")
	}
	m, err := a.motorEmulador(*en)
	var sinEquipo *errSinEquipo
	if errors.As(err, &sinEquipo) && que == "estado" {
		// Mirar no arranca nada: sin saber dónde, se dice y ya.
		fmt.Fprintln(a.sal, "nubeiro · emulador")
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Nada, Clave: "emulador", Valor: "sin arrancar · di dónde con «nubeiro emulador arrancar --en <equipo>»"}})
		return 0
	}
	if err != nil {
		return a.informar(err)
	}
	cabecera := "nubeiro · emulador"
	if que != "estado" {
		cabecera += " · " + que
	}
	if m.En != "" {
		cabecera += " · " + m.En
	}
	fmt.Fprintln(a.sal, cabecera)

	if *enSeco {
		fmt.Fprintln(a.sal, "en seco · no se lanza nada")
		var plan []string
		if que == "parar" || que == "vaciar" {
			plan = append(plan, m.PlanParar()...)
		}
		if que == "arrancar" || que == "vaciar" {
			plan = append(plan, m.Plan()...)
		}
		for _, o := range plan {
			fmt.Fprintln(a.sal, "       $ "+o)
		}
		return 0
	}

	m.Avisar = func(p contexto.Paso) {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Esperando, Clave: p.Clave, Valor: p.Valor}})
	}
	ctx := context.Background()
	var pasos []contexto.Paso
	switch que {
	case "estado":
		pasos, err = m.Estado(ctx)
	case "parar":
		pasos, err = m.Parar(ctx)
	case "arrancar", "vaciar":
		if que == "vaciar" {
			pasos, err = m.Parar(ctx)
		}
		if err == nil {
			var mas []contexto.Paso
			var g contexto.Guardado
			mas, g, err = m.Arrancar(ctx, *reconstruir)
			pasos = append(pasos, mas...)
			if err == nil {
				err = a.guardarEmulador(m, g)
			}
		}
	}
	filas := make([]plano.Fila, len(pasos))
	for i, p := range pasos {
		filas[i] = filaDePaso(p, *ordenes)
		if p.Estado == contexto.PasoNota {
			filas[i].Marca = plano.Nada
		}
	}
	plano.Escribir(a.sal, filas)
	if err != nil {
		return a.informar(err)
	}
	if que == "arrancar" || que == "vaciar" {
		fmt.Fprintf(a.sal, "trabaja ahí con «nubeiro contexto %s», o añade «--contexto %s» a una orden\n", m.Def.Contexto, m.Def.Contexto)
	}
	return 0
}

var nombreDeEquipo = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.@-]*$`)

// aqui es cómo se dice, en --en y en el contexto guardado, que el emulador
// corre en este equipo.
const aqui = "aqui"

// errSinEquipo: no se sabe en qué equipo corre el emulador. No se arranca en
// este por las buenas: el que usa nubeiro puede no aguantarlo.
type errSinEquipo struct{}

func (*errSinEquipo) Error() string {
	return "di en qué equipo corre el emulador: «nubeiro emulador arrancar --en <equipo>», con el nombre con el que entras por ssh; «--en aqui» es este equipo"
}

// motorEmulador monta el motor del emulador del primer proveedor que lo
// tiene. en es el equipo pedido; vacío, el que quedó guardado en su contexto.
func (a *app) motorEmulador(en string) (*emulador.Motor, error) {
	cat := a.catalogo()
	for _, nombre := range cat.Nombres() {
		n := cat.Nubes[nombre]
		if n.Emulador == nil {
			continue
		}
		if avisos := erroresDe(n.ValidarTodo(archivo.OpcionesValidar{}), n.Emulador.Ruta); len(avisos) > 0 {
			return nil, &errorOrden{1, "CATALOGO_ROTO", []string{"archivo", n.Emulador.Ruta, "reason", avisos[0]}}
		}
		libre := a.libre
		if libre == nil {
			libre = a.lanzador
		}
		eq := a.equipo()
		conocido := false
		if arch, err := contexto.LeerArchivo(a.rutas.ArchivoContextos()); err == nil {
			g, ok := arch.Contextos[n.Emulador.Valor.Contexto]
			conocido = ok && g.Perfil == n.Emulador.Valor.Contexto && g.Clase == n.Emulador.Valor.Clase
			if conocido && en == "" {
				en = g.En
			}
		}
		if en == "" {
			return nil, &errSinEquipo{}
		}
		// BLINDAJE -> El equipo acaba como argumento de ssh, venga de --en o
		// de contextos.yaml: un nombre, nunca algo que ssh lea como opción.
		if !nombreDeEquipo.MatchString(en) {
			return nil, &errorOrden{2, "OPCION_NO_VALE", []string{"opción", "--en", "reason", "«" + en + "» no es un nombre de equipo: el de ~/.ssh/config, o usuario@equipo"}}
		}
		if en == aqui {
			en = ""
		}
		return &emulador.Motor{
			Conocido: conocido,
			En:       en,
			Zocalo:   filepath.Join(a.dirZocalos(), fmt.Sprintf("nubeiro-emulador-%d.sock", n.Emulador.Valor.Puerto)),
			Escribir: escribirSecreto,
			Quitar:   os.Remove,
			Def:      n.Emulador.Valor, Proveedor: n.Proveedor,
			Lanzador: a.lanzador, Libre: libre, Equipo: eq,
			Hay:    a.tiene,
			Dormir: a.esperar,
			Ahora:  a.ahora,
			Leer:   os.ReadFile,
		}, nil
	}
	return nil, &errorOrden{1, "SIN_EMULADOR", []string{"reason", "el catálogo no tiene emulador de ninguna nube"}}
}

// erroresDe son los textos de los errores de un archivo.
func erroresDe(avisos []archivo.Aviso, ruta string) []string {
	var out []string
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError && av.Ruta == ruta {
			out = append(out, av.Texto)
		}
	}
	return out
}

// equipo es este equipo, visto por el emulador.
func (a *app) equipo() emulador.Equipo {
	eq := emulador.Equipo{Home: a.home, SO: a.so, Arq: a.arq, UID: a.uid, GID: a.gid}
	if eq.SO == "" {
		eq.SO, eq.Arq, eq.UID, eq.GID = runtime.GOOS, runtime.GOARCH, os.Getuid(), os.Getgid()
	}
	return eq
}

// esperar duerme, o hace como que duerme en las pruebas.
func (a *app) esperar(ctx context.Context, d time.Duration) error {
	if a.dormir != nil {
		return a.dormir(ctx, d)
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

// escribirSecreto deja un fichero traído de otro equipo, solo para su dueño.
func escribirSecreto(ruta string, datos []byte) error {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	return os.WriteFile(ruta, datos, 0o600)
}

// dirZocalos es donde va el fichero por el que se maneja el túnel. Su ruta
// no puede ser larga (ssh no admite más de unos cien bytes): la carpeta de
// ejecución del usuario si la hay, y si no la de estado.
func (a *app) dirZocalos() string {
	if a.zocalos != "" {
		return a.zocalos
	}
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return d
	}
	return a.rutas.Estado
}

// guardarEmulador deja el contexto del emulador en contextos.yaml, con el
// equipo donde corre. No lo elige: arrancar el emulador no cambia dónde se
// trabaja.
func (a *app) guardarEmulador(m *emulador.Motor, g contexto.Guardado) error {
	nombre := m.Def.Contexto
	if g.En = m.En; g.En == "" {
		g.En = aqui
	}
	if _, err := a.hogar(); err != nil {
		return &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	ruta := a.rutas.ArchivoContextos()
	arch, err := contexto.LeerArchivo(ruta)
	if err != nil {
		return &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	if arch.Contextos == nil {
		arch.Contextos = map[string]contexto.Guardado{}
	}
	arch.Contextos[nombre] = g
	if err := arch.Escribir(ruta); err != nil {
		return &errorOrden{1, "CONTEXTOS_ROTOS", []string{"reason", err.Error()}}
	}
	return nil
}

// falloEmulador pasa un fallo del motor a la línea [ERR].
func falloEmulador(err error) (*errorOrden, bool) {
	var sin *errSinEquipo
	if errors.As(err, &sin) {
		return &errorOrden{2, "FALTA_EQUIPO", []string{"reason", sin.Error()}}, true
	}
	var f *emulador.Fallo
	if !errors.As(err, &f) {
		return nil, false
	}
	return &errorOrden{1, f.Codigo, []string{f.Clave, f.Valor, "reason", f.Razon}}, true
}

// doctorEmulador es la fila del emulador en doctor. Solo la hay si existe un
// contexto de emulador: quien no lo usa no necesita docker.
func (a *app) doctorEmulador(ctx context.Context) (doctor.Fila, bool) {
	m, err := a.motorEmulador("")
	if err != nil {
		return doctor.Fila{}, false
	}
	arch, err := contexto.LeerArchivo(a.rutas.ArchivoContextos())
	if err != nil {
		return doctor.Fila{}, false
	}
	if g, ok := arch.Contextos[m.Def.Contexto]; !ok || g.Clase != m.Def.Clase {
		return doctor.Fila{}, false
	}
	fila := doctor.Fila{Clave: "emulador", Origen: m.Def.Programas[0]}
	valor, err := m.Doctor(ctx)
	var f *emulador.Fallo
	switch {
	case errors.As(err, &f):
		fila.Estado, fila.Codigo, fila.Razon = doctor.Mal, f.Codigo, f.Razon
	case err != nil:
		fila.Estado, fila.Codigo, fila.Razon = doctor.Mal, "EMULADOR_NO_SE_MIRA", err.Error()
	default:
		fila.Valor = valor
	}
	return fila, true
}

// emuladorDelCatalogo es el motor sin equipo: para saber qué emulador hay,
// no para lanzar nada.
func (a *app) emuladorDelCatalogo() (*emulador.Motor, error) {
	return a.motorEmulador(aqui)
}
