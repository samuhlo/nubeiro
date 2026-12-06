package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/entrega/entregaprueba"
)

// pruebaEntrega es una prueba con un servidor de releases y el PATH que se diga.
func pruebaEntrega(t *testing.T, versiones ...string) (*prueba, *entregaprueba.Publicado) {
	t.Helper()
	p := nuevaPrueba(t)
	pub := entregaprueba.Nuevo(t, versiones...)
	p.entrega = pub.Instalador(p.home)
	t.Setenv("PATH", filepath.Join(p.home, ".local", "bin")+string(os.PathListSeparator)+"/usr/bin")
	return p, pub
}

func (p *prueba) enUso(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(p.home, ".local", "bin", "nubeiro"))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(string(b), "nubeiro ")
}

func contiene(t *testing.T, texto string, trozos ...string) {
	t.Helper()
	for _, trozo := range trozos {
		if !strings.Contains(texto, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, texto)
		}
	}
}

func TestInstalar(t *testing.T) {
	p, _ := pruebaEntrega(t, "0.1.0-alpha.1")
	if codigo := p.correr("instalar"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(),
		"nubeiro · instalar · 0.1.0-alpha.1\n",
		"[--]   canal     aún no hay ninguna versión estable: se instala la preview\n",
		"[ok]   versión   0.1.0-alpha.1",
		"[canal preview]",
		"[ok]   suma      SHA-256 comprobado",
		"[ok]   en uso    ~/.local/bin/nubeiro",
		"[~/.local/share/nubeiro/versiones/0.1.0-alpha.1]",
	)
	if strings.Contains(p.sal.String(), "PATH") {
		t.Errorf("avisa del PATH estando la carpeta en él:\n%s", p.sal)
	}
	if p.enUso(t) != "0.1.0-alpha.1" {
		t.Errorf("en uso %q", p.enUso(t))
	}
}

func TestInstalarAvisaSiLaCarpetaNoEstaEnElPath(t *testing.T) {
	p, _ := pruebaEntrega(t, "0.1.0")
	t.Setenv("PATH", "/usr/bin")
	if codigo := p.correr("instalar"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[--]   PATH      ~/.local/bin no está en tu PATH: añádela para escribir solo «nubeiro»\n")
	if strings.Contains(p.sal.String(), "canal     aún no hay") {
		t.Errorf("con una estable no hay aviso de canal:\n%s", p.sal)
	}
}

func TestInstalarEnSecoNoEscribe(t *testing.T) {
	p, _ := pruebaEntrega(t, "0.1.0")
	if codigo := p.correr("instalar", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[..]   versión   0.1.0", "[..]   en uso    ~/.local/bin/nubeiro", "en seco: no se ha descargado ni escrito nada\n")
	if _, err := os.Stat(filepath.Join(p.home, ".local")); !os.IsNotExist(err) {
		t.Errorf("en seco ha escrito en ~/.local: %v", err)
	}
}

func TestActualizarVolverYDesinstalar(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.1")
	if codigo := p.correr("actualizar"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_INSTALACION :: ") {
		t.Fatalf("actualizar sin instalación: código %d, %s", codigo, p.err)
	}
	p.correr("instalar")
	if codigo := p.correr("actualizar"); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   al día   0.1.0-alpha.1   [canal preview]\n") {
		t.Fatalf("al día: código %d\n%s%s", codigo, p.sal, p.err)
	}

	pub.Publicar("0.1.0-alpha.2")
	if codigo := p.correr("actualizar"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "nubeiro · actualizar · 0.1.0-alpha.1 → 0.1.0-alpha.2\n", "[ok]   anterior   0.1.0-alpha.1", "[nubeiro volver]")
	if p.enUso(t) != "0.1.0-alpha.2" {
		t.Errorf("en uso %q", p.enUso(t))
	}

	if codigo := p.correr("volver"); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   en uso     0.1.0-alpha.1") || p.enUso(t) != "0.1.0-alpha.1" {
		t.Fatalf("volver: código %d, en uso %q\n%s%s", codigo, p.enUso(t), p.sal, p.err)
	}

	// La configuración y las ejecuciones son del usuario: se quedan.
	os.MkdirAll(p.rutas.Config, 0o700)
	os.MkdirAll(p.rutas.Ejecuciones, 0o700)
	os.WriteFile(p.rutas.ArchivoPerfil(), []byte("alumno: samu\n"), 0o600)
	if codigo := p.correr("desinstalar"); codigo != 0 {
		t.Fatalf("desinstalar: código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[ok]   quitado    ~/.local/bin/nubeiro\n", "[ok]   quitado    ~/.local/share/nubeiro\n", "[--]   se queda   ~/.config/nubeiro", "[--]   se queda   ~/.local/state/nubeiro")
	if p.enUso(t) != "" {
		t.Error("el enlace sigue")
	}
	if _, err := os.Stat(p.rutas.ArchivoPerfil()); err != nil {
		t.Errorf("el perfil no tenía que borrarse: %v", err)
	}

	// Borrar lo del usuario pide escribirlo, como cualquier otro borrado.
	if codigo := p.correr("desinstalar", "--todo"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_CONFIRMAR :: ") {
		t.Fatalf("desinstalar --todo sin confirmar: código %d, %s", codigo, p.err)
	}
	if _, err := os.Stat(p.rutas.ArchivoPerfil()); err != nil {
		t.Fatalf("sin confirmar se borró el perfil: %v", err)
	}
	p.ent = strings.NewReader("nubeiro\n")
	if codigo := p.correr("desinstalar", "--todo"); codigo != 0 {
		t.Fatalf("desinstalar --todo: código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "escribe nubeiro para borrar también tu configuración y tus ejecuciones: ")
	contiene(t, p.sal.String(), "[ok]   quitado   ~/.config/nubeiro\n", "[ok]   quitado   ~/.local/state/nubeiro\n")
	for _, ruta := range []string{p.rutas.Config, p.rutas.Estado} {
		if _, err := os.Stat(ruta); !os.IsNotExist(err) {
			t.Errorf("sigue %s", ruta)
		}
	}
}

func TestDesinstalarTodoConfirmadoPorOpcion(t *testing.T) {
	p, _ := pruebaEntrega(t, "0.1.0")
	p.correr("instalar")
	os.MkdirAll(p.rutas.Config, 0o700)
	if codigo := p.correr("desinstalar", "--todo", "--confirmar", "otra cosa"); codigo != 1 || p.enUso(t) == "" {
		t.Fatalf("con otra palabra: código %d, en uso %q", codigo, p.enUso(t))
	}
	if codigo := p.correr("desinstalar", "--todo", "--confirmar", "nubeiro"); codigo != 0 || p.enUso(t) != "" {
		t.Fatalf("confirmado: código %d, en uso %q\n%s", codigo, p.enUso(t), p.err)
	}
	if _, err := os.Stat(p.rutas.Config); !os.IsNotExist(err) {
		t.Errorf("sigue la configuración: %v", err)
	}
}

func TestInstalarFallos(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0")
	for _, args := range [][]string{{"instalar", "--canal", "beta"}, {"instalar", "sobra"}, {"instalar", "--nada"}, {"volver", "sobra"}, {"instalar", "--canal", "estable", "--version", "0.1.0"}} {
		if codigo := p.correr(args...); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE :: ") {
			t.Errorf("%v: código %d, %s", args, codigo, p.err)
		}
	}
	pub.Sumas[entregaprueba.Adjunto("0.1.0")] = strings.Repeat("a", 64)
	if codigo := p.correr("instalar"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SUMA_INCORRECTA :: reason: ") {
		t.Errorf("suma incorrecta: código %d, %s", codigo, p.err)
	}
	if p.enUso(t) != "" {
		t.Error("se instaló con la suma mal")
	}
	if codigo := p.correr("volver"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: SIN_INSTALACION :: ") {
		t.Errorf("volver sin instalación: código %d, %s", codigo, p.err)
	}
}

func TestAyudaNombraLaInstalacion(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("ayuda")
	contiene(t, p.sal.String(), "nubeiro instalar", "nubeiro actualizar", "nubeiro volver", "nubeiro desinstalar", "--canal preview|estable")
}
