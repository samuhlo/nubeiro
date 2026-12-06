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
// terminal: instalar el programa de la nube o actualizar nubeiro.
// =============================================================================

// Sistema es la vista 012.
type Sistema struct {
	cargado bool
	datos   DatosSistema
	linea   string
	real    bool
}

type sistemaCargado struct {
	datos DatosSistema
	linea string
	real  bool
}

// sistemaHecho llega al volver de una orden lanzada en la terminal.
type sistemaHecho struct{}

func (v *Sistema) Nombre() string { return "sistema" }

func (v *Sistema) Cargar(a *App) tea.Msg {
	datos := a.F.Sistema()
	linea, real := a.F.Linea()
	return sistemaCargado{datos, linea, real}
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
		v.datos, v.linea, v.real, v.cargado = m.datos, m.linea, m.real, true
	case sistemaHecho:
		v.cargado = false
		return func() tea.Msg { return v.Cargar(a) }
	case tea.KeyPressMsg:
		switch m.String() {
		case "q":
			return tea.Quit
		case "esc":
			return a.Cambiar("inicio")
		case "r":
			v.cargado = false
			return func() tea.Msg { return v.Cargar(a) }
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
		}
	}
	return nil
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
	for _, f := range v.datos.Filas {
		fila := Fila{Marca: f.Marca, Clave: f.Clave, Valor: f.Valor, Origen: f.Origen, Aviso: f.Marca == "✗"}
		if f.Razon != "" {
			fila.Debajo = []string{f.Razon}
		}
		if f.Marca == "✗" {
			mal++
		}
		fs = append(fs, fila)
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
		teclas = append(teclas, "u actualizar nubeiro")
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
