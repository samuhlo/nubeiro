package archivo

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const provMin = "proveedor: aws\nprograma: aws\n"

func TestCargarJuntaSerieYPropiasYLaPropiaGana(t *testing.T) {
	serie := fstest.MapFS{
		"aws/proveedor.yaml":           {Data: []byte(provMin)},
		"aws/recetas/red/receta.yaml":  {Data: []byte("receta: red\ntitulo: red de serie\n")},
		"aws/recetas/red/user-data.sh": {Data: []byte("echo hola\n")},
		"aws/recetas/web/receta.yaml":  {Data: []byte("receta: web\ntitulo: web\n")},
		"aws/piezas/vpc-crear.yaml":    {Data: []byte("pieza: vpc-crear\n")},
		"aws/recursos/vpc.yaml":        {Data: []byte("recurso: vpc\n")},
		"aws/listas/zonas.yaml":        {Data: []byte("lista: zonas\n")},
		"aws/tarifas/s3.yaml":          {Data: []byte("tarifa: s3\n")},
	}
	propias := fstest.MapFS{
		"perfil.yaml":                   {Data: []byte("alumno: x\n")},
		"aws/recetas/red/receta.yaml":   {Data: []byte("receta: red\ntitulo: red mía\n")},
		"aws/recetas/nueva/receta.yaml": {Data: []byte("receta: nueva\ntitulo: nueva\n")},
		"aws/recetas/rota/receta.yaml":  {Data: []byte("receta: rota\ntitlo: x\n")},
		"gcloud/recetas/x/receta.yaml":  {Data: []byte("receta: x\n")},
	}
	cat := Cargar(Fuente{Nombre: "serie", FS: serie}, Fuente{Nombre: "propia", FS: propias, Raiz: "~/.config/nubeiro"})

	nube := cat.Nubes["aws"]
	if nube == nil {
		t.Fatal("falta aws")
	}
	if len(cat.Nubes) != 1 {
		t.Errorf("gcloud no tiene proveedor.yaml en ninguna fuente y no es una nube: %v", cat.Nubes)
	}
	red := nube.Recetas["red"]
	if red.Valor.Titulo != "red mía" || red.Fuente != "propia" || red.Ruta != "~/.config/nubeiro/aws/recetas/red/receta.yaml" {
		t.Errorf("red = %+v", red)
	}
	if nube.Recetas["web"].Fuente != "serie" || nube.Recetas["nueva"].Valor.Titulo != "nueva" {
		t.Errorf("recetas = %v", nube.Recetas)
	}
	if _, ok := nube.Recetas["rota"]; ok {
		t.Error("una receta que no se lee no se ofrece")
	}
	if len(nube.Errores) != 1 || !strings.Contains(nube.Errores[0].Error(), "aws/recetas/rota/receta.yaml: línea 2: clave desconocida «titlo»") {
		t.Errorf("errores = %v", nube.Errores)
	}
	if _, ok := nube.Piezas["vpc-crear"]; !ok {
		t.Error("falta la pieza")
	}
	if _, ok := nube.Recursos["vpc"]; !ok {
		t.Error("falta el recurso")
	}
	if _, ok := nube.Listas["zonas"]; !ok {
		t.Error("falta la lista")
	}
	if _, ok := nube.Tarifas["s3"]; !ok {
		t.Error("falta la tarifa")
	}
	// El fichero de la receta propia se busca en su carpeta, no en la de serie.
	if _, err := nube.Recetas["red"].Fichero("user-data.sh"); err == nil {
		t.Error("la receta propia no tiene user-data.sh")
	}
	if datos, err := nube.Recetas["web"].Fichero("../red/user-data.sh"); err == nil {
		t.Errorf("no se sale de la carpeta de la receta: %q", datos)
	}
}

func TestUnaPropiaRotaTapaLaDeSerie(t *testing.T) {
	serie := fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte(provMin)},
		"aws/recetas/red/receta.yaml": {Data: []byte("receta: red\n")},
	}
	propias := fstest.MapFS{"aws/recetas/red/receta.yaml": {Data: []byte("receta: [\n")}}
	nube := Cargar(Fuente{Nombre: "serie", FS: serie}, Fuente{Nombre: "propia", FS: propias}).Nubes["aws"]
	if _, ok := nube.Recetas["red"]; ok {
		t.Error("si la copia propia está rota no se usa la de serie a escondidas")
	}
	if len(nube.Errores) != 1 {
		t.Errorf("errores = %v", nube.Errores)
	}
}

func TestReferencias(t *testing.T) {
	serie := fstest.MapFS{
		"aws/proveedor.yaml":        {Data: []byte(provMin)},
		"aws/piezas/nat-crear.yaml": {Data: []byte("pieza: nat-crear\n")},
		"aws/listas/zonas.yaml":     {Data: []byte("lista: zonas\n")},
		"aws/recursos/subred.yaml":  {Data: []byte("recurso: subred\n")},
		"aws/tarifas/s3.yaml":       {Data: []byte("tarifa: s3\n")},
	}
	nube := Cargar(Fuente{Nombre: "serie", FS: serie}).Nubes["aws"]
	if _, ok := nube.BuscarPieza("aws/piezas/nat-crear"); !ok {
		t.Error("aws/piezas/nat-crear")
	}
	if _, ok := nube.BuscarPieza("nat-crear"); !ok {
		t.Error("nat-crear")
	}
	if _, ok := nube.BuscarTarifa("aws/tarifas/s3"); !ok {
		t.Error("aws/tarifas/s3")
	}
	if !nube.HayOrigenDeOpciones("aws/zonas") || !nube.HayOrigenDeOpciones("subred") || nube.HayOrigenDeOpciones("nada") {
		t.Error("orígenes de opciones mal resueltos")
	}
}

func TestCopiarUnaRecetaConSusFicheros(t *testing.T) {
	serie := fstest.MapFS{
		"aws/proveedor.yaml":             {Data: []byte(provMin)},
		"aws/recetas/web/receta.yaml":    {Data: []byte("receta: web\n")},
		"aws/recetas/web/user-data.sh":   {Data: []byte("echo hola\n")},
		"aws/recetas/web/json/mrap.json": {Data: []byte("{}\n")},
	}
	e := Cargar(Fuente{Nombre: "serie", FS: serie}).Nubes["aws"].Recetas["web"]
	dst := t.TempDir() + "/web"
	if err := e.CopiarA(dst); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"receta.yaml", "user-data.sh", "json/mrap.json"} {
		if _, err := os.Stat(dst + "/" + f); err != nil {
			t.Errorf("falta %s: %v", f, err)
		}
	}
}

// Un borrador es una receta más, marcada; no tapa a una que ya está.
func TestLosBorradoresSeLeenConLasRecetas(t *testing.T) {
	receta := func(titulo string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("receta: x\ntitulo: " + titulo + "\npasos:\n  - id: a\n    orden: aws s3 ls\n")}
	}
	propia := fstest.MapFS{
		"aws/proveedor.yaml":                  &fstest.MapFile{Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/fijada/receta.yaml":      receta("fijada"),
		"aws/borradores/nueva/receta.yaml":    receta("nueva"),
		"aws/borradores/fijada/receta.yaml":   receta("la que no se usa"),
		"aws/borradores/nueva/enunciado.txt":  &fstest.MapFile{Data: []byte("una cosa\n")},
		"aws/borradores/sin-receta/notas.txt": &fstest.MapFile{Data: []byte("nada\n")},
	}
	n := Cargar(Fuente{Nombre: "propia", FS: propia, Raiz: "~/.config/nubeiro"}).Nubes["aws"]
	nueva, fijada := n.Recetas["nueva"], n.Recetas["fijada"]
	if !nueva.Borrador || nueva.Dir() != "aws/borradores/nueva" || fijada.Borrador || fijada.Valor.Titulo != "fijada" || len(n.Recetas) != 2 {
		t.Errorf("recetas: %+v", n.Recetas)
	}
	if e, err := nueva.Fichero("enunciado.txt"); err != nil || string(e) != "una cosa\n" {
		t.Errorf("los ficheros del borrador: %v %q", err, e)
	}
	if len(n.Errores) != 1 || !strings.Contains(n.Errores[0].Error(), "ya hay una receta «fijada»") {
		t.Errorf("errores: %v", n.Errores)
	}
}
