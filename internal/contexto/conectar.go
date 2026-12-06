package contexto

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// =============================================================================
// [AUTH] CONECTAR PEGANDO CREDENCIALES
// El bloque que da el laboratorio se escribe en el perfil del programa de la
// nube, como haría «aws configure», y se comprueba. nubeiro no lo guarda en
// ningún otro sitio y nunca lo enseña.
// =============================================================================

// Pegado son las credenciales pegadas, por clave.
type Pegado map[string]string

// LeerPegado saca las líneas «clave=valor» del bloque. Ignora cabeceras
// («[default]»), comentarios y claves que no se esperan.
func LeerPegado(texto string, claves []archivo.ClaveCredencial) (Pegado, error) {
	esperada := map[string]bool{}
	for _, c := range claves {
		esperada[c.Nombre] = true
	}
	p := Pegado{}
	for _, linea := range strings.Split(texto, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(linea), "=")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if ok && esperada[k] && v != "" {
			p[k] = v
		}
	}
	for _, c := range claves {
		if p[c.Nombre] == "" {
			return nil, fmt.Errorf("falta «%s» en lo pegado", c.Nombre)
		}
	}
	return p, nil
}

const mascara = "············"

// Enmascarar enseña una línea pegada sin su secreto: de los valores solo
// asoma lo que la clave permite (Muestra), y de las líneas que no se
// reconocen, nada.
func Enmascarar(linea string, claves []archivo.ClaveCredencial) string {
	k, v, ok := strings.Cut(strings.TrimSpace(linea), "=")
	if !ok {
		return strings.TrimSpace(linea)
	}
	k, v = strings.TrimSpace(k), strings.TrimSpace(v)
	muestra := 0
	for _, c := range claves {
		if c.Nombre == k {
			muestra = c.Muestra
		}
	}
	if muestra > len(v) {
		muestra = len(v)
	}
	return k + "=" + v[:muestra] + mascara
}

// EstadoPaso de una línea del resultado de conectar.
type EstadoPaso int

const (
	PasoBien EstadoPaso = iota
	PasoMal
	PasoNota
)

// Paso es una línea del resultado de conectar.
type Paso struct {
	Estado EstadoPaso
	Clave  string
	Valor  string
	Origen string
	Orden  string // lo que se lanzó, para «ver órdenes»; sin secretos
	Codigo string // si está mal
	Razon  string
}

// Conectar escribe lo pegado en el perfil del contexto, comprueba quién soy y
// lo que pida la clase, y devuelve las líneas del resultado y lo que hay que
// guardar del contexto. Si las credenciales no valen, para ahí y no lo da por
// conectado. regionOrigen dice de dónde salió la región del contexto.
func Conectar(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, c Contexto, clase string, pegado Pegado, regionOrigen string, ahora time.Time) ([]Paso, Guardado) {
	g := c.Guardado
	cfg := p.Contextos.Conectar

	paso, ok := escribirCredenciales(ctx, l, cfg, c, pegado)
	if !ok {
		return []Paso{paso}, g
	}
	return ComprobarConexion(ctx, l, p, c, clase, []Paso{paso}, regionOrigen, ahora)
}

// IniciarSesion lanza en la terminal la orden con la que la clase inicia
// sesión (por ejemplo, sso) y comprueba como Conectar.
func IniciarSesion(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, c Contexto, clase, regionOrigen string, ahora time.Time) ([]Paso, Guardado) {
	linea := strings.ReplaceAll(p.Contextos.Clases[clase].Inicia, "{perfil}", c.Perfil)
	paso := Paso{Clave: "sesión", Orden: linea}
	args, err := orden.Partir(linea)
	if err != nil {
		return []Paso{mal(paso, "SESION_NO_INICIADA", "la orden «"+linea+"» está mal escrita: "+err.Error())}, c.Guardado
	}
	r, err := l.Lanzar(ctx, orden.Peticion{Args: args, Interactiva: true})
	switch {
	case err != nil:
		return []Paso{mal(paso, "SESION_NO_INICIADA", err.Error())}, c.Guardado
	case r.Codigo != 0:
		return []Paso{mal(paso, "SESION_NO_INICIADA", fmt.Sprintf("«%s» terminó con salida %d", linea, r.Codigo))}, c.Guardado
	}
	paso.Valor = "iniciada con «" + linea + "»"
	return ComprobarConexion(ctx, l, p, c, clase, []Paso{paso}, regionOrigen, ahora)
}

// ComprobarConexion mira quién soy y lo que pida la clase, tras escribir las
// credenciales o iniciar la sesión (la pantalla lanza el inicio de sesión por
// su cuenta y después llama a esta). pasos son las líneas ya hechas.
func ComprobarConexion(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, c Contexto, clase string, pasos []Paso, regionOrigen string, ahora time.Time) ([]Paso, Guardado) {
	g := c.Guardado
	s := MirarSesion(ctx, l, p, c, ahora)
	if s.Estado != Conectado {
		return append(pasos, Paso{
			Estado: PasoMal, Clave: "identidad", Origen: p.QuienSoy.Origen, Orden: s.Orden,
			Codigo: "CREDENCIALES_NO_VALEN", Razon: motivo(s),
		}), g
	}
	pasos = append(pasos,
		Paso{Clave: "identidad", Valor: identidadCorta(p.QuienSoy.Corta, s.Identidad), Origen: p.QuienSoy.Origen, Orden: s.Orden},
		Paso{Clave: "cuenta", Valor: cuentaEspaciada(s.Cuenta), Origen: p.QuienSoy.Origen},
		Paso{Clave: "región", Valor: c.Region, Origen: regionOrigen},
	)

	e := &orden.Ejecutor{Lanzador: l, Proveedor: p, Perfil: c.Perfil, Region: c.Region}
	cl := p.Contextos.Clases[clase]
	for _, comp := range cl.Comprueba {
		pasos = append(pasos, comprobar(ctx, e, comp))
	}
	if cl.Dura > 0 {
		pasos = append(pasos, Paso{Estado: PasoNota, Clave: "caduca", Valor: "en unas " + Duracion(cl.Dura) + ", contadas desde ahora"})
	}

	g.Clase, g.Conectado, g.Cuenta = clase, ahora, s.Cuenta
	return pasos, g
}

// escribirCredenciales lanza tal cual las órdenes de Escribe con lo pegado.
// BLINDAJE -> Los valores pegados van como secretos: en la orden que se
// enseña y en cualquier error salen como <oculto>.
func escribirCredenciales(ctx context.Context, l orden.Lanzador, cfg archivo.Conectar, c Contexto, pegado Pegado) (Paso, bool) {
	return EscribirPerfil(ctx, l, cfg, c, pegado, nil)
}

// EscribirPerfil es escribirCredenciales con más sustituciones, que no son
// secretas: las del emulador, que además de las claves escribe a dónde apunta
// el perfil.
func EscribirPerfil(ctx context.Context, l orden.Lanzador, cfg archivo.Conectar, c Contexto, pegado Pegado, otros map[string]string) (Paso, bool) {
	paso := Paso{Clave: "credenciales", Origen: cfg.Donde}
	var secretos []string
	for _, v := range pegado {
		secretos = append(secretos, v)
	}
	var mostradas []string
	for _, plantilla := range cfg.Escribe {
		args, err := orden.Partir(plantilla)
		if err != nil {
			return mal(paso, "CREDENCIALES_NO_GUARDADAS", "la orden «"+plantilla+"» está mal escrita: "+err.Error()), false
		}
		for i, a := range args {
			a = strings.ReplaceAll(a, "{perfil}", c.Perfil)
			a = strings.ReplaceAll(a, "{region}", c.Region)
			for k, v := range pegado {
				a = strings.ReplaceAll(a, "{"+k+"}", v)
			}
			for k, v := range otros {
				a = strings.ReplaceAll(a, "{"+k+"}", v)
			}
			args[i] = a
		}
		mostrada := orden.Mostrar(args, secretos)
		mostradas = append(mostradas, mostrada)
		paso.Orden = strings.Join(mostradas, "\n")
		r, err := l.Lanzar(ctx, orden.Peticion{Args: args})
		if err != nil {
			return mal(paso, "CREDENCIALES_NO_GUARDADAS", ocultarTodo(err.Error(), secretos)), false
		}
		if r.Codigo != 0 {
			return mal(paso, "CREDENCIALES_NO_GUARDADAS", ocultarTodo(strings.TrimSpace(string(r.Error)), secretos)), false
		}
	}
	paso.Valor = "guardadas en el perfil «" + c.Perfil + "»"
	return paso, true
}

func comprobar(ctx context.Context, e *orden.Ejecutor, comp archivo.ComprobacionClase) Paso {
	o := orden.Orden{Titulo: comp.Titulo, Linea: comp.Orden}
	paso := Paso{Clave: comp.Titulo, Origen: comp.Origen}
	if args, err := e.Preparar(o); err == nil {
		paso.Orden = orden.Mostrar(args, nil)
	}
	_, err := e.Lanzar(ctx, o)
	var f *orden.Fallo
	switch {
	case err == nil:
		paso.Valor = "existe"
	case errors.As(err, &f):
		paso.Estado, paso.Valor, paso.Codigo, paso.Razon = PasoMal, "no está", f.Codigo, f.Mensaje
	default:
		paso.Estado, paso.Valor, paso.Razon = PasoMal, "no se pudo mirar", err.Error()
	}
	return paso
}

func mal(p Paso, codigo, razon string) Paso {
	p.Estado, p.Codigo, p.Razon = PasoMal, codigo, razon
	return p
}

func ocultarTodo(texto string, secretos []string) string {
	for _, s := range secretos {
		texto = strings.ReplaceAll(texto, s, "<oculto>")
	}
	return texto
}

// identidadCorta saca lo que importa de la identidad con la expresión del
// proveedor; si no casa, la deja entera.
func identidadCorta(patron, identidad string) string {
	if patron == "" {
		return identidad
	}
	re, err := regexp.Compile(patron)
	if err != nil {
		return identidad
	}
	if m := re.FindStringSubmatch(identidad); len(m) > 1 {
		return m[1]
	}
	return identidad
}

// cuentaEspaciada escribe la cuenta en grupos de cuatro: «4712 0000 8830».
func cuentaEspaciada(cuenta string) string {
	var grupos []string
	for len(cuenta) > 4 {
		grupos = append(grupos, cuenta[:4])
		cuenta = cuenta[4:]
	}
	return strings.Join(append(grupos, cuenta), " ")
}

// motivo dice en claro por qué no se conectó.
func motivo(s Sesion) string {
	if s.Motivo != "" {
		return s.Motivo
	}
	return s.Texto()
}
