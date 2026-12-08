package valores

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
)

const receta = `receta: red
titulo: red
valores:
  alumno:          { titulo: alumno, defecto: "{perfil.alumno}" }
  vpc_nombre:      { titulo: vpc · nombre, defecto: "{patron:vpc}" }
  vpc_cidr:        { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  publica_nombre:  { titulo: pública · nombre, defecto: "{patron:subred:Publica}" }
  publica_cidr:    { titulo: pública · cidr, tipo: cidr, dentro_de: vpc_cidr, defecto: 10.0.1.0/24 }
  privada_cidr:    { titulo: privada · cidr, tipo: cidr, dentro_de: vpc_cidr, sin_solape: publica_cidr, defecto: 10.0.2.0/24 }
  sg_nombre:       { titulo: grupo, defecto: "SG-{vpc_nombre}" }
  tipo:            { titulo: tipo, defecto: "{perfil.defecto.tipo}" }
  nat:             { titulo: nat gateway, tipo: si_no, defecto: no }
  nat_nombre:      { titulo: nat · nombre, cuando: nat, defecto: "ng-{alumno}" }
  puertos:         { titulo: puertos, tipo: lista, defecto: [22, 80] }
  disco:           { titulo: disco, tipo: numero, defecto: 8 }
  region_b:        { titulo: región b, tipo: region, defecto: us-west-2 }
  origen:          { titulo: origen, tipo: eleccion, de: [todos, mi ip], defecto: todos }
  guardado:        { titulo: guardado, tipo: tamaño, defecto: 500 GB }
variantes:
  lab-9-pasos:
    describe: el lab de MP5163
    vpc_nombre: cloud-samu
    publica_nombre: cloud-publica
    nat: sí
`

func perfil(t *testing.T) hogar.Perfil {
	t.Helper()
	p, err := hogar.LeerPerfilDe([]byte(`alumno: samuel_l
region: us-east-1
etiquetas:
  Owner: "{alumno}"
patrones:
  vpc: "VPC-{alumno}"
  subred: "Subred-{papel}-{alumno}"
defecto:
  tipo: t3.micro
`))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

var aws = archivo.Proveedor{Proveedor: "aws", Programa: "aws", Regiones: []string{"us-east-1", "us-west-2"}}

func nuevo(t *testing.T) *Formulario {
	t.Helper()
	r, err := archivo.LeerReceta([]byte(receta))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func comprobar(t *testing.T, f *Formulario, nombre, texto string, origen Origen) {
	t.Helper()
	v := f.Valor(nombre)
	if v == nil {
		t.Fatalf("no hay valor %q", nombre)
	}
	if v.Texto() != texto || v.Origen != origen {
		t.Errorf("%s = %q [%s], quiero %q [%s]", nombre, v.Texto(), v.Origen, texto, origen)
	}
}

func TestValoresPorDefectoConSuOrigen(t *testing.T) {
	f := nuevo(t)
	comprobar(t, f, "alumno", "samuel_l", Perfil)
	comprobar(t, f, "vpc_nombre", "VPC-samuel_l", Patron)
	comprobar(t, f, "publica_nombre", "Subred-Publica-samuel_l", Patron)
	comprobar(t, f, "vpc_cidr", "10.0.0.0/16", Receta)
	comprobar(t, f, "sg_nombre", "SG-VPC-samuel_l", Receta)
	comprobar(t, f, "tipo", "t3.micro", Perfil)
	comprobar(t, f, "nat", "no", Receta)
	comprobar(t, f, "puertos", "22, 80", Receta)
	if errs := f.Validar(); len(errs) > 0 {
		t.Errorf("con los valores por defecto no debería haber errores: %v", errs)
	}
}

func TestElegirVariante(t *testing.T) {
	f := nuevo(t)
	if err := f.ElegirVariante("lab-9-pasos"); err != nil {
		t.Fatal(err)
	}
	comprobar(t, f, "vpc_nombre", "cloud-samu", Variante)
	comprobar(t, f, "publica_nombre", "cloud-publica", Variante)
	comprobar(t, f, "nat", "sí", Variante)
	comprobar(t, f, "sg_nombre", "SG-cloud-samu", Receta)
	comprobar(t, f, "vpc_cidr", "10.0.0.0/16", Receta)
	if f.Variante != "lab-9-pasos" {
		t.Errorf("variante = %q", f.Variante)
	}
	if err := f.ElegirVariante("nada"); err == nil {
		t.Error("una variante que no existe no vale")
	}
}

func TestCambiarAlumnoRecalculaLoQueNoHasTocado(t *testing.T) {
	f := nuevo(t)
	if err := f.Cambiar("publica_nombre", "mi-publica"); err != nil {
		t.Fatal(err)
	}
	if err := f.Cambiar("alumno", "samu"); err != nil {
		t.Fatal(err)
	}
	comprobar(t, f, "alumno", "samu", Tu)
	comprobar(t, f, "vpc_nombre", "VPC-samu", Patron)
	comprobar(t, f, "sg_nombre", "SG-VPC-samu", Receta)
	comprobar(t, f, "publica_nombre", "mi-publica", Tu)
}

func TestCambiarUnValorQueNoExiste(t *testing.T) {
	if err := nuevo(t).Cambiar("nada", "x"); err == nil || err.Error() != "la receta no tiene ningún valor «nada»" {
		t.Errorf("error = %v", err)
	}
}

func TestValidacionDeCadaTipo(t *testing.T) {
	casos := []struct{ valor, texto, error string }{
		{"vpc_cidr", "10.0.0.0/33", "vpc · cidr: «10.0.0.0/33» no es un cidr"},
		{"vpc_cidr", "10.0.0.5/16", "vpc · cidr: «10.0.0.5/16» no empieza la red; sería 10.0.0.0/16"},
		{"publica_cidr", "192.168.1.0/24", "pública · cidr: 192.168.1.0/24 no cabe en vpc · cidr (10.0.0.0/16)"},
		{"privada_cidr", "10.0.1.128/25", "privada · cidr: 10.0.1.128/25 pisa a pública · cidr (10.0.1.0/24)"},
		{"disco", "ocho", "disco: «ocho» no es un número"},
		{"nat", "quizá", "nat gateway: «quizá» no es sí ni no"},
		{"region_b", "marte-1", "región b: «marte-1» no es una región de aws"},
		{"origen", "un amigo", "origen: «un amigo» no es una de: todos, mi ip"},
		{"guardado", "mucho", "guardado: «mucho» no es un tamaño; escribe por ejemplo 500 GB o 5 TB"},
	}
	for _, c := range casos {
		f := nuevo(t)
		err := f.Cambiar(c.valor, c.texto)
		if err == nil || err.Error() != c.error {
			t.Errorf("%s = %q: error = %v, quiero %q", c.valor, c.texto, err, c.error)
		}
		if f.Valor(c.valor).Origen == Tu {
			t.Errorf("%s: un valor que no vale no se queda", c.valor)
		}
	}
}

func TestUnCambioQueRompeAOtroSeVeAlValidar(t *testing.T) {
	f := nuevo(t)
	if err := f.Cambiar("vpc_cidr", "172.16.0.0/16"); err != nil {
		t.Fatal(err)
	}
	errs := f.Validar()
	if len(errs) != 2 || !strings.Contains(errs[0].Error(), "pública · cidr: 10.0.1.0/24 no cabe en vpc · cidr (172.16.0.0/16)") {
		t.Errorf("errores = %v", errs)
	}
}

func TestTamañosYListas(t *testing.T) {
	f := nuevo(t)
	if err := f.Cambiar("guardado", "5 tb"); err != nil {
		t.Fatal(err)
	}
	comprobar(t, f, "guardado", "5 TB", Tu)
	if err := f.Cambiar("puertos", "22, 80 ,443"); err != nil {
		t.Fatal(err)
	}
	if l := f.Valor("puertos").Dato; !l.EsLista || strings.Join(l.Lista, "|") != "22|80|443" {
		t.Errorf("puertos = %+v", l)
	}
}

func TestCuandoEscondeYEnseña(t *testing.T) {
	f := nuevo(t)
	if f.Visible("nat_nombre") {
		t.Error("nat_nombre solo se ve con nat a sí")
	}
	f.Cambiar("nat", "sí")
	if !f.Visible("nat_nombre") {
		t.Error("con nat a sí se ve nat_nombre")
	}
}

func TestDetectadoNoSeRecalculaPeroTuGana(t *testing.T) {
	f := nuevo(t)
	f.Detectar("tipo", "t2.micro")
	comprobar(t, f, "tipo", "t2.micro", Detectado)
	f.Cambiar("alumno", "otro")
	comprobar(t, f, "tipo", "t2.micro", Detectado)
	f.Cambiar("tipo", "t3.small")
	comprobar(t, f, "tipo", "t3.small", Tu)
	f.Detectar("tipo", "t2.micro")
	comprobar(t, f, "tipo", "t3.small", Tu)
}

func TestCambiados(t *testing.T) {
	f := nuevo(t)
	f.ElegirVariante("lab-9-pasos")
	f.Cambiar("vpc_cidr", "10.1.0.0/16")
	f.Cambiar("publica_cidr", "10.1.1.0/24")
	f.Cambiar("privada_cidr", "10.1.2.0/24")
	got := f.ParaVariante()
	want := []string{"vpc_nombre=cloud-samu", "vpc_cidr=10.1.0.0/16", "publica_nombre=cloud-publica", "publica_cidr=10.1.1.0/24", "privada_cidr=10.1.2.0/24", "nat=sí"}
	var gotS []string
	for _, k := range got.Claves {
		gotS = append(gotS, k+"="+got.Mapa[k].Texto)
	}
	if strings.Join(gotS, ",") != strings.Join(want, ",") {
		t.Errorf("para variante = %v", gotS)
	}
	if n := f.CuantosCambiados(); n != 3 {
		t.Errorf("cambiados = %d", n)
	}
}

func TestUnSiNoQueNoSePreguntaNoActivaNada(t *testing.T) {
	r, err := archivo.LeerReceta([]byte(`receta: red
titulo: red
valores:
  privada: { titulo: privada, tipo: si_no, defecto: no }
  nat:     { titulo: nat, tipo: si_no, defecto: sí, cuando: privada }
pasos:
  - id: x
    orden: aws x
    deshace: "no"
`))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	if f.Si("nat") || f.Cumple("nat") || !f.Cumple("no nat") {
		t.Error("nat no se pregunta sin privada: no está a sí")
	}
	f.Cambiar("privada", "sí")
	if !f.Si("nat") || !f.CumpleTodo(archivo.Cuando{"privada", "nat"}) || f.CumpleTodo(archivo.Cuando{"privada", "no nat"}) {
		t.Error("con privada, nat está a sí")
	}
	if !f.CumpleTodo(nil) {
		t.Error("sin cuando, se cumple")
	}
}

func TestDosSiNoQueDependenElUnoDelOtroNoCuelgan(t *testing.T) {
	r, err := archivo.LeerReceta([]byte(`receta: red
titulo: red
valores:
  a: { titulo: a, tipo: si_no, defecto: sí, cuando: b }
  b: { titulo: b, tipo: si_no, defecto: sí, cuando: a }
pasos:
  - id: x
    orden: aws x
    deshace: "no"
`))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	if f.Si("a") || f.Visible("b") {
		t.Error("un cuando en bucle no se cumple")
	}
}

func TestLaRegionEnUnValorPorDefecto(t *testing.T) {
	r, err := archivo.LeerReceta([]byte(`receta: b
titulo: b
valores:
  bucket: { titulo: bucket, defecto: "proba-{cuenta}-{region}" }
pasos:
  - id: x
    orden: aws x {bucket}
    deshace: "no"
`))
	if err != nil {
		t.Fatal(err)
	}
	f, _ := Nuevo(&r.Cabecera, perfil(t), aws)
	comprobar(t, f, "bucket", "proba-<cuenta>-<region>", Receta)
	f.PonerContexto("471200008830", "us-west-2")
	comprobar(t, f, "bucket", "proba-471200008830-us-west-2", Receta)
}

// Samu, 2026-12-05: con «claves propias» a no, la máquina usa vockey aunque
// la variante dé nombres de clave. Un valor que no se pregunta vale su
// defecto, no lo que diga la variante.
func TestUnValorQueNoSePreguntaValeSuDefecto(t *testing.T) {
	r, err := archivo.LeerReceta([]byte(`receta: r
titulo: r
valores:
  propias: { titulo: claves propias, tipo: si_no, defecto: no }
  clave:   { titulo: clave, defecto: vockey, cuando: propias }
variantes:
  lab: { describe: lab, propias: sí, clave: clave-mia }
pasos:
  - id: a
    orden: aws ec2 run-instances --key-name {clave}
    deshace: "no"
`))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	f.ElegirVariante("lab")
	comprobar(t, f, "clave", "clave-mia", Variante)
	f.Cambiar("propias", "no")
	if got := f.Texto("clave"); got != "vockey" {
		t.Errorf("con propias a no, clave = %q", got)
	}
	if p := f.ParaVariante().Mapa["clave"]; p.Texto != "clave-mia" {
		t.Errorf("la variante guarda lo suyo: %q", p.Texto)
	}
	f.Cambiar("propias", "sí")
	comprobar(t, f, "clave", "clave-mia", Variante)
	// Uno que has escrito tú se queda aunque no se pregunte.
	f.Cambiar("clave", "otra")
	f.Cambiar("propias", "no")
	comprobar(t, f, "clave", "otra", Tu)
}

// AWS CLI no entiende «~»: una carpeta se escribe con él y llega entera.
func TestUnaCarpetaSeLeeConElHomeYTieneQueExistir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.MkdirAll(filepath.Join(home, "web", "img"), 0o755); err != nil {
		t.Fatal(err)
	}
	r, err := archivo.LeerReceta([]byte("receta: x\ntitulo: x\nvalores:\n  carpeta: { titulo: carpeta, tipo: carpeta, defecto: ~/web }\n"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Valor("carpeta").Texto(); got != filepath.Join(home, "web") {
		t.Errorf("defecto = %q", got)
	}
	if err := f.Cambiar("carpeta", "~/web/img"); err != nil {
		t.Fatal(err)
	}
	if got := f.Valor("carpeta").Texto(); got != filepath.Join(home, "web", "img") {
		t.Errorf("escrito = %q", got)
	}
	if err := f.Cambiar("carpeta", "~/no-esta"); err == nil || !strings.Contains(err.Error(), "no hay ninguna carpeta") {
		t.Errorf("una carpeta que no existe: %v", err)
	}
	if err := f.Cambiar("carpeta", filepath.Join(home, "web")); err != nil {
		t.Errorf("una ruta entera también vale: %v", err)
	}
}

// Una carpeta con «crea» es la que la receta pide llenar en un paso a mano:
// puede faltar, y el formulario no para por ello.
func TestUnaCarpetaConCreaPuedeNoExistirTodavia(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "un-fichero"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := archivo.LeerReceta([]byte("receta: x\ntitulo: x\nvalores:\n" +
		"  proyecto: { titulo: proyecto, tipo: carpeta, crea: sí, defecto: ~/taller }\n" +
		"  subir: { titulo: subir, tipo: si_no, defecto: no }\n" +
		"  web: { titulo: web, tipo: carpeta, crea: sí, defecto: ~/web, cuando: subir }\n"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := Nuevo(&r.Cabecera, perfil(t), aws)
	if err != nil {
		t.Fatal(err)
	}
	if errs := f.Validar(); len(errs) != 0 {
		t.Errorf("una carpeta con «crea» que falta no para el formulario: %v", errs)
	}
	// Solo las que se preguntan: «web» depende de un sí/no que está a no.
	if got := f.CarpetasPorCrear(); len(got) != 1 || got[0] != filepath.Join(home, "taller") {
		t.Errorf("por crear = %v", got)
	}
	if err := f.Cambiar("proyecto", "~/otra"); err != nil {
		t.Errorf("otra que tampoco existe: %v", err)
	}
	if err := f.Cambiar("proyecto", "~/un-fichero"); err == nil || !strings.Contains(err.Error(), "no es una carpeta") {
		t.Errorf("un fichero no es una carpeta: %v", err)
	}
}
