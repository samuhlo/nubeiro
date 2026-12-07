package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/pantalla"
)

// instaladoDesdeElCanal deja nubeiro instalado desde un servidor de releases
// de prueba, con un reloj que se puede adelantar.
func instaladoDesdeElCanal(t *testing.T, versiones ...string) (*prueba, *fuente, func(time.Duration)) {
	t.Helper()
	p, _ := pruebaEntrega(t, versiones...)
	ahora := time.Date(2026, 12, 6, 10, 42, 0, 0, time.UTC)
	p.ahora = func() time.Time { return ahora }
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("instalar: %s", p.err)
	}
	return p, &fuente{a: p.app}, func(d time.Duration) { ahora = ahora.Add(d) }
}

func TestNovedadMiraElCanalYLoApunta(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.3")
	ahora := time.Date(2026, 12, 6, 10, 42, 0, 0, time.UTC)
	p.ahora = func() time.Time { return ahora }
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("instalar: %s", p.err)
	}
	f := &fuente{a: p.app}
	// Sin haber mirado nunca no se sabe, y lo sabido no llama a nadie.
	if n := f.Novedad(pantalla.LoSabido); n.Sabe || n.Hay || n.Texto != "" {
		t.Errorf("sin mirar: %+v", n)
	}
	if n := f.Novedad(pantalla.SiHaceFalta); !n.Sabe || n.Hay || n.Texto != "al día · mirado hoy 10:42" || n.Canal != "preview" || n.Version != "0.1.0-alpha.3" {
		t.Errorf("al día: %+v", n)
	}
	// Sale una versión nueva: lo apuntado sigue valiendo unas horas…
	pub.Publicar("0.1.0-alpha.4")
	ahora = ahora.Add(5 * time.Hour)
	if n := f.Novedad(pantalla.SiHaceFalta); n.Hay || n.Texto != "al día · mirado hoy 10:42" {
		t.Errorf("antes de tiempo: %+v", n)
	}
	// …pero pedirlo ahora pregunta ya, y pasado el plazo se pregunta solo.
	if n := f.Novedad(pantalla.Ahora); !n.Hay || n.Version != "0.1.0-alpha.4" || n.Texto != "0.1.0-alpha.4 disponible" {
		t.Errorf("mirando ahora: %+v", n)
	}
	pub.Publicar("0.1.0-alpha.5")
	ahora = ahora.Add(7 * time.Hour)
	if n := f.Novedad(pantalla.SiHaceFalta); !n.Hay || n.Version != "0.1.0-alpha.5" {
		t.Errorf("pasado el plazo: %+v", n)
	}
	// Lo apuntado se lee sin red, y lo ve también el inicio.
	if n := f.Novedad(pantalla.LoSabido); !n.Hay || n.Version != "0.1.0-alpha.5" {
		t.Errorf("lo sabido: %+v", n)
	}
	// Tras actualizar, lo apuntado era de la versión de antes: ya no vale.
	if codigo := p.correr("actualizar"); codigo != 0 {
		t.Fatalf("actualizar: %s", p.err)
	}
	if n := f.Novedad(pantalla.LoSabido); n.Sabe || n.Hay {
		t.Errorf("tras actualizar: %+v", n)
	}
	if d := f.Sistema(); d.Anterior != "0.1.0-alpha.3" {
		t.Errorf("anterior: %+v", d)
	}
}

func TestNovedadSinRedNoMolestaNiInsiste(t *testing.T) {
	p, f, adelantar := instaladoDesdeElCanal(t, "0.1.0-alpha.3")
	p.entrega.API = "http://127.0.0.1:1" // nadie escucha ahí
	antes := time.Now()
	n := f.Novedad(pantalla.SiHaceFalta)
	if n.Hay || n.Sabe || !strings.HasPrefix(n.Texto, "no se pudo mirar") {
		t.Errorf("sin red: %+v", n)
	}
	if time.Since(antes) > 6*time.Second {
		t.Errorf("sin red tardó %s", time.Since(antes))
	}
	// El fallo queda apuntado un rato: no se vuelve a salir a la red enseguida.
	p.entrega.API = ""
	p.entrega.Cliente = nil // si preguntara, reventaría
	adelantar(10 * time.Minute)
	if n := f.Novedad(pantalla.SiHaceFalta); !strings.HasPrefix(n.Texto, "no se pudo mirar") {
		t.Errorf("insiste antes de tiempo: %+v", n)
	}
}

func TestNovedadSeApagaConUnaOpcionYNoValeSinInstalador(t *testing.T) {
	p, f, _ := instaladoDesdeElCanal(t, "0.1.0-alpha.3")
	if codigo := p.correr("opciones", "mirar_versiones", "no"); codigo != 0 || p.sal.String() != "[ok]   mirar_versiones   no   [preferencias]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	p.entrega.Cliente = nil // si preguntara, reventaría
	if n := f.Novedad(pantalla.SiHaceFalta); n.Hay || n.Sabe || n.Texto != "no se mira: mirar_versiones está en «no»" {
		t.Errorf("apagado: %+v", n)
	}
	if codigo := p.correr("opciones", "mirar_versiones", "quizá"); codigo != 2 || !strings.Contains(p.err.String(), "reason: vale «sí» o «no»") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Un nubeiro que no viene del instalador no mira nada.
	q := nuevaPrueba(t)
	if n := (&fuente{a: q.app}).Novedad(pantalla.Ahora); n != (pantalla.Novedad{}) {
		t.Errorf("sin instalador: %+v", n)
	}
}

func TestVolverYReabrirDesdeLaVista(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.3")
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("instalar: %s", p.err)
	}
	f := &fuente{a: p.app}
	// Este proceso es el nubeiro instalado que está en uso.
	enUso := filepath.Join(p.home, ".local", "share", "nubeiro", "versiones", "0.1.0-alpha.3", "nubeiro")
	p.ejecutable = func() (string, error) { return enUso, nil }
	for _, que := range []string{"actualizar", "volver"} {
		cmd, err := f.OrdenSistema(que)
		if err != nil || !strings.HasSuffix(strings.Join(cmd.Args, " "), " "+que) {
			t.Errorf("orden de %s: %v, %v", que, cmd, err)
		}
	}
	// Nada ha cambiado todavía: no hay que reabrir.
	if f.Reabrir() {
		t.Error("sin cambio de versión no se reabre")
	}
	pub.Publicar("0.1.0-alpha.4")
	if codigo := p.correr("actualizar"); codigo != 0 {
		t.Fatalf("actualizar: %s", p.err)
	}
	if !f.Reabrir() {
		t.Error("tras actualizar, la versión en uso es otra: toca reabrir")
	}
	// Un nubeiro lanzado desde otro sitio (el de desarrollo) no se cambia por el instalado.
	p.ejecutable = func() (string, error) { return "/tmp/go-build/nubeiro", nil }
	if f.Reabrir() {
		t.Error("el de desarrollo no se reabre como el instalado")
	}
	p.ejecutable = func() (string, error) { return "", errors.New("no se sabe") }
	if f.Reabrir() {
		t.Error("sin saber quién soy no se reabre")
	}
	// Reabrir lanza el enlace en la vista de sistema.
	var lanzado []string
	p.reabrir = func(args []string) error { lanzado = args; return nil }
	if err := p.reabrirse(); err != nil || strings.Join(lanzado, " ") != filepath.Join(p.home, ".local", "bin", "nubeiro")+" -vista sistema" {
		t.Errorf("reabrir: %v %v", lanzado, err)
	}
}

// Lo que el trabajo de distribución dejó pendiente: el doctor también dice
// si hay una versión más nueva, mirando el canal como la pantalla.
func TestDoctorDiceSiHayVersionNueva(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.3")
	ahora := time.Date(2026, 12, 6, 10, 42, 0, 0, time.UTC)
	p.ahora = func() time.Time { return ahora }
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("instalar: %s", p.err)
	}
	p.correr("doctor")
	if !strings.Contains(p.sal.String(), "[ok]   actualizaciones   al día · mirado hoy 10:42") || !strings.Contains(p.sal.String(), "[canal preview]") {
		t.Errorf("al día:\n%s", p.sal)
	}
	// El doctor solo mira: lo que pregunta no lo deja apuntado.
	if _, err := os.Stat(p.rutaNovedad()); !os.IsNotExist(err) {
		t.Errorf("el doctor ha escrito %s", p.rutaNovedad())
	}
	// Sale otra, y el doctor la ve.
	pub.Publicar("0.1.0-alpha.4")
	codigo := p.correr("doctor")
	if !strings.Contains(p.sal.String(), "[--]   actualizaciones   0.1.0-alpha.4 disponible · ponla con: nubeiro actualizar") {
		t.Errorf("con versión nueva:\n%s", p.sal)
	}
	// Que haya una versión nueva no es un fallo del equipo.
	if strings.Contains(p.err.String(), "actualizaciones") {
		t.Errorf("código %d, errores:\n%s", codigo, p.err)
	}
	// Con mirar_versiones a no, no se sale a la red y se dice.
	if codigo := p.correr("opciones", "mirar_versiones", "no"); codigo != 0 {
		t.Fatalf("opciones: %s", p.err)
	}
	p.entrega.Cliente = nil // si preguntara, reventaría
	p.correr("doctor")
	if !strings.Contains(p.sal.String(), "[--]   actualizaciones   no se mira: mirar_versiones está en «no»") {
		t.Errorf("apagado:\n%s", p.sal)
	}
}

func TestDoctorSinInstaladorNoHablaDeVersiones(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("doctor")
	if strings.Contains(p.sal.String(), "actualizaciones") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestNovedadesEnsenaLasNotasDeLoPublicadoDespues(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.3")
	pub.Notas["0.1.0-alpha.3"] = "# nubeiro 0.1.0-alpha.3\n\nTercera alpha.\n"
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("instalar: %s", p.err)
	}
	// Al día: las notas de la versión en uso.
	if codigo := p.correr("novedades"); codigo != 0 {
		t.Fatalf("al día: código %d: %s", codigo, p.err)
	}
	if got, want := p.sal.String(), "nubeiro · novedades · 0.1.0-alpha.3 · al día\n\n// 0.1.0-alpha.3\n\nTercera alpha.\n"; got != want {
		t.Errorf("al día:\n%q\nquiere\n%q", got, want)
	}

	// Con versiones nuevas: sus notas, de la más nueva a la más vieja, sin la
	// de la versión en uso y sin la línea de título de cada una.
	pub.Publicar("0.1.0-alpha.4")
	pub.Publicar("0.1.0-alpha.5")
	pub.Notas["0.1.0-alpha.5"] = "# nubeiro 0.1.0-alpha.5\n\nQuinta alpha.\n\n## Qué cambia\n\n- una cosa\n"
	if codigo := p.correr("novedades"); codigo != 0 {
		t.Fatalf("con novedades: código %d: %s", codigo, p.err)
	}
	want := "nubeiro · novedades · 0.1.0-alpha.3 → 0.1.0-alpha.5\n\n" +
		"// 0.1.0-alpha.5\n\nQuinta alpha.\n\n## Qué cambia\n\n- una cosa\n\n" +
		"// 0.1.0-alpha.4\n\nnotas no disponibles: https://github.com/samuhlo/nubeiro/releases/tag/v0.1.0-alpha.4\n"
	if got := p.sal.String(); got != want {
		t.Errorf("con novedades:\n%q\nquiere\n%q", got, want)
	}

	// Una versión concreta, y una que no existe.
	if codigo := p.correr("novedades", "--version", "0.1.0-alpha.3"); codigo != 0 || p.sal.String() != "nubeiro · novedades · 0.1.0-alpha.3\n\n// 0.1.0-alpha.3\n\nTercera alpha.\n" {
		t.Errorf("--version: código %d\n%q%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("novedades", "--version", "9.9.9"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_VERSION ::") {
		t.Errorf("versión que no existe: código %d: %s", codigo, p.err)
	}
	if codigo := p.correr("novedades", "sobra"); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE ::") {
		t.Errorf("con un argumento de más: código %d: %s", codigo, p.err)
	}
	// Sin red lo dice con su código y no escribe notas a medias.
	pub.Estado = 500
	if codigo := p.correr("novedades"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_RED ::") || p.sal.Len() != 0 {
		t.Errorf("sin red: código %d, salida %q, error %s", codigo, p.sal, p.err)
	}
}

func TestLaPantallaLanzaNovedades(t *testing.T) {
	p, f, _ := instaladoDesdeElCanal(t, "0.1.0-alpha.3")
	_ = p
	cmd, err := f.OrdenSistema("novedades")
	if err != nil || cmd.Args[len(cmd.Args)-1] != "novedades" {
		t.Errorf("orden de novedades: %v, %v", cmd, err)
	}
}
