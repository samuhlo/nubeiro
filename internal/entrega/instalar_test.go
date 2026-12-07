package entrega_test

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/entrega/entregaprueba"
)

// nuevoPublicado da un servidor con esas versiones y un instalador que
// escribe en una carpeta temporal.
func nuevoPublicado(t *testing.T, versiones ...string) (*entregaprueba.Publicado, *Instalador) {
	t.Helper()
	p := entregaprueba.Nuevo(t, versiones...)
	return p, p.Instalador(t.TempDir())
}

func instalar(t *testing.T, i *Instalador, p Peticion) Plan {
	t.Helper()
	plan, err := i.Planear(context.Background(), p)
	if err != nil {
		t.Fatalf("planear %+v: %v", p, err)
	}
	if err := i.Aplicar(context.Background(), plan); err != nil {
		t.Fatalf("aplicar %s: %v", plan.Entrega.Version, err)
	}
	return plan
}

// enUso lee qué versión contesta el nubeiro del enlace.
func enUso(t *testing.T, i *Instalador) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(i.Enlaces, "nubeiro"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(string(b), "nubeiro ")
}

func codigoDe(err error) string {
	var f Fallo
	if errors.As(err, &f) {
		return f.Codigo
	}
	if err == nil {
		return ""
	}
	return "otro: " + err.Error()
}

func versionesEnDisco(t *testing.T, i *Instalador) string {
	t.Helper()
	dirs, _ := os.ReadDir(filepath.Join(i.Raiz, "versiones"))
	var nombres []string
	for _, d := range dirs {
		nombres = append(nombres, d.Name())
	}
	return strings.Join(nombres, " ")
}

func TestInstalarPorPrimeraVez(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0-alpha.1", "0.1.0-alpha.2")
	plan := instalar(t, i, Peticion{})
	if !plan.SinEstable || plan.Canal != Preview || plan.Instalada != "" {
		t.Errorf("sin estable publicada tiene que ir preview y decirlo: %+v", plan)
	}
	if v := enUso(t, i); v != "0.1.0-alpha.2" {
		t.Errorf("en uso %q", v)
	}
	binario := filepath.Join(i.Raiz, "versiones", "0.1.0-alpha.2", "nubeiro")
	info, err := os.Stat(binario)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("binario: %v, permisos %v", err, info.Mode().Perm())
	}
	if destino, _ := os.Readlink(filepath.Join(i.Enlaces, "nubeiro")); destino != binario {
		t.Errorf("el enlace apunta a %q", destino)
	}
	e, hay, err := i.Estado()
	if err != nil || !hay || e != (Estado{Version: "0.1.0-alpha.2", Canal: Preview}) {
		t.Errorf("estado %+v, hay %v, err %v", e, hay, err)
	}
}

func TestInstalarPrefiereEstable(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0", "0.2.0-alpha.1")
	plan := instalar(t, i, Peticion{})
	if plan.SinEstable || plan.Canal != Estable || enUso(t, i) != "0.1.0" {
		t.Errorf("plan %+v, en uso %s", plan, enUso(t, i))
	}
	// Con el canal dicho, se sigue ese.
	if instalar(t, i, Peticion{Canal: Preview}); enUso(t, i) != "0.2.0-alpha.1" {
		t.Errorf("en uso %s", enUso(t, i))
	}
}

func TestActualizarVolverYPodar(t *testing.T) {
	p, i := nuevoPublicado(t, "0.1.0-alpha.1")
	instalar(t, i, Peticion{})

	plan, err := i.Planear(context.Background(), Peticion{})
	if err != nil || !plan.AlDia {
		t.Fatalf("con la misma versión publicada tiene que estar al día: %+v, %v", plan, err)
	}

	p.Publicar("0.1.0-alpha.2")
	plan = instalar(t, i, Peticion{})
	if plan.AlDia || plan.Instalada != "0.1.0-alpha.1" || enUso(t, i) != "0.1.0-alpha.2" {
		t.Errorf("plan %+v, en uso %s", plan, enUso(t, i))
	}
	if e, _, _ := i.Estado(); e != (Estado{Version: "0.1.0-alpha.2", Canal: Preview, Anterior: "0.1.0-alpha.1"}) {
		t.Errorf("estado %+v", e)
	}

	// Se guardan la versión en uso y la anterior; la más vieja se borra.
	p.Publicar("0.1.0-alpha.3")
	instalar(t, i, Peticion{})
	if en := versionesEnDisco(t, i); en != "0.1.0-alpha.2 0.1.0-alpha.3" {
		t.Errorf("en disco: %s", en)
	}

	e, err := i.Volver()
	if err != nil || e != (Estado{Version: "0.1.0-alpha.2", Canal: Preview, Anterior: "0.1.0-alpha.3"}) || enUso(t, i) != "0.1.0-alpha.2" {
		t.Errorf("volver: %+v, %v, en uso %s", e, err, enUso(t, i))
	}

	// Reinstalar la que ya está no pierde la anterior.
	instalar(t, i, Peticion{Version: "0.1.0-alpha.2"})
	if e, _, _ := i.Estado(); e.Anterior != "0.1.0-alpha.3" {
		t.Errorf("estado tras reinstalar %+v", e)
	}
}

func TestVolverSinAnterior(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0")
	if _, err := i.Volver(); codigoDe(err) != "SIN_INSTALACION" {
		t.Errorf("sin instalar: %v", err)
	}
	instalar(t, i, Peticion{})
	if _, err := i.Volver(); codigoDe(err) != "SIN_ANTERIOR" {
		t.Errorf("recién instalado: %v", err)
	}
}

func TestElCanalNoBajaDeVersion(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0", "0.2.0-alpha.1")
	instalar(t, i, Peticion{Canal: Preview})
	if _, err := i.Planear(context.Background(), Peticion{Canal: Estable}); codigoDe(err) != "NO_BAJA" {
		t.Errorf("estable más vieja que la instalada: %v", err)
	}
	// Pedida por su número, sí.
	if instalar(t, i, Peticion{Version: "0.1.0"}); enUso(t, i) != "0.1.0" {
		t.Errorf("en uso %s", enUso(t, i))
	}
	// MOTIVO -> Bajar a una versión concreta no saca del canal: quien sigue
	// preview vuelve a la más nueva con el siguiente «actualizar».
	if e, _, _ := i.Estado(); e.Canal != Preview || e.Anterior != "0.2.0-alpha.1" {
		t.Errorf("estado %+v", e)
	}
	if plan := instalar(t, i, Peticion{}); plan.Entrega.Version.String() != "0.2.0-alpha.1" {
		t.Errorf("tras bajar, actualizar elige %s", plan.Entrega.Version)
	}
}

func TestElCanalDeUnaVersionPedida(t *testing.T) {
	// Sin instalación, el canal es el de la versión.
	_, i := nuevoPublicado(t, "0.1.0", "0.2.0-alpha.1")
	instalar(t, i, Peticion{Version: "0.1.0"})
	if e, _, _ := i.Estado(); e.Canal != Estable {
		t.Errorf("estable pedida por número: %+v", e)
	}
	// Una alpha pasa la instalación a preview: en estable no podría seguir.
	instalar(t, i, Peticion{Version: "0.2.0-alpha.1"})
	if e, _, _ := i.Estado(); e.Canal != Preview {
		t.Errorf("alpha pedida por número: %+v", e)
	}
}

func TestAplicarQuitaDescargasQueQuedaronAMedias(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0")
	resto := filepath.Join(i.Raiz, "descarga-vieja")
	os.MkdirAll(resto, 0o755)
	os.WriteFile(filepath.Join(resto, "nubeiro"), []byte("a medias"), 0o600)
	instalar(t, i, Peticion{})
	if restos, _ := filepath.Glob(filepath.Join(i.Raiz, "descarga-*")); len(restos) != 0 {
		t.Errorf("quedan descargas: %v", restos)
	}
}

func TestUnaRedireccionNoSaleDeHTTPS(t *testing.T) {
	if err := URLSegura("https://objects.githubusercontent.com/x"); err != nil {
		t.Errorf("https: %v", err)
	}
	for _, mala := range []string{"http://objects.githubusercontent.com/x", "ftp://ejemplo.test/x", "http://127.0.0.1.ejemplo.test/x", "://"} {
		if codigoDe(URLSegura(mala)) != "URL_INSEGURA" {
			t.Errorf("%s se da por buena", mala)
		}
	}
}

func TestSumaIncorrectaNoInstala(t *testing.T) {
	p, i := nuevoPublicado(t, "0.1.0")
	instalar(t, i, Peticion{})
	p.Publicar("0.1.1")
	p.Sumas[entregaprueba.Adjunto("0.1.1")] = strings.Repeat("0", 64)
	plan, err := i.Planear(context.Background(), Peticion{})
	if err != nil {
		t.Fatal(err)
	}
	if err := i.Aplicar(context.Background(), plan); codigoDe(err) != "SUMA_INCORRECTA" {
		t.Fatalf("aplicar: %v", err)
	}
	if enUso(t, i) != "0.1.0" || versionesEnDisco(t, i) != "0.1.0" {
		t.Errorf("en uso %s, en disco %s", enUso(t, i), versionesEnDisco(t, i))
	}
	if restos, _ := filepath.Glob(filepath.Join(i.Raiz, "descarga-*")); len(restos) != 0 {
		t.Errorf("quedan restos de la descarga: %v", restos)
	}
	p.Sumas[entregaprueba.Adjunto("0.1.1")] = "no es una suma"
	if err := i.Aplicar(context.Background(), plan); codigoDe(err) != "SUMA_INCORRECTA" {
		t.Errorf("suma mal escrita: %v", err)
	}
}

func TestBinarioQueNoArrancaNoSeUsa(t *testing.T) {
	p, i := nuevoPublicado(t, "0.1.0")
	instalar(t, i, Peticion{})
	p.Publicar("0.1.1")
	p.Binarios[entregaprueba.Adjunto("0.1.1")] = []byte("roto")
	plan, _ := i.Planear(context.Background(), Peticion{})
	if err := i.Aplicar(context.Background(), plan); codigoDe(err) != "NO_ARRANCA" {
		t.Fatalf("aplicar: %v", err)
	}
	// Uno que arranca pero dice otra versión tampoco vale.
	p.Binarios[entregaprueba.Adjunto("0.1.1")] = []byte("nubeiro 9.9.9")
	if err := i.Aplicar(context.Background(), plan); codigoDe(err) != "NO_ARRANCA" {
		t.Fatalf("aplicar con otra versión: %v", err)
	}
	if enUso(t, i) != "0.1.0" || versionesEnDisco(t, i) != "0.1.0" {
		t.Errorf("en uso %s, en disco %s", enUso(t, i), versionesEnDisco(t, i))
	}
}

func TestNoPisaUnNubeiroAjeno(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0")
	ajeno := filepath.Join(i.Enlaces, "nubeiro")
	os.MkdirAll(i.Enlaces, 0o755)
	os.WriteFile(ajeno, []byte("hecho a mano"), 0o755)
	if _, err := i.Planear(context.Background(), Peticion{}); codigoDe(err) != "ENLACE_AJENO" {
		t.Fatalf("planear: %v", err)
	}
	if quitado, err := i.Desinstalar(); err != nil || len(quitado) != 0 {
		t.Errorf("desinstalar: %v, %v", quitado, err)
	}
	if b, _ := os.ReadFile(ajeno); string(b) != "hecho a mano" {
		t.Errorf("el archivo ajeno cambió: %q", b)
	}
}

func TestDesinstalar(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0")
	instalar(t, i, Peticion{})
	quitado, err := i.Desinstalar()
	if err != nil || len(quitado) != 2 {
		t.Fatalf("desinstalar: %v, %v", quitado, err)
	}
	for _, ruta := range []string{filepath.Join(i.Enlaces, "nubeiro"), i.Raiz} {
		if _, err := os.Lstat(ruta); !os.IsNotExist(err) {
			t.Errorf("sigue %s", ruta)
		}
	}
	if _, hay, _ := i.Estado(); hay {
		t.Error("sigue habiendo estado")
	}
}

func TestFallosDeLaConsulta(t *testing.T) {
	p, i := nuevoPublicado(t, "0.1.0-alpha.1")
	if _, err := i.Planear(context.Background(), Peticion{Version: "0.5.0"}); codigoDe(err) != "SIN_VERSION" {
		t.Errorf("versión sin publicar: %v", err)
	}
	if _, err := i.Planear(context.Background(), Peticion{Version: "la última"}); codigoDe(err) != "VERSION_INVALIDA" {
		t.Errorf("versión mal escrita: %v", err)
	}
	if _, err := i.Planear(context.Background(), Peticion{Canal: Estable}); codigoDe(err) != "SIN_VERSION" {
		t.Errorf("canal sin versiones: %v", err)
	}
	otra := *i
	otra.Plataforma = "plan9-386"
	if _, err := otra.Planear(context.Background(), Peticion{}); codigoDe(err) != "SIN_VERSION" {
		t.Errorf("plataforma sin binario: %v", err)
	}
	// GUARD -> Un fallo de la consulta no es «no hay estable»: no se cambia
	// de canal por un error de red.
	p.Estado = http.StatusForbidden
	if _, err := i.Planear(context.Background(), Peticion{}); codigoDe(err) != "SIN_RED" {
		t.Errorf("api con 403: %v", err)
	}
}

func TestSoloSeBajaPorHTTPS(t *testing.T) {
	_, i := nuevoPublicado(t, "0.1.0")
	plan, err := i.Planear(context.Background(), Peticion{})
	if err != nil {
		t.Fatal(err)
	}
	plan.Entrega.Binario.URL = "http://descargas.ejemplo.test/nubeiro"
	if err := i.Aplicar(context.Background(), plan); codigoDe(err) != "URL_INSEGURA" {
		t.Errorf("descarga por http: %v", err)
	}
	i.API = "http://api.ejemplo.test"
	if _, err := i.Planear(context.Background(), Peticion{}); codigoDe(err) != "URL_INSEGURA" {
		t.Errorf("api por http: %v", err)
	}
}

func TestNovedadesSegunElCanalYLaVersionEnUso(t *testing.T) {
	pub := entregaprueba.Nuevo(t, "0.1.0", "0.2.0-alpha.1", "0.2.0", "0.3.0-alpha.1")
	i := pub.Instalador(t.TempDir())
	versiones := func(p Peticion, enUso string) (string, bool) {
		t.Helper()
		notas, posteriores, err := i.Novedades(context.Background(), p, enUso)
		if err != nil {
			t.Fatal(err)
		}
		var vs []string
		for _, n := range notas {
			vs = append(vs, n.Version)
		}
		return strings.Join(vs, " "), posteriores
	}
	// Sin instalación se ve todo lo publicado; quien sigue estable, solo eso.
	if vs, post := versiones(Peticion{}, "0.1.0"); vs != "0.3.0-alpha.1 0.2.0 0.2.0-alpha.1" || !post {
		t.Errorf("todo lo posterior: %q %v", vs, post)
	}
	if vs, post := versiones(Peticion{Canal: Estable}, "0.1.0"); vs != "0.2.0" || !post {
		t.Errorf("estable: %q %v", vs, post)
	}
	// Al día, las de la versión en uso; sin saber cuál está en uso, o con una
	// más nueva que todo lo del canal, las de la más nueva.
	if vs, post := versiones(Peticion{Canal: Estable}, "0.2.0"); vs != "0.2.0" || post {
		t.Errorf("al día: %q %v", vs, post)
	}
	if vs, post := versiones(Peticion{}, ""); vs != "0.3.0-alpha.1" || post {
		t.Errorf("sin versión en uso: %q %v", vs, post)
	}
	if vs, post := versiones(Peticion{Canal: Estable}, "0.3.0-alpha.1"); vs != "0.2.0" || post {
		t.Errorf("más nueva que el canal: %q %v", vs, post)
	}
}
