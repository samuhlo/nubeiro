package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] IDENTIDADES
// nubeiro identidad [<nombre>|guardar <nombre> …|quitar <nombre>]
// Varias identidades guardadas (la de casa, la que pide un examen) y una en
// uso: cambiar de una a otra cambia el sufijo de los nombres y las etiquetas
// de todo lo que se cree después.
// =============================================================================

const usoIdentidad = "nubeiro identidad [<nombre>|guardar <nombre> --alumno a --nombre-completo n --etiqueta k=v|quitar <nombre>] [--json]"

// identidadDeLaOrden saca «--identidad <nombre>» de cualquier orden y la deja
// puesta para esta sola vez. Lo de detrás de «--» es de la orden de dentro.
// MOTIVO -> En «encargo abrir» la opción es suya: fija la identidad del
// encargo en vez de valer para una orden.
func (a *app) identidadDeLaOrden(args []string) ([]string, int) {
	a.identidad = ""
	if len(args) > 0 && (args[0] == "encargo" || args[0] == "identidad") {
		return args, 0
	}
	resto, pedida, falta := sacarOpcion(args, "identidad")
	if falta {
		return nil, a.fallo(2, "OPCION_NO_VALE", "reason", "di cuál: --identidad <nombre>")
	}
	if pedida == "" {
		return resto, 0
	}
	// GUARD -> Se mira antes de repartir: una identidad que no existe es una
	// orden que no se entiende (2), no un hogar roto (1).
	h, err := a.hogar()
	if err != nil {
		return nil, a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	if _, err := h.Perfil.Con(pedida); err != nil {
		return nil, a.fallo(2, "IDENTIDAD_DESCONOCIDA", "identidad", pedida, "reason", err.Error())
	}
	a.identidad = pedida
	return resto, 0
}

// sacarOpcion quita «--nombre dato» (o «--nombre=dato») de los argumentos de
// una orden y devuelve el dato; lo de detrás de «--» no se mira. falta dice
// que la opción vino sin su dato.
func sacarOpcion(args []string, nombre string) (resto []string, dato string, falta bool) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		pegado, esPegado := strings.CutPrefix(strings.TrimPrefix(arg, "-"), "-"+nombre+"=")
		if !esPegado {
			pegado, esPegado = strings.CutPrefix(arg, "-"+nombre+"=")
		}
		switch {
		case arg == "--":
			return append(resto, args[i:]...), dato, false
		case arg == "--"+nombre || arg == "-"+nombre:
			if i+1 >= len(args) {
				return nil, "", true
			}
			i++
			dato = args[i]
		case esPegado:
			dato = pegado
		default:
			resto = append(resto, arg)
		}
	}
	return resto, dato, false
}

// iaDeLaOrden saca «--modelo» y «--esfuerzo» de las órdenes que preguntan a
// la ia: valen para esa sola vez y no se guardan.
// MOTIVO -> Se sacan antes de repartir porque «pregunta» toma todos sus
// argumentos como texto: las opciones no pueden acabar dentro de la petición.
func (a *app) iaDeLaOrden(args []string) ([]string, int) {
	a.eleccion = ia.Eleccion{}
	if len(args) == 0 {
		return args, 0
	}
	switch {
	case args[0] == "pregunta", args[0] == "arreglo", args[0] == "enunciado":
	case args[0] == "receta" && len(args) > 1 && args[1] == "nueva":
	default:
		return args, 0
	}
	var falta bool
	if args, a.eleccion.Modelo, falta = sacarOpcion(args, "modelo"); falta {
		return nil, a.fallo(2, "OPCION_NO_VALE", "reason", "di cuál: --modelo <modelo>")
	}
	if args, a.eleccion.Esfuerzo, falta = sacarOpcion(args, "esfuerzo"); falta {
		return nil, a.fallo(2, "OPCION_NO_VALE", "reason", "di cuál: --esfuerzo <nivel>")
	}
	return args, 0
}

// perfilDe es el perfil con la identidad con la que se lanzó una ejecución:
// seguirla después de cambiar de identidad no le cambia las etiquetas a
// medias. Si se pide otra para esta orden, o aquella ya no existe, vale la de ahora.
func (a *app) perfilDe(h *hogar.Hogar, ej *ejecucion.Ejecucion) hogar.Perfil {
	if a.identidad != "" || ej.Identidad == "" || ej.Identidad == h.Perfil.EnUso() {
		return h.Perfil
	}
	a.identidad = ej.Identidad
	suyo, err := a.hogar()
	a.identidad = ""
	if err != nil {
		return h.Perfil
	}
	return suyo.Perfil
}

func (a *app) identidades(args []string) int {
	fs := flag.NewFlagSet("identidad", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	comoJSON := fs.Bool("json", false, "una línea json por identidad")
	var id hogar.Identidad
	fs.StringVar(&id.Alumno, "alumno", "", "el sufijo de los nombres")
	fs.StringVar(&id.NombreCompleto, "nombre-completo", "", "el nombre entero")
	fs.Func("etiqueta", "clave=valor", func(s string) error {
		k, v, ok := strings.Cut(s, "=")
		if !ok || k == "" {
			return errors.New("clave=valor")
		}
		id.Etiquetas = append(id.Etiquetas, hogar.Par{Clave: k, Valor: v})
		return nil
	})
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) > 2 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", usoIdentidad)
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	conDatos := id.Alumno != "" || id.NombreCompleto != "" || len(id.Etiquetas) > 0
	switch {
	case len(sueltos) == 0 && !conDatos:
		return a.identidadLista(h, *comoJSON)
	case len(sueltos) == 2 && sueltos[0] == "guardar":
		if err := hogar.GuardarIdentidad(a.rutas, sueltos[1], id); err != nil {
			return a.identidadNoVale(err)
		}
		if codigo := a.identidadFila(sueltos[1]); codigo != 0 {
			return codigo
		}
		if ahora, err := a.hogar(); err == nil && ahora.Perfil.EnUso() != sueltos[1] {
			fmt.Fprintln(a.sal, "ponla en uso: nubeiro identidad "+sueltos[1])
		}
		return 0
	case len(sueltos) == 2 && sueltos[0] == "quitar" && !conDatos:
		if e, ok := a.encargoAbierto(); ok && e.Identidad == sueltos[1] {
			return a.fallo(1, "IDENTIDAD_EN_USO", "identidad", sueltos[1], "reason", "la usa el encargo abierto «"+e.Nombre+"»; ciérralo antes: nubeiro encargo cerrar")
		}
		if err := hogar.QuitarIdentidad(a.rutas, sueltos[1]); err != nil {
			return a.identidadNoVale(err)
		}
		plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "identidad", Valor: sueltos[1] + " · quitada"}})
		return 0
	case len(sueltos) == 1 && !conDatos:
		if _, err := hogar.CambiarOpcion(a.rutas, "identidad", sueltos[0]); err != nil {
			return a.identidadNoVale(&hogar.NoVale{Clave: sueltos[0], Desconocida: true, Razon: razonDe(err)})
		}
		return a.identidadFila(sueltos[0])
	}
	return a.fallo(2, "OPCION_NO_VALE", "reason", usoIdentidad)
}

func razonDe(err error) string {
	var nv *hogar.NoVale
	if errors.As(err, &nv) {
		return nv.Razon
	}
	return err.Error()
}

// resumenIdentidad es una identidad en una línea: su sufijo, su nombre
// completo si lo tiene y las etiquetas que llevaría lo creado con ella.
func resumenIdentidad(p hogar.Perfil) string {
	partes := []string{"alumno " + p.Alumno}
	if p.NombreCompleto != "" {
		partes = append(partes, p.NombreCompleto)
	}
	for _, e := range p.Etiquetas {
		partes = append(partes, e.Clave+"="+e.Valor)
	}
	return strings.Join(partes, " · ")
}

func (a *app) identidadFila(nombre string) int {
	p, err := hogar.LeerPerfil(a.rutas)
	if err == nil {
		p, err = p.Con(nombre)
	}
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	plano.Escribir(a.sal, []plano.Fila{{Marca: plano.Ok, Clave: "identidad", Valor: nombre + " · " + resumenIdentidad(p)}})
	return 0
}

func (a *app) identidadLista(h *hogar.Hogar, comoJSON bool) int {
	// MOTIVO -> Se parte del perfil del archivo: el del hogar ya lleva encima
	// las etiquetas del encargo abierto, que no son de ninguna identidad.
	perfil, err := hogar.LeerPerfil(a.rutas)
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	enUso := h.Perfil.EnUso()
	nombres := perfil.NombresIdentidades()
	var filas [][]string
	for _, n := range nombres {
		p, err := perfil.Con(n)
		if err != nil {
			continue
		}
		if comoJSON {
			linea := struct {
				Nombre         string            `json:"nombre"`
				EnUso          bool              `json:"en_uso,omitempty"`
				Alumno         string            `json:"alumno"`
				NombreCompleto string            `json:"nombre_completo,omitempty"`
				Etiquetas      map[string]string `json:"etiquetas,omitempty"`
			}{Nombre: n, EnUso: n == enUso, Alumno: p.Alumno, NombreCompleto: p.NombreCompleto, Etiquetas: map[string]string{}}
			for _, e := range p.Etiquetas {
				linea.Etiquetas[e.Clave] = e.Valor
			}
			a.escribirJSON(linea)
			continue
		}
		marca := ""
		if n == enUso {
			marca = "▸"
		}
		filas = append(filas, []string{marca, n, resumenIdentidad(p)})
	}
	if comoJSON {
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · identidades")
	plano.Tabla(a.sal, filas)
	if len(nombres) == 1 {
		fmt.Fprintln(a.sal, "guarda otra: nubeiro identidad guardar <nombre> --alumno <sufijo>")
	}
	return 0
}

// identidadNoVale pinta el fallo de una orden de identidades.
func (a *app) identidadNoVale(err error) int {
	var enUso *hogar.EnUso
	var nv *hogar.NoVale
	switch {
	case errors.As(err, &enUso):
		return a.fallo(1, "IDENTIDAD_EN_USO", "identidad", enUso.Nombre, "reason", "está en uso; cambia antes a otra: nubeiro identidad "+enUso.Otra)
	case !errors.As(err, &nv):
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	case nv.Desconocida:
		return a.fallo(2, "IDENTIDAD_DESCONOCIDA", "identidad", nv.Clave, "reason", nv.Razon)
	case nv.Clave == "alumno":
		return a.opcionNoVale(err)
	}
	return a.fallo(2, "OPCION_NO_VALE", "identidad", nv.Clave, "reason", nv.Razon)
}
