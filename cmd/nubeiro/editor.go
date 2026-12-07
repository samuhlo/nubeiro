package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// =============================================================================
// [FLOW] EDITOR
// nubeiro edita con nvim y con nada más. No mira $VISUAL ni $EDITOR ni tiene
// opción para otro: «que siempre abra el nvim […] tenia cambiado el editor y
// me salto vscode, y no quiero que pase por error» (Samu, 2026-12-07).
// Dentro de herdr lo abre en otra pestaña, espera a que se cierre y vuelve a
// la suya; si herdr no deja, lo abre aquí mismo, como fuera de herdr.
// =============================================================================

// editorDeSerie es el único editor que nubeiro lanza.
const editorDeSerie = "nvim"

// editorElegido es nvim; las pruebas ponen otro en a.editor.
func (a *app) editorElegido() string {
	if a.editor != "" {
		return a.editor
	}
	return editorDeSerie
}

// lineaEditor es la orden del editor, partida, o el fallo de que no está.
func (a *app) lineaEditor() ([]string, error) {
	args, err := orden.Partir(a.editorElegido())
	if err != nil {
		return nil, err
	}
	if len(args) == 0 || !a.tiene(args[0]) {
		return nil, &errorOrden{1, "SIN_EDITOR", []string{"editor", a.editorElegido(), "reason", "nubeiro edita con " + a.editorElegido() + " y no está instalado"}}
	}
	return args, nil
}

// enHerdr dice si nubeiro corre dentro de una pestaña de herdr y puede
// pedirle otra.
func (a *app) enHerdr() bool {
	return a.entorno != nil && a.entorno("HERDR_ENV") == "1" && a.tiene("herdr")
}

// abrirEditor abre un archivo en el editor y vuelve cuando se cierra: en
// otra pestaña si se está en herdr, y si no, en esta terminal.
func (a *app) abrirEditor(ruta string) error {
	args, err := a.lineaEditor()
	if err != nil {
		return err
	}
	if a.enHerdr() {
		if abierta, err := a.editarEnPestana(context.Background(), args, ruta); abierta {
			return err
		}
	}
	r, err := a.lanzador.Lanzar(context.Background(), orden.Peticion{Args: append(args, ruta), Interactiva: true})
	if err != nil {
		return err
	}
	if r.Codigo != 0 {
		return fmt.Errorf("el editor terminó con salida %d", r.Codigo)
	}
	return nil
}

// cadaCuantoSeMiraLaPestana es cada cuánto se pregunta a herdr si la pestaña
// del editor sigue abierta.
const cadaCuantoSeMiraLaPestana = 300 * time.Millisecond

// editarEnPestana abre el editor en una pestaña nueva de herdr y espera a
// que se cierre. abierta dice si la pestaña llegó a abrirse: si no, quien
// llama edita aquí.
// MOTIVO -> herdr no sabe lanzar una orden y avisar cuando acaba: se le
// pide una pestaña, se escribe en su shell el editor seguido de «exit», que
// cierra la pestaña al salir, y se mira hasta que ya no está.
func (a *app) editarEnPestana(ctx context.Context, editor []string, ruta string) (abierta bool, err error) {
	herdr := func(args ...string) (orden.Respuesta, bool) {
		r, err := a.lanzador.Lanzar(ctx, orden.Peticion{Args: append([]string{"herdr"}, args...)})
		return r, err == nil && r.Codigo == 0
	}
	// La pestaña se llama como la receta: la carpeta de su archivo.
	etiqueta := editor[0] + " · " + filepath.Base(filepath.Dir(ruta))
	r, bien := herdr("tab", "create", "--label", etiqueta, "--cwd", filepath.Dir(ruta), "--focus")
	var creada struct {
		Result struct {
			Tab struct {
				ID string `json:"tab_id"`
			} `json:"tab"`
			Pane struct {
				ID string `json:"pane_id"`
			} `json:"root_pane"`
		} `json:"result"`
	}
	if !bien || json.Unmarshal(r.Salida, &creada) != nil || creada.Result.Tab.ID == "" || creada.Result.Pane.ID == "" {
		return false, nil
	}
	tab := creada.Result.Tab.ID
	linea := strings.Join(citarTodos(append(append([]string{}, editor...), ruta)), " ") + "; exit"
	if _, bien := herdr("pane", "run", creada.Result.Pane.ID, linea); !bien {
		herdr("tab", "close", tab)
		return false, nil
	}
	fmt.Fprintln(a.sal, "editando en otra pestaña de herdr: "+a.conTilde(ruta))
	fmt.Fprintln(a.sal, "al cerrar el editor se sigue aquí")
	for {
		if _, sigue := herdr("tab", "get", tab); !sigue {
			break
		}
		if err := a.esperar(ctx, cadaCuantoSeMiraLaPestana); err != nil {
			return true, err
		}
	}
	// De vuelta a la pestaña de nubeiro, que es donde se sigue.
	if mia := a.entorno("HERDR_TAB_ID"); mia != "" {
		herdr("tab", "focus", mia)
	}
	return true, nil
}
