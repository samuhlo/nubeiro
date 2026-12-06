package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/entrega/entregaprueba"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// pruebaEntrega es una prueba con un servidor de releases y el PATH que se diga.
func pruebaEntrega(t *testing.T, versiones ...string) (*prueba, *entregaprueba.Publicado) {
	t.Helper()
	p := nuevaPrueba(t)
	pub := entregaprueba.Nuevo(t, versiones...)
	p.entrega = pub.Instalador(p.home)
	// El programa de la nube está, salvo en las pruebas que dicen que falta;
	// y si falta, se baja de este servidor, nunca de la red.
	p.hay = func(string) bool { return true }
	p.baseProgramas = pub.URL + "/d"
	// /bin además de /usr/bin: en macOS mkdir, chmod y ln, que usa el
	// instalador de mentira del programa de la nube, están ahí.
	t.Setenv("PATH", strings.Join([]string{filepath.Join(p.home, ".local", "bin"), "/usr/bin", "/bin"}, string(os.PathListSeparator)))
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
	for _, args := range [][]string{{"instalar", "--canal", "beta"}, {"instalar", "sobra", "mas"}, {"actualizar", "sobra"}, {"instalar", "aws", "--canal", "preview"}, {"instalar", "--nada"}, {"volver", "sobra"}, {"instalar", "--canal", "estable", "--version", "0.1.0"}} {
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

// zipDeAWS es un zip con un instalador de mentira que hace lo que el oficial:
// deja «aws» en --install-dir y su enlace en --bin-dir.
func zipDeAWS(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	h := &zip.FileHeader{Name: "aws/install", Method: zip.Deflate}
	h.SetMode(0o755)
	w, err := z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(`#!/bin/sh
set -e
[ "$1" = --install-dir ] && [ "$3" = --bin-dir ] || exit 64
mkdir -p "$2/v2/current/bin" "$4"
printf '#!/bin/sh\necho "aws-cli/2.99.0 prueba"\n' > "$2/v2/current/bin/aws"
chmod 755 "$2/v2/current/bin/aws"
ln -s "$2/v2/current/bin/aws" "$4/aws"
`))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestInstalarInstalaElProgramaQueFalta(t *testing.T) {
	p, pub := pruebaEntrega(t, "0.1.0-alpha.1")
	pub.Binarios["awscli-exe-linux-x86_64.zip"] = zipDeAWS(t)
	p.hay = func(string) bool { return false }
	p.responde("aws --version", "aws-cli/2.99.0 prueba\n")

	// En seco dice que lo instalaría y no escribe.
	if codigo := p.correr("instalar", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[..]   aws", "no está instalado: se instalaría", "/d/awscli-exe-linux-x86_64.zip]")
	if _, err := os.Stat(filepath.Join(p.home, ".local")); err == nil {
		t.Error("en seco ha escrito en ~/.local")
	}

	// Con --solo-nubeiro no se toca el programa de la nube.
	if codigo := p.correr("instalar", "--solo-nubeiro"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	if strings.Contains(p.sal.String(), "aws") {
		t.Errorf("--solo-nubeiro habla de aws:\n%s", p.sal)
	}

	// Si AWS CLI no se puede instalar, nubeiro queda instalado y sale con 1.
	zipBueno := pub.Binarios["awscli-exe-linux-x86_64.zip"]
	delete(pub.Binarios, "awscli-exe-linux-x86_64.zip")
	if codigo := p.correr("instalar"); codigo != 1 || p.enUso(t) != "0.1.0-alpha.1" {
		t.Fatalf("sin descarga de aws: código %d, en uso %q\n%s", codigo, p.enUso(t), p.sal)
	}
	contiene(t, p.err.String(), "[ERR] :: SIN_RED :: programa: aws · reason: ")
	pub.Binarios["awscli-exe-linux-x86_64.zip"] = zipBueno

	if codigo := p.correr("instalar"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(),
		"[ok]   en uso    ~/.local/bin/nubeiro",
		"no está instalado: se descarga y se instala",
		"2.99.0 · mínima 2.15",
		"[~/.local/bin/aws]",
	)
	aws := filepath.Join(p.home, ".local", "bin", "aws")
	if destino, err := os.Readlink(aws); err != nil || !strings.HasPrefix(destino, filepath.Join(p.home, ".local", "share", "nubeiro", "programas", "aws")) {
		t.Errorf("enlace de aws: %q, %v", destino, err)
	}

	// Desinstalar se lleva también el programa.
	if codigo := p.correr("desinstalar"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[ok]   quitado   ~/.local/bin/aws")
	if _, err := os.Lstat(aws); err == nil {
		t.Error("el enlace de aws sigue tras desinstalar")
	}
}

func TestInstalarUnPrograma(t *testing.T) {
	p, pub := pruebaEntrega(t)
	p.responde("aws --version", "aws-cli/2.37.9 Python/3.14.0\n")

	// Ya está: lo dice con su versión y no descarga nada.
	if codigo := p.correr("instalar", "aws"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[ok]   aws   2.37.9 · mínima 2.15")

	// Falta y la descarga no existe: fallo con su código, sin instalar nubeiro.
	p.hay = func(string) bool { return false }
	if codigo := p.correr("instalar", "aws"); codigo != 1 {
		t.Fatalf("código %d: %s", codigo, p.sal)
	}
	contiene(t, p.err.String(), "[ERR] :: SIN_RED :: programa: aws · reason: ")
	if _, err := os.Lstat(filepath.Join(p.home, ".local", "bin", "nubeiro")); err == nil {
		t.Error("instalar aws ha instalado nubeiro")
	}

	// Falta y está publicado: queda instalado.
	pub.Binarios["awscli-exe-linux-x86_64.zip"] = zipDeAWS(t)
	if codigo := p.correr("instalar", "aws"); codigo != 0 {
		t.Fatalf("código %d: %s", codigo, p.err)
	}
	contiene(t, p.sal.String(), "[ok]   aws", "[~/.local/bin/aws]")

	// Está, pero es anterior a la mínima: [ERR] en la salida de errores y código 1.
	p.hay = func(string) bool { return true }
	p.responde("aws --version", "aws-cli/2.9.0 Python/3.9\n")
	if codigo := p.correr("instalar", "aws"); codigo != 1 || strings.Contains(p.sal.String(), "[ERR]") {
		t.Fatalf("aws antiguo: código %d\n%s", codigo, p.sal)
	}
	contiene(t, p.err.String(), "[ERR] :: VERSION_ANTIGUA :: programa: aws · reason: 2.9.0 es anterior a 2.15")

	if codigo := p.correr("instalar", "gcloud"); codigo != 2 {
		t.Fatalf("código %d", codigo)
	}
	contiene(t, p.err.String(), "[ERR] :: PROGRAMA_DESCONOCIDO :: programa: gcloud · reason: nubeiro sabe instalar: aws")
	if codigo := p.correr("actualizar", "aws"); codigo != 2 {
		t.Fatalf("actualizar aws: código %d", codigo)
	}
}

// Las instrucciones de serie de cada plataforma publicada se entienden.
func TestElCatalogoSabeInstalarAWS(t *testing.T) {
	p := nuevaPrueba(t)
	provs, err := p.proveedores()
	if err != nil || len(provs) == 0 {
		t.Fatal(err)
	}
	for _, plataforma := range []string{"linux-amd64", "darwin-arm64"} {
		como, hay := provs[0].Instalacion[plataforma]
		if !hay || !strings.HasPrefix(como.Descarga, "https://awscli.amazonaws.com/") || len(como.Ordenes) == 0 {
			t.Errorf("%s: %+v", plataforma, como)
		}
		for _, o := range como.Ordenes {
			if args, err := orden.Partir(o); err != nil || len(args) == 0 {
				t.Errorf("%s: la orden %q no se entiende: %v", plataforma, o, err)
			}
		}
	}
}
