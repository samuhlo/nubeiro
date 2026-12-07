package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func existe(ruta string) bool {
	_, err := os.Stat(ruta)
	return err == nil
}

// Lo que se crea desde nubeiro nace borrador: está aparte, se usa como
// cualquier receta y, si convence, se fija con las demás.
func TestLoCreadoNaceBorradorYSeFija(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, recetaDelAgente)
	if codigo := p.correr("receta", "nueva", "mi-red", "--desde", "una", "vpc"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	borrador := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red")
	fijada := filepath.Join(p.rutas.Config, "aws", "recetas", "mi-red")
	if !existe(filepath.Join(borrador, "receta.yaml")) || existe(fijada) {
		t.Fatalf("la receta nueva no está en borradores:\n%s", p.sal)
	}
	for _, trozo := range []string{
		"[ok]   receta     ~/.config/nubeiro/aws/borradores/mi-red/receta.yaml\n",
		"es un borrador: si te convence, «nubeiro receta fijar mi-red»; si no, «nubeiro receta quitar mi-red»\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	lista := func() string {
		p.correr("recetas")
		for _, l := range strings.Split(p.sal.String(), "\n") {
			if strings.HasPrefix(l, "  mi-red ") {
				return l
			}
		}
		return ""
	}
	if l := lista(); !strings.HasSuffix(l, "[borrador]") {
		t.Errorf("en la lista: %q", l)
	}
	if p.correr("recetas", "--json"); !strings.Contains(p.sal.String(), `"borrador":true`) || strings.Count(p.sal.String(), `"borrador"`) != 1 {
		t.Errorf("recetas --json no marca el borrador, o marca más de uno")
	}
	if codigo := p.correr("receta", "mi-red", "--en-seco"); codigo != 0 {
		t.Errorf("un borrador se lanza como cualquier receta: código %d\n%s%s", codigo, p.sal, p.err)
	}

	if codigo := p.correr("receta", "fijar", "mi-red"); codigo != 0 {
		t.Fatalf("fijar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "nubeiro · receta fijar · mi-red\n[ok]   fijada   ~/.config/nubeiro/aws/recetas/mi-red · ya está con las demás\n" {
		t.Errorf("salida:\n%s", p.sal)
	}
	if existe(borrador) || !existe(filepath.Join(fijada, "receta.yaml")) || !existe(filepath.Join(fijada, "enunciado.txt")) {
		t.Error("fijar no la ha pasado, con sus ficheros, a recetas")
	}
	if l := lista(); !strings.HasSuffix(l, "[propia]") {
		t.Errorf("en la lista, fijada: %q", l)
	}
	for nombre, codigo := range map[string]string{"mi-red": "YA_FIJADA", "servidor-web": "DE_SERIE", "no-existe": "NO_EXISTE"} {
		if sale := p.correr("receta", "fijar", nombre); sale != 1 || !strings.Contains(p.err.String(), "[ERR] :: "+codigo) {
			t.Errorf("fijar %s: sale %d\n%s", nombre, sale, p.err)
		}
	}
}

func TestQuitarUnaRecetaPropia(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	dir := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red")
	p.responde("true "+filepath.Join(dir, "receta.yaml"), "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	escribirPropia(t, p, "aws/variantes/mi-red.yaml", "mia: { describe: la mía, vpc_cidr: 10.1.0.0/16 }\n")
	if codigo := p.correr("receta", "quitar", "mi-red"); codigo != 0 {
		t.Fatalf("quitar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "nubeiro · receta quitar · mi-red\n[ok]   quitada   ~/.config/nubeiro/aws/borradores/mi-red · con sus variantes guardadas\n" {
		t.Errorf("salida:\n%s", p.sal)
	}
	if existe(dir) || existe(filepath.Join(p.rutas.Config, "aws", "variantes", "mi-red.yaml")) {
		t.Error("quitar deja la carpeta o las variantes")
	}
	if sale := p.correr("receta", "quitar", "mi-red"); sale != 1 || !strings.Contains(p.err.String(), "[ERR] :: NO_EXISTE") {
		t.Errorf("quitar lo que no está: %d\n%s", sale, p.err)
	}
	// Una de serie no se quita.
	if sale := p.correr("receta", "quitar", "servidor-web"); sale != 1 || !strings.Contains(p.err.String(), "[ERR] :: DE_SERIE :: receta: servidor-web") {
		t.Errorf("quitar una de serie: %d\n%s", sale, p.err)
	}
	// La copia editada de una de serie sí: vuelve la de serie, con sus
	// variantes guardadas, que valen también para ella.
	copia := filepath.Join(p.rutas.Config, "aws", "recetas", "coste-s3")
	p.responde("true "+filepath.Join(copia, "receta.yaml"), "")
	p.correr("receta", "editar", "coste-s3")
	escribirPropia(t, p, "aws/variantes/coste-s3.yaml", "mia: { describe: la mía }\n")
	if codigo := p.correr("receta", "quitar", "coste-s3"); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   quitada   ~/.config/nubeiro/aws/recetas/coste-s3 · tu copia: vuelve la de serie\n") {
		t.Errorf("quitar la copia: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if e := p.catalogo().Nubes["aws"].Recetas["coste-s3"]; e.Fuente != "serie" || existe(copia) || !existe(filepath.Join(p.rutas.Config, "aws", "variantes", "coste-s3.yaml")) {
		t.Errorf("tras quitar la copia: fuente %s", e.Fuente)
	}
}

// Seguir y limpiar una ejecución necesitan su receta: mientras quede una
// sin limpiar, la receta no se quita.
func TestNoSeQuitaUnaRecetaConEjecucionesSinLimpiar(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	sale := p.correr("receta", "quitar", "red")
	if sale != 1 || !strings.Contains(p.err.String(), "[ERR] :: TIENE_EJECUCIONES :: receta: red") || !strings.Contains(p.err.String(), "nubeiro limpiar 0001") {
		t.Errorf("quitar con una ejecución sin limpiar: %d\n%s%s", sale, p.sal, p.err)
	}
	if !existe(filepath.Join(p.rutas.Config, "aws", "recetas", "red", "receta.yaml")) {
		t.Error("la receta se ha quitado")
	}
}

// La pantalla ve los borradores marcados, y quita y fija por el mismo camino
// que el modo plano.
func TestLaPantallaVeQuitaYFijaLosBorradores(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	p.responde("true "+filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml"), "")
	if codigo := p.correr("receta", "nueva", "mi-red"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	f := &fuente{a: p.app}
	fs, _ := f.Recetas()
	borradores, propias := 0, 0
	for _, x := range fs {
		if x.Borrador {
			borradores++
		}
		if x.Propia {
			propias++
		}
		if x.Nombre == "mi-red" && !(x.Borrador && x.Propia) {
			t.Errorf("mi-red no sale como borrador propio: %+v", x)
		}
	}
	if borradores != 1 || propias != 1 {
		t.Fatalf("%d borradores y %d propias entre %d recetas", borradores, propias, len(fs))
	}
	if aviso, err := f.FijarReceta("mi-red"); err != nil || aviso != "«mi-red» fijada: ya está con las demás" {
		t.Errorf("fijar: %q %v", aviso, err)
	}
	if _, err := f.FijarReceta("mi-red"); err == nil || err.Error() != "ya está fijada, con las demás" {
		t.Errorf("fijar otra vez: %v", err)
	}
	if aviso, err := f.QuitarReceta("mi-red"); err != nil || aviso != "«mi-red» quitada" {
		t.Errorf("quitar: %q %v", aviso, err)
	}
	if _, err := f.QuitarReceta("servidor-web"); err == nil || err.Error() != "es de serie: solo se quitan las tuyas" {
		t.Errorf("quitar una de serie: %v", err)
	}
}

// Editar un borrador lo abre donde está: no lo copia ni lo fija.
func TestEditarUnBorradorNoLoFija(t *testing.T) {
	p := nuevaPrueba(t)
	p.editor = "true"
	borrador := filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")
	p.responde("true "+borrador, "")
	p.correr("receta", "nueva", "mi-red")
	if codigo := p.correr("receta", "editar", "mi-red"); codigo != 0 || strings.Contains(p.sal.String(), "copia propia") {
		t.Fatalf("editar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !existe(borrador) || existe(filepath.Join(p.rutas.Config, "aws", "recetas", "mi-red")) {
		t.Error("editar ha movido el borrador")
	}
}

// Un borrador que no se lee, o que no se usa porque ya hay una receta con su
// nombre, no está en el catálogo pero ocupa su carpeta: también se quita.
func TestQuitarUnBorradorQueNoSeUsa(t *testing.T) {
	p := nuevaPrueba(t)
	escribirPropia(t, p, "aws/borradores/rota/receta.yaml", "receta: rota\npasos: [\n")
	escribirPropia(t, p, "aws/borradores/servidor-web/receta.yaml", "receta: servidor-web\ntitulo: otra\npasos:\n  - id: a\n    orden: aws s3 ls\n")
	for _, nombre := range []string{"rota", "servidor-web"} {
		if codigo := p.correr("receta", "quitar", nombre); codigo != 0 || !strings.Contains(p.sal.String(), "[ok]   quitada   ~/.config/nubeiro/aws/borradores/"+nombre+" · no se usaba\n") {
			t.Errorf("quitar %s: código %d\n%s%s", nombre, codigo, p.sal, p.err)
		}
		if existe(filepath.Join(p.rutas.Config, "aws", "borradores", nombre)) {
			t.Errorf("la carpeta de %s sigue ahí", nombre)
		}
	}
	// La de serie sigue en su sitio, y ya sin nada tuyo no se quita.
	if e := p.catalogo().Nubes["aws"].Recetas["servidor-web"]; e.Fuente != "serie" {
		t.Errorf("servidor-web: %s", e.Fuente)
	}
	if sale := p.correr("receta", "quitar", "servidor-web"); sale != 1 || !strings.Contains(p.err.String(), "[ERR] :: DE_SERIE") {
		t.Errorf("quitar la de serie: %d\n%s", sale, p.err)
	}
	// Un nombre que no es de receta no llega a ser una ruta.
	fuera := filepath.Join(p.rutas.Config, "aws", "piezas")
	os.MkdirAll(fuera, 0o700)
	if sale := p.correr("receta", "quitar", "../piezas"); sale != 1 || !existe(fuera) {
		t.Errorf("quitar ../piezas: %d\n%s", sale, p.err)
	}
}

// La pantalla pide una receta a la ia por el mismo camino que el modo plano:
// queda de borrador y dice cómo quedó. El texto puede ser la ruta de un
// fichero con el enunciado.
func TestLaPantallaPideUnaRecetaALaIA(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	conAgente(t, p)
	p.responde(lineaAgente, recetaDelAgente)
	f := &fuente{a: p.app}
	enunciado := filepath.Join(p.home, "practica.txt")
	if err := os.WriteFile(enunciado, []byte("Práctica 7: una vpc con su nombre\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r, err := f.RecetaConIA(context.Background(), "mi-red", "~/practica.txt")
	if err != nil || r.Rota || !strings.HasPrefix(r.Aviso, "«mi-red» escrita · sin errores · ") {
		t.Fatalf("receta con ia: %+v %v", r, err)
	}
	if !strings.Contains(p.doble.Entradas[lineaAgente], "Práctica 7: una vpc con su nombre") {
		t.Error("al agente no le llega lo que dice el fichero")
	}
	if !existe(filepath.Join(p.rutas.Config, "aws", "borradores", "mi-red", "receta.yaml")) {
		t.Error("no queda de borrador")
	}
	// Nada se escribe en la salida: lo cuenta la pantalla.
	if p.sal.String()+p.err.String() != "" {
		t.Errorf("salida: %q %q", p.sal, p.err)
	}
	if _, err := f.RecetaConIA(context.Background(), "mi-red", "otra cosa"); err == nil || !strings.Contains(err.Error(), "ya hay una receta «mi-red»") {
		t.Errorf("no pisa la que ya está: %v", err)
	}

	// Lo que no se lee como receta se dice, y se puede quitar.
	p.responde(lineaAgente, "no sé hacer eso: [")
	r, err = f.RecetaConIA(context.Background(), "rota", "algo raro")
	if err != nil || !r.Rota || !strings.HasPrefix(r.Aviso, "«rota» no se lee: ") {
		t.Fatalf("rota: %+v %v", r, err)
	}
	if aviso, err := f.QuitarReceta("rota"); err != nil || aviso != "«rota» quitada · no se usaba" {
		t.Errorf("quitar la rota: %q %v", aviso, err)
	}

	// Si se deja de esperar, no queda nada escrito.
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if _, err := f.RecetaConIA(ctx, "otra", "una vpc"); err == nil || err.Error() != "se dejó de esperar a la ia" {
		t.Errorf("cancelada: %v", err)
	}
	if existe(filepath.Join(p.rutas.Config, "aws", "borradores", "otra")) {
		t.Error("una petición cancelada deja su carpeta")
	}
}
