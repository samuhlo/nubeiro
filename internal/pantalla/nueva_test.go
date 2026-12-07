package pantalla

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// conIA es una fuente con recetas a la que se le puede pedir una con la ia.
type conIA struct {
	conReceta
	pedidas  [][2]string // nombre y texto de cada petición
	escrita  RecetaEscrita
	err      error
	nuevas   []string // lo pedido a NuevaReceta
	contexto context.Context
}

func (f *conIA) RecetaConIA(ctx context.Context, nombre, texto string) (RecetaEscrita, error) {
	f.contexto = ctx
	if ctx.Err() != nil {
		return RecetaEscrita{}, errors.New("se dejó de esperar a la ia")
	}
	f.pedidas = append(f.pedidas, [2]string{nombre, texto})
	return f.escrita, f.err
}

func teclear(a *App, texto string) {
	for _, l := range texto {
		teclaTodo(a, string(l))
	}
}

// Crear una receta está a la vista en la lista: una entrada destacada arriba,
// que no estorba (el cursor empieza en la primera receta) y que abre la
// elección entre hacerla a mano o con la ia.
func TestRecetaNuevaEstaALaVistaYSeEligeComo(t *testing.T) {
	a := abrir(t, &conIA{}, "recetas")
	p := pantalla(a)
	if n, r := strings.Index(p, "+ receta nueva"), strings.Index(p, "    redes "); n < 0 || r < n || !strings.Contains(p, "▸ red pública y privada") {
		t.Fatalf("la entrada va arriba y el cursor en la primera receta:\n%s", p)
	}
	teclaTodo(a, "g")
	contiene(t, pantalla(a), "▸ + receta nueva", "RECETA NUEVA", "con ia", "a mano", "nace borrador")
	// Sobre la entrada no hay receta que leer, editar ni quitar.
	for _, l := range []string{"l", "e", "d", "F"} {
		teclaTodo(a, l)
		if p := pantalla(a); !strings.Contains(p, "// 002  RECETAS") || strings.Contains(p, "quitar «") {
			t.Fatalf("%s sobre la entrada nueva:\n%s", l, p)
		}
	}
	teclaTodo(a, "enter")
	contiene(t, pantalla(a), "// 016  RECETA NUEVA", "▸ con ia", "  a mano", "enter elegir · esc volver")
	teclaTodo(a, "esc")
	contiene(t, pantalla(a), "// 002  RECETAS")
	// «n» lleva al mismo sitio desde cualquier fila; buscando, la entrada no sale.
	teclaTodo(a, "j")
	teclaTodo(a, "n")
	contiene(t, pantalla(a), "// 016  RECETA NUEVA")
	teclaTodo(a, "esc")
	for _, l := range []string{"f", "w", "e", "b", "enter"} {
		teclaTodo(a, l)
	}
	if p := pantalla(a); strings.Contains(p, "+ receta nueva") || !strings.Contains(p, "▸ servidor web") {
		t.Errorf("buscando:\n%s", p)
	}
	// Ni en comprobar ni en la calculadora, que son para elegir.
	for _, vista := range []string{"comprobar", "calculadora"} {
		if p := pantalla(abrir(t, &conIA{}, vista)); strings.Contains(p, "+ receta nueva") {
			t.Errorf("%s ofrece crear una receta:\n%s", vista, p)
		}
	}
}

func TestRecetaNuevaAMano(t *testing.T) {
	f := &conIA{}
	a := abrir(t, f, "recetas")
	teclaTodo(a, "n")
	teclaTodo(a, "j")
	teclaTodo(a, "enter")
	contiene(t, pantalla(a), "// 016  RECETA NUEVA · a mano", "nombre: ▏", "minúsculas, cifras y guiones")
	teclear(a, "mia")
	contiene(t, pantalla(a), "nombre: mia▏")
	// Bubble Tea lanzaría el editor; aquí se simula su vuelta.
	_, cmd := a.Update(teclaDe("enter"))
	if cmd == nil {
		t.Fatal("enter lanza el editor con la receta nueva")
	}
	_, cmd = a.Update(editadoMsg{"«mia»: sin errores · sin avisos"})
	correrTodo(a, cmd)
	contiene(t, pantalla(a), "// 002  RECETAS", "«mia»: sin errores · sin avisos")
}

func TestRecetaNuevaConIADesdeUnEnunciadoPegado(t *testing.T) {
	f := &conIA{conReceta: conReceta{r: nuevaRecetaFalsa(t)}, escrita: RecetaEscrita{Aviso: "«cola» escrita · sin errores · sin avisos"}}
	a := abrir(t, f, "recetas")
	teclaTodo(a, "n")
	teclaTodo(a, "enter")
	contiene(t, pantalla(a), "// 016  RECETA NUEVA · con ia", "nombre: ▏")
	teclear(a, "cola")
	teclaTodo(a, "enter")
	contiene(t, pantalla(a), "// 016  RECETA NUEVA · con ia · cola", "pega el enunciado o cuenta con tus palabras qué quieres montar")
	// Sin texto no se pide nada.
	teclaTodo(a, "enter")
	if len(f.pedidas) != 0 {
		t.Fatalf("pedida sin texto: %v", f.pedidas)
	}
	// Al pegar, una terminal manda los saltos de línea como retornos de carro.
	_, cmd := a.Update(tea.PasteMsg{Content: "Práctica 7\r\n\r\nMonta una cola SQS\rcon su cola de errores"})
	correrTodo(a, cmd)
	teclear(a, " y un tema")
	contiene(t, pantalla(a), "│ Práctica 7", "│ con su cola de errores y un tema▏", "4 líneas · 14 palabras")
	teclaTodo(a, "enter")
	if len(f.pedidas) != 0 {
		t.Fatal("un enter solo abre otra línea")
	}
	// Enter en una línea vacía la pide. Mientras, se ve que trabaja.
	_, cmd = a.Update(teclaDe("enter"))
	contiene(t, pantalla(a), "la ia está escribiendo «cola»", "esc dejar de esperar")
	correrTodo(a, cmd)
	if len(f.pedidas) != 1 || f.pedidas[0] != [2]string{"cola", "Práctica 7\n\nMonta una cola SQS\ncon su cola de errores y un tema"} {
		t.Fatalf("pedidas: %q", f.pedidas)
	}
	// Al acabar, la receta abierta para leerla, sobre la lista, con cómo quedó.
	contiene(t, pantalla(a), "// 008  ", "«cola» escrita · sin errores · sin avisos")
	teclaTodo(a, "esc")
	contiene(t, pantalla(a), "// 002  RECETAS")
}

func TestRecetaNuevaConIACuandoNoSale(t *testing.T) {
	f := &conIA{err: errors.New("no hay ninguna ia elegida; elige una con «nubeiro ia entrar claude»")}
	a := abrir(t, f, "recetas")
	pedir := func() tea.Cmd {
		_, cmd := a.Update(teclaDe("enter"))
		return cmd
	}
	teclaTodo(a, "n")
	teclaTodo(a, "enter")
	teclear(a, "cola")
	teclaTodo(a, "enter")
	teclear(a, "una cola")
	teclaTodo(a, "enter")
	correrTodo(a, pedir())
	// Un fallo deja el texto como estaba, para volver a pedirla.
	contiene(t, pantalla(a), "│ una cola", "no hay ninguna ia elegida; elige una con «nubeiro ia entrar claude»")

	// esc mientras trabaja deja de esperar: lo que llegue después no cuenta.
	f.err = nil
	f.escrita = RecetaEscrita{Aviso: "«cola» escrita"}
	// El texto acaba ya en una línea vacía: un enter la vuelve a pedir.
	cmd := pedir()
	contiene(t, pantalla(a), "la ia está escribiendo «cola»")
	teclaTodo(a, "esc")
	correrTodo(a, cmd)
	if f.contexto == nil || f.contexto.Err() == nil {
		t.Error("esc no cancela la petición")
	}
	if p := pantalla(a); !strings.Contains(p, "│ una cola") || strings.Contains(p, "«cola» escrita") || len(f.pedidas) != 1 {
		t.Errorf("tras dejar de esperar (pedidas %d):\n%s", len(f.pedidas), p)
	}

	// Lo que la ia devuelve y no se lee como receta: se dice, y se quita o se
	// vuelve a pedir desde aquí, porque en la lista no va a salir.
	f.escrita = RecetaEscrita{Aviso: "«cola» no se lee: línea 3: el yaml no se entiende", Rota: true}
	correrTodo(a, pedir())
	contiene(t, pantalla(a), "«cola» no se lee: línea 3: el yaml no se entiende", "r pedirla otra vez · d quitarla · esc dejarla")
	teclaTodo(a, "r")
	if len(f.recetasQuitadas) != 1 || len(f.pedidas) != 3 {
		t.Errorf("r quita lo escrito y la pide otra vez: quitadas %v, pedidas %d", f.recetasQuitadas, len(f.pedidas))
	}
	teclaTodo(a, "d")
	if len(f.recetasQuitadas) != 2 || !strings.Contains(pantalla(a), "│ una cola") {
		t.Errorf("d quita lo escrito y deja el texto: %v\n%s", f.recetasQuitadas, pantalla(a))
	}
}

// Leer carga su documento con un mensaje: sin él Bubble Tea no vuelve a
// pintar, y la receta abierta sola (al acabar la ia) salía en blanco hasta
// pulsar una tecla.
func TestLeerCargaSuDocumentoConUnMensaje(t *testing.T) {
	a := abrir(t, &conReceta{}, "recetas")
	v := &Leer{r: nuevaRecetaFalsa(t)}
	msg := v.Cargar(a)
	if msg == nil {
		t.Fatal("Cargar no devuelve mensaje: la pantalla no se repinta")
	}
	a.pila = append(a.pila, v)
	a.Update(msg)
	contiene(t, pantalla(a), "// 008  RECETA · red pública y privada", "1 · vpc")
}
