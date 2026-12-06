package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/pantalla"
)

// =============================================================================
// [UI] FUENTE DE LA PANTALLA
// Lo que la pantalla completa enseña y hace, sobre el mismo hogar, catálogo y
// contextos que el modo plano. La línea de contexto se guarda y solo se
// vuelve a preguntar al cargar una vista o tras conectar: pintar no llama a
// la nube.
// =============================================================================

type fuente struct {
	a     *app
	mu    sync.Mutex
	linea string
	real  bool
	hay   bool // ya se ha calculado la línea
}

func (f *fuente) Version() string { return version }

func (f *fuente) Linea() (string, bool) {
	f.mu.Lock()
	hay := f.hay
	f.mu.Unlock()
	if !hay {
		f.refrescar()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.linea, f.real
}

// refrescar vuelve a mirar el contexto actual y su sesión.
func (f *fuente) refrescar() (contexto.Contexto, contexto.Sesion, bool) {
	linea, real := "sin contextos", false
	defer func() {
		f.mu.Lock()
		f.linea, f.real, f.hay = linea, real, true
		f.mu.Unlock()
	}()
	e, err := f.a.entornoConexion("")
	if err != nil {
		linea = err.Error()
		return contexto.Contexto{}, contexto.Sesion{}, false
	}
	s := contexto.MirarSesion(context.Background(), f.a.lanzador, e.p, e.c, f.a.ahora())
	linea, real = contexto.Linea(e.c, s), bool(e.c.Real)
	return e.c, s, true
}

func (f *fuente) Inicio() pantalla.DatosInicio {
	d := pantalla.DatosInicio{Contexto: "sin contextos", Piezas: "una sola cosa", Explorar: "lo que hay", Comprobar: "¿está bien?"}
	if c, s, ok := f.refrescar(); ok {
		d.Contexto = c.Nombre + " · " + strings.SplitN(s.Texto(), " · ", 2)[0]
	}
	cat := f.a.catalogo()
	recetas, variantes := 0, 0
	for _, n := range cat.Nubes {
		recetas += len(n.Recetas)
		for _, r := range n.Recetas {
			variantes += len(r.Valor.Variantes.Claves)
		}
	}
	d.Recetas = fmt.Sprintf("%d · %s", recetas, contar(variantes, "variante", "variantes"))
	ejs, _ := ejecucion.Ejecuciones(f.a.rutas.Ejecuciones)
	medias := 0
	for _, e := range ejs {
		if e.Estado == ejecucion.AMedias || e.Estado == ejecucion.EnMarcha {
			medias++
		}
	}
	switch {
	case len(ejs) == 0:
		d.Ejecuciones = "ninguna"
	case medias == 0:
		d.Ejecuciones = contar(len(ejs), "hecha", "hechas")
	default:
		d.Ejecuciones = fmt.Sprintf("%d a medias", medias)
	}
	return d
}

func (f *fuente) Contextos() ([]pantalla.FilaContexto, error) {
	e, err := f.a.entornoConexion("")
	if err != nil && !strings.Contains(err.Error(), "no hay contextos") {
		return nil, err
	}
	provs, err := f.a.proveedores()
	if err != nil {
		return nil, err
	}
	h, err := f.a.hogar()
	if err != nil {
		return nil, err
	}
	arch, err := contexto.LeerArchivo(h.Rutas.ArchivoContextos())
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	cs, err := contexto.Listar(ctx, f.a.lanzador, provs, arch, h.Perfil.Region)
	if err != nil {
		return nil, err
	}
	filas := make([]pantalla.FilaContexto, len(cs))
	var wg sync.WaitGroup
	for i, c := range cs {
		filas[i] = pantalla.FilaContexto{Nombre: c.Nombre, Resumen: resumen(c, false), Origen: c.Origen,
			Actual: c.Nombre == e.c.Nombre, Real: bool(c.Real), SSO: c.Clase == contexto.ClaseSSO}
		if c.SinPerfil {
			filas[i].Estado = "el perfil «" + c.Perfil + "» ya no existe"
			continue
		}
		p, err := proveedor(provs, c.Proveedor)
		if err != nil {
			filas[i].Estado = "desconocido"
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := contexto.MirarSesion(ctx, f.a.lanzador, p, c, f.a.ahora())
			filas[i].Estado, filas[i].Orden = s.Texto(), s.Orden
			// MOTIVO -> La sesión del actual ya está mirada: la línea de
			// contexto sale de aquí sin volver a preguntar.
			if filas[i].Actual {
				f.mu.Lock()
				f.linea, f.real, f.hay = contexto.Linea(c, s), bool(c.Real), true
				f.mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return filas, nil
}

func (f *fuente) Usar(nombre string) error {
	e, err := f.a.entornoConexion(nombre)
	if err != nil {
		return err
	}
	e.arch.Actual = nombre
	if err := e.arch.Escribir(e.ruta); err != nil {
		return err
	}
	f.refrescar()
	return nil
}

func (f *fuente) Pegado(nombre string) ([]archivo.ClaveCredencial, string, error) {
	e, err := f.a.entornoConexion(nombre)
	if err != nil {
		return nil, "", err
	}
	clase, inicia, err := e.clase()
	if err != nil {
		return nil, "", err
	}
	if inicia {
		return nil, "", errors.New("«" + nombre + "» se conecta con sso; pulsa s")
	}
	return e.p.Contextos.Conectar.Claves, e.p.Contextos.Clases[clase].Como, nil
}

func (f *fuente) Pegar(nombre, texto string) ([]contexto.Paso, error) {
	e, err := f.a.entornoConexion(nombre)
	if err != nil {
		return nil, err
	}
	clase, _, err := e.clase()
	if err != nil {
		return nil, err
	}
	pasos, err := f.a.pegarEn(context.Background(), e, clase, texto)
	f.refrescar()
	return pasos, err
}

func (f *fuente) Sesion(nombre string) (*exec.Cmd, error) {
	e, err := f.a.entornoConexion(nombre)
	if err != nil {
		return nil, err
	}
	inicia := e.p.Contextos.Clases[e.c.Clase].Inicia
	if inicia == "" {
		return nil, nil
	}
	args, err := orden.Partir(strings.ReplaceAll(inicia, "{perfil}", e.c.Perfil))
	if err != nil {
		return nil, err
	}
	return exec.Command(args[0], args[1:]...), nil
}

func (f *fuente) TrasSesion(nombre string) ([]contexto.Paso, error) {
	e, err := f.a.entornoConexion(nombre)
	if err != nil {
		return nil, err
	}
	inicia := strings.ReplaceAll(e.p.Contextos.Clases[e.c.Clase].Inicia, "{perfil}", e.c.Perfil)
	hecho := []contexto.Paso{{Clave: "sesión", Valor: "iniciada con «" + inicia + "»", Orden: inicia}}
	pasos, g := contexto.ComprobarConexion(context.Background(), f.a.lanzador, e.p, e.c, e.c.Clase, hecho, e.c.RegionOrigen, f.a.ahora())
	err = f.a.guardarConexion(e, g)
	f.refrescar()
	return pasos, err
}

// -----------------------------------------------------------------------------
// ENTRADA DE LA PANTALLA
// -----------------------------------------------------------------------------

// pantallaCompleta abre la pantalla, o la pinta una vez si no hay terminal o
// se pide -once.
//
//	nubeiro [-once] [-vista inicio|contexto]
func (a *app) pantallaCompleta(args []string) int {
	fs := flag.NewFlagSet("nubeiro", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	once := fs.Bool("once", false, "pintar una vez y salir")
	vista := fs.String("vista", "inicio", "inicio o contexto")
	if err := fs.Parse(args); err != nil {
		return a.fallo(2, "OPCION_NO_VALE", "reason", err.Error()+"; mira «nubeiro ayuda»")
	}
	f := &fuente{a: a}
	if *once || !a.tty {
		ancho, _ := strconv.Atoi(os.Getenv("COLUMNS"))
		if err := pantalla.UnaVez(a.sal, f, *vista, ancho, a.tty); err != nil {
			return a.fallo(2, "VISTA_NO_EXISTE", "vista", *vista, "reason", err.Error())
		}
		return 0
	}
	if err := pantalla.Ejecutar(f, *vista); err != nil {
		return a.fallo(1, "PANTALLA_FALLA", "reason", err.Error())
	}
	return 0
}
