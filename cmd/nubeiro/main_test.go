package main

import (
	"fmt"
	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// prueba es una app con un doble y un home temporal.
type prueba struct {
	*app
	doble    *orden.Doble
	sal, err *strings.Builder
}

func nuevaPrueba(t *testing.T) *prueba {
	t.Helper()
	home := t.TempDir()
	var sal, errs strings.Builder
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{}}
	return &prueba{
		app: &app{
			ent: strings.NewReader(""),
			sal: &sal, errs: &errs,
			lanzador: d,
			rutas: hogar.RutasDe(func(k string) string {
				if k == "HOME" {
					return home
				}
				return ""
			}),
			home:    home,
			usuario: "samuh",
			ahora:   func() time.Time { return time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC) },
		},
		doble: d, sal: &sal, err: &errs,
	}
}

func (p *prueba) correr(args ...string) int {
	p.sal.Reset()
	p.err.Reset()
	return p.ejecutar(args)
}

func (p *prueba) responde(linea, salida string) {
	p.doble.Respuestas[linea] = orden.Respuesta{Salida: []byte(salida)}
}

func (p *prueba) falla(linea string, codigo int, stderr string) {
	p.doble.Respuestas[linea] = orden.Respuesta{Codigo: codigo, Error: []byte(stderr)}
}

func (p *prueba) leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(p.rutas.Config, ruta))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestVersion(t *testing.T) {
	p := nuevaPrueba(t)
	for _, arg := range []string{"version", "--version", "-version"} {
		if codigo := p.correr(arg); codigo != 0 || p.sal.String() != "nubeiro "+version+"\n" {
			t.Errorf("%s: código %d, salida %q", arg, codigo, p.sal)
		}
	}
}

func TestOrdenDesconocida(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("volar"); codigo != 2 || p.sal.String() != "" {
		t.Errorf("código %d, salida %q", codigo, p.sal)
	}
	want := "[ERR] :: ORDEN_DESCONOCIDA :: orden: volar · reason: mira «nubeiro ayuda»\n"
	if p.err.String() != want {
		t.Errorf("errores = %q, quiero %q", p.err, want)
	}
}

func TestAyudaListaLasOrdenes(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("ayuda"); codigo != 0 || !strings.Contains(p.sal.String(), "nubeiro doctor") || !strings.Contains(p.sal.String(), "nubeiro contexto") {
		t.Errorf("código %d, salida %q", codigo, p.sal)
	}
}

func TestDoctorNoCreaElHogar(t *testing.T) {
	p := nuevaPrueba(t)
	p.responde("aws --version", "aws-cli/2.37.9 Python/3.14\n")
	p.responde("timedatectl show --property=NTPSynchronized --value", "yes\n")
	if codigo := p.correr("doctor"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   aws ") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if _, err := os.Stat(p.rutas.Config); !os.IsNotExist(err) {
		t.Error("doctor no debería crear la configuración")
	}
}

func TestSinOrdenPintaElInicioUnaVezSinTerminal(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr(); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// MOTIVO -> Cuántas recetas hay sale del catálogo de serie, que crece.
	serie := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: catalogo.FS}).Nubes["aws"]
	recetas, variantes := 0, 0
	for _, e := range serie.Recetas {
		// Lo que solo calcula se cuenta en la calculadora, no aquí.
		if ejecucion.SoloCalcula(e.Valor) {
			continue
		}
		recetas++
		variantes += len(e.Valor.Variantes.Claves)
	}
	cuantas := fmt.Sprintf("%d · %d variantes", recetas, variantes)
	for _, trozo := range []string{"el que lleva las nubes", "academy · us-east-1 · 4712…8830", "▸ r  Recetas ", "p  Calculadora   s3 ", "c  Contexto      academy · conectado", "│  RECETAS", "│  módulos ", cuantas, "ninguna", "nubeiro " + version, "[terminal] vista única · sin TTY"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestOnceConVistaContexto(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("-once", "-vista", "contexto"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"  nubeiro   contexto        academy · us-east-1 · 4712…8830\n",
		"  // 001  CONTEXTO\n",
		"  ▸ academy    perfil · us-east-1     conectado                   [~/.aws]\n",
		"    ud4        sso · eu-north-1       sesión caducada             [~/.aws]\n",
		// El emulador se ofrece aunque nunca se haya arrancado, con su equipo.
		"    emulador   emulador · us-east-1   sin arrancar · en macmini   [catálogo]\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if codigo := p.correr("-once", "-vista", "nada"); codigo != 2 {
		t.Errorf("vista que no existe: %d", codigo)
	}
}
