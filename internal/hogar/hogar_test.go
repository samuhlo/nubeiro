package hogar

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const plantillaPerfil = `# perfil de prueba
alumno: {usuario}
region: us-east-1
etiquetas:
  Owner: "{alumno}"
patrones:
  vpc: "VPC-{alumno}"
defecto:
  tipo: t3.micro
  disco: { gib: 8, tipo: gp3 }
`

const plantillaPreferencias = "ver_ordenes: a petición\n"

func plantillas() Plantillas {
	return Plantillas{Perfil: []byte(plantillaPerfil), Preferencias: []byte(plantillaPreferencias)}
}

func rutasEn(t *testing.T) Rutas {
	t.Helper()
	home := t.TempDir()
	return RutasDe(entorno(map[string]string{"HOME": home}))
}

func TestAbrirLaPrimeraVezCreaCarpetasYPerfil(t *testing.T) {
	r := rutasEn(t)
	h, err := Abrir(r, plantillas(), "samuh")
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	for _, d := range []string{r.Config, r.Estado, r.Ejecuciones} {
		if info, err := os.Stat(d); err != nil || !info.IsDir() {
			t.Errorf("falta la carpeta %s", d)
		}
	}
	if h.Perfil.Alumno != "samuh" || h.Perfil.Region != "us-east-1" {
		t.Errorf("perfil = %+v", h.Perfil)
	}
	escrito, _ := os.ReadFile(filepath.Join(r.Config, "perfil.yaml"))
	if !strings.Contains(string(escrito), "alumno: samuh\n") || !strings.Contains(string(escrito), "# perfil de prueba") {
		t.Errorf("perfil.yaml escrito:\n%s", escrito)
	}
	if h.Preferencias.VerOrdenes != APeticion {
		t.Errorf("preferencias = %+v", h.Preferencias)
	}
}

func TestAbrirNoPisaUnPerfilQueYaExiste(t *testing.T) {
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "perfil.yaml"), "alumno: samuel_l\nnombre_completo: Samuel-Lopez-Lopez\nregion: eu-west-1\n")
	h, err := Abrir(r, plantillas(), "samuh")
	if err != nil {
		t.Fatalf("Abrir: %v", err)
	}
	if h.Perfil.Alumno != "samuel_l" || h.Perfil.NombreCompleto != "Samuel-Lopez-Lopez" || h.Perfil.Region != "eu-west-1" {
		t.Errorf("perfil = %+v", h.Perfil)
	}
	escrito, _ := os.ReadFile(filepath.Join(r.Config, "perfil.yaml"))
	if !strings.HasPrefix(string(escrito), "alumno: samuel_l") {
		t.Errorf("perfil.yaml pisado:\n%s", escrito)
	}
}

func TestPerfilConClaveDesconocidaDiceDondeEsta(t *testing.T) {
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "perfil.yaml"), "alumno: samuel_l\nregoin: us-east-1\n")
	_, err := Abrir(r, plantillas(), "samuh")
	if err == nil {
		t.Fatal("esperaba error por «regoin»")
	}
	if !strings.Contains(err.Error(), "perfil.yaml") || !strings.Contains(err.Error(), "regoin") || !strings.Contains(err.Error(), "línea 2") {
		t.Errorf("error poco claro: %v", err)
	}
}

func TestPerfilSinAlumnoNoVale(t *testing.T) {
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "perfil.yaml"), "region: us-east-1\n")
	if _, err := Abrir(r, plantillas(), "samuh"); err == nil || !strings.Contains(err.Error(), "alumno") {
		t.Fatalf("esperaba error por falta de alumno, es %v", err)
	}
}

func TestPerfilDato(t *testing.T) {
	r := rutasEn(t)
	h, err := Abrir(r, plantillas(), "samuh")
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]string{
		"alumno":            "samuh",
		"region":            "us-east-1",
		"etiquetas.Owner":   "{alumno}",
		"patrones.vpc":      "VPC-{alumno}",
		"defecto.tipo":      "t3.micro",
		"defecto.disco.gib": "8",
	}
	for ruta, want := range casos {
		got, ok := h.Perfil.Dato(ruta)
		if !ok || got != want {
			t.Errorf("Dato(%q) = %q, %v; quiero %q", ruta, got, ok, want)
		}
	}
	for _, ruta := range []string{"nada", "defecto.nada", "defecto.disco", "alumno.x"} {
		if got, ok := h.Perfil.Dato(ruta); ok {
			t.Errorf("Dato(%q) = %q; no debería existir como texto", ruta, got)
		}
	}
}

func TestPreferenciasVerOrdenesSiempre(t *testing.T) {
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "preferencias.yaml"), "ver_ordenes: siempre\n")
	h, err := Abrir(r, plantillas(), "samuh")
	if err != nil {
		t.Fatal(err)
	}
	if h.Preferencias.VerOrdenes != Siempre {
		t.Errorf("preferencias = %+v", h.Preferencias)
	}
}

func TestPreferenciasValorDesconocido(t *testing.T) {
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "preferencias.yaml"), "ver_ordenes: a veces\n")
	_, err := Abrir(r, plantillas(), "samuh")
	if err == nil || !strings.Contains(err.Error(), "a veces") {
		t.Fatalf("esperaba error por «a veces», es %v", err)
	}
}

func TestLeerPerfilNoCreaNada(t *testing.T) {
	r := rutasEn(t)
	_, err := LeerPerfil(r)
	if !os.IsNotExist(err) {
		t.Fatalf("esperaba «no existe», es %v", err)
	}
	if _, err := os.Stat(r.Config); !os.IsNotExist(err) {
		t.Error("LeerPerfil no debería crear la carpeta")
	}
}

func escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPreferenciasRecetasPor(t *testing.T) {
	for escrito, quiero := range map[string]string{"": "tema", "recetas_por: modulo\n": "módulo", "recetas_por: módulo\n": "módulo", "recetas_por: servicio\n": "servicio", "recetas_por: tema\n": "tema"} {
		r := rutasEn(t)
		escribir(t, filepath.Join(r.Config, "preferencias.yaml"), "ver_ordenes: siempre\n"+escrito)
		h, err := Abrir(r, plantillas(), "samuh")
		if err != nil || h.Preferencias.RecetasPor != quiero {
			t.Errorf("%q: %+v, %v", escrito, h.Preferencias, err)
		}
	}
	r := rutasEn(t)
	escribir(t, filepath.Join(r.Config, "preferencias.yaml"), "recetas_por: color\n")
	if _, err := Abrir(r, plantillas(), "samuh"); err == nil || !strings.Contains(err.Error(), "recetas_por «color» no vale; es «tema», «módulo» o «servicio»") {
		t.Errorf("valor que no vale: %v", err)
	}
}
