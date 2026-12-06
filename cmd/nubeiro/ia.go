package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/doctor"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/ia"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] IA: MOTORES, SESIÓN, MODELO Y ESFUERZO
// nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [m]|esfuerzo [nivel]]
// nubeiro no inicia sesión en ninguna ia: lanza el programa que ya sabe
// hacerlo con tu suscripción (los motores de catalogo/ia.yaml) y apunta en
// preferencias.yaml cuál se usa, con qué modelo y con cuánto esfuerzo.
// =============================================================================

const usoIA = "nubeiro ia [motor <nombre>|entrar <motor>|salir [motor]|modelo [<modelo>]|esfuerzo [<nivel>]] [--json]"

// motoresIA son los motores de serie con los propios encima.
func (a *app) motoresIA() (ia.Motores, error) {
	fuentes := [][]byte{catalogo.MotoresIA}
	propios, err := os.ReadFile(a.rutas.ArchivoIA())
	switch {
	case err == nil:
		fuentes = append(fuentes, propios)
	case !os.IsNotExist(err):
		return ia.Motores{}, &errorOrden{1, "IA_ROTA", []string{"archivo", a.conTilde(a.rutas.ArchivoIA()), "reason", err.Error()}}
	}
	ms, err := ia.Cargar(fuentes...)
	if err != nil {
		return ms, &errorOrden{1, "IA_ROTA", []string{"archivo", a.conTilde(a.rutas.ArchivoIA()), "reason", err.Error()}}
	}
	return ms, nil
}

func (a *app) sitioIA() ia.Sitio {
	return ia.Sitio{Lanzador: a.lanzador, Carpeta: a.rutas.CarpetaIA, Hay: a.tiene}
}

// motorDesconocido es el fallo de nombrar un motor que no está.
func motorDesconocido(ms ia.Motores, nombre string) error {
	return &errorOrden{2, "MOTOR_DESCONOCIDO", []string{"motor", nombre, "reason", "no hay ningún motor con ese nombre; están " + strings.Join(ms.Nombres, ", ")}}
}

// validarIA mira un dato de ia contra los motores antes de guardarlo.
func (a *app) validarIA(clave, dato string) error {
	ms, err := a.motoresIA()
	if err != nil {
		return err
	}
	if clave == "ia.motor" && dato != "" {
		if _, ok := ms.Motor(dato); !ok {
			return motorDesconocido(ms, dato)
		}
	}
	return nil
}

// estadoMotor es un motor mirado, como se enseña en una línea.
type estadoMotor struct {
	Motor     string `json:"motor"`
	Titulo    string `json:"titulo,omitempty"`
	Programa  string `json:"programa"`
	Instalado bool   `json:"instalado"`
	Sesion    bool   `json:"sesion"`
	Dice      string `json:"dice,omitempty"`
	EnUso     bool   `json:"en_uso,omitempty"`
	Modelo    string `json:"modelo,omitempty"`
	Esfuerzo  string `json:"esfuerzo,omitempty"`

	sinSesionQueMirar bool
	propio            bool
}

func (a *app) mirarMotor(m ia.Motor, pr hogar.Preferencias) estadoMotor {
	e := a.sitioIA().Mirar(context.Background(), m)
	em := estadoMotor{Motor: m.Nombre, Titulo: m.Titulo, Programa: m.Programa, Instalado: e.Instalado, Sesion: e.Sesion, Dice: e.Dice,
		sinSesionQueMirar: m.Sesion.Orden == "", propio: m.Propio}
	if pr.IA.Motor == m.Nombre {
		em.EnUso, em.Modelo, em.Esfuerzo = true, pr.IA.Modelo, pr.IA.Esfuerzo
	}
	return em
}

// texto es el estado del motor en una frase; ok dice si está para preguntar.
func (e estadoMotor) texto(agenteAMano bool) (texto string, ok bool) {
	var partes []string
	switch {
	case e.EnUso && agenteAMano:
		partes = append(partes, "elegido")
	case e.EnUso:
		partes = append(partes, "en uso")
	}
	switch {
	case !e.Instalado:
		return strings.Join(append(partes, "falta el programa "+e.Programa), " · "), false
	case !e.Sesion:
		return strings.Join(append(partes, "sin sesión", "entra con: nubeiro ia entrar "+e.Motor), " · "), false
	case e.sinSesionQueMirar:
		partes = append(partes, "lista para preguntar")
	default:
		partes = append(partes, "sesión abierta")
	}
	if e.Dice != "" {
		partes = append(partes, e.Dice)
	}
	if e.Modelo != "" {
		partes = append(partes, "modelo "+e.Modelo)
	}
	if e.Esfuerzo != "" {
		partes = append(partes, "esfuerzo "+e.Esfuerzo)
	}
	return strings.Join(partes, " · "), true
}

func (a *app) ia(args []string) int {
	comoJSON := false
	var sueltos []string
	for _, arg := range args {
		if arg == "--json" || arg == "-json" {
			comoJSON = true
			continue
		}
		sueltos = append(sueltos, arg)
	}
	if len(sueltos) == 0 {
		return a.iaEstado(comoJSON)
	}
	switch sueltos[0] {
	case "motor":
		if len(sueltos) != 2 {
			return a.fallo(2, "OPCION_NO_VALE", "reason", usoIA)
		}
		if _, err := a.hogar(); err != nil {
			return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
		}
		o, err := a.cambiarOpcion("ia.motor", sueltos[1])
		if err != nil {
			return a.opcionNoVale(err)
		}
		return a.enseñarOpcion(o, comoJSON)
	}
	return a.fallo(2, "ORDEN_DESCONOCIDA", "orden", "ia "+sueltos[0], "reason", usoIA)
}

// iaEstado enseña cada motor: si su programa está, si su sesión vale y cuál
// se usa. Con «agente:» escrito a mano, que gana, también se dice.
func (a *app) iaEstado(comoJSON bool) int {
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	ms, err := a.motoresIA()
	if err != nil {
		return a.informar(err)
	}
	pr := h.Preferencias
	agente := strings.TrimSpace(pr.Agente)
	var filas []plano.Fila
	if agente != "" && !comoJSON {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "agente", Valor: agente + " · escrito a mano: gana al motor", Origen: "preferencias"})
	}
	for _, nombre := range ms.Nombres {
		m, _ := ms.Motor(nombre)
		e := a.mirarMotor(m, pr)
		if comoJSON {
			a.escribirJSON(e)
			continue
		}
		texto, ok := e.texto(agente != "")
		fila := plano.Fila{Marca: plano.Nada, Clave: nombre, Valor: texto, Origen: "serie"}
		if ok {
			fila.Marca = plano.Ok
		}
		if e.propio {
			fila.Origen = "propia"
		}
		filas = append(filas, fila)
	}
	if comoJSON {
		return 0
	}
	fmt.Fprintln(a.sal, "nubeiro · ia")
	plano.Escribir(a.sal, filas)
	if pr.IA.Motor == "" && agente == "" {
		fmt.Fprintln(a.sal, "ningún motor elegido: nubeiro ia motor <nombre>")
	}
	return 0
}

// doctorIA es la fila del doctor sobre la ia. Solo mira, y que no haya
// sesión no es un fallo del equipo: se dice cómo entrar.
func (a *app) doctorIA() []doctor.Fila {
	pr, err := hogar.LeerPreferencias(a.rutas)
	if err != nil {
		return nil // lo dice ya la fila de preferencias
	}
	f := doctor.Fila{Estado: doctor.Desconocido, Clave: "ia"}
	ms, err := a.motoresIA()
	var eo *errorOrden
	switch {
	case errors.As(err, &eo):
		f.Estado, f.Codigo, f.Razon = doctor.Mal, eo.cod, eo.Error()
	case strings.TrimSpace(pr.Agente) != "":
		f.Estado, f.Valor, f.Origen = doctor.Bien, "agente escrito a mano: "+strings.TrimSpace(pr.Agente), "preferencias"
	case pr.IA.Motor == "":
		f.Valor = "ningún motor elegido · entra con: nubeiro ia entrar <motor>"
	default:
		m, ok := ms.Motor(pr.IA.Motor)
		if !ok {
			f.Valor = pr.IA.Motor + " · no hay ningún motor con ese nombre; están " + strings.Join(ms.Nombres, ", ")
			break
		}
		e := a.mirarMotor(m, pr)
		e.EnUso = false // en el doctor solo sale el elegido: no hace falta decirlo
		texto, listo := e.texto(false)
		f.Valor = m.Nombre + " · " + texto
		if listo {
			f.Estado = doctor.Bien
		}
	}
	return []doctor.Fila{f}
}
