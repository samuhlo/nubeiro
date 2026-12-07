package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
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
	// versionAlLanzar es la versión que estaba en uso al pedir actualizar o
	// volver desde la vista de sistema.
	versionAlLanzar string
	// busca es el proveedor con cuyas palabras se busca; nil: aún no se ha mirado.
	busca *archivo.Proveedor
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
	d := pantalla.DatosInicio{Contexto: "sin contextos", Explorar: "sin conectar", Sistema: "listo", Fichas: map[string][]pantalla.Par{}}
	if c, s, ok := f.refrescar(); ok {
		d.Contexto = c.Nombre + " · " + strings.SplitN(s.Texto(), " · ", 2)[0]
		if c.Region != "" {
			d.Explorar = c.Region
		}
		d.Fichas["contexto"] = []pantalla.Par{{Clave: "actual", Valor: c.Nombre}, {Clave: "es", Valor: resumen(c, false)}, {Clave: "sesión", Valor: s.Texto()}}
		if s.Cuenta != "" {
			d.Fichas["contexto"] = append(d.Fichas["contexto"], pantalla.Par{Clave: "cuenta", Valor: contexto.CuentaCorta(s.Cuenta)})
		}
		d.Fichas["explorar"] = []pantalla.Par{{Clave: "mira en", Valor: c.Nombre + " · " + c.Region}, {Clave: "cuándo", Valor: "al entrar: el inicio no llama a la nube"}}
	}
	cat := f.a.catalogo()
	recetas, variantes, piezas, comprobables := 0, 0, 0, 0
	var calculos []string
	grupos := map[string]bool{}
	for _, n := range cat.Nubes {
		piezas += len(n.Piezas)
		for _, p := range n.Piezas {
			for _, s := range n.ServiciosDe(&p.Valor.Cabecera, p.Valor.Sobre) {
				grupos[s] = true
			}
		}
		for nombre, r := range n.Recetas {
			if ejecucion.SoloCalcula(r.Valor) {
				calculos = append(calculos, nombreCorto(nombre))
				continue
			}
			recetas++
			variantes += len(r.Valor.Variantes.Claves)
			if len(r.Valor.Comprobaciones) > 0 {
				comprobables++
			}
		}
	}
	sort.Strings(calculos)
	d.Calculadora = strings.Join(calculos, " · ")
	f.fichasDelCatalogo(&d, cat)
	d.Recetas = fmt.Sprintf("%d · %s", recetas, contar(variantes, "variante", "variantes"))
	d.Acciones = fmt.Sprintf("%d · %s", piezas, contar(len(grupos), "servicio", "servicios"))
	d.Comprobar = contar(comprobables, "receta", "recetas")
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
	f.fichasDeLoHecho(&d, cat, ejs)
	f.inicioDeOpciones(&d)
	// MOTIVO -> Sin el programa de la nube no funciona nada de lo demás: es
	// lo único del equipo que el inicio avisa. Solo mira si está; la versión
	// la pregunta la vista de sistema.
	if provs, err := f.a.proveedores(); err == nil {
		for _, p := range provs {
			if f.a.falta(p.Programa) {
				d.Sistema = "falta " + p.Programa + " cli"
				d.Aviso = "falta " + p.Programa + " cli · s para instalarlo"
				break
			}
		}
	}
	programa := "instalado"
	if d.Aviso != "" {
		programa = "falta: entra y pulsa i para instalarlo"
	}
	d.Fichas["sistema"] = []pantalla.Par{{Clave: "aws cli", Valor: programa}, {Clave: "nubeiro", Valor: pantalla.VersionCorta(version)}}
	return d
}

// cuentas escribe «VPC 4 · EC2 6»: cuántos hay de cada cosa, en el orden dado.
func cuentas(orden []string, n map[string]int) string {
	var ps []string
	for _, k := range orden {
		if n[k] > 0 {
			ps = append(ps, fmt.Sprintf("%s %d", k, n[k]))
		}
	}
	return strings.Join(ps, " · ")
}

// fichasDelCatalogo llena las fichas del inicio con lo que hay en el
// catálogo: recetas por módulo y por servicio, acciones por servicio y los
// cálculos con la fecha de sus tarifas.
func (f *fuente) fichasDelCatalogo(d *pantalla.DatosInicio, cat *archivo.Catalogo) {
	porModulo, recetasDe, accionesDe := map[string]int{}, map[string]int{}, map[string]int{}
	var modulos, servicios, calculos, tarifas []string
	comprobables := 0
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, s := range n.Proveedor.Servicios {
			servicios = append(servicios, s.Titulo)
		}
		for _, k := range ordenadas(n.Recetas) {
			r := n.Recetas[k].Valor
			if ejecucion.SoloCalcula(r) {
				calculos = append(calculos, r.Titulo)
				continue
			}
			m := moduloDe(r.Origen)
			if m == "" {
				m = "sin módulo"
			}
			if porModulo[m] == 0 {
				modulos = append(modulos, m)
			}
			porModulo[m]++
			for _, s := range n.TitulosDeServicios(n.ServiciosDe(&r.Cabecera, "")) {
				recetasDe[s]++
			}
			if len(r.Comprobaciones) > 0 {
				comprobables++
			}
		}
		for _, p := range n.Piezas {
			for _, s := range n.TitulosDeServicios(n.ServiciosDe(&p.Valor.Cabecera, p.Valor.Sobre)) {
				accionesDe[s]++
			}
		}
		for _, k := range ordenadas(n.Tarifas) {
			tarifas = append(tarifas, k+" · del "+n.Tarifas[k].Valor.Fecha)
		}
	}
	sort.Strings(modulos)
	d.Fichas["recetas"] = []pantalla.Par{{Clave: "módulos", Valor: cuentas(modulos, porModulo)}, {Clave: "servicios", Valor: cuentas(servicios, recetasDe)}}
	d.Fichas["acciones"] = []pantalla.Par{{Clave: "servicios", Valor: cuentas(servicios, accionesDe)}}
	d.Fichas["calculadora"] = []pantalla.Par{{Clave: "cálculos", Valor: strings.Join(calculos, " · ")}, {Clave: "tarifas", Valor: strings.Join(tarifas, " · ")}}
	d.Fichas["comprobar"] = []pantalla.Par{{Clave: "se pueden", Valor: contar(comprobables, "receta", "recetas") + ", y cualquier ejecución"}}
}

// fichasDeLoHecho llena las fichas del inicio con lo último que se hizo: qué
// recetas y qué acciones, y cómo están las ejecuciones. Es para acordarse.
func (f *fuente) fichasDeLoHecho(d *pantalla.DatosInicio, cat *archivo.Catalogo, ejs []*ejecucion.Ejecucion) {
	esPieza := func(nombre string) bool {
		for _, n := range cat.Nubes {
			if _, ok := n.Piezas[nombre]; ok {
				return true
			}
		}
		return false
	}
	ahora := f.a.ahora()
	var recetas, acciones, ultimas, medias []pantalla.Par
	anade := func(ps *[]pantalla.Par, clave, valor string, tope int) {
		if len(*ps) >= tope {
			return
		}
		if len(*ps) > 0 {
			clave = ""
		}
		*ps = append(*ps, pantalla.Par{Clave: clave, Valor: valor})
	}
	vistas := map[string]bool{}
	// Las ejecuciones vienen de la más nueva a la más vieja.
	for _, e := range ejs {
		cuando := ejecucion.Cuando(e.Inicio, ahora)
		anade(&ultimas, "últimas", fmt.Sprintf("%s %s · %s · %s", e.Numero, e.Titulo, cuando, e.Estado), 3)
		if e.Estado == ejecucion.AMedias || e.Estado == ejecucion.EnMarcha {
			anade(&medias, "a medias", fmt.Sprintf("%s %s · %d de %d", e.Numero, e.Titulo, e.Hechos(), len(e.Pasos)), 3)
		}
		if vistas[e.Receta] {
			continue
		}
		vistas[e.Receta] = true
		if esPieza(e.Receta) {
			anade(&acciones, "lo último", e.Titulo+" · "+cuando, 3)
		} else {
			anade(&recetas, "lo último", e.Titulo+" · "+cuando, 3)
		}
	}
	// Lo último va delante: es lo que más ayuda a acordarse, y lo que no
	// debe quedar fuera si la ficha no cabe entera.
	d.Fichas["recetas"] = append(recetas, d.Fichas["recetas"]...)
	d.Fichas["acciones"] = append(acciones, d.Fichas["acciones"]...)
	if len(ejs) == 0 {
		ultimas = []pantalla.Par{{Clave: "últimas", Valor: "todavía ninguna"}}
	}
	d.Fichas["ejecuciones"] = append(medias, ultimas...)
}

// Sistema mira el equipo como doctor, con la instalación de nubeiro delante.
func (f *fuente) Sistema() pantalla.DatosSistema {
	var d pantalla.DatosSistema
	instalacion := pantalla.FilaSistema{Marca: "·", Clave: "nubeiro", Valor: pantalla.VersionCorta(version), Origen: "sin instalador"}
	if e, hay, err := f.a.entrega.Estado(); err == nil && hay {
		d.Instalado, d.Anterior = true, e.Anterior
		instalacion = pantalla.FilaSistema{Marca: "✓", Clave: "nubeiro", Valor: version + " · canal " + string(e.Canal), Origen: f.a.conTilde(f.a.entrega.Raiz)}
		if e.Anterior != "" {
			instalacion.Valor += " · anterior " + e.Anterior
		}
	}
	d.Filas = append(d.Filas, instalacion)
	provs, err := f.a.proveedores()
	if err != nil {
		d.Filas = append(d.Filas, pantalla.FilaSistema{Marca: "✗", Clave: "catálogo", Valor: "roto", Razon: err.Error()})
		return d
	}
	for _, p := range provs {
		if d.Falta == "" && f.a.falta(p.Programa) {
			d.Falta = p.Programa
		}
	}
	filas := doctor.Comprobar(context.Background(), doctor.Entorno{
		Lanzador: f.a.lanzador, Proveedores: provs, Rutas: f.a.rutas, Home: f.a.home, Ahora: f.a.ahora(),
	})
	if fila, hay := f.a.doctorEmulador(context.Background()); hay {
		filas = append(filas, fila)
	}
	filas = append(filas, f.a.doctorIA()...)
	for _, fila := range filas {
		fs := pantalla.FilaSistema{Marca: "✓", Clave: fila.Clave, Valor: fila.Valor, Origen: fila.Origen}
		switch fila.Estado {
		case doctor.Mal:
			fs.Marca, fs.Razon = "✗", fila.Razon
			if fs.Valor == "" {
				fs.Valor = strings.ToLower(strings.ReplaceAll(fila.Codigo, "_", " "))
			}
		case doctor.Desconocido:
			fs.Marca = "·"
		}
		d.Filas = append(d.Filas, fs)
	}
	return d
}

// inicioDeOpciones pone en el inicio quién eres ahora y con qué ia se
// pregunta. No lanza nada: la sesión de la ia se mira en su vista.
func (f *fuente) inicioDeOpciones(d *pantalla.DatosInicio) {
	h, err := f.a.hogar()
	if err != nil {
		d.Opciones = "no se leen"
		return
	}
	p, pr := h.Perfil, h.Preferencias
	con := "sin ia"
	switch {
	case strings.TrimSpace(pr.Agente) != "":
		con = "agente a mano"
	case pr.IA.Motor != "":
		con = pr.IA.Motor
	}
	d.Opciones = p.EnUso() + " · " + con
	ficha := []pantalla.Par{{Clave: "identidad", Valor: p.EnUso() + " · " + resumenIdentidad(p)}}
	if vpc, ok := p.Patrones["vpc"]; ok {
		ficha = append(ficha, pantalla.Par{Clave: "nombres", Valor: "una vpc se llama " + strings.ReplaceAll(vpc, "{alumno}", p.Alumno)})
	}
	ia := con
	if pr.IA.Motor != "" && strings.TrimSpace(pr.Agente) == "" {
		for _, x := range []string{pr.IA.Modelo, pr.IA.Esfuerzo} {
			if x != "" {
				ia += " · " + x
			}
		}
	}
	d.Fichas["opciones"] = append(ficha, pantalla.Par{Clave: "ia", Valor: ia})
}

// Opciones son las opciones del perfil y de las preferencias.
func (f *fuente) Opciones() ([]hogar.Opcion, error) {
	h, err := f.a.hogar()
	if err != nil {
		return nil, err
	}
	return h.Opciones(), nil
}

// CambiarOpcion, QuitarOpcion y RenombrarOpcion hacen lo mismo que la orden
// «nubeiro opciones»; de un fallo, la pantalla enseña solo la razón.
func (f *fuente) CambiarOpcion(clave, dato string) error {
	_, err := f.a.cambiarOpcion(clave, dato)
	return soloRazon(err)
}

func (f *fuente) QuitarOpcion(clave string) error {
	return soloRazon(hogar.QuitarOpcion(f.a.rutas, clave))
}

func (f *fuente) RenombrarOpcion(clave, nuevo string) error {
	_, err := hogar.RenombrarOpcion(f.a.rutas, clave, nuevo)
	return soloRazon(err)
}

func soloRazon(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(razonDe(err))
}

// OrdenSistema lanza este mismo nubeiro en la terminal para instalar el
// programa de la nube que falta, para actualizarse o para volver a la
// versión anterior, y espera a un enter para volver a la pantalla.
func (f *fuente) OrdenSistema(que string) (*exec.Cmd, error) {
	yo, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := []string{que}
	switch que {
	case "instalar":
		falta := f.Sistema().Falta
		if falta == "" {
			return nil, errors.New("no falta nada por instalar")
		}
		args = []string{"instalar", falta}
	case "actualizar", "volver":
		// Para saber, al volver, si la versión en uso ha cambiado.
		if e, hay, err := f.a.entrega.Estado(); err == nil && hay {
			f.versionAlLanzar = e.Version
		}
	case "novedades":
	default:
		return nil, errors.New("no sé hacer «" + que + "» desde aquí")
	}
	guion := `"$0" "$@"; printf '\n  enter para volver '; read -r _`
	return exec.Command("bash", append([]string{"-c", guion, yo}, args...)...), nil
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
			Actual: c.Nombre == e.c.Nombre, Real: bool(c.Real), SSO: c.Clase == contexto.ClaseSSO, Temporal: c.EsTemporal}
		if p, err := proveedor(provs, c.Proveedor); err == nil {
			filas[i].Emulador = bool(p.Contextos.Clases[c.Clase].Emulador)
		}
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
	// MOTIVO -> El emulador se ofrece aunque no se haya arrancado nunca y aún
	// no tenga contexto: si no, desde la pantalla no habría por dónde empezar.
	if m, err := f.a.motorEmulador(); err == nil && !slices.ContainsFunc(filas, func(fc pantalla.FilaContexto) bool { return fc.Nombre == m.Def.Contexto }) {
		filas = append(filas, pantalla.FilaContexto{Nombre: m.Def.Contexto, Resumen: m.Def.Clase + " · " + m.Def.Region,
			Estado: "sin arrancar · en " + m.En(), Origen: "catálogo", Emulador: true})
	}
	return filas, nil
}

// Emulador arranca o para el emulador desde la pantalla.
func (f *fuente) Emulador(nombre, que string, aviso func(p contexto.Paso, tarda bool)) ([]contexto.Paso, error) {
	m, err := f.a.motorEmulador()
	if err != nil {
		return nil, err
	}
	if nombre != m.Def.Contexto {
		return nil, errors.New("«" + nombre + "» no es el emulador")
	}
	ctx := context.Background()
	var pasos []contexto.Paso
	if que == "parar" {
		pasos, err = m.Parar(ctx)
	} else {
		var g contexto.Guardado
		m.Hecho = func(p contexto.Paso) { aviso(p, false) }
		m.Progreso = func(clave, texto string) { aviso(contexto.Paso{Clave: clave, Valor: texto}, true) }
		if pasos, g, err = m.Arrancar(ctx, false); err == nil {
			err = f.a.guardarEmulador(m.Def.Contexto, g)
		}
	}
	f.refrescar()
	if eo, ok := falloEmulador(err); ok {
		return pasos, eo
	}
	return pasos, err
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

// Quitar quita un contexto temporal desde la pantalla y lo cuenta en una
// línea: lo hecho con el perfil y lo que siga montado.
func (f *fuente) Quitar(nombre string) (string, error) {
	e, err := f.a.entornoConexion("")
	if err != nil && !strings.Contains(err.Error(), "no hay contextos") {
		return "", err
	}
	provs, err := f.a.proveedores()
	if err != nil {
		return "", err
	}
	cs, err := contexto.Listar(context.Background(), f.a.lanzador, provs, e.arch, e.h.Perfil.Region)
	if err != nil {
		return "", err
	}
	filas, err := f.a.quitarContexto(provs, e.arch, e.ruta, cs, nombre)
	if err != nil {
		return "", err
	}
	f.refrescar()
	aviso := "«" + nombre + "» quitado"
	for _, fila := range filas {
		switch fila.Clave {
		case "perfil":
			aviso += " · perfil " + strings.TrimPrefix(fila.Valor, nombre+" · ")
		case "sin limpiar":
			aviso += " · sin limpiar " + fila.Valor
		}
	}
	return aviso, nil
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
//	nubeiro [-once] [-vista <vista>]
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
	reabrir, err := pantalla.Ejecutar(f, *vista)
	if err != nil {
		return a.fallo(1, "PANTALLA_FALLA", "reason", err.Error())
	}
	if reabrir {
		// Solo vuelve de aquí si no pudo lanzar la versión nueva.
		if err := a.reabrirse(); err != nil {
			return a.fallo(1, "NO_SE_REABRE", "reason", err.Error()+"; la versión nueva ya está en uso: vuelve a abrir nubeiro")
		}
	}
	return 0
}

// -----------------------------------------------------------------------------
// IA EN LA VISTA DE OPCIONES
// -----------------------------------------------------------------------------

// MotoresIA mira cada motor de ia como lo hace «nubeiro ia».
func (f *fuente) MotoresIA() ([]pantalla.MotorIA, error) {
	h, err := f.a.hogar()
	if err != nil {
		return nil, err
	}
	ms, err := f.a.motoresIA()
	if err != nil {
		return nil, soloRazon(err)
	}
	var nombres []string
	for _, g := range ms.Grupos() {
		nombres = append(nombres, g.Nombres...)
	}
	var out []pantalla.MotorIA
	for _, nombre := range nombres {
		m, _ := ms.Motor(nombre)
		e := f.a.mirarMotor(m, h.Preferencias)
		enUso := e.EnUso
		// «en uso» lo pone la vista; aquí va solo cómo está el motor.
		e.EnUso, e.Modelo, e.Esfuerzo = false, "", ""
		texto, listo := e.texto(false)
		// En la vista se entra con e: sobra decir la orden; lo que el motor
		// diga de cómo se entra, sí.
		texto = strings.Replace(texto, " · entra con: nubeiro ia entrar "+nombre, "", 1)
		out = append(out, pantalla.MotorIA{Nombre: nombre, Titulo: m.Titulo, Por: m.Por, Estado: texto, Listo: listo, EnUso: enUso,
			ModeloDeSerie: m.DeSerie.Modelo, EsfuerzoDeSerie: m.DeSerie.Esfuerzo})
	}
	return out, nil
}

// ModelosIA son los modelos del motor elegido; libre dice que su lista son
// alias y además vale un nombre entero.
func (f *fuente) ModelosIA() ([]string, bool, error) {
	m, _, err := f.a.motorElegido()
	if err != nil {
		return nil, false, soloRazon(err)
	}
	modelos, fija, err := f.a.modelosDe(m)
	if errors.Is(err, ia.ErrSinLista) {
		return nil, true, nil
	}
	return modelos, fija, soloRazon(err)
}

// EsfuerzosIA son los niveles de esfuerzo del motor elegido.
func (f *fuente) EsfuerzosIA() ([]string, error) {
	m, _, err := f.a.motorElegido()
	if err != nil {
		return nil, soloRazon(err)
	}
	if m.ConEsfuerzo == "" {
		return nil, errors.New(m.Nombre + " no tiene esfuerzo que elegir")
	}
	return m.Esfuerzos, nil
}

func (f *fuente) motorIA(nombre string) (ia.Motor, error) {
	ms, err := f.a.motoresIA()
	if err != nil {
		return ia.Motor{}, soloRazon(err)
	}
	m, ok := ms.Motor(nombre)
	if !ok {
		return ia.Motor{}, soloRazon(motorDesconocido(ms, nombre))
	}
	return m, nil
}

// EntrarIA da la orden de inicio de sesión del motor, para lanzarla en la
// terminal.
func (f *fuente) EntrarIA(motor string) (*exec.Cmd, error) {
	m, err := f.motorIA(motor)
	if err != nil {
		return nil, err
	}
	switch {
	case !f.a.tiene(m.Programa):
		return nil, errors.New("falta el programa " + m.Programa + ": instálalo y vuelve a entrar")
	case m.Sesion.Orden != "" && f.a.sitioIA().Mirar(context.Background(), m).Sesion:
		return nil, errors.New(m.Nombre + " ya tiene la sesión abierta")
	case m.Entrar == "":
		return nil, errors.New(m.Nombre + " no se abre desde aquí: " + comoSeEntra(m))
	}
	args, err := f.a.ordenDeEntrar(m)
	if err != nil {
		return nil, soloRazon(err)
	}
	return exec.Command(args[0], args[1:]...), nil
}

// TrasEntrarIA mira la sesión del motor al volver de la terminal. Si vale y
// no había ningún motor elegido, lo deja elegido.
func (f *fuente) TrasEntrarIA(motor string) (string, error) {
	m, err := f.motorIA(motor)
	if err != nil {
		return "", err
	}
	h, err := f.a.hogar()
	if err != nil {
		return "", err
	}
	mirado := f.a.sitioIA().Mirar(context.Background(), m)
	if !mirado.Sesion {
		return "", errors.New(m.Nombre + " · el inicio de sesión no terminó; repite con e")
	}
	pr := h.Preferencias
	if elegido, err := f.a.elegirSiNoHay(m, pr); err != nil {
		return "", soloRazon(err)
	} else if elegido {
		pr.IA.Motor = m.Nombre
	}
	e := estadoDe(m, mirado, pr)
	e.Modelo, e.Esfuerzo = "", ""
	texto, _ := e.texto(strings.TrimSpace(pr.Agente) != "")
	return m.Nombre + " · " + texto, nil
}

// SalirIA cierra la sesión de un motor.
func (f *fuente) SalirIA(motor string) error {
	m, err := f.motorIA(motor)
	if err != nil {
		return err
	}
	return soloRazon(f.a.salirDeMotor(m))
}
