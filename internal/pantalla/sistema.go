package pantalla

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// =============================================================================
// [UI] 012 · SISTEMA
// El equipo, como lo ve «nubeiro doctor»: nubeiro instalado, el programa de
// la nube, reloj y carpetas. Lo que falta se arregla desde aquí, soltando la
// terminal: instalar el programa de la nube, actualizar nubeiro o volver a la
// versión anterior. Dice también si hay una versión más nueva publicada.
// =============================================================================

// Sistema es la vista 012.
type Sistema struct {
	cargado bool
	datos   DatosSistema
	linea   string
	real    bool
	// novedad es lo que se sabe de las versiones publicadas; mirando, que se
	// está preguntando ahora.
	novedad Novedad
	mirando bool
}

type sistemaCargado struct {
	datos   DatosSistema
	linea   string
	real    bool
	novedad Novedad
	// mirar es cómo preguntar después por la versión nueva, ya sin parar la
	// pantalla.
	mirar Mirar
}

// sistemaHecho llega al volver de una orden lanzada en la terminal.
type sistemaHecho struct{}

// novedadMirada llega con lo que contestó el canal.
type novedadMirada struct{ novedad Novedad }

func (v *Sistema) Nombre() string { return "sistema" }

func (v *Sistema) Cargar(a *App) tea.Msg { return v.cargar(a, SiHaceFalta) }

func (v *Sistema) cargar(a *App, mirar Mirar) tea.Msg {
	datos := a.F.Sistema()
	linea, real := a.F.Linea()
	return sistemaCargado{datos, linea, real, a.F.Novedad(LoSabido), mirar}
}

func (v *Sistema) lanzar(a *App, que string) tea.Cmd {
	cmd, err := a.F.OrdenSistema(que)
	if err != nil {
		a.Aviso = err.Error()
		return nil
	}
	return tea.ExecProcess(cmd, func(error) tea.Msg { return sistemaHecho{} })
}

func (v *Sistema) Actualizar(a *App, msg tea.Msg) tea.Cmd {
	switch m := msg.(type) {
	case sistemaCargado:
		v.datos, v.linea, v.real, v.novedad, v.cargado = m.datos, m.linea, m.real, m.novedad, true
		if !m.datos.Instalado {
			return nil
		}
		// MOTIVO -> Preguntar por la versión nueva sale a la red: va aparte,
		// para que la vista se vea ya con lo que se sabía.
		v.mirando = true
		return func() tea.Msg { return novedadMirada{a.F.Novedad(m.mirar)} }
	case novedadMirada:
		v.novedad, v.mirando = m.novedad, false
	case sistemaHecho:
		// GUARD -> Si desde aquí se actualizó o se volvió, este proceso es
		// ya la versión de antes: se sale para abrir la que está en uso.
		if a.F.Reabrir() {
			a.Reabrir = true
			return tea.Quit
		}
		v.cargado = false
		return func() tea.Msg { return v.cargar(a, Ahora) }
	case tea.KeyPressMsg:
		switch m.String() {
		case "q":
			return tea.Quit
		case "esc":
			return a.Cambiar("inicio")
		case "r":
			v.cargado = false
			return func() tea.Msg { return v.cargar(a, Ahora) }
		case "i":
			if v.datos.Falta == "" {
				a.Aviso = "no falta nada por instalar"
				return nil
			}
			return v.lanzar(a, "instalar")
		case "u":
			if !v.datos.Instalado {
				a.Aviso = "este nubeiro no viene del instalador: no se actualiza solo"
				return nil
			}
			return v.lanzar(a, "actualizar")
		case "a":
			switch {
			case !v.datos.Instalado:
				a.Aviso = "este nubeiro no viene del instalador: no guarda versión anterior"
				return nil
			case v.datos.Anterior == "":
				a.Aviso = "no hay ninguna versión anterior guardada"
				return nil
			}
			return v.lanzar(a, "volver")
		}
	}
	return nil
}

// filaNovedad es la fila de las versiones publicadas: va debajo de la de
// nubeiro y solo si viene del instalador.
func (v *Sistema) filaNovedad() Fila {
	n := v.novedad
	f := Fila{Marca: "·", Clave: "actualizaciones", Valor: n.Texto}
	if n.Canal != "" {
		f.Origen = "canal " + n.Canal
	}
	switch {
	case n.Hay:
		f.Valor, f.Aviso = n.Texto+" · u para actualizar", true
	case n.Texto == "" && v.mirando:
		f.Valor = "mirando si hay versión nueva…"
	case n.Texto == "":
		f.Valor = "sin mirar todavía"
	case n.Sabe && n.Version != "":
		f.Marca = "✓"
	}
	return f
}

func (v *Sistema) Pintar(a *App) string {
	var b strings.Builder
	b.WriteString(a.cabecera("sistema", v.linea, v.real) + "\n\n")
	b.WriteString(titulo("012", "sistema", "") + "\n\n")
	if !v.cargado {
		b.WriteString("  " + gris("mirando el equipo…") + "\n")
	}
	var fs []Fila
	mal := 0
	for i, f := range v.datos.Filas {
		fila := Fila{Marca: f.Marca, Clave: f.Clave, Valor: f.Valor, Origen: f.Origen, Aviso: f.Marca == "✗"}
		if f.Razon != "" {
			fila.Debajo = []string{f.Razon}
		}
		if f.Marca == "✗" {
			mal++
		}
		fs = append(fs, fila)
		if i == 0 && v.datos.Instalado {
			fs = append(fs, v.filaNovedad())
		}
	}
	for _, l := range filas(fs, -1) {
		b.WriteString(l + "\n")
	}
	if v.cargado {
		resumen := gris("todo listo")
		if mal > 0 {
			resumen = amarillo(contarMal(mal))
		}
		b.WriteString("\n  " + resumen + "\n")
	}
	teclas := []string{"r repetir"}
	if v.datos.Falta != "" {
		teclas = append([]string{"i instalar " + v.datos.Falta}, teclas...)
	}
	if v.datos.Instalado {
		if v.novedad.Hay {
			teclas = append(teclas, "u actualizar a "+v.novedad.Version)
		} else {
			teclas = append(teclas, "u actualizar nubeiro")
		}
		if v.datos.Anterior != "" {
			teclas = append(teclas, "a volver a "+v.datos.Anterior)
		}
	}
	b.WriteString("\n" + a.pie(append(teclas, "esc inicio", "q salir")...) + "\n")
	return b.String()
}
func contarMal(n int) string {
	if n == 1 {
		return "1 cosa pide arreglo"
	}
	return fmt.Sprintf("%d cosas piden arreglo", n)
}
