package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recetaEncadenada tiene un valor que sale de otro, para ver qué pasa con lo
// que la hoja no cambia.
const recetaEncadenada = `receta: cadena
titulo: cadena
valores:
  nombre: { titulo: nombre, defecto: uno }
  grupo:  { titulo: grupo, defecto: "{nombre}-grupo" }
pasos:
  - id: vpc
    titulo: vpc
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag {nombre} --group {grupo}
    deshace: "no"
`

func escribirHoja(t *testing.T, texto string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "hoja.yaml")
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestRecetaHojaEscribeTodosLosValores(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "hoja", "red", "--variante", "lab"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"# hoja de valores · red de prueba · variante lab\n" +
		"# cambia lo que pida el enunciado y lánzala: nubeiro receta red --hoja <este fichero>\n" +
		"# lo que dejes como está se sigue calculando; una línea borrada también\n" +
		"vpc_nombre: cloud-samu # vpc · nombre [variante]\n" +
		"vpc_cidr: 10.0.0.0/16 # vpc · cidr [receta]\n" +
		"nat: no # nat gateway [receta]\n" +
		"nat_nombre: ng-samu # nat · nombre [receta] · solo si nat\n" +
		"tipo: t3.micro # tipo [receta] · avanzado\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
}

func TestRecetaHojaAUnFichero(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	ruta := filepath.Join(t.TempDir(), "red.yaml")
	if codigo := p.correr("receta", "hoja", "red", "-o", ruta); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "hoja: "+ruta+"\n" {
		t.Errorf("salida: %q", p.sal)
	}
	b, err := os.ReadFile(ruta)
	if err != nil || !strings.Contains(string(b), "vpc_nombre: VPC-samuh # vpc · nombre [patrón]\n") {
		t.Errorf("hoja: %v\n%s", err, b)
	}
}

func TestRecetaConHojaUsaSusValores(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	hoja := escribirHoja(t, "vpc_nombre: mi-red\nvpc_cidr: 10.7.0.0/16\n")
	if codigo := p.correr("receta", "red", "--hoja", hoja, "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"Name=tag:Name,Values=mi-red" + awsAcademy,
		"aws ec2 create-vpc --cidr-block 10.7.0.0/16" + awsAcademy,
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestValorGanaALaHoja(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	hoja := escribirHoja(t, "vpc_nombre: mi-red\n")
	p.correr("receta", "red", "--valor", "vpc_nombre=otra", "--hoja", hoja, "--en-seco")
	if !strings.Contains(p.sal.String(), "Values=otra"+awsAcademy) {
		t.Errorf("--valor no gana:\n%s", p.sal)
	}
}

// Lo que la hoja deja como estaba se sigue calculando: si cambia «nombre»,
// «grupo» lo sigue aunque su línea siga en la hoja con el dato de antes.
func TestLoQueLaHojaNoCambiaSeSigueCalculando(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	escribirPropia(t, p, "aws/recetas/cadena/receta.yaml", recetaEncadenada)
	hoja := escribirHoja(t, "nombre: tres\ngrupo: uno-grupo\n")
	if codigo := p.correr("receta", "cadena", "--hoja", hoja, "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "--tag tres --group tres-grupo") {
		t.Errorf("salida:\n%s", p.sal)
	}
	// Y lo que sí cambia, se queda.
	hoja = escribirHoja(t, "nombre: tres\ngrupo: mi-grupo\n")
	p.correr("receta", "cadena", "--hoja", hoja, "--en-seco")
	if !strings.Contains(p.sal.String(), "--tag tres --group mi-grupo") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestHojaConUnValorQueLaRecetaNoTiene(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	hoja := escribirHoja(t, "vpc_nombre: x\nvpc_nonbre: y\n")
	if codigo := p.correr("receta", "red", "--hoja", hoja, "--en-seco"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	want := "[ERR] :: HOJA_NO_VALE :: hoja: " + hoja + " · línea: 2 · reason: la receta no tiene ningún valor «vpc_nonbre»\n"
	if p.err.String() != want {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}
}

func TestHojaConUnDatoQueNoVale(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	hoja := escribirHoja(t, "vpc_cidr: nada\n")
	if codigo := p.correr("receta", "red", "--hoja", hoja, "--en-seco"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	want := "[ERR] :: HOJA_NO_VALE :: hoja: " + hoja + " · línea: 1 · reason: vpc · cidr: «nada» no es un cidr"
	if !strings.HasPrefix(p.err.String(), want) {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}
}

func TestHojaQueNoEstaONoSeEntiende(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "red", "--hoja", "/no/hay/hoja.yaml", "--en-seco"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.HasPrefix(p.err.String(), "[ERR] :: HOJA_NO_SE_LEE :: hoja: /no/hay/hoja.yaml · reason: ") {
		t.Errorf("errores: %s", p.err)
	}
	hoja := escribirHoja(t, "- esto\n- es una lista\n")
	if codigo := p.correr("receta", "red", "--hoja", hoja, "--en-seco"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "HOJA_NO_VALE") || !strings.Contains(p.err.String(), "pares «clave: valor»") {
		t.Errorf("errores: %s", p.err)
	}
}

// La hoja de una receta de serie con listas y sí/no, vuelta a meter, deja el
// mismo plan que la variante de la que salió.
func TestHojaDeIdaYVueltaConUnaRecetaDeSerie(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	ruta := filepath.Join(t.TempDir(), "a1.yaml")
	if codigo := p.correr("receta", "hoja", "servidor-web", "--variante", "a1", "-o", ruta); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	b, _ := os.ReadFile(ruta)
	for _, trozo := range []string{"puertos_copia: [22, 80, 443] # ", "segundo_disco: sí # ", "disco2_gib: 8 # "} {
		if !strings.Contains(string(b), trozo) {
			t.Errorf("falta %q en la hoja:\n%s", trozo, b)
		}
	}
	if codigo := p.correr("receta", "servidor-web", "--variante", "a1", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	conVariante := p.sal.String()
	if codigo := p.correr("receta", "servidor-web", "--hoja", ruta, "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != conVariante {
		t.Errorf("con la hoja:\n%s\ncon la variante:\n%s", p.sal, conVariante)
	}
}

// --hoja es de lo que lleva valores; lo demás la sigue rechazando.
func TestLimpiarNoAdmiteHoja(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("limpiar", "1", "--hoja", "x.yaml"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	if !strings.Contains(p.err.String(), "[ERR] :: OPCION_NO_VALE") {
		t.Errorf("errores: %s", p.err)
	}
}
