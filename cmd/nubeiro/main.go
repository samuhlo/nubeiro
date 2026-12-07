// =============================================================================
// [FLOW] ENTRADA
// nubeiro y sus subórdenes, con flag de la librería estándar y el reparto a
// mano, como n_ein. Cada subórden vive en su propio fichero de este paquete.
// =============================================================================

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"strings"
	"sync/atomic"
	"time"

	"github.com/charmbracelet/x/term"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// app es todo lo que una subórden toca fuera de sí: salida, programas,
// carpetas y reloj. Las pruebas lo montan con un doble y carpetas temporales.
type app struct {
	ent       io.Reader
	sal, errs io.Writer
	// leerOculto lee una línea sin eco; solo existe si la entrada es una terminal.
	leerOculto func() (string, error)
	tty        bool // la salida es una terminal: se puede abrir la pantalla completa
	lanzador   orden.Lanzador
	libre      orden.Lanzador // el lanzador sin el guardia de los emuladores; nil: no lo hay
	rutas      hogar.Rutas
	home       string
	// entorno lee una variable del entorno del proceso; nil: no hay ninguna.
	entorno func(string) string
	usuario string
	ahora   func() time.Time
	editor  string                                           // solo para las pruebas; vacío: nvim (editor.go)
	hay     func(programa string) bool                       // nil: lo busca en PATH
	dormir  func(ctx context.Context, d time.Duration) error // nil: espera de verdad
	entrega *entrega.Instalador                              // de dónde se baja nubeiro y dónde se instala
	zocalos string                                           // carpeta del fichero del túnel del emulador; vacío: la del sistema
	// cargas cuenta las veces que se ha leído el catálogo: leerlo es caro, y
	// las pruebas miran que lo que se repite (teclear) no lo haga.
	cargas atomic.Int64
	// baseProgramas, si no está vacía, es de dónde se baja el programa de la
	// nube en lugar de la dirección del proveedor (solo para las pruebas).
	baseProgramas string

	// ejecutable dice qué fichero es este proceso (nil: os.Executable) y
	// reabrir lo cambia por otro nubeiro (nil: lo lanza en su lugar). Las
	// pruebas los sustituyen.
	ejecutable func() (string, error)
	reabrir    func(args []string) error

	// identidad es la identidad pedida para esta sola orden (--identidad);
	// vacía, vale la del encargo abierto o la que está en uso.
	identidad string
	// eleccion son el modelo y el esfuerzo pedidos para esta sola orden
	// (--modelo, --esfuerzo); vacíos, valen los guardados.
	eleccion ia.Eleccion

	// piezaSuelta es una pieza montada al vuelo (una orden libre): se suma al
	// catálogo mientras dura la orden.
	piezaSuelta *archivo.Pieza

	lector   *bufio.Reader
	lectorDe io.Reader
}

func main() {
	home, _ := os.UserHomeDir()
	usuario := os.Getenv("USER")
	if u, err := user.Current(); err == nil && usuario == "" {
		usuario = u.Username
	}
	a := &app{
		ent: os.Stdin, sal: os.Stdout, errs: os.Stderr,
		lanzador: orden.Sistema{},
		rutas:    hogar.RutasDelSistema(),
		home:     home,
		entorno:  os.Getenv,
		usuario:  usuario,
		ahora:    time.Now,
	}
	// Cada programa lleva las variables de entorno que pide su proveedor.
	if provs, err := a.proveedores(); err == nil {
		for _, p := range provs {
			if len(p.Entorno) > 0 {
				a.lanzador = orden.ConEntorno{Lanzador: a.lanzador, Programa: p.Programa, Entorno: p.Entorno}
			}
		}
	}
	a.lanzador = a.conGuardia(a.lanzador)
	a.entrega = instaladorDelSistema(a.rutas)
	a.baseProgramas = os.Getenv("NUBEIRO_PROGRAMAS_BASE_URL")
	// MOTIVO -> El programa de la nube que instala nubeiro queda junto a su
	// enlace: tiene que encontrarse aunque esa carpeta no esté en el PATH. Va
	// al final, para no tapar a ningún otro.
	if !enElPath(a.rutas.Enlaces) {
		os.Setenv("PATH", os.Getenv("PATH")+string(os.PathListSeparator)+a.rutas.Enlaces)
	}
	a.tty = term.IsTerminal(os.Stdout.Fd())
	if fd := os.Stdin.Fd(); term.IsTerminal(fd) {
		a.leerOculto = func() (string, error) {
			b, err := term.ReadPassword(fd)
			return string(b), err
		}
	}
	os.Exit(a.ejecutar(os.Args[1:]))
}

// ejecutar reparte a la subórden y devuelve el código de salida:
// 0 bien, 1 algo de lo mirado o hecho está mal, 2 la orden no se entiende.
func (a *app) ejecutar(args []string) int {
	args, codigo := a.identidadDeLaOrden(args)
	if codigo != 0 {
		return codigo
	}
	if args, codigo = a.iaDeLaOrden(args); codigo != 0 {
		return codigo
	}
	if len(args) == 0 || args[0] == "-once" || args[0] == "--once" || args[0] == "-vista" || args[0] == "--vista" {
		return a.pantallaCompleta(args)
	}
	switch args[0] {
	case "version", "-version", "--version":
		fmt.Fprintln(a.sal, "nubeiro "+version)
		return 0
	case "ayuda", "-h", "-help", "--help":
		return a.ayuda()
	case "doctor":
		return a.doctor()
	case "contexto":
		return a.contexto(args[1:])
	case "conectar":
		return a.conectar(args[1:])
	case "emulador":
		return a.emulador(args[1:])
	case "receta":
		return a.receta(args[1:])
	case "recetas":
		return a.recetas(args[1:])
	case "coste":
		return a.coste(args[1:])
	case "seguir":
		return a.seguir(args[1:])
	case "limpiar":
		return a.limpiar(args[1:])
	case "ejecuciones":
		return a.ejecuciones(args[1:])
	case "comprobar":
		return a.comprobar(args[1:])
	case "ver":
		return a.ver(args[1:])
	case "piezas":
		return a.piezas(args[1:])
	case "pieza":
		if len(args) < 2 {
			return a.fallo(2, "FALTA_PIEZA", "reason", "di qué pieza: nubeiro pieza <nombre>; mira «nubeiro piezas»")
		}
		return a.recetaEjecutar(args[1:])
	case "etiquetar":
		return a.etiquetar(args[1:])
	case "borrar":
		return a.borrar(args[1:])
	case "tarifa":
		return a.tarifa(args[1:])
	case "skill":
		return a.skill(args[1:])
	case "_editar":
		// De dentro: la pantalla se lanza a sí misma para editar en otra
		// pestaña de herdr y esperar (editor.go). No sale en la ayuda.
		if len(args) != 2 {
			return a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro _editar <fichero>")
		}
		if err := a.abrirEditor(args[1]); err != nil {
			return a.informar(err)
		}
		return 0
	case "encargo":
		return a.encargo(args[1:])
	case "orden":
		return a.orden(args[1:])
	case "buscar":
		return a.buscar(args[1:])
	case "llega":
		return a.llega(args[1:])
	case "enunciado":
		return a.enunciado(args[1:])
	case "pregunta":
		return a.pregunta(args[1:])
	case "arreglo":
		return a.arreglo(args[1:])
	case "simulacros":
		return a.simulacros(args[1:])
	case "simulacro":
		return a.simulacro(args[1:])
	case "entrar":
		return a.entrar(args[1:])
	case "copiar":
		return a.copiar(args[1:])
	case "opciones":
		return a.opciones(args[1:])
	case "identidad":
		return a.identidades(args[1:])
	case "ia":
		return a.ia(args[1:])
	case "instalar", "actualizar":
		return a.instalar(args[0], args[1:])
	case "novedades":
		return a.novedades(args[1:])
	case "volver":
		return a.volver(args[1:])
	case "desinstalar":
		return a.desinstalar(args[1:])
	}
	return a.fallo(2, "ORDEN_DESCONOCIDA", "orden", args[0], "reason", "mira «nubeiro ayuda»")
}

// ayuda escribe las órdenes del modo plano, en las mismas secciones que el
// menú de la pantalla: montar, revisar y ajustes.
func (a *app) ayuda() int {
	fmt.Fprint(a.sal, `nubeiro `+version+` · el que lleva las nubes

// pantalla completa
  nubeiro                     abre el menú (sin terminal, lo pinta una vez)
      -vista <vista>          empieza en inicio, recetas, acciones, explorar, comprobar,
                              ejecuciones, contexto, opciones, sistema o ayuda
      -once                   pinta una vez y sale

// montar
  nubeiro buscar <texto>      busca en recetas, acciones y tipos de recurso a la vez; vale
                              «target group» y vale «grupo de destino» (--json)
  nubeiro recetas             lista las recetas, con los servicios que usa cada una
      --por tema|modulo|servicio  agrupadas por tema (lo normal), por módulo o por servicio
  nubeiro receta <nombre>     pregunta los valores, enseña lo que va a pasar y lo hace
      --variante <v>          los valores de una práctica guardada
      --valor clave=dato      cambia un valor (se puede repetir)
      --hoja <fichero>        los valores de una hoja; los --valor ganan
      --hasta <paso>          para tras ese paso; nubeiro seguir <n> continúa
      --si                    no pregunta: valores por defecto y sin confirmar
      --ordenes · --explica   enseña las órdenes lanzadas · el porqué de cada paso
      --en-seco               enseña lo que haría, con sus órdenes, y no lanza nada
      --json                  una línea json por paso; también en recetas, piezas, ver,
                              ejecuciones, comprobar y --en-seco
      --contexto c · --region r · --confirmar <contexto real>
  nubeiro receta leer <nombre>       la receta como documento, para estudiarla
  nubeiro receta guion <nombre>      la receta como guion de bash (-o fichero)
  nubeiro receta hoja <nombre>       sus valores en un fichero, para rellenarlos de una vez (-o fichero)
  nubeiro receta editar <nombre>     la abre en nvim (de serie: hace antes una copia propia)
  nubeiro receta nueva <nombre>      una receta nueva desde la plantilla; nace borrador
  nubeiro receta fijar <nombre>      pasa un borrador con las demás recetas
  nubeiro receta quitar <nombre>     borra una receta tuya de este equipo (nada de la cuenta)
      --desde <descripción>          la escribe el agente desde lo que le cuentes (o un fichero)
  nubeiro receta comprobar [nombre]  revisa una receta o pieza, o todo el catálogo, sin llamar a la nube
  nubeiro piezas              lista las piezas: las acciones sueltas del menú «acciones»
  nubeiro pieza <nombre>      una sola acción, con las mismas opciones que receta
  nubeiro orden -- aws …      lanza una orden de aws tal cual, para lo que el catálogo no tiene:
                              queda apuntada como una ejecución (y dentro del encargo abierto)
      --deshace "aws …"       cómo se deshace, para que limpiar la borre (se puede repetir)
  nubeiro coste               la calculadora: lista los cálculos de coste
  nubeiro coste <nombre>      pide las cantidades y calcula con la tarifa; no toca la nube
      --variante · --valor · --si · --ordenes (enseña las cuentas) · --informe
  nubeiro tarifa actualizar <t>  pide los precios a la nube, enseña qué cambia y los guarda
      --contexto c · --si · --ordenes

// con ia (propone, no lanza nada)
  nubeiro ia                  los motores de ia: si su programa está, si su sesión vale y cuál
                              se usa (--json)
  nubeiro ia entrar <motor>   deja el motor con sesión y elegido: claude y openai usan la de
                              n_ein; si falta, suelta la terminal al inicio de sesión
  nubeiro ia salir [motor]    cierra la sesión de un motor suelto (claude-code, openai-pi)
  nubeiro ia motor <nombre>   elige con cuál se pregunta: claude, openai o uno tuyo
  nubeiro ia modelo [<modelo>]   lista los modelos del motor elegido, o guarda uno (vale un trozo
                              del nombre si solo hay uno así)
  nubeiro ia esfuerzo [<nivel>]  lista los niveles de esfuerzo del motor, o guarda uno
      --modelo <m> · --esfuerzo <nivel>  en pregunta, arreglo, enunciado y receta nueva --desde:
                              otro modelo u otro esfuerzo solo para esa orden
  nubeiro enunciado <fichero> de un enunciado (texto o pdf) saca qué receta lo cubre, qué queda
                              fuera y una hoja de valores con sus nombres (--receta r · -o hoja)
  nubeiro pregunta <texto>    pregunta cómo hacer algo con nubeiro
  nubeiro arreglo <n>         por qué falló una ejecución y cómo seguir

// practicar
  nubeiro simulacros          lista los enunciados para practicar sin instrucciones
  nubeiro simulacro <nombre>  el enunciado: qué tiene que quedar montado, no cómo
      --corregir              pasa sus comprobaciones sobre lo que hayas montado, como sea
      --solucion              enseña cómo lo haría nubeiro, sin lanzar nada

// revisar
  nubeiro ver [tipo] [id]     explora lo que hay: tipos, recursos de un tipo, o uno
      --region r · --mias · --ordenes
  nubeiro entrar <máquina>    entra por ssh con su clave, su usuario y su ip de ahora
      --por <máquina>         a través de otra, si no tiene ip pública
      --usuario u · --clave <fichero> · --ordenes · --en-seco
      -- <orden>              lanza esa orden dentro en vez de abrir una sesión
      --pieza <pieza>         lanza dentro, como root, el guion de una pieza de máquina
                              (disco-montar, disco-crecer…), con sus --valor clave=dato
      --guion <fichero>       lanza dentro, como root, un guion de bash tuyo
  nubeiro copiar <máquina> <origen>… <destino>
                              copia por scp; lo que está en la máquina empieza por «:»
  nubeiro llega <recurso>     por qué no llego a una máquina o a un balanceador: mira, de fuera
                              adentro, dónde se corta (--puerto n; el 22 si no se dice)
  nubeiro etiquetar <tipo> <id> clave=valor|-clave
  nubeiro borrar <tipo> <id>  tras escribir su nombre (--confirmar <nombre>)
  nubeiro comprobar <receta|n> pasa las comprobaciones contra lo que hay en la cuenta
      --variante · --valor · --ordenes · --informe
  nubeiro ejecuciones         lista las ejecuciones
  nubeiro encargo abrir <n>   abre un encargo: lo que lances queda dentro (--etiqueta clave=valor)
      --identidad <nombre>    lo de dentro usa esa identidad, sea cual sea la que esté en uso
  nubeiro encargo             lista los encargos · cerrar · ver [n] · comprobar [n] · guion [n]
  nubeiro encargo limpiar [n] borra lo de todas sus ejecuciones, tras escribir su nombre
  nubeiro seguir <n>          retoma una ejecución a medias (--valor para corregir)
  nubeiro limpiar <n>         borra lo que creó, tras escribir su número (--confirmar <n>)

// ajustes
  nubeiro opciones            lo que hay en tu perfil y tus preferencias, por apartados (--json)
  nubeiro opciones <clave> [<dato>]  enseña una, o la cambia: solo se toca su línea del archivo
      --quitar                borra una etiqueta, un patrón o un valor por defecto
      --renombrar <nombre>    cambia el nombre de una etiqueta o de un patrón
  nubeiro identidad           lista tus identidades: sufijo, nombre completo y etiquetas (--json)
  nubeiro identidad <nombre>  pone en uso esa; la de base se llama como su alumno
  nubeiro identidad guardar <nombre>  guarda otra, o cambia una guardada
      --alumno <sufijo> · --nombre-completo <nombre> · --etiqueta clave=valor
  nubeiro identidad quitar <nombre>
      --identidad <nombre>    en cualquier orden: usa esa identidad solo esta vez
  nubeiro contexto [nombre]   lista los contextos, los fijos y aparte los temporales (los labs),
                              o cambia al que digas
      --real sí|no            marca el contexto como real (avisa y pide confirmación)
      --temporal sí|no        lo pasa a temporal, que se puede quitar, o a fijo
      --region <región>       fija la región del contexto
  nubeiro contexto quitar <nombre>  quita uno temporal: borra su perfil de aws, con sus
                              credenciales; en la cuenta no borra nada
  nubeiro conectar [contexto]  pega las credenciales del lab y comprueba
      --region <región>       la región del contexto
      --ordenes               enseña las órdenes lanzadas (sin secretos)
  nubeiro emulador            el emulador de aws, que corre en el mac mini del homelab:
                              en marcha o parado, el túnel y su contexto
      arrancar                lo arranca allí por ssh, abre el túnel, escribe su perfil y
                              deja el contexto «emulador» listo; cada paso sale según
                              termina. La primera vez construye la imagen (un minuto)
      --reconstruir           construye la imagen otra vez, con el paquete más nuevo
      parar · vaciar          lo para (lo creado se pierde) · lo para y lo arranca vacío
      --ordenes · --en-seco   enseña las órdenes lanzadas · las enseña y no lanza nada
  nubeiro doctor              programa de cada nube y su versión, reloj, carpetas
  nubeiro instalar aws        instala aws cli para tu usuario, si falta
  nubeiro actualizar          baja la versión más nueva de tu canal y la pone en uso
      --canal preview|estable · --version <v> · --en-seco
      --doctor                al acabar pasa el doctor; en una terminal va paso a paso
  nubeiro novedades           las notas de las versiones publicadas después de la tuya
      --canal preview|estable · --version <v>
  nubeiro volver              vuelve a la versión anterior
  nubeiro instalar            lo mismo que actualizar, también si aún no está instalado;
                              si falta aws cli, lo instala (--solo-nubeiro: no)
  nubeiro desinstalar         quita el programa y deja tu configuración y tus ejecuciones
      --todo                  las quita también, tras escribir nubeiro (--confirmar nubeiro)
  nubeiro skill               la skill que enseña a un agente (n_ein) a manejar nubeiro
      --en <carpeta>          la deja en <carpeta>/nubeiro/SKILL.md
  nubeiro version             la versión de nubeiro
  nubeiro ayuda               esto

salida: [ok] hecho o bien · [..] en marcha · [--] no se hace o no se sabe · [ERR] en stderr
códigos: 0 bien · 1 algo de lo mirado o hecho está mal · 2 la orden no se entiende
`)
	return 0
}

// errorOrden es un fallo con su código de salida y su línea [ERR], para
// pintarlo en modo plano o dar su razón en la pantalla.
type errorOrden struct {
	codigo int
	cod    string
	pares  []string
}

func (e *errorOrden) Error() string {
	for i := 0; i+1 < len(e.pares); i += 2 {
		if e.pares[i] == "reason" {
			return e.pares[i+1]
		}
	}
	return e.cod
}

// informar pinta un error como línea [ERR] y da su código de salida.
func (a *app) informar(err error) int {
	if eo, ok := err.(*errorOrden); ok {
		return a.fallo(eo.codigo, eo.cod, eo.pares...)
	}
	if eo, ok := falloEmulador(err); ok {
		return a.fallo(eo.codigo, eo.cod, eo.pares...)
	}
	return a.fallo(1, "ERROR", "reason", err.Error())
}

// fallo escribe «[ERR] :: CODIGO :: k: v · …» en la salida de errores.
func (a *app) fallo(codigo int, cod string, pares ...string) int {
	e := plano.Error{Codigo: cod}
	for i := 0; i+1 < len(pares); i += 2 {
		e.Campos = append(e.Campos, [2]string{pares[i], pares[i+1]})
	}
	fmt.Fprintln(a.errs, plano.LineaError(e))
	return codigo
}

// escribirJSON escribe una línea JSON: con --json, cada cosa es una línea y
// no sale nada más por la salida.
func (a *app) escribirJSON(v any) {
	b, _ := json.Marshal(v)
	fmt.Fprintln(a.sal, string(b))
}

// soloJSON lee las opciones de una orden que solo admite --json.
func (a *app) soloJSON(orden string, args []string) (bool, int) {
	fs := flag.NewFlagSet(orden, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	comoJSON := fs.Bool("json", false, "una línea json por cosa")
	if sueltos, err := leerOpciones(fs, args); err != nil || len(sueltos) != 0 {
		return false, a.fallo(2, "OPCION_NO_VALE", "reason", "nubeiro "+orden+" [--json]")
	}
	return *comoJSON, 0
}

// catalogo junta los archivos de serie con los propios de ~/.config/nubeiro,
// que ganan si se llaman igual.
func (a *app) catalogo() *archivo.Catalogo {
	a.cargas.Add(1)
	cat := archivo.Cargar(
		archivo.Fuente{Nombre: "serie", FS: catalogo.FS, Raiz: "catalogo"},
		archivo.Fuente{Nombre: "propia", FS: os.DirFS(a.rutas.Config), Raiz: a.conTilde(a.rutas.Config)},
	)
	if pz := a.piezaSuelta; pz != nil {
		if n := cat.Nubes[pz.Proveedor]; n != nil {
			n.Piezas[pz.Nombre] = archivo.Entrada[archivo.Pieza]{Valor: *pz, Nombre: pz.Nombre, Fuente: "al vuelo"}
		}
	}
	return cat
}

// conGuardia pone delante del lanzador el guardia de los contextos de
// emulador: por él sale todo, así que ningún camino se lo salta.
func (a *app) conGuardia(l orden.Lanzador) orden.Lanzador {
	provs, err := a.proveedores()
	if err != nil {
		return l
	}
	a.libre = l
	return &contexto.Guardia{
		Lanzador:    l,
		Proveedores: provs,
		Contextos:   func() (contexto.Archivo, error) { return contexto.LeerArchivo(a.rutas.ArchivoContextos()) },
		Ahora:       a.ahora,
	}
}

// proveedores son los proveedores del catálogo, en orden.
func (a *app) proveedores() ([]archivo.Proveedor, error) {
	cat := a.catalogo()
	var provs []archivo.Proveedor
	for _, nombre := range cat.Nombres() {
		n := cat.Nubes[nombre]
		for _, e := range n.Errores {
			if strings.HasSuffix(e.Ruta, "/proveedor.yaml") {
				return nil, e
			}
		}
		provs = append(provs, n.Proveedor)
	}
	return provs, nil
}

// hogar abre el hogar, creándolo la primera vez, con la identidad de esta
// orden si se pidió una. Con un encargo abierto, sus etiquetas se suman a las
// del perfil: llegan a todo lo que se cree dentro.
func (a *app) hogar() (*hogar.Hogar, error) {
	h, err := hogar.Abrir(a.rutas, hogar.Plantillas{
		Perfil:       catalogo.PlantillaPerfil,
		Preferencias: catalogo.PlantillaPreferencias,
	}, a.usuario)
	if err != nil {
		return h, err
	}
	e, abierto := a.encargoAbierto()
	// La identidad pedida para esta orden gana a la del encargo abierto, y
	// esta a la que está en uso.
	switch {
	case a.identidad != "":
		if h.Perfil, err = h.Perfil.Con(a.identidad); err != nil {
			return h, err
		}
		h.Perfil.OrigenIdentidad = "orden"
	case abierto && e.Identidad != "":
		if h.Perfil, err = h.Perfil.Con(e.Identidad); err != nil {
			return h, fmt.Errorf("el encargo abierto «%s» usa una identidad que ya no está: %w; guárdala o cierra el encargo (nubeiro encargo cerrar)", e.Nombre, err)
		}
		h.Perfil.OrigenIdentidad = "encargo"
	}
	if abierto {
		for _, et := range e.Etiquetas {
			h.Perfil.Etiquetas = append(h.Perfil.Etiquetas, hogar.Par{Clave: et.Clave, Valor: et.Valor})
		}
	}
	return h, nil
}

// leerOpciones lee opciones y argumentos mezclados («contexto ud4 --real sí»):
// flag para en el primer argumento suelto, así que se sigue después de cada uno.
func leerOpciones(fs *flag.FlagSet, args []string) ([]string, error) {
	var sueltos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		if fs.NArg() == 0 {
			return sueltos, nil
		}
		sueltos = append(sueltos, fs.Arg(0))
		args = fs.Args()[1:]
	}
}
