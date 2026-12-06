package entrega_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/entrega"
	"github.com/samuhlo/nubeiro/internal/entrega/entregaprueba"
)

// instaladorDeMentira hace lo que el instalador oficial de AWS CLI: deja el
// programa en --install-dir y un enlace en --bin-dir.
const instaladorDeMentira = `#!/bin/sh
set -e
while [ $# -gt 0 ]; do
  case "$1" in
    --install-dir) carpeta="$2"; shift 2 ;;
    --bin-dir) enlaces="$2"; shift 2 ;;
    *) exit 64 ;;
  esac
done
mkdir -p "$carpeta/v2/current/bin" "$enlaces"
printf '#!/bin/sh\necho "aws-cli/2.99.0 prueba"\n' > "$carpeta/v2/current/bin/aws"
chmod 755 "$carpeta/v2/current/bin/aws"
ln -s "$carpeta/v2/current/bin/aws" "$enlaces/aws"
`

func zipCon(t *testing.T, ficheros map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for nombre, contenido := range ficheros {
		h := &zip.FileHeader{Name: nombre, Method: zip.Deflate}
		h.SetMode(0o755)
		w, err := z.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(contenido))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// zipConEnlace es un zip con un enlace simbólico y un fichero detrás de él.
func zipConEnlace(t *testing.T, nombre, destino string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	h := &zip.FileHeader{Name: nombre}
	h.SetMode(os.ModeSymlink | 0o777)
	w, err := z.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte(destino))
	w, _ = z.Create(nombre + "/dentro")
	w.Write([]byte("x"))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func programaDePrueba(pub *entregaprueba.Publicado) entrega.Programa {
	return entrega.Programa{
		Nombre:   "aws",
		Descarga: pub.URL + "/d/awscli-prueba.zip",
		Ordenes:  []string{"{descarga}/aws/install --install-dir {carpeta} --bin-dir {enlaces}"},
	}
}

func TestInstalarPrograma(t *testing.T) {
	// El hogar lleva espacios: las rutas van a las órdenes como un argumento.
	base := filepath.Join(t.TempDir(), "casa con espacios")
	pub := entregaprueba.Nuevo(t)
	pub.Binarios["awscli-prueba.zip"] = zipCon(t, map[string]string{"aws/install": instaladorDeMentira})
	i := pub.Instalador(base)

	enlace, err := i.InstalarPrograma(context.Background(), programaDePrueba(pub))
	if err != nil {
		t.Fatal(err)
	}
	if enlace != filepath.Join(base, ".local", "bin", "aws") {
		t.Errorf("enlace %q", enlace)
	}
	dice, err := exec.Command(enlace, "--version").Output()
	if err != nil || !strings.Contains(string(dice), "aws-cli/2.99.0") {
		t.Errorf("el programa instalado contesta %q, %v", dice, err)
	}
	if propio, existe := i.ProgramaPropio("aws"); !propio || !existe {
		t.Errorf("propio %v, existe %v", propio, existe)
	}
	if restos, _ := filepath.Glob(filepath.Join(i.Raiz, "descarga-*")); len(restos) != 0 {
		t.Errorf("quedan restos de la descarga: %v", restos)
	}

	// Desinstalar se lleva también el programa y su enlace.
	quitado, err := i.Desinstalar()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(enlace); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("el enlace de aws sigue: %v", err)
	}
	if !strings.Contains(strings.Join(quitado, "\n"), enlace) {
		t.Errorf("no dice que quitó %s: %v", enlace, quitado)
	}
}

func TestInstalarProgramaNoPisaUnoAjeno(t *testing.T) {
	base := t.TempDir()
	pub := entregaprueba.Nuevo(t)
	pub.Binarios["awscli-prueba.zip"] = zipCon(t, map[string]string{"aws/install": instaladorDeMentira})
	i := pub.Instalador(base)
	ajeno := filepath.Join(i.Enlaces, "aws")
	os.MkdirAll(i.Enlaces, 0o755)
	os.WriteFile(ajeno, []byte("el de otro"), 0o755)

	_, err := i.InstalarPrograma(context.Background(), programaDePrueba(pub))
	var f entrega.Fallo
	if !errors.As(err, &f) || f.Codigo != "ENLACE_AJENO" {
		t.Fatalf("error %v, se esperaba ENLACE_AJENO", err)
	}
	if b, _ := os.ReadFile(ajeno); string(b) != "el de otro" {
		t.Errorf("ha tocado el aws ajeno: %q", b)
	}
	// Desinstalar tampoco lo toca.
	if _, err := i.Desinstalar(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(ajeno); string(b) != "el de otro" {
		t.Errorf("desinstalar ha tocado el aws ajeno: %q", b)
	}
}

func TestInstalarProgramaQueFalla(t *testing.T) {
	base := t.TempDir()
	pub := entregaprueba.Nuevo(t)
	i := pub.Instalador(base)
	var f entrega.Fallo

	// La descarga no existe.
	_, err := i.InstalarPrograma(context.Background(), programaDePrueba(pub))
	if !errors.As(err, &f) || f.Codigo != "SIN_RED" {
		t.Errorf("sin descarga: %v", err)
	}

	// El instalador termina mal: sale su razón y no queda nada a medias.
	pub.Binarios["awscli-prueba.zip"] = zipCon(t, map[string]string{"aws/install": "#!/bin/sh\necho 'no cabe' >&2\nexit 3\n"})
	_, err = i.InstalarPrograma(context.Background(), programaDePrueba(pub))
	if !errors.As(err, &f) || f.Codigo != "PROGRAMA_NO_SE_INSTALA" || !strings.Contains(f.Motivo, "no cabe") {
		t.Errorf("instalador que falla: %v", err)
	}
	if _, err := os.Stat(i.CarpetaPrograma("aws")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("queda la carpeta del programa a medias: %v", err)
	}

	// Un zip que quiere escribir fuera de su carpeta no se descomprime.
	pub.Binarios["awscli-prueba.zip"] = zipCon(t, map[string]string{"../fuera": "x"})
	_, err = i.InstalarPrograma(context.Background(), programaDePrueba(pub))
	if !errors.As(err, &f) || f.Codigo != "PROGRAMA_NO_SE_INSTALA" {
		t.Errorf("zip con ruta de fuera: %v", err)
	}

	// Tampoco uno con un enlace que apunta fuera, ni siquiera con ruta absoluta:
	// lo que viniera detrás se escribiría a través de él.
	for _, destino := range []string{"/tmp", "../../fuera"} {
		pub.Binarios["awscli-prueba.zip"] = zipConEnlace(t, "aws/enlace", destino)
		_, err = i.InstalarPrograma(context.Background(), programaDePrueba(pub))
		if !errors.As(err, &f) || f.Codigo != "PROGRAMA_NO_SE_INSTALA" || !strings.Contains(f.Motivo, "apunta fuera") {
			t.Errorf("zip con enlace a %s: %v", destino, err)
		}
	}

	// Sin instrucciones para esta plataforma.
	_, err = i.InstalarPrograma(context.Background(), entrega.Programa{Nombre: "aws"})
	if !errors.As(err, &f) || f.Codigo != "PROGRAMA_NO_SE_INSTALA" {
		t.Errorf("sin instrucciones: %v", err)
	}
}

func TestInstalarProgramaEscribeSuFichero(t *testing.T) {
	base := t.TempDir()
	pub := entregaprueba.Nuevo(t)
	pub.Binarios["programa.pkg"] = []byte("paquete")
	i := pub.Instalador(base)
	p := entrega.Programa{
		Nombre:   "aws",
		Descarga: pub.URL + "/d/programa.pkg",
		Escribe:  "donde={carpeta}\n",
		Ordenes: []string{
			"mkdir -p {carpeta} {enlaces}",
			"cp {fichero} {carpeta}/opciones",
			"cp {descarga} {carpeta}/aws",
			"ln -sf {carpeta}/aws {enlaces}/aws",
		},
	}
	if _, err := i.InstalarPrograma(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	opciones, _ := os.ReadFile(filepath.Join(i.CarpetaPrograma("aws"), "opciones"))
	if string(opciones) != "donde="+i.CarpetaPrograma("aws")+"\n" {
		t.Errorf("fichero escrito: %q", opciones)
	}
	if b, _ := os.ReadFile(filepath.Join(i.Enlaces, "aws")); string(b) != "paquete" {
		t.Errorf("lo descargado: %q", b)
	}
}
