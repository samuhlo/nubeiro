package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/samuhlo/nubeiro/internal/clave"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/plano"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] ENTRAR Y COPIAR
// nubeiro entrar <máquina> arma el ssh con su clave, su usuario y su dirección
// de ahora, y nubeiro copiar <máquina> el scp. No guardan nada ni dejan
// ejecución: lo de dentro de la máquina sigue siendo de quien entra.
// =============================================================================

type opcionesEntrar struct {
	usuario, clave, por, region, contexto string
	ordenes, enSeco                       bool
	guion, pieza                          string   // un guion tuyo, o el de una pieza de máquina
	valores                               []string // los valores de esa pieza
}

func (o *opcionesEntrar) flags(fs *flag.FlagSet) {
	fs.StringVar(&o.usuario, "usuario", "", "usuario de la máquina")
	fs.StringVar(&o.clave, "clave", "", "fichero de la clave privada")
	fs.StringVar(&o.por, "por", "", "máquina por la que se salta")
	fs.StringVar(&o.region, "region", "", "región")
	fs.StringVar(&o.contexto, "contexto", "", "contexto")
	fs.BoolVar(&o.ordenes, "ordenes", false, "enseña la orden")
	fs.BoolVar(&o.enSeco, "en-seco", false, "enseña la orden y no entra")
	fs.StringVar(&o.guion, "guion", "", "fichero de bash que corre dentro, como root")
	fs.StringVar(&o.pieza, "pieza", "", "pieza de máquina cuyo guion corre dentro")
	fs.Func("valor", "clave=dato de la pieza", func(s string) error { o.valores = append(o.valores, s); return nil })
}

// acceso es una máquina ya lista para entrar: las opciones de ssh que valen
// igual para ssh y para scp, y a quién.
type acceso struct {
	a       explorar.Acceso
	opcion  []string // -i clave -o …
	destino string   // usuario@dirección
	filas   []plano.Fila
	claves  []string // las claves privadas que se usan, para ajustar sus permisos
	cab     string
}

// entrar abre una sesión en una máquina, o lanza en ella una orden.
//
//	nubeiro entrar <máquina> [--por <máquina>] [--usuario u] [--clave fichero] [--ordenes] [--en-seco] [-- orden…]
func (a *app) entrar(args []string) int {
	args, dentro := cortarEn(args, "--")
	fs := flag.NewFlagSet("entrar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEntrar
	o.flags(fs)
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "FALTA_MAQUINA", "reason", "di en cuál: nubeiro entrar <máquina> [--por <máquina>] [-- orden]")
	}
	// Un guion entra por la entrada estándar y corre como root, igual que
	// cuando una pieza lo manda por Systems Manager.
	var guion []byte
	switch {
	case o.guion != "" && o.pieza != "", (o.guion != "" || o.pieza != "") && len(dentro) > 0:
		return a.fallo(2, "OPCION_NO_VALE", "reason", "una sola de --guion, --pieza y «-- orden»")
	case o.guion != "":
		if guion, err = os.ReadFile(o.guion); err != nil {
			return a.fallo(2, "GUION_NO_SE_LEE", "guion", o.guion, "reason", err.Error())
		}
	case o.pieza != "":
		var codigo int
		if guion, codigo = a.guionDePieza(o.pieza, o.valores); codigo != 0 {
			return codigo
		}
	}
	ac, err := a.prepararAcceso(sueltos[0], "entrar", o)
	if err != nil {
		return a.informar(err)
	}
	if guion != nil {
		return a.entrarConGuion(ac, guion, o)
	}
	lanzar := append(append([]string{"ssh"}, ac.opcion...), ac.destino)
	lanzar = append(lanzar, dentro...)
	codigo, salida := a.lanzarAcceso(ac, lanzar, o)
	switch {
	case codigo != 0:
		return codigo
	case salida == 255:
		return a.fallo(1, "NO_SE_ENTRA", "máquina", ac.a.Como(), "reason", "ssh no ha podido conectar; "+ac.a.SiNoConecta)
	case salida != 0 && len(dentro) > 0:
		// MOTIVO -> Sin orden, lo que devuelve ssh es cómo acabó lo último
		// que se tecleó en la sesión: no es un fallo de nubeiro.
		return a.fallo(1, "ORDEN_FALLA", "máquina", ac.a.Como(), "salida", strconv.Itoa(salida), "reason", "la orden terminó mal dentro de la máquina")
	}
	return 0
}

// guionDePieza es el guion de una pieza de máquina (su «<pieza>.sh») con los
// valores puestos: lo mismo que la pieza manda por Systems Manager.
func (a *app) guionDePieza(nombre string, pares []string) ([]byte, int) {
	h, err := a.hogar()
	if err != nil {
		return nil, a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	nube, e, ok := buscarReceta(a.catalogo(), nombre)
	if !ok {
		return nil, a.fallo(1, "NO_EXISTE", "pieza", nombre, "reason", "no hay ninguna pieza «"+nombre+"»; mira «nubeiro piezas»")
	}
	if _, err := e.Fichero(nombre + ".sh"); err != nil {
		return nil, a.fallo(1, "SIN_GUION", "pieza", nombre, "reason", "esa pieza no lleva un guion para dentro de una máquina ("+nombre+".sh)")
	}
	f, err := valores.Nuevo(&e.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return nil, a.fallo(1, "RECETA_ROTA", "pieza", nombre, "reason", err.Error())
	}
	if codigo := a.ponerValores(f, opcionesEjecutar{valores: pares}); codigo != 0 {
		return nil, codigo
	}
	ent := &valores.Entorno{Form: f, Guardados: map[string]any{}, LeerFichero: e.Fichero}
	guion, err := ent.Contenido(nombre + ".sh")
	if err != nil {
		return nil, a.fallo(1, "GUION_NO_SALE", "pieza", nombre, "reason", err.Error())
	}
	return []byte(guion), 0
}

// entrarConGuion lanza un guion dentro de la máquina por ssh y enseña lo que
// dijo.
func (a *app) entrarConGuion(ac *acceso, guion []byte, o opcionesEntrar) int {
	args := append(append([]string{"ssh"}, ac.opcion...), ac.destino, "sudo", "bash", "-s")
	if o.enSeco {
		a.lanzarAcceso(ac, args, o)
		fmt.Fprint(a.sal, string(guion))
		return 0
	}
	if err := a.dejarEntrar(ac); err != nil {
		return a.informar(err)
	}
	if o.ordenes {
		ac.filas[len(ac.filas)-1].Ordenes = []string{orden.Mostrar(args, nil)}
	}
	fmt.Fprintln(a.sal, ac.cab)
	plano.Escribir(a.sal, ac.filas)
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: args, Entrada: guion})
	if err != nil {
		return a.fallo(1, "NO_SE_LANZA", "programa", "ssh", "reason", err.Error())
	}
	fmt.Fprint(a.sal, string(r.Salida))
	if len(r.Error) > 0 {
		fmt.Fprint(a.sal, string(r.Error))
	}
	switch {
	case r.Codigo == 255:
		return a.fallo(1, "NO_SE_ENTRA", "máquina", ac.a.Como(), "reason", "ssh no ha podido conectar; "+ac.a.SiNoConecta)
	case r.Codigo != 0:
		return a.fallo(1, "ORDEN_FALLA", "máquina", ac.a.Como(), "salida", strconv.Itoa(r.Codigo), "reason", "el guion terminó mal dentro de la máquina")
	}
	return 0
}

// copiar lleva ficheros a una máquina o los trae: lo que está en la máquina
// se escribe con «:» delante.
//
//	nubeiro copiar <máquina> <origen>… <destino>
func (a *app) copiar(args []string) int {
	fs := flag.NewFlagSet("copiar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEntrar
	o.flags(fs)
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) < 3 {
		return a.fallo(2, "FALTA_MAQUINA", "reason", "nubeiro copiar <máquina> <origen>… <destino>; lo que está en la máquina empieza por «:» (nubeiro copiar web index.html :/var/www/html/)")
	}
	rutas, enLaMaquina, carpeta := sueltos[1:], false, false
	for i, r := range rutas {
		if strings.HasPrefix(r, ":") {
			enLaMaquina = true
		} else if info, err := os.Stat(r); err == nil && info.IsDir() && i < len(rutas)-1 {
			// Una carpeta de origen se copia entera; el destino no cuenta.
			carpeta = true
		}
	}
	if !enLaMaquina {
		return a.fallo(2, "FALTA_DESTINO", "reason", "lo que está en la máquina empieza por «:»: nubeiro copiar "+sueltos[0]+" index.html :/var/www/html/")
	}
	ac, err := a.prepararAcceso(sueltos[0], "copiar", o)
	if err != nil {
		return a.informar(err)
	}
	lanzar := append([]string{"scp"}, ac.opcion...)
	if carpeta {
		lanzar = append(lanzar, "-r")
	}
	for _, r := range rutas {
		if strings.HasPrefix(r, ":") {
			r = ac.destino + r
		}
		lanzar = append(lanzar, r)
	}
	codigo, salida := a.lanzarAcceso(ac, lanzar, o)
	switch {
	case codigo != 0:
		return codigo
	case salida == 255:
		return a.fallo(1, "NO_SE_ENTRA", "máquina", ac.a.Como(), "reason", "scp no ha podido conectar; "+ac.a.SiNoConecta)
	case salida != 0:
		return a.fallo(1, "COPIA_FALLA", "máquina", ac.a.Como(), "salida", strconv.Itoa(salida), "reason", "scp no ha podido copiar")
	}
	if !o.enSeco {
		fmt.Fprintln(a.sal, "[ok]   copiado")
	}
	return 0
}

// cortarEn parte los argumentos en la primera marca: lo de antes y lo de después.
func cortarEn(args []string, marca string) (antes, despues []string) {
	for i, x := range args {
		if x == marca {
			return args[:i], args[i+1:]
		}
	}
	return args, nil
}

// prepararAcceso busca la máquina (y aquella por la que se salta), mira que
// se pueda entrar y arma las opciones de ssh. No pinta nada: el fallo sale
// como error, para el modo plano y para la pantalla.
func (a *app) prepararAcceso(que, para string, o opcionesEntrar) (*acceso, error) {
	h, err := a.hogar()
	if err != nil {
		return nil, &errorOrden{1, "HOGAR_ROTO", []string{"reason", err.Error()}}
	}
	x, t, err := a.explorador(h, o.contexto, o.region)
	if err != nil {
		return nil, err
	}
	if porque, no := t.noLanza()["ssh"]; no {
		return nil, &errorOrden{1, "NO_SE_LANZA", []string{"contexto", t.c.Nombre, "reason", "aquí no se lanza «ssh»: " + porque}}
	}
	ctx := context.Background()
	m, err := a.buscarAcceso(ctx, x, que)
	if err != nil {
		return nil, err
	}
	ac := &acceso{a: m, cab: "nubeiro · " + t.linea() + " · " + para + " · " + m.Como()}
	if o.usuario != "" {
		m.Usuario = o.usuario
	}
	direccion := m.Direccion
	var salto []string
	if o.por != "" {
		s, err := a.buscarAcceso(ctx, x, o.por)
		if err != nil {
			return nil, err
		}
		if s.Direccion == "" {
			return nil, &errorOrden{1, "SIN_IP_PUBLICA", []string{"máquina", s.Como(), "reason", "no tiene ip pública: no sirve para saltar a otra"}}
		}
		claveSalto, _, err := a.claveDe(ctx, x, s, "")
		if err != nil {
			return nil, err
		}
		ac.claves = append(ac.claves, claveSalto)
		// El salto es otro ssh, con su propia clave, que solo hace de túnel.
		tunel := append(append([]string{"ssh"}, a.opcionesSSH(claveSalto, s.ID)...), "-W", "%h:%p", s.Usuario+"@"+s.Direccion)
		// BLINDAJE -> ssh pasa el ProxyCommand a un shell: cada trozo va
		// citado, o una ruta de clave con espacios partiría la orden.
		salto = []string{"-o", "ProxyCommand=" + orden.Mostrar(tunel, nil)}
		direccion = m.Privada
		ac.filas = append(ac.filas, plano.Fila{Marca: plano.Ok, Clave: "por", Valor: s.Como() + " · " + s.ID + " · " + s.Direccion, Origen: s.Servicio})
	}
	if direccion == "" {
		return nil, &errorOrden{1, "SIN_IP_PUBLICA", []string{"máquina", m.Como(), "reason", "no tiene ip pública; entra a través de otra que sí: nubeiro " + para + " " + que + " --por <máquina>"}}
	}
	fichero, nota, err := a.claveDe(ctx, x, m, o.clave)
	if err != nil {
		return nil, err
	}
	ac.claves = append(ac.claves, fichero)
	ac.opcion = append(a.opcionesSSH(fichero, m.ID), salto...)
	ac.destino = m.Usuario + "@" + direccion
	ac.filas = append([]plano.Fila{{Marca: plano.Ok, Clave: m.Titulo, Valor: m.ID + " · " + direccion, Origen: m.Servicio}}, ac.filas...)
	enClave := a.conTilde(fichero)
	if nota != "" {
		enClave += " · " + nota
	}
	ac.filas = append(ac.filas, plano.Fila{Marca: plano.Ok, Clave: "clave", Valor: enClave, Origen: m.Clave})
	return ac, nil
}

// buscarAcceso busca una máquina a la que se pueda entrar y que esté encendida.
func (a *app) buscarAcceso(ctx context.Context, x *explorar.Explorador, que string) (explorar.Acceso, error) {
	m, err := x.Acceso(ctx, que)
	var sin *explorar.ErrSinAcceso
	var varios *explorar.ErrVarios
	switch {
	case errors.As(err, &sin):
		return m, &errorOrden{1, "NO_EXISTE", []string{sin.Titulo, que, "reason", sin.Error() + "; mira «nubeiro ver " + sin.Tipo + "»"}}
	case errors.As(err, &varios):
		return m, &errorOrden{1, "VARIAS", []string{"máquina", que, "reason", varios.Error() + "; di cuál por su id"}}
	case err != nil:
		return m, &errorOrden{1, "NO_SE_PUEDE_MIRAR", []string{"reason", err.Error()}}
	}
	if !m.Encendida {
		return m, &errorOrden{1, "MAQUINA_PARADA", []string{m.Titulo, m.Como(), "reason", "está «" + m.Estado + "»; " + m.SiParada}}
	}
	return m, nil
}

// claveDe es el fichero de la clave privada de una máquina: el que se diga
// o, de donde su tipo de recurso dice que se busque, el que sea de su par de
// claves. nota dice que se ha comprobado.
// MOTIVO -> Un fichero con el nombre esperado puede ser de otro lab: ssh
// contesta «Permission denied» y parece cosa de la red (visto en el lab). Se
// compara la huella antes de entrar; lo que no se puede comparar sigue como
// antes, con el primero que exista.
func (a *app) claveDe(ctx context.Context, x *explorar.Explorador, m explorar.Acceso, dicha string) (ruta, nota string, err error) {
	var candidatos []string
	if dicha != "" {
		if _, err := os.Stat(dicha); err != nil {
			return "", "", &errorOrden{1, "SIN_CLAVE", []string{m.Titulo, m.Como(), "reason", "no encuentro «" + dicha + "»"}}
		}
		candidatos = []string{dicha}
	}
	for _, f := range m.Ficheros {
		if dicha != "" {
			break
		}
		ruta := f
		if strings.HasPrefix(f, "~/") {
			ruta = filepath.Join(a.home, f[2:])
		}
		if _, err := os.Stat(ruta); err != nil {
			continue
		}
		if abs, err := filepath.Abs(ruta); err == nil {
			ruta = abs
		}
		candidatos = append(candidatos, ruta)
	}
	if len(candidatos) == 0 {
		return "", "", &errorOrden{1, "SIN_CLAVE", []string{m.Titulo, m.Como(), "clave", m.Clave,
			"reason", "no encuentro el fichero de la clave «" + m.Clave + "» (" + strings.Join(m.Ficheros, ", ") + "); dilo con --clave <fichero>"}}
	}
	huella := x.HuellaDeClave(ctx, m)
	if huella == "" {
		return candidatos[0], "", nil
	}
	sinComparar := ""
	for _, c := range candidatos {
		datos, err := os.ReadFile(c)
		coincide, sabe := false, false
		if err == nil {
			coincide, sabe = clave.Coincide(datos, huella)
		}
		switch {
		case coincide:
			return c, "es la de " + m.Clave, nil
		case !sabe && sinComparar == "":
			sinComparar = c
		}
	}
	if sinComparar != "" {
		return sinComparar, "", nil
	}
	razon := a.conTilde(candidatos[0]) + " no es la clave «" + m.Clave + "» de esta cuenta: su huella no coincide"
	if m.SiOtraClave != "" {
		razon += "; " + m.SiOtraClave
	}
	return "", "", &errorOrden{1, "CLAVE_NO_VALE", []string{m.Titulo, m.Como(), "clave", m.Clave, "reason", razon}}
}

// opcionesSSH son las que comparten ssh y scp. La huella de cada máquina se
// apunta por su id y en un fichero de nubeiro: en un lab las direcciones se
// reutilizan y ssh se negaría a entrar en una máquina nueva con la ip de otra.
func (a *app) opcionesSSH(clave, id string) []string {
	return []string{"-i", clave, "-o", "IdentitiesOnly=yes", "-o", "HostKeyAlias=" + id,
		"-o", "UserKnownHostsFile=" + filepath.Join(a.rutas.Estado, "ssh", "hosts"), "-o", "StrictHostKeyChecking=accept-new"}
}

// lanzarAcceso pinta lo que va a usar y lanza la orden conectada a la
// terminal. Devuelve un código si no pudo lanzarla, y la salida del programa.
func (a *app) lanzarAcceso(ac *acceso, args []string, o opcionesEntrar) (codigo, salida int) {
	if h, err := a.hogar(); err == nil {
		o.ordenes = o.ordenes || h.Preferencias.VerOrdenes == hogar.Siempre
	}
	if !o.enSeco {
		if err := a.dejarEntrar(ac); err != nil {
			return a.informar(err), 0
		}
	}
	if o.ordenes || o.enSeco {
		ac.filas[len(ac.filas)-1].Ordenes = []string{orden.Mostrar(args, nil)}
	}
	fmt.Fprintln(a.sal, ac.cab)
	plano.Escribir(a.sal, ac.filas)
	if o.enSeco {
		return 0, 0
	}
	if !a.tiene(args[0]) {
		return a.fallo(1, "FALTA_PROGRAMA", "programa", args[0], "reason", "no está instalado"), 0
	}
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: args, Interactiva: true})
	if err != nil {
		return a.fallo(1, "NO_SE_LANZA", "programa", args[0], "reason", err.Error()), 0
	}
	return 0, r.Codigo
}

// dejarEntrar deja listo lo que ssh necesita en disco: las claves, sin
// permisos para otros, y la carpeta de las huellas.
func (a *app) dejarEntrar(ac *acceso) error {
	// BLINDAJE -> ssh no acepta una clave que otros pueden leer, y la del lab
	// se descarga así.
	for _, clave := range ac.claves {
		if info, err := os.Stat(clave); err == nil && info.Mode().Perm()&0o077 != 0 {
			if err := os.Chmod(clave, 0o600); err != nil {
				return &errorOrden{1, "CLAVE_ABIERTA", []string{"clave", a.conTilde(clave), "reason", "ssh no la acepta con esos permisos y no se pueden cambiar: " + err.Error()}}
			}
			for i := range ac.filas {
				if ac.filas[i].Clave == "clave" && strings.HasPrefix(ac.filas[i].Valor, a.conTilde(clave)) {
					ac.filas[i].Valor += " · permisos a 600"
				}
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(a.rutas.Estado, "ssh"), 0o700); err != nil {
		return &errorOrden{1, "ESTADO_ROTO", []string{"reason", err.Error()}}
	}
	return nil
}

// tiene dice si un programa está instalado.
func (a *app) tiene(programa string) bool {
	if a.hay != nil {
		return a.hay(programa)
	}
	_, err := exec.LookPath(programa)
	return err == nil
}
