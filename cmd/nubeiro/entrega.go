package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/marca"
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
// «instalar» deja además instalado el programa de cada nube que falte; con
// un nombre («instalar aws») instala solo ese programa.
//
//	nubeiro instalar|actualizar [--canal preview|estable] [--version v] [--en-seco]
//	nubeiro instalar [--solo-nubeiro]
//	nubeiro instalar <programa> [--en-seco]
func (a *app) instalar(orden string, args []string) int {
	uso := "nubeiro " + orden + " [--canal preview|estable] [--version 0.1.0] [--en-seco]"
	if orden == "instalar" {
		uso += " [--solo-nubeiro]  ·  nubeiro instalar <programa> [--en-seco]"
	}
	fs := flag.NewFlagSet(orden, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	canal := fs.String("canal", "", "preview o estable")
	pedida := fs.String("version", "", "una versión concreta")
	enSeco := fs.Bool("en-seco", false, "enseña lo que haría")
	conDoctor := fs.Bool("doctor", false, "al acabar, pasa el doctor")
	soloNubeiro := new(bool)
	if orden == "instalar" {
		soloNubeiro = fs.Bool("solo-nubeiro", false, "no instala el programa de la nube")
	}
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) > 1 || (len(sueltos) == 1 && orden != "instalar") {
		return a.fallo(2, "OPCION_NO_VALE", "reason", uso)
	}
	if len(sueltos) == 1 {
		if *canal != "" || *pedida != "" || *soloNubeiro || *conDoctor {
			return a.fallo(2, "OPCION_NO_VALE", "reason", "al instalar un programa solo vale --en-seco: nubeiro instalar "+sueltos[0]+" [--en-seco]")
		}
		return a.instalarProgramas(sueltos[0], *enSeco)
	}
	if *canal != "" && *pedida != "" {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "--canal y --version no van juntos: una versión concreta no se elige por canal")
	}
	if *enSeco && *conDoctor {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "--en-seco y --doctor no van juntos: en seco no se instala nada que mirar")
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

	// Con terminal se cuenta paso a paso; sin ella, las filas planas.
	if a.tty {
		return a.instalarPorPasos(orden, p, *enSeco, orden == "instalar" && !*soloNubeiro, *conDoctor)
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
		if *conDoctor {
			fmt.Fprintln(a.sal)
			a.doctor()
		}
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
	codigo := 0
	if orden == "instalar" && !*soloNubeiro {
		codigo = a.instalarProgramas("", *enSeco)
	}
	if *enSeco {
		fmt.Fprintln(a.sal, "en seco: no se ha descargado ni escrito nada")
	} else if *conDoctor {
		// MOTIVO -> Es lo que install.sh enseña al terminar: cómo ha quedado
		// el equipo. Lo que diga no cambia el código de la instalación.
		fmt.Fprintln(a.sal)
		a.doctor()
	}
	return codigo
}

// instalarPorPasos es instalar y actualizar en una terminal: el logo, la
// cabecera y un paso por línea (superficie.go). Hace lo mismo que las filas
// planas y sale con el mismo código; los fallos llevan además su [ERR].
func (a *app) instalarPorPasos(orden string, p entrega.Peticion, enSeco, conProgramas, conDoctor bool) int {
	s := &superficie{sal: a.sal, p: marca.Pintor{Color: marca.ConColor()}, plan: enSeco}
	ctx := context.Background()
	// MOTIVO -> El canal se mira mientras se abre el logo: la apertura no
	// alarga la espera.
	var plan entrega.Plan
	var errPlan error
	mirado := make(chan struct{})
	go func() {
		plan, errPlan = a.entrega.Planear(ctx, p)
		close(mirado)
	}()
	s.abrir()
	s.mientras("mirando el canal…", func() { <-mirado })
	fmt.Fprintln(a.sal)
	if errPlan != nil {
		s.linea(fmt.Sprintf("%s %-10s %s", s.p.Tinta(marca.Yellow, "✗"), "canal", s.p.Tinta(marca.Yellow, motivoCorto(errPlan))))
		return a.falloEntrega(errPlan)
	}

	nueva := plan.Entrega.Version.String()
	cambia := plan.Instalada != "" && plan.Instalada != nueva
	titulo := nueva
	if cambia {
		titulo = plan.Instalada + " → " + nueva
	}
	s.linea(s.gris("instalador · " + string(plan.Canal) + " · " + titulo + " · hogar " + a.conTilde(a.entrega.Raiz)))
	if plan.SinEstable {
		s.linea(s.gris("aún no hay ninguna versión estable: se instala la preview"))
	}
	if orden == "actualizar" && plan.AlDia {
		fmt.Fprintln(a.sal)
		s.linea(s.claro("al día.") + " " + s.gris(nueva+" es la más nueva del canal "+string(plan.Canal)))
		if conDoctor {
			fmt.Fprintln(a.sal)
			s.total = 1
			a.pasoDoctor(s)
		}
		return 0
	}

	var provs []archivo.Proveedor
	if conProgramas {
		var err error
		if provs, err = a.proveedores(); err != nil {
			return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
		}
	}
	s.total = 2 + len(provs)
	if conDoctor {
		s.total++
	}
	switch {
	case enSeco:
		s.titulo("PLAN")
	default:
		s.titulo(strings.ToUpper(orden))
	}

	adjunto := plan.Entrega.Binario.Nombre
	var falloPaso error
	if s.paso("descarga", func() (string, error) {
		if enSeco {
			return adjunto + " · se bajaría y se comprobaría su SHA-256", nil
		}
		if falloPaso = a.entrega.Aplicar(ctx, plan); falloPaso != nil {
			return motivoCorto(falloPaso), falloPaso
		}
		return adjunto + " · SHA-256 comprobado", nil
	}) != nil {
		return a.falloEntrega(falloPaso)
	}
	_ = s.paso("en uso", func() (string, error) {
		detalle := a.conTilde(plan.Enlace)
		if cambia {
			detalle += " · la anterior, " + plan.Instalada + ", vuelve con nubeiro volver"
		}
		return detalle, nil
	})

	codigo := 0
	for _, prov := range provs {
		var falla func() int
		if s.paso(prov.Programa, func() (detalle string, err error) {
			detalle, falla = a.pasoPrograma(ctx, prov, enSeco)
			if falla != nil {
				return detalle, errors.New(detalle)
			}
			return detalle, nil
		}) != nil {
			// GUARD -> nubeiro ya está instalado: que falle el programa de la
			// nube lo dice el código de salida, pero no deshace nada.
			codigo = falla()
			s.hechos++
		}
	}
	if conDoctor {
		a.pasoDoctor(s)
	}

	fmt.Fprintln(a.sal)
	if enSeco {
		s.linea(s.gris("en seco: no se ha descargado ni escrito nada"))
		return codigo
	}
	abre := "nubeiro"
	if !enElPath(a.rutas.Enlaces) {
		abre = a.conTilde(plan.Enlace)
		s.linea(s.claro(a.conTilde(a.rutas.Enlaces) + " no está en tu PATH: añádela para escribir solo «nubeiro»"))
	}
	s.linea(s.claro("listo.") + " " + s.gris("ábrelo con") + " " + s.claro(abre))
	return codigo
}

// pasoDoctor es el último paso: cómo ha quedado el equipo. Lo que esté mal
// sale debajo; no cambia el código de la instalación.
func (a *app) pasoDoctor(s *superficie) {
	var mal []doctor.Fila
	_ = s.paso("doctor", func() (string, error) {
		filas, err := a.filasDoctor()
		if err != nil {
			return "no se pudo mirar: " + err.Error(), nil
		}
		for _, f := range filas {
			if f.Estado == doctor.Mal {
				mal = append(mal, f)
			}
		}
		if len(mal) == 0 {
			return fmt.Sprintf("%d comprobaciones · todo listo", len(filas)), nil
		}
		return fmt.Sprintf("%d comprobaciones · %d piden arreglo", len(filas), len(mal)), nil
	})
	for _, f := range mal {
		s.linea("    " + s.p.Tinta(marca.Yellow, "✗ "+f.Clave) + "  " + s.gris(f.Razon))
	}
}

// pasoPrograma es el paso del programa de una nube: dice cómo está o lo
// instala si falta. Si falla, da cómo escribir su [ERR] y con qué código.
func (a *app) pasoPrograma(ctx context.Context, p archivo.Proveedor, enSeco bool) (detalle string, falla func() int) {
	esta := func(como string) (string, func() int) {
		fila := doctor.Programa(ctx, a.lanzador, p)
		if fila.Estado == doctor.Mal {
			return strings.ToLower(strings.ReplaceAll(fila.Codigo, "_", " ")), func() int {
				return a.fallo(1, fila.Codigo, "programa", p.Programa, "reason", fila.Razon)
			}
		}
		version, _, _ := strings.Cut(fila.Valor, " · ")
		return version + " · " + como, nil
	}
	if !a.falta(p.Programa) {
		return esta("ya está")
	}
	como, descarga := a.descargaDe(p)
	switch {
	case enSeco && descarga == "":
		return "no está, y nubeiro no sabe instalarlo en " + a.entrega.Plataforma, nil
	case enSeco:
		return "no está: se instalaría", nil
	}
	enlace, err := a.entrega.InstalarPrograma(ctx, entrega.Programa{
		Nombre: p.Programa, Descarga: descarga, Escribe: como.Escribe, Ordenes: como.Ordenes,
	})
	if err != nil {
		codigoFallo, motivo := "PROGRAMA_NO_SE_INSTALA", err.Error()
		var f entrega.Fallo
		if errors.As(err, &f) {
			codigoFallo, motivo = f.Codigo, f.Motivo
		}
		return strings.ToLower(strings.ReplaceAll(codigoFallo, "_", " ")), func() int {
			return a.fallo(1, codigoFallo, "programa", p.Programa, "reason", motivo)
		}
	}
	return esta("instalado en " + a.conTilde(enlace))
}

// descargaDe es cómo se instala el programa de un proveedor en esta
// plataforma y de dónde se baja.
// MOTIVO -> La otra base permite probar la instalación contra un servidor
// de este equipo, con el nombre de descarga que declara el proveedor.
func (a *app) descargaDe(p archivo.Proveedor) (como archivo.InstalacionPrograma, descarga string) {
	como = p.Instalacion[a.entrega.Plataforma]
	descarga = como.Descarga
	if a.baseProgramas != "" && descarga != "" {
		descarga = strings.TrimRight(a.baseProgramas, "/") + "/" + path.Base(descarga)
	}
	return como, descarga
}

// =============================================================================
// [FLOW] EL PROGRAMA DE LA NUBE
// =============================================================================

// falta dice si un programa no está: ni en el PATH ni junto al enlace de
// nubeiro.
func (a *app) falta(programa string) bool {
	if a.hay != nil {
		return !a.hay(programa)
	}
	if _, err := exec.LookPath(programa); err == nil {
		return false
	}
	_, err := os.Stat(filepath.Join(a.rutas.Enlaces, programa))
	return err != nil
}

// instalarProgramas instala el programa de cada proveedor que falte. Con un
// nombre mira solo ese, y dice también si ya estaba.
func (a *app) instalarProgramas(nombre string, enSeco bool) int {
	provs, err := a.proveedores()
	if err != nil {
		return a.fallo(1, "CATALOGO_ROTO", "reason", err.Error())
	}
	codigo, visto := 0, false
	var programas []string
	for _, p := range provs {
		programas = append(programas, p.Programa)
		if nombre != "" && p.Programa != nombre {
			continue
		}
		visto = true
		if c := a.instalarPrograma(p, nombre != "", enSeco); c != 0 {
			codigo = c
		}
	}
	if !visto && nombre != "" {
		return a.fallo(2, "PROGRAMA_DESCONOCIDO", "programa", nombre, "reason", "nubeiro sabe instalar: "+strings.Join(programas, ", "))
	}
	return codigo
}

// instalarPrograma instala el programa de un proveedor si falta y comprueba
// que arranca. Si ya está, solo lo dice cuando se pidió por su nombre.
func (a *app) instalarPrograma(p archivo.Proveedor, pedido, enSeco bool) int {
	ctx := context.Background()
	// dice escribe cómo ha quedado el programa: su versión, o el fallo en la
	// salida de errores si no arranca o es anterior a la mínima.
	dice := func(origen string) int {
		fila := doctor.Programa(ctx, a.lanzador, p)
		if fila.Estado == doctor.Mal {
			return a.fallo(1, fila.Codigo, "programa", p.Programa, "reason", fila.Razon)
		}
		if origen != "" {
			fila.Origen = origen
		}
		plano.Escribir(a.sal, []plano.Fila{filaPlana(fila)})
		return 0
	}
	if !a.falta(p.Programa) {
		if pedido {
			return dice("")
		}
		return 0
	}
	como, descarga := a.descargaDe(p)
	if enSeco {
		valor := "no está instalado: se instalaría"
		if descarga == "" {
			valor = "no está instalado y nubeiro no sabe instalarlo en " + a.entrega.Plataforma
		}
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Esperando, Clave: p.Programa, Valor: valor, Origen: descarga}})
		return 0
	}
	if descarga != "" {
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Esperando, Clave: p.Programa, Valor: "no está instalado: se descarga y se instala", Origen: descarga}})
	}
	enlace, err := a.entrega.InstalarPrograma(ctx, entrega.Programa{
		Nombre: p.Programa, Descarga: descarga, Escribe: como.Escribe, Ordenes: como.Ordenes,
	})
	if err != nil {
		var f entrega.Fallo
		if errors.As(err, &f) {
			return a.fallo(1, f.Codigo, "programa", p.Programa, "reason", f.Motivo)
		}
		return a.fallo(1, "PROGRAMA_NO_SE_INSTALA", "programa", p.Programa, "reason", err.Error())
	}
	return dice(a.conTilde(enlace))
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
