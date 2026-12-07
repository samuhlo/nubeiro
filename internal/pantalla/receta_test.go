package pantalla

import (
	"context"
	"errors"
	"github.com/charmbracelet/x/ansi"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/documento"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/valores"
)

const recetaYAML = `receta: red
titulo: red pública y privada
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: "VPC-{perfil.alumno}", explica: "El nombre de la VPC; sale en la etiqueta Name." }
  vpc_cidr:   { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  nat:        { titulo: nat gateway, tipo: si_no, defecto: no }
  tipo:       { titulo: tipo, tipo: eleccion, de: [t3.micro, t3.small], defecto: t3.micro }
  disco:      { titulo: disco, tipo: numero, defecto: 8, avanzado: sí }
variantes:
  lab-9-pasos:
    describe: el lab de MP5163
    vpc_nombre: cloud-samu
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada dentro de AWS.
    orden: aws ec2 create-vpc
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances
`

type recetaFalsa struct {
	form       *valores.Formulario
	variants   archivo.Ordenado[archivo.Variante]
	real       bool
	falla      bool // la primera vez, la máquina falla con un arreglo
	aMano      bool // la primera vez, la máquina es un paso a mano
	vueltas    int
	guardada   string
	comprobada *ejecucion.Ejecucion
}

func nuevaRecetaFalsa(t *testing.T) *recetaFalsa {
	r, err := archivo.LeerReceta([]byte(recetaYAML))
	if err != nil {
		t.Fatal(err)
	}
	p, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	f, err := valores.Nuevo(&r.Cabecera, p, archivo.Proveedor{Proveedor: "aws"})
	if err != nil {
		t.Fatal(err)
	}
	return &recetaFalsa{form: f, variants: r.Variantes}
}

func (r *recetaFalsa) Nombre() string                                { return "red" }
func (r *recetaFalsa) Titulo() string                                { return "red pública y privada" }
func (r *recetaFalsa) Linea() (string, bool)                         { return "academy · us-east-1 · 4712…8830", r.real }
func (r *recetaFalsa) Form() *valores.Formulario                     { return r.form }
func (r *recetaFalsa) Variantes() archivo.Ordenado[archivo.Variante] { return r.variants }
func (r *recetaFalsa) GuardarVariante(n string) error                { r.guardada = n; return nil }
func (r *recetaFalsa) Enlace(*ejecucion.Ejecucion, string) string    { return "https://consola/vpc" }
func (r *recetaFalsa) Destino() Destino {
	return Destino{Contexto: "academy", Cuenta: "4712…8830", Real: r.real, Regiones: []string{"us-east-1"}}
}
func (r *recetaFalsa) Plan() ([]ejecucion.PasoPlan, error) {
	return []ejecucion.PasoPlan{
		{Numero: 1, ID: "vpc", Titulo: "vpc", Hace: true, Region: "us-east-1", Explica: "Una VPC es tu red privada dentro de AWS.",
			Ordenes: []string{"aws ec2 create-vpc --cidr-block " + r.form.Texto("vpc_cidr")}},
		{Numero: 2, ID: "maquina", Titulo: "máquina", Hace: true, Region: "us-east-1", Ordenes: []string{"aws ec2 run-instances --instance-type " + r.form.Texto("tipo")}},
	}, nil
}
func (r *recetaFalsa) Nueva() (*ejecucion.Ejecucion, error) {
	dir, _ := os.MkdirTemp("", "nubeiro-pantalla-")
	return ejecucion.NuevaEn(dir, "0007", []*ejecucion.Paso{{ID: "vpc", Titulo: "vpc", Estado: ejecucion.Pendiente}, {ID: "maquina", Titulo: "máquina", Estado: ejecucion.Pendiente}}), nil
}
func (r *recetaFalsa) Ejecutar(_ context.Context, ej *ejecucion.Ejecucion, avisar func(ejecucion.Evento), _ func() bool) error {
	r.vueltas++
	for _, p := range ej.Pasos {
		if p.Estado.Terminado() {
			continue
		}
		avisar(ejecucion.Evento{Tipo: ejecucion.Empieza, Paso: p.ID, Titulo: p.Titulo})
		avisar(ejecucion.Evento{Tipo: ejecucion.OrdenTipo, Paso: p.ID, Orden: "aws ec2 " + p.ID})
		if p.ID == "maquina" && r.aMano && r.vueltas == 1 {
			p.Estado = ejecucion.AMano
			avisar(ejecucion.Evento{Tipo: ejecucion.AManoTipo, Paso: p.ID, Texto: "entra en la máquina y monta el disco en /datos"})
			return &ejecucion.Parada{Paso: p.ID, Titulo: p.Titulo, Manual: "entra en la máquina y monta el disco en /datos"}
		}
		if p.ID == "maquina" && r.falla && r.vueltas == 1 {
			e := &ejecucion.ErrorTramo{Codigo: "UnauthorizedOperation", Claro: "este lab no deja usar t3.large", Orden: "aws ec2 run-instances --instance-type t3.large",
				Arreglo: &archivo.Arreglo{Cambia: "tipo", Dice: "este lab no deja usar ese tipo"}}
			p.Estado = ejecucion.Fallado
			avisar(ejecucion.Evento{Tipo: ejecucion.FallaTipo, Paso: p.ID, Texto: e.Claro})
			return &ejecucion.ErrorPaso{Paso: p.ID, Fallo: e}
		}
		p.Estado = ejecucion.Hecho
		p.Tramos = []*ejecucion.Tramo{{Estado: ejecucion.Hecho, Ordenes: []string{"aws ec2 " + p.ID}, Resumen: map[string]string{"vpc": "vpc-0a1b2c3d", "maquina": "i-0ab1cd2ef"}[p.ID]}}
		avisar(ejecucion.Evento{Tipo: ejecucion.HechoTipo, Paso: p.ID, Texto: p.Tramos[0].Resumen})
	}
	return nil
}
func (r *recetaFalsa) Limpiar(context.Context, *ejecucion.Ejecucion, string, func(ejecucion.Evento)) error {
	return errors.New("no")
}

// conReceta es una falsa que también da recetas.
type conReceta struct {
	falsa
	r *recetaFalsa
}

func (f *conReceta) Recetas() ([]FilaReceta, error) {
	return []FilaReceta{
		{Nombre: "red", Titulo: "red pública y privada", Grupo: "redes", Resumen: "vpc, subredes, igw, máquinas", Origen: "MP5163", Variantes: 2,
			OrigenEntero: "MP5163 · laboratorio VPC en 9 pasos", Servicios: []string{"VPC", "EC2"}, Pasos: 9, NombresVariantes: []string{"lab-9-pasos", "practica-2-5"},
			Describe: "Una VPC con una subred que sale a internet y otra que no, y una máquina en cada una.",
			Esquema:  "internet ── igw ── pública ── privada\n                   ec2        ec2\n"},
		{Nombre: "peering", Titulo: "peering entre dos vpc", Grupo: "redes", Resumen: "conexión, rutas, reglas", Origen: "MP5163", Servicios: []string{"VPC", "EC2"}},
		{Nombre: "web", Titulo: "servidor web", Grupo: "cómputo", Resumen: "ec2, disco, ami, copia", Origen: "MP5161", Servicios: []string{"EC2"}},
		{Nombre: "mia", Titulo: "una mía", Grupo: "varios"},
	}, nil
}
func (f *conReceta) Servicios() []Servicio         { return serviciosDePrueba() }
func (f *conReceta) Receta(string) (Receta, error) { return f.r, nil }

// correrTodo procesa mensajes hasta que no quedan (incluidos los del canal
// de la ejecución); los ticks del giro se ignoran.
func correrTodo(a *App, cmd tea.Cmd) {
	pend := []tea.Cmd{cmd}
	for i := 0; len(pend) > 0 && i < 200; i++ {
		c := pend[0]
		pend = pend[1:]
		if c == nil {
			continue
		}
		msg := c()
		switch m := msg.(type) {
		case nil, giroMsg, tea.QuitMsg:
			continue
		case tea.BatchMsg:
			for _, x := range m {
				pend = append(pend, x)
			}
			continue
		}
		if _, esTick := msg.(interface{ esTick() }); esTick {
			continue
		}
		_, sig := a.Update(msg)
		pend = append(pend, sig)
	}
}

func teclaTodo(a *App, t string) {
	k := teclaDe(t)
	_, cmd := a.Update(k)
	correrTodo(a, cmd)
}

func TestRecetasUnaVez(t *testing.T) {
	var b strings.Builder
	if err := UnaVez(&b, &conReceta{}, "recetas", 90, false); err != nil {
		t.Fatal(err)
	}
	want := `  nubeiro   recetas         academy · us-east-1 · 4712…8830 · 3 h 12 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 002  RECETAS · por tema

    redes                  │  RED PÚBLICA Y PRIVADA                              VPC · EC2
  ▸ red pública y privada  │  MP5163 · laboratorio VPC en 9 pasos
    peering entre dos vpc  │
    cómputo                │  internet ── igw ── pública ── privada
    servidor web           │                     ec2        ec2
    varios                 │
    una mía                │  una vpc con una subred que sale a internet y otra que no, y
                           │  una máquina en cada una.
                           │
                           │  pasos      9
                           │  variantes  lab-9-pasos, practica-2-5
                           │
                           │  sin pantalla
                           │  nubeiro receta red

  enter abrir · l leer · e editar · n nueva · m agrupar · f buscar · esc inicio · q salir

[terminal] vista única · sin TTY
`
	if b.String() != want {
		t.Errorf("recetas:\n%s\nquiero:\n%s", b.String(), want)
	}
}

// «m» recorre las maneras de agrupar y el cursor sigue en la misma receta; la
// elegida se recuerda al volver a la vista.
func TestRecetasPorModuloYPorServicio(t *testing.T) {
	a := abrir(t, &conReceta{}, "recetas")
	a.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	teclaTodo(a, "j")
	teclaTodo(a, "j") // servidor web
	teclaTodo(a, "m")
	p := pantalla(a)
	for _, trozo := range []string{
		"// 002  RECETAS · por módulo",
		"    MP5161 ", "  ▸ servidor web ",
		"    MP5163 ", "    red pública y privada ", "    peering entre dos vpc ",
		"    sin módulo ", "    una mía ",
		"│  SERVIDOR WEB",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("por módulo: falta %q en:\n%s", trozo, p)
		}
	}
	if strings.Index(p, "    MP5161 ") > strings.Index(p, "    MP5163 ") || strings.Index(p, "    sin módulo ") < strings.Index(p, "    MP5163 ") {
		t.Errorf("los módulos no van en orden, con «sin módulo» al final:\n%s", p)
	}
	teclaTodo(a, "m")
	p = pantalla(a)
	for _, trozo := range []string{
		"// 002  RECETAS · por servicio",
		"    VPC ", "    EC2 ", "  ▸ servidor web ", "    sin servicio ", "    una mía ",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("por servicio: falta %q en:\n%s", trozo, p)
		}
	}
	// Una receta de dos servicios sale en los dos.
	if n := strings.Count(p, "red pública y privada "); n != 2 {
		t.Errorf("«red pública y privada» sale %d veces por servicio:\n%s", n, p)
	}
	// Al volver a la vista sigue por servicio.
	teclaTodo(a, "esc")
	teclaTodo(a, "r")
	if !strings.Contains(pantalla(a), "// 002  RECETAS · por servicio") {
		t.Errorf("no recuerda la agrupación:\n%s", pantalla(a))
	}
	teclaTodo(a, "m")
	if !strings.Contains(pantalla(a), "// 002  RECETAS · por tema") {
		t.Errorf("m no vuelve a por tema:\n%s", pantalla(a))
	}
	// La preferencia dice cómo se abre.
	b := abrir(t, &conReceta{falsa: falsa{por: "módulo"}}, "recetas")
	if !strings.Contains(pantalla(b), "// 002  RECETAS · por módulo") {
		t.Errorf("no abre como dice la preferencia:\n%s", pantalla(b))
	}
}

// palabrasDeFuera es una fuente que sabe cómo llama la consola a las cosas.
type palabrasDeFuera struct{ conReceta }

func (f *palabrasDeFuera) Coincide(texto, buscado string) bool {
	return archivo.Proveedor{Palabras: map[string]string{"server": "servidor"}}.Coincide(texto, buscado)
}

func TestBuscarSinTildesYConLasPalabrasDeLaConsola(t *testing.T) {
	a := abrir(t, &palabrasDeFuera{}, "recetas")
	for _, l := range []string{"f", "s", "e", "r", "v", "e", "r", "enter"} {
		teclaTodo(a, l)
	}
	if p := pantalla(a); !strings.Contains(p, "servidor web") || strings.Contains(p, "peering") {
		t.Errorf("«server» encuentra «servidor web»:\n%s", p)
	}
	b := abrir(t, &conReceta{}, "recetas")
	for _, l := range []string{"f", "P", "Ú", "B", "L", "I", "C", "A", "enter"} {
		teclaTodo(b, l)
	}
	if p := pantalla(b); !strings.Contains(p, "red pública y privada") || strings.Contains(p, "servidor web") {
		t.Errorf("sin mirar tildes ni mayúsculas:\n%s", p)
	}
}

func TestBuscarReceta(t *testing.T) {
	a := abrir(t, &conReceta{}, "recetas")
	for _, l := range []string{"f", "w", "e", "b", "enter"} {
		teclaTodo(a, l)
	}
	p := pantalla(a)
	if strings.Contains(p, "peering") || !strings.Contains(p, "▸ servidor web") {
		t.Errorf("búsqueda:\n%s", p)
	}
}

func TestValoresVarianteYCambios(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	p := pantalla(a)
	for _, trozo := range []string{
		"  nubeiro   receta          academy · us-east-1 · 4712…8830",
		"  // 003  RECETA · red pública y privada",
		"  ▸ variante       ninguna        [receta]",
		"    vpc · nombre   VPC-samuel_l   [perfil]",
		"    nat gateway    no             [receta]",
		"5 valores · 0 cambiados",
		"enter cambiar · a avanzado · g guardar variante · ? explica · x seguir · esc volver",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	if strings.Contains(p, "disco") {
		t.Error("lo avanzado no sale sin a")
	}
	teclaTodo(a, "enter")
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "variante       lab-9-pasos · el lab de MP5163") || !strings.Contains(pantalla(a), "cloud-samu") {
		t.Errorf("variante elegida:\n%s", pantalla(a))
	}
	teclaTodo(a, "j")
	teclaTodo(a, "j")
	teclaTodo(a, "enter")
	for _, l := range []string{"backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "backspace", "1", "0", ".", "9", ".", "0", ".", "0", "/", "1", "6", "enter"} {
		teclaTodo(a, l)
	}
	if r.form.Texto("vpc_cidr") != "10.9.0.0/16" || !strings.Contains(pantalla(a), "1 cambiados") {
		t.Errorf("cidr = %q\n%s", r.form.Texto("vpc_cidr"), pantalla(a))
	}
	teclaTodo(a, "j")
	teclaTodo(a, "enter")
	if !r.form.Si("nat") {
		t.Error("enter sobre un sí/no lo cambia")
	}
	teclaTodo(a, "a")
	if !strings.Contains(pantalla(a), "disco") {
		t.Error("a enseña lo avanzado")
	}
	teclaTodo(a, "g")
	for _, l := range []string{"m", "i", "a", "enter"} {
		teclaTodo(a, l)
	}
	if r.guardada != "mia" || !strings.Contains(pantalla(a), "variante «mia» guardada") {
		t.Errorf("guardada %q\n%s", r.guardada, pantalla(a))
	}
}

func TestDeLosValoresALoHecho(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	p := pantalla(a)
	for _, trozo := range []string{"// 004  VA A CREAR · en academy · cuenta 4712…8830", "  ▸  1  vpc", "     2  máquina", "2 pasos", "x crear · v ver órdenes · ? explica · s exportar guion · esc cambiar valores"} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "?")
	teclaTodo(a, "v")
	p = pantalla(a)
	if !strings.Contains(p, "       una vpc es tu red privada dentro de aws.") || !strings.Contains(p, "       $ aws ec2 create-vpc --cidr-block 10.0.0.0/16") {
		t.Errorf("? y v:\n%s", p)
	}
	teclaTodo(a, "x")
	p = pantalla(a)
	for _, trozo := range []string{"// 006  HECHO · 2 de 2", "para las capturas", "  ▸ vpc       vpc-0a1b2c3d   ↗", "    máquina   i-0ab1cd2ef    ↗"} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
}

func TestUnFalloProponeElArregloYSigue(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	r.falla = true
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	teclaTodo(a, "x")
	p := pantalla(a)
	for _, trozo := range []string{
		"// 005  EJECUTANDO · red pública y privada · ejecución 0007",
		"  ✓ vpc       vpc-0a1b2c3d",
		"  ✗ máquina   este lab no deja usar t3.large",
		"  ✗ máquina   este lab no deja usar t3.large\n    UnauthorizedOperation · aws ec2 run-instances",
		"lo creado se queda como está · ejecución 0007 guardada",
		"  ▸ cambiar tipo y reintentar         t",
		"    reintentar igual                  r",
		"    deshacer lo creado                d",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "cambiar tipo") {
		t.Fatalf("corregir:\n%s", pantalla(a))
	}
	for i := 0; i < 8; i++ {
		teclaTodo(a, "backspace")
	}
	for _, l := range []string{"t", "3", ".", "s", "m", "a", "l", "l", "enter"} {
		teclaTodo(a, l)
	}
	if r.form.Texto("tipo") != "t3.small" || !strings.Contains(pantalla(a), "// 006  HECHO · 2 de 2") {
		t.Errorf("tipo %q\n%s", r.form.Texto("tipo"), pantalla(a))
	}
}

func TestUnPasoAManoParaLoDiceYSigue(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	r.aMano = true
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	teclaTodo(a, "x")
	p := pantalla(a)
	for _, trozo := range []string{
		"  ✓ vpc       vpc-0a1b2c3d",
		"  · máquina   a mano",
		"  a mano · máquina\n    entra en la máquina y monta el disco en /datos",
		"ejecución 0007 guardada · x hecho, sigue · d deshacer · q salir",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	if strings.Contains(p, "✗") {
		t.Errorf("un paso a mano no es un fallo:\n%s", p)
	}
	teclaTodo(a, "x")
	if !strings.Contains(pantalla(a), "// 006  HECHO · 2 de 2") {
		t.Errorf("tras seguir:\n%s", pantalla(a))
	}
}

func TestCrearEnUnaCuentaRealPideElNombre(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	r.real = true
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	teclaTodo(a, "x")
	if !strings.Contains(pantalla(a), "academy es una cuenta real · escribe academy para crear:") {
		t.Fatalf("pantalla:\n%s", pantalla(a))
	}
	for _, l := range []string{"a", "c", "a", "enter"} {
		teclaTodo(a, l)
	}
	if r.vueltas != 0 || !strings.Contains(pantalla(a), "no se ha escrito «academy»; no se crea nada") {
		t.Errorf("con otro nombre no se crea: vueltas %d\n%s", r.vueltas, pantalla(a))
	}
	teclaTodo(a, "x")
	for _, l := range []string{"a", "c", "a", "d", "e", "m", "y", "enter"} {
		teclaTodo(a, l)
	}
	if r.vueltas != 1 {
		t.Errorf("con el nombre sí: vueltas %d", r.vueltas)
	}
}

// siempre es una fuente con «ver_ordenes: siempre».
type siempre struct{ conReceta }

func (f *siempre) VerSiempre() bool { return true }

func TestVerSiemprePorPreferencia(t *testing.T) {
	a := abrir(t, &siempre{}, "contexto")
	if !strings.Contains(pantalla(a), "      $ aws sts get-caller-identity --profile academy") {
		t.Errorf("con ver_ordenes: siempre salen sin pulsar v:\n%s", pantalla(a))
	}
	tecla(a, "V")
	if strings.Contains(pantalla(a), "$ aws sts") {
		t.Error("V las esconde")
	}
	r := nuevaRecetaFalsa(t)
	a = abrir(t, &siempre{conReceta{r: r}}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	if !strings.Contains(pantalla(a), "$ aws ec2 create-vpc --cidr-block 10.0.0.0/16") {
		t.Errorf("plan con órdenes:\n%s", pantalla(a))
	}
}

func TestExplicaEnLosValoresYOrdenesEnLoHecho(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "enter")
	teclaTodo(a, "j")
	teclaTodo(a, "?")
	if !strings.Contains(pantalla(a), "       el nombre de la vpc; sale en la etiqueta name.") {
		t.Errorf("? en un valor:\n%s", pantalla(a))
	}
	teclaTodo(a, "x")
	teclaTodo(a, "x")
	teclaTodo(a, "v")
	if !strings.Contains(pantalla(a), "  ▸ vpc       vpc-0a1b2c3d   ↗\n      $ aws ec2 vpc") {
		t.Errorf("v en lo hecho:\n%s", pantalla(a))
	}
	teclaTodo(a, "V")
	if !strings.Contains(pantalla(a), "      $ aws ec2 maquina") {
		t.Errorf("V en lo hecho:\n%s", pantalla(a))
	}
}

// conEjecuciones da dos ejecuciones: una hecha y una a medias.
type conEjecuciones struct {
	conReceta
	ejs     []*ejecucion.Ejecucion
	limpiar []string
}

func (f *conEjecuciones) Ejecuciones() ([]*ejecucion.Ejecucion, error) { return f.ejs, nil }
func (f *conEjecuciones) RecetaDe(*ejecucion.Ejecucion) (Receta, error) {
	return &recetaLimpia{recetaFalsa: f.r, f: f}, nil
}

type recetaLimpia struct {
	*recetaFalsa
	f *conEjecuciones
}

func (r *recetaLimpia) Limpiar(_ context.Context, ej *ejecucion.Ejecucion, conf string, avisar func(ejecucion.Evento)) error {
	r.f.limpiar = append(r.f.limpiar, conf)
	for _, d := range ej.Deshacer() {
		avisar(ejecucion.Evento{Tipo: ejecucion.Borrando, Titulo: d.Titulo, Orden: d.Ordenes[0]})
		avisar(ejecucion.Evento{Tipo: ejecucion.Borrado, Titulo: d.Titulo})
	}
	avisar(ejecucion.Evento{Tipo: ejecucion.Borrado, Titulo: "~/.ssh/clave.pem"})
	return nil
}

// conEncargo es una fuente con un encargo abierto.
type conEncargo struct{ conEjecuciones }

func (f *conEncargo) EncargoAbierto() string { return "a1" }

func TestElEncargoAbiertoSeVeYFiltraLasEjecuciones(t *testing.T) {
	ejs := ejecucionesDePrueba(t)
	ejs[0].Encargo = "a1"
	f := &conEncargo{conEjecuciones{conReceta: conReceta{r: nuevaRecetaFalsa(t)}, ejs: ejs}}
	a := abrir(t, f, "ejecuciones")
	p := pantalla(a)
	for _, trozo := range []string{
		" · encargo a1\n", // al final de la línea de contexto de cualquier vista
		"encargo    a1",   // en la ficha de la ejecución señalada
		"e solo el encargo",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	if !strings.Contains(p, "0006  servidor web") {
		t.Fatalf("antes de filtrar salen todas:\n%s", p)
	}
	teclaTodo(a, "e")
	p = pantalla(a)
	if strings.Contains(p, "0006  servidor web") || !strings.Contains(p, "0007  red pública y privada") || !strings.Contains(p, "// 010  EJECUCIONES · encargo a1") {
		t.Errorf("solo las del encargo:\n%s", p)
	}
	teclaTodo(a, "e")
	if !strings.Contains(pantalla(a), "0006  servidor web") {
		t.Errorf("e otra vez las enseña todas:\n%s", pantalla(a))
	}
}

// Sin encargo abierto, ni se nombra ni se ofrece.
func TestSinEncargoNoSeOfrece(t *testing.T) {
	f := &conEjecuciones{conReceta: conReceta{r: nuevaRecetaFalsa(t)}, ejs: ejecucionesDePrueba(t)}
	a := abrir(t, f, "ejecuciones")
	if p := pantalla(a); strings.Contains(p, "encargo") {
		t.Errorf("sin encargo:\n%s", p)
	}
}

func ejecucionesDePrueba(t *testing.T) []*ejecucion.Ejecucion {
	ahora := time.Now()
	hecha := ejecucion.NuevaEn(t.TempDir(), "0007", []*ejecucion.Paso{
		{ID: "vpc", Titulo: "vpc", Estado: ejecucion.Hecho, Tramos: []*ejecucion.Tramo{{Estado: ejecucion.Hecho, Resumen: "vpc-0a1b2c3d",
			Deshacer: []ejecucion.Deshacer{{Titulo: "vpc", Ordenes: []string{"aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"}}}}}},
		{ID: "maquina", Titulo: "máquina", Estado: ejecucion.Hecho, Tramos: []*ejecucion.Tramo{{Estado: ejecucion.Hecho, Resumen: "i-0ab1cd2ef",
			Deshacer: []ejecucion.Deshacer{{Titulo: "máquina", Ordenes: []string{"aws ec2 terminate-instances --instance-ids i-0ab1cd2ef", "aws ec2 wait instance-terminated --instance-ids i-0ab1cd2ef"}}}}}},
	})
	hecha.Titulo, hecha.Estado, hecha.Contexto, hecha.Inicio = "red pública y privada", ejecucion.Hecha, "academy", ahora
	medias := ejecucion.NuevaEn(t.TempDir(), "0006", []*ejecucion.Paso{
		{ID: "vpc", Titulo: "vpc", Estado: ejecucion.Hecho},
		{ID: "maquina", Titulo: "máquina", Estado: ejecucion.Fallado, Tramos: []*ejecucion.Tramo{{Estado: ejecucion.Fallado, Error: &ejecucion.ErrorTramo{Claro: "este lab no deja usar t3.large"}}}},
	})
	medias.Titulo, medias.Estado, medias.Contexto, medias.Inicio = "servidor web", ejecucion.AMedias, "academy", ahora.Add(-48*time.Hour)
	return []*ejecucion.Ejecucion{hecha, medias}
}

func TestEjecucionesUnaVez(t *testing.T) {
	ejs := ejecucionesDePrueba(t)
	var b strings.Builder
	if err := UnaVez(&b, &conEjecuciones{ejs: ejs}, "ejecuciones", 100, false); err != nil {
		t.Fatal(err)
	}
	hoy := ejecucion.Cuando(ejs[0].Inicio, time.Now())
	for _, trozo := range []string{
		"  // 010  EJECUCIONES\n",
		// la lista: número, receta y cuándo; lo demás, en la ficha
		"  ▸ 0007  red pública y privada  │",
		"    0006  servidor web           │",
		"│  RED PÚBLICA Y PRIVADA\n",
		"│  ejecución  0007 · " + hoy + "\n",
		"│  estado     hecha · 2 de 2\n",
		"│  dónde      academy",
		"│  lo que hizo\n",
		"│  ✓ vpc · vpc-0a1b2c3d\n",
		"enter ver · s seguir · b comprobar · o órdenes · L limpiar · esc inicio · q salir",
	} {
		if !strings.Contains(b.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, b.String())
		}
	}
}

func TestLimpiarDesdeEjecuciones(t *testing.T) {
	f := &conEjecuciones{conReceta: conReceta{r: nuevaRecetaFalsa(t)}, ejs: ejecucionesDePrueba(t)}
	a := abrir(t, f, "ejecuciones")
	teclaTodo(a, "L")
	p := pantalla(a)
	for _, trozo := range []string{
		"// 010  LIMPIAR · ejecución 0007 · red pública y privada",
		"se borra, en este orden\n     1  máquina   i-0ab1cd2ef\n     2  vpc       vpc-0a1b2c3d\n",
		"no se toca: nada que esta ejecución no haya creado",
		"escribe 0007 para borrar:",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	for _, l := range []string{"7", "enter"} {
		teclaTodo(a, l)
	}
	if len(f.limpiar) != 0 || !strings.Contains(pantalla(a), "no se ha escrito 0007; no se borra nada") {
		t.Errorf("con el número mal no se borra: %v\n%s", f.limpiar, pantalla(a))
	}
	for _, l := range []string{"0", "0", "0", "7", "enter"} {
		teclaTodo(a, l)
	}
	if len(f.limpiar) != 1 || !strings.Contains(pantalla(a), "✓ limpiada · ejecución 0007") {
		t.Errorf("limpiar %v\n%s", f.limpiar, pantalla(a))
	}
	// En el lab, lo borrado salía como «· máquina windows ·», sin nada.
	for _, trozo := range []string{"· máquina · aws ec2 terminate-instances", "✓ máquina borrado", "✓ ~/.ssh/clave.pem borrado"} {
		if !strings.Contains(pantalla(a), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, pantalla(a))
		}
	}
	if strings.Contains(pantalla(a), "· máquina · \n") {
		t.Errorf("una línea vacía:\n%s", pantalla(a))
	}
}

func TestVerYSeguirUnaAMedias(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	f := &conEjecuciones{conReceta: conReceta{r: r}, ejs: ejecucionesDePrueba(t)}
	a := abrir(t, f, "ejecuciones")
	teclaTodo(a, "j")
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "// 010  EJECUCIÓN 0006 · red pública y privada · a medias · 1 de 2") || !strings.Contains(pantalla(a), "  ✗ máquina   este lab no deja usar t3.large") {
		t.Errorf("detalle:\n%s", pantalla(a))
	}
	teclaTodo(a, "s")
	if r.vueltas != 1 || !strings.Contains(pantalla(a), "// 006  HECHO") {
		t.Errorf("seguir: vueltas %d\n%s", r.vueltas, pantalla(a))
	}
}
func (r *recetaFalsa) SoloCalcula() bool                            { return false }
func (r *recetaFalsa) Tarifa() (string, []byte, error)              { return "", nil, errors.New("no") }
func (r *recetaFalsa) ActualizarTarifa() (*exec.Cmd, error)         { return nil, errors.New("no") }
func (r *recetaFalsa) Recargar() error                              { return nil }
func (r *recetaFalsa) Informe(*ejecucion.Ejecucion) (string, error) { return "", errors.New("no") }
func (r *recetaFalsa) Comprobar(_ context.Context, ej *ejecucion.Ejecucion) ([]comprobar.Linea, error) {
	r.comprobada = ej
	return []comprobar.Linea{
		{Estado: comprobar.Bien, Titulo: "vpc cloud-samu", Detalle: "10.0.0.0/16", Ordenes: []string{"aws ec2 describe-vpcs"}},
		{Estado: comprobar.Mal, Titulo: "ruta privada", Detalle: "tiene salida a internet y no debería"},
		{Estado: comprobar.AMano, Titulo: "ssh a la privada desde la pública", Detalle: "entra por ssh"},
	}, nil
}
func (r *recetaFalsa) InformeComprobar([]comprobar.Linea) (string, error) { return "~/informe.md", nil }

func TestComprobarDesdeElInicio(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "inicio")
	teclaTodo(a, "b")
	if !strings.Contains(pantalla(a), "// 009  COMPROBAR · elige la receta") {
		t.Fatalf("lista:\n%s", pantalla(a))
	}
	teclaTodo(a, "enter")
	teclaTodo(a, "x")
	p := pantalla(a)
	for _, trozo := range []string{
		"  nubeiro   comprobar       academy",
		"// 009  COMPROBAR · red pública y privada · contra lo que hay en la cuenta",
		"▸ ✓ vpc cloud-samu                      10.0.0.0/16",
		"  ✗ ruta privada                        tiene salida a internet y no debería",
		"  · ssh a la privada desde la pública   a mano · entra por ssh",
		"1 bien · 1 mal · 1 a mano",
		"enter ver el recurso · v ver órdenes · r repetir · m informe · esc volver",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "v")
	if !strings.Contains(pantalla(a), "      $ aws ec2 describe-vpcs") {
		t.Errorf("v:\n%s", pantalla(a))
	}
	teclaTodo(a, "m")
	if !strings.Contains(pantalla(a), "informe en ~/informe.md") {
		t.Errorf("m:\n%s", pantalla(a))
	}
	if r.comprobada != nil {
		t.Error("desde la lista se comprueba la receta, no una ejecución")
	}
}

func TestComprobarUnaEjecucionDesde010(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	f := &conEjecuciones{conReceta: conReceta{r: r}, ejs: ejecucionesDePrueba(t)}
	a := abrir(t, f, "ejecuciones")
	teclaTodo(a, "b")
	if !strings.Contains(pantalla(a), "// 009  COMPROBAR · red pública y privada · ejecución 0007") || r.comprobada == nil {
		t.Errorf("pantalla:\n%s", pantalla(a))
	}
}
func (r *recetaFalsa) Documento() (string, []documento.Linea) {
	return "MP5163", []documento.Linea{
		{Tipo: documento.Parrafo, Texto: "una vpc con dos subredes."},
		{Tipo: documento.Blanco},
		{Tipo: documento.Paso, Texto: "1 · vpc"},
		{Tipo: documento.Orden, Sangria: 4, Texto: "$ aws ec2 create-vpc --cidr-block {vpc_cidr}"},
	}
}

func TestLeerUnaReceta(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "l")
	p := pantalla(a)
	for _, trozo := range []string{
		"// 008  RECETA · red pública y privada · MP5163",
		"  una vpc con dos subredes.\n\n  1 · vpc\n      $ aws ec2 create-vpc --cidr-block {vpc_cidr}\n",
		"j/k mover · e editar · s exportar guion · x ejecutar · esc volver",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "x")
	if !strings.Contains(pantalla(a), "// 003  RECETA · red pública y privada") {
		t.Errorf("x pasa a los valores:\n%s", pantalla(a))
	}
}
func (r *recetaFalsa) Guion() (string, error) { return "~/guiones/red.sh", nil }

func TestExportarGuionDesdeElPlanYDesdeLeer(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "recetas")
	teclaTodo(a, "l")
	teclaTodo(a, "s")
	if !strings.Contains(pantalla(a), "guion en ~/guiones/red.sh · corre con bash y aws cli, sin nubeiro") {
		t.Errorf("008:\n%s", pantalla(a))
	}
	teclaTodo(a, "x")
	teclaTodo(a, "x")
	teclaTodo(a, "s")
	if !strings.Contains(pantalla(a), "guion en ~/guiones/red.sh") {
		t.Errorf("004:\n%s", pantalla(a))
	}
}

func TestEditarYNuevaDesdeLaLista(t *testing.T) {
	a := abrir(t, &conReceta{}, "recetas")
	// Bubble Tea lanzaría el editor; aquí se simula su vuelta.
	_, cmd := a.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if cmd == nil {
		t.Fatal("e lanza el editor")
	}
	_, cmd = a.Update(editadoMsg{"copia propia en ~/x · «red»: sin errores · sin avisos"})
	correrTodo(a, cmd)
	if !strings.Contains(pantalla(a), "copia propia en ~/x · «red»: sin errores · sin avisos") {
		t.Errorf("aviso tras editar:\n%s", pantalla(a))
	}
	teclaTodo(a, "n")
	for _, l := range []string{"m", "i", "a"} {
		teclaTodo(a, l)
	}
	if !strings.Contains(pantalla(a), "nombre de la receta nueva: mia") {
		t.Errorf("nueva:\n%s", pantalla(a))
	}
	_, cmd = a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Error("enter lanza el editor con la receta nueva")
	}
}

// La ficha de una ejecución dice con qué variante se hizo y qué valores
// cambiaste tú, y marca el paso que falló.
func TestLaFichaDeUnaEjecucionDiceLoQueCambiaste(t *testing.T) {
	e := &ejecucion.Ejecucion{Numero: "0006", Titulo: "servidor web", Contexto: "academy", Region: "us-east-1", Cuenta: "471200008830",
		Variante: "practica-02", Estado: ejecucion.AMedias, Inicio: time.Now(),
		Valores: []ejecucion.ValorGuardado{
			{Nombre: "tipo", Dato: archivo.Dato{Texto: "t3.small"}, Origen: "tú"},
			{Nombre: "puertos", Dato: archivo.Dato{Lista: []string{"22", "80"}, EsLista: true}, Origen: "tú"},
			{Nombre: "zona", Dato: archivo.Dato{Texto: "us-east-1a"}, Origen: "detectado"},
		},
		Pasos: []*ejecucion.Paso{{Titulo: "grupo", Estado: ejecucion.Hecho}, {Titulo: "máquina", Estado: ejecucion.Fallado}, {Titulo: "alarma", Estado: ejecucion.Pendiente}},
	}
	got := ansi.Strip(strings.Join(fichaEjecucion(e, time.Now(), 60), "\n"))
	for _, trozo := range []string{
		"SERVIDOR WEB\n",
		"estado     a medias · 1 de 3\n",
		"dónde      academy · us-east-1 · 4712…8830\n",
		"variante   practica-02\n",
		"cambiaste  tipo=t3.small · puertos=22, 80\n",
		"lo que hizo\n✓ grupo\n✗ máquina\n· alarma",
	} {
		if !strings.Contains(got, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, got)
		}
	}
	if strings.Contains(got, "zona") {
		t.Errorf("enseña un valor que no cambiaste:\n%s", got)
	}
}

// Las flechas van y vuelven: → abre lo señalado y ← hace de esc. Ni → lanza
// nada ni ← sale de nubeiro.
func TestLasFlechasVanYVuelven(t *testing.T) {
	r := nuevaRecetaFalsa(t)
	a := abrir(t, &conReceta{r: r}, "inicio")
	paso := func(pulsa, quiere string) {
		t.Helper()
		teclaTodo(a, pulsa)
		if p := pantalla(a); !strings.Contains(p, quiere) {
			t.Fatalf("tras %s falta %q en:\n%s", pulsa, quiere, p)
		}
	}
	paso("right", "// 002  RECETAS")
	paso("right", "// 003  RECETA")
	paso("right", "// 004  VA A CREAR")
	// Crear es de «x»: la flecha no pasa de aquí.
	paso("right", "// 004  VA A CREAR")
	if r.vueltas != 0 {
		t.Errorf("→ ha lanzado la receta %d veces", r.vueltas)
	}
	paso("left", "// 003  RECETA")
	paso("left", "// 002  RECETAS")
	paso("left", "el que lleva las nubes")
	// En el inicio, donde esc sale, ← no hace nada.
	if _, cmd := a.Update(teclaDe("left")); cmd != nil {
		if _, sale := cmd().(tea.QuitMsg); sale {
			t.Error("← en el inicio sale de nubeiro")
		}
	}
	paso("left", "el que lleva las nubes")
}

// De cada vista de arriba, ← vuelve al inicio. Escribiendo, las flechas no
// hacen nada; y → no hace lo que tiene consecuencias: no cambia de contexto.
func TestLasFlechasNoHacenMasQueNavegar(t *testing.T) {
	for _, vista := range vistas[1:] {
		a := abrir(t, &conReceta{r: nuevaRecetaFalsa(t)}, vista)
		teclaTodo(a, "left")
		if p := pantalla(a); !strings.Contains(p, "el que lleva las nubes") {
			t.Errorf("← en %s no vuelve al inicio:\n%s", vista, p)
		}
	}

	f := &conReceta{r: nuevaRecetaFalsa(t)}
	a := abrir(t, f, "contexto")
	teclaTodo(a, "right")
	if len(f.usados) != 0 || !strings.Contains(pantalla(a), "// 001  CONTEXTO") {
		t.Errorf("→ en contexto ha usado %v:\n%s", f.usados, pantalla(a))
	}

	a = abrir(t, f, "recetas")
	for _, l := range []string{"f", "w", "left", "right"} {
		teclaTodo(a, l)
	}
	if p := pantalla(a); !strings.Contains(p, "// 002  RECETAS") || !strings.Contains(p, "f w▏") {
		t.Errorf("las flechas, escribiendo en el buscador:\n%s", p)
	}
}

// conBorradores da, además de las de serie, un borrador y una propia fijada.
type conBorradores struct{ conReceta }

func (f *conBorradores) Recetas() ([]FilaReceta, error) {
	fs, _ := f.conReceta.Recetas()
	return append([]FilaReceta{
		{Nombre: "cola", Titulo: "cola de mensajes", Grupo: "varios", Servicios: []string{"SQS"}, Propia: true, Borrador: true},
		{Nombre: "mia", Titulo: "mi red", Grupo: "redes", Servicios: []string{"VPC"}, Propia: true},
	}, fs...), nil
}

// Lo creado desde nubeiro va arriba, en «borradores», se agrupe como se
// agrupe; F lo fija y d lo quita tras confirmar. Una de serie no se quita.
func TestLosBorradoresVanArribaYSeFijanOSeQuitan(t *testing.T) {
	f := &conBorradores{}
	a := abrir(t, f, "recetas")
	arriba := func() {
		t.Helper()
		p := pantalla(a)
		b, c, r := strings.Index(p, "    borradores "), strings.Index(p, "▸ cola de mensajes"), strings.Index(p, "mi red")
		if b < 0 || c < b || r < c {
			t.Fatalf("el borrador no va arriba en su grupo:\n%s", p)
		}
	}
	arriba()
	contiene(t, pantalla(a), "borrador · F lo fija con las demás · d lo quita", "e editar · n nueva · d quitar · F fijar · m agrupar")
	teclaTodo(a, "m")
	arriba()
	teclaTodo(a, "m")
	arriba()
	teclaTodo(a, "m")

	teclaTodo(a, "F")
	if len(f.recetasFijadas) != 1 || f.recetasFijadas[0] != "cola" || !strings.Contains(pantalla(a), "«cola» fijada: ya está con las demás") {
		t.Errorf("F: %v\n%s", f.recetasFijadas, pantalla(a))
	}
	// d pregunta antes; esc lo deja como estaba.
	teclaTodo(a, "d")
	contiene(t, pantalla(a), "quitar «cola»: se borra de este equipo, y nada de la cuenta · enter quitarla · esc dejarla")
	teclaTodo(a, "esc")
	if len(f.recetasQuitadas) != 0 || !strings.Contains(pantalla(a), "// 002  RECETAS") {
		t.Errorf("esc no deja la receta: %v", f.recetasQuitadas)
	}
	teclaTodo(a, "d")
	teclaTodo(a, "enter")
	if len(f.recetasQuitadas) != 1 || f.recetasQuitadas[0] != "cola" || !strings.Contains(pantalla(a), "«cola» quitada") {
		t.Errorf("d y enter: %v\n%s", f.recetasQuitadas, pantalla(a))
	}

	// Una propia ya fijada se quita, pero no se fija otra vez; una de serie, ni lo uno ni lo otro.
	teclaTodo(a, "j")
	if p := pantalla(a); !strings.Contains(p, "▸ mi red") || !strings.Contains(p, "n nueva · d quitar · m agrupar") {
		t.Fatalf("la propia fijada:\n%s", p)
	}
	teclaTodo(a, "F")
	contiene(t, pantalla(a), "«mi red» ya está fijada")
	teclaTodo(a, "j")
	if p := pantalla(a); strings.Contains(p, "d quitar") || strings.Contains(p, "F fijar") {
		t.Fatalf("una de serie no ofrece quitar ni fijar:\n%s", p)
	}
	teclaTodo(a, "d")
	teclaTodo(a, "enter")
	if len(f.recetasQuitadas) != 1 || len(f.recetasFijadas) != 1 {
		t.Errorf("con una de serie: quitadas %v, fijadas %v", f.recetasQuitadas, f.recetasFijadas)
	}

	// En comprobar la lista es para elegir: ni se quita ni se fija.
	b := abrir(t, f, "comprobar")
	teclaTodo(b, "d")
	teclaTodo(b, "F")
	if p := pantalla(b); strings.Contains(p, "quitar «cola»") || len(f.recetasFijadas) != 1 {
		t.Errorf("comprobar deja quitar o fijar:\n%s", p)
	}
}
