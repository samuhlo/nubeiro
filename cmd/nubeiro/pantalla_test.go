package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/samuhlo/nubeiro/internal/pantalla"
)

// conducir lanza un comando de la pantalla y los que vengan detrás.
func conducir(a *pantalla.App, cmd tea.Cmd) {
	pend := []tea.Cmd{cmd}
	for i := 0; len(pend) > 0 && i < 100; i++ {
		c := pend[0]
		pend = pend[1:]
		if c == nil {
			continue
		}
		switch m := c().(type) {
		case nil, tea.QuitMsg:
		case tea.BatchMsg:
			pend = append(pend, m...)
		default:
			_, sig := a.Update(m)
			pend = append(pend, sig)
		}
	}
}

func pulsar(a *pantalla.App, teclas ...string) {
	for _, t := range teclas {
		k := tea.KeyPressMsg{Code: []rune(t)[0], Text: t}
		if t == "enter" {
			k = tea.KeyPressMsg{Code: tea.KeyEnter}
		}
		_, cmd := a.Update(k)
		conducir(a, cmd)
	}
}

func TestCosteDeS3EnPantalla(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	a, err := pantalla.Nueva(&fuente{a: p.app}, "calculadora")
	if err != nil {
		t.Fatal(err)
	}
	conducir(a, a.Init())
	// La busca por nombre: la lista de serie crece y cambia de orden.
	pulsar(a, "f", "s", "3", "enter")
	pulsar(a, "enter", "enter", "enter", "x")
	ver := func() string { return ansi.Strip(a.Pintar()) }
	for _, trozo := range []string{
		"  nubeiro   calculadora     cálculo",
		"// 006  CALCULADO · coste de s3 · al mes · tarifas del 2026-12-04",
		"bucket 2 · us-west-2",
		"total                            1.039,36 $        985,60 $",
		"los 100 gb gratis de salida son de la cuenta: se gastaron en bucket 1",
		"sin contar: la recuperación · peticiones · impuestos",
		"r con recuperación · v ver cuentas · ? explica · t tarifas · a actualizar tarifas · m informe · esc inicio",
	} {
		if !strings.Contains(ver(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, ver())
		}
	}
	pulsar(a, "v")
	if !strings.Contains(ver(), "standard: 10 TB = 10.240 GB · 10.240 × 0,09 = 921,60") {
		t.Errorf("v enseña las cuentas:\n%s", ver())
	}
	pulsar(a, "r")
	if !strings.Contains(ver(), "1.088,00 $") || !strings.Contains(ver(), "7,25 $") {
		t.Errorf("r cuenta la recuperación:\n%s", ver())
	}
	pulsar(a, "m")
	// El informe va con los de la calculadora, y no queda ninguna ejecución.
	if !strings.Contains(ver(), "informe en ~/.local/state/nubeiro/calculos/coste-s3.md") {
		t.Errorf("m escribe el informe:\n%s", ver())
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Estado, "calculos", "coste-s3.md")); err != nil {
		t.Error(err)
	}
	if ejs, _ := os.ReadDir(p.rutas.Ejecuciones); len(ejs) != 0 {
		t.Errorf("la calculadora ha dejado %d ejecuciones", len(ejs))
	}
}

// Tras «a actualizar tarifas», la receta vuelve a leer el catálogo y calcula
// con la tarifa propia que se acaba de guardar.
func TestCosteDeS3CalculaConLaTarifaRecienGuardada(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	f := &fuente{a: p.app}
	r, err := f.Receta("coste-s3")
	if err != nil {
		t.Fatal(err)
	}
	cmd, err := r.ActualizarTarifa()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cmd.Args[3:], " "); !strings.Contains(got, " tarifa actualizar s3") {
		t.Errorf("orden: %q", cmd.Args)
	}

	_, datos, err := r.Tarifa()
	if err != nil {
		t.Fatal(err)
	}
	escribirPropia(t, p, "aws/tarifas/s3.yaml", strings.Replace(string(datos), "fecha: 2026-12-04", "fecha: 2026-12-06", 1))
	if err := r.Recargar(); err != nil {
		t.Fatal(err)
	}
	ej, err := r.Nueva()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Ejecutar(t.Context(), ej, nil, func() bool { return false }); err != nil {
		t.Fatal(err)
	}
	for _, pe := range ej.Pasos {
		for _, tr := range pe.Tramos {
			if tr.Calculo != nil && tr.Calculo.Fecha != "2026-12-06" {
				t.Errorf("calcula con la tarifa del %s", tr.Calculo.Fecha)
			}
		}
	}
}

func TestAbridorDeEnlaces(t *testing.T) {
	for sistema, quiere := range map[string]string{"linux": "xdg-open", "darwin": "open", "freebsd": "xdg-open"} {
		if da := abridorDeEnlaces(sistema); da != quiere {
			t.Errorf("%s: %q, quiere %q", sistema, da, quiere)
		}
	}
}

// El inicio y la vista de sistema dicen si falta el programa de la nube y
// dan la orden que lo instala.
func TestSistemaEnPantalla(t *testing.T) {
	p, _ := pruebaEntrega(t)
	p.falla("aws configure list-profiles", 255, "")
	p.responde("aws --version", "aws-cli/2.37.9 Python/3.14.0\n")
	f := &fuente{a: p.app}

	if d := f.Inicio(); d.Sistema != "listo" || d.Aviso != "" || !strings.Contains(d.Acciones, " servicios") || d.Calculadora != "s3" {
		t.Errorf("inicio con todo: %+v", d)
	}
	d := f.Sistema()
	if d.Falta != "" || d.Instalado || len(d.Filas) < 3 {
		t.Fatalf("sistema: %+v", d)
	}
	if n := d.Filas[0]; n.Clave != "nubeiro" || n.Origen != "sin instalador" {
		t.Errorf("fila de nubeiro: %+v", n)
	}
	if a := d.Filas[1]; a.Marca != "✓" || a.Clave != "aws" || a.Valor != "2.37.9 · mínima 2.15" {
		t.Errorf("fila de aws: %+v", a)
	}
	if _, err := f.OrdenSistema("instalar"); err == nil {
		t.Error("da una orden de instalar sin faltar nada")
	}

	p.hay = func(string) bool { return false }
	delete(p.doble.Respuestas, "aws --version")
	if d := f.Inicio(); d.Sistema != "falta aws cli" || d.Aviso != "falta aws cli · s para instalarlo" {
		t.Errorf("inicio sin aws: %+v", d)
	}
	d = f.Sistema()
	if a := d.Filas[1]; d.Falta != "aws" || a.Marca != "✗" || a.Valor != "no instalado" || !strings.Contains(a.Razon, "nubeiro instalar aws") {
		t.Errorf("sistema sin aws: %+v", d)
	}
	cmd, err := f.OrdenSistema("instalar")
	if err != nil || !strings.HasSuffix(strings.Join(cmd.Args, " "), " instalar aws") {
		t.Errorf("orden de instalar: %v, %v", cmd, err)
	}
	if cmd, err := f.OrdenSistema("actualizar"); err != nil || !strings.HasSuffix(strings.Join(cmd.Args, " "), " actualizar") {
		t.Errorf("orden de actualizar: %v, %v", cmd, err)
	}

	// Instalado por el instalador: se puede actualizar desde la vista.
	p2, _ := pruebaEntrega(t, "0.1.0-alpha.1")
	p2.responde("aws --version", "aws-cli/2.37.9\n")
	if codigo := p2.correr("instalar"); codigo != 0 {
		t.Fatal(p2.err)
	}
	if d := (&fuente{a: p2.app}).Sistema(); !d.Instalado || !strings.Contains(d.Filas[0].Valor, "canal preview") {
		t.Errorf("sistema instalado: %+v", d)
	}
}

// Las acciones llegan agrupadas: delante las que no parten de un recurso y
// después por tipo, con su plural de grupo.
func TestAccionesAgrupadas(t *testing.T) {
	p := nuevaPrueba(t)
	fs, err := (&fuente{a: p.app}).Piezas("")
	if err != nil || len(fs) < 50 {
		t.Fatalf("%d acciones, %v", len(fs), err)
	}
	visto := false
	for _, f := range fs {
		if f.Sobre == "" && visto {
			t.Fatalf("«%s» no parte de un recurso y va detrás de las que sí", f.Nombre)
		}
		visto = visto || f.Sobre != ""
		if f.Nombre == "maquina-parar" && (f.Sobre != "maquina" || f.Grupo != "máquinas") {
			t.Errorf("maquina-parar: %+v", f)
		}
	}
	// Con tipo, solo las de ese tipo: son las acciones del explorador.
	fs, _ = (&fuente{a: p.app}).Piezas("maquina")
	for _, f := range fs {
		if f.Sobre != "maquina" {
			t.Errorf("«%s» no es de máquina", f.Nombre)
		}
	}
	if len(fs) == 0 {
		t.Error("sin acciones de máquina")
	}
}

// El inicio se acuerda de lo último que se hizo: en la ficha de Recetas y en
// la de Ejecuciones.
func TestElInicioDiceLoUltimoQueSeHizo(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	f := &fuente{a: p.app}
	if d := f.Inicio(); d.Fichas["ejecuciones"][0] != (pantalla.Par{Clave: "últimas", Valor: "todavía ninguna"}) {
		t.Errorf("sin ejecuciones: %+v", d.Fichas["ejecuciones"])
	}
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	d := f.Inicio()
	if r := d.Fichas["recetas"]; len(r) < 3 || r[0] != (pantalla.Par{Clave: "lo último", Valor: "red de prueba · hoy 18:00"}) || r[1].Clave != "módulos" || r[2].Clave != "servicios" {
		t.Errorf("ficha de recetas: %+v", r)
	}
	if e := d.Fichas["ejecuciones"]; len(e) != 1 || e[0] != (pantalla.Par{Clave: "últimas", Valor: "0001 red de prueba · hoy 18:00 · hecha"}) {
		t.Errorf("ficha de ejecuciones: %+v", e)
	}
	if c := d.Fichas["calculadora"]; len(c) != 2 || c[0].Valor != "coste de s3" || !strings.HasPrefix(c[1].Valor, "s3 · del 20") {
		t.Errorf("ficha de la calculadora: %+v", c)
	}
	if a := d.Fichas["acciones"]; len(a) != 1 || !strings.Contains(a[0].Valor, "VPC ") || !strings.Contains(a[0].Valor, "S3 ") {
		t.Errorf("ficha de acciones: %+v", a)
	}
}

// Teclear en el buscador de una lista no relee el catálogo: comparar una
// fila con lo escrito no puede costar una carga, que eran tantas por letra
// como filas. Las palabras de la consola siguen encontrando.
func TestTeclearEnBuscarNoCargaElCatalogo(t *testing.T) {
	p := nuevaPrueba(t)
	p.falla("aws configure list-profiles", 255, "")
	a, err := pantalla.Nueva(&fuente{a: p.app}, "recetas")
	if err != nil {
		t.Fatal(err)
	}
	conducir(a, a.Init())
	antes := p.app.cargas.Load()
	// Como en la terminal: tras cada tecla se pinta.
	for _, tecla := range []string{"f", "s", "u", "b", "n", "e", "t"} {
		pulsar(a, tecla)
		a.Pintar()
	}
	ver := ansi.Strip(a.Pintar())
	// Una carga, la que resuelve las palabras del proveedor, y ninguna más.
	if n := p.app.cargas.Load() - antes; n > 1 {
		t.Errorf("teclear siete letras cargó el catálogo %d veces", n)
	}
	if !strings.Contains(ver, "red pública y privada") || strings.Contains(ver, "bucket con ficheros") {
		t.Errorf("«subnet» no deja solo lo que habla de subredes:\n%s", ver)
	}
}

// De la lista de recetas a una receta escrita por la ia: se pega el
// enunciado, y al acabar se lee la receta, con su esquema, y queda de
// borrador, arriba en la lista.
func TestRecetaNuevaConIAEnPantalla(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, recetaDelAgente)
	a, err := pantalla.Nueva(&fuente{a: p.app}, "recetas")
	if err != nil {
		t.Fatal(err)
	}
	conducir(a, a.Init())
	ver := func() string { return ansi.Strip(a.Pintar()) }
	pulsar(a, "n", "enter", "m", "i", "-", "r", "e", "d", "enter")
	_, cmd := a.Update(tea.PasteMsg{Content: "Práctica 7\nUna vpc sola, con su nombre.\n"})
	conducir(a, cmd)
	if !strings.Contains(ver(), "│ Una vpc sola, con su nombre.") {
		t.Fatalf("lo pegado no se ve:\n%s", ver())
	}
	pulsar(a, "enter")
	for _, trozo := range []string{"// 008  RECETA · una red mínima", "una vpc sola.", "«mi-red» escrita · sin errores · sin avisos"} {
		if !strings.Contains(ver(), trozo) {
			t.Fatalf("falta %q al acabar:\n%s", trozo, ver())
		}
	}
	if !strings.Contains(p.doble.Entradas[lineaAgente], "Práctica 7\nUna vpc sola, con su nombre.") {
		t.Error("al agente no le llega el enunciado pegado")
	}
	// De vuelta en la lista, el borrador está arriba y señalado.
	_, cmd = a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	conducir(a, cmd)
	lista := ver()
	if b, r := strings.Index(lista, "    borradores "), strings.Index(lista, "▸ una red mínima"); b < 0 || r < b || !strings.Contains(lista, "d quitar · F fijar") {
		t.Errorf("la lista tras crearla:\n%s", lista)
	}
	if cuantasPedidas(p.doble, "create-vpc") != 0 {
		t.Error("no se lanza nada")
	}
}
