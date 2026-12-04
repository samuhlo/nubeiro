package archivo

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestGuardarVarianteYLeerlaConLaReceta(t *testing.T) {
	config := t.TempDir()
	valores := Ordenado[Dato]{Claves: []string{"vpc_nombre", "puertos"}, Mapa: map[string]Dato{
		"vpc_nombre": {Texto: "examen-vpc", Hay: true},
		"puertos":    {Lista: []string{"22", "443"}, EsLista: true, Hay: true},
	}}
	if err := GuardarVariante(config, "aws", "red", "examen", "lo del examen del 9", valores); err != nil {
		t.Fatal(err)
	}
	otra := Ordenado[Dato]{Claves: []string{"vpc_nombre"}, Mapa: map[string]Dato{"vpc_nombre": {Texto: "otra", Hay: true}}}
	if err := GuardarVariante(config, "aws", "red", "otra", "", otra); err != nil {
		t.Fatal(err)
	}
	// Guardar otra vez con el mismo nombre la sustituye.
	valores.Mapa["vpc_nombre"] = Dato{Texto: "examen-vpc-2", Hay: true}
	if err := GuardarVariante(config, "aws", "red", "examen", "lo del examen del 9", valores); err != nil {
		t.Fatal(err)
	}

	escrito, _ := os.ReadFile(filepath.Join(config, "aws", "variantes", "red.yaml"))
	if !strings.HasPrefix(string(escrito), "# variantes de la receta «red» guardadas desde nubeiro") {
		t.Errorf("archivo:\n%s", escrito)
	}

	serie := fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/red/receta.yaml": {Data: []byte(`receta: red
valores:
  vpc_nombre: { titulo: vpc }
  puertos: { titulo: puertos, tipo: lista }
variantes:
  lab:
    describe: el lab
    vpc_nombre: cloud-samu
`)},
	}
	nube := Cargar(Fuente{Nombre: "serie", FS: serie}, Fuente{Nombre: "propia", FS: os.DirFS(config), Raiz: "~/.config/nubeiro"}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	vs := nube.Recetas["red"].Valor.Variantes
	if strings.Join(vs.Claves, ",") != "lab,examen,otra" {
		t.Fatalf("variantes = %v", vs.Claves)
	}
	ex := vs.Mapa["examen"]
	if ex.Describe != "lo del examen del 9" || ex.Valores.Mapa["vpc_nombre"].Texto != "examen-vpc-2" || strings.Join(ex.Valores.Mapa["puertos"].Lista, ",") != "22,443" {
		t.Errorf("examen = %+v", ex)
	}
	if ex.Ruta != "~/.config/nubeiro/aws/variantes/red.yaml" {
		t.Errorf("ruta = %q", ex.Ruta)
	}
	if avisos := nube.ValidarReceta("red", OpcionesValidar{}); len(avisos) > 0 {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestUnaVarianteGuardadaConUnValorQueYaNoExisteSeAvisaEnSuArchivo(t *testing.T) {
	config := t.TempDir()
	GuardarVariante(config, "aws", "red", "vieja", "", Ordenado[Dato]{Claves: []string{"borrado"}, Mapa: map[string]Dato{"borrado": {Texto: "x", Hay: true}}})
	serie := fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/red/receta.yaml": {Data: []byte("receta: red\nvalores:\n  vpc_nombre: { titulo: vpc }\n")},
	}
	nube := Cargar(Fuente{Nombre: "serie", FS: serie}, Fuente{Nombre: "propia", FS: os.DirFS(config), Raiz: "~/.config/nubeiro"}).Nubes["aws"]
	avisos := nube.ValidarReceta("red", OpcionesValidar{})
	if len(avisos) != 1 || avisos[0].Ruta != "~/.config/nubeiro/aws/variantes/red.yaml" || !strings.Contains(avisos[0].Texto, "«borrado» no es un valor de la receta") {
		t.Errorf("avisos = %v", avisos)
	}
}
