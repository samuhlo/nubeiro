package pantalla

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/hogar"
)

func opcionesDePrueba() []hogar.Opcion {
	return []hogar.Opcion{
		{Clave: "identidad", Dato: "samuh", Origen: "perfil", Apartado: "identidad", Vale: []string{"samuh", "examen"}, Archivo: "perfil.yaml", Que: "La identidad en uso."},
		{Clave: "alumno", Dato: "samuh", Origen: "perfil", Apartado: "identidad", Archivo: "perfil.yaml", Que: "El sufijo de tus nombres: es el {alumno} de los patrones y de las etiquetas."},
		{Clave: "nombre_completo", Dato: "", Origen: "perfil", Apartado: "identidad", Archivo: "perfil.yaml", Que: "Tu nombre entero."},
		{Clave: "etiquetas.Owner", Dato: "{alumno}", Origen: "perfil", Apartado: "etiquetas", Archivo: "perfil.yaml", Que: "Una etiqueta que lleva todo lo que crea nubeiro."},
		{Clave: "patrones.vpc", Dato: "VPC-{alumno}", Origen: "perfil", Apartado: "nombres", Archivo: "perfil.yaml", Que: "Cómo se llama un recurso de este tipo."},
		{Clave: "region", Dato: "us-east-1", Origen: "perfil", Apartado: "por defecto", Archivo: "perfil.yaml", Que: "La región de un contexto que no dice la suya."},
		{Clave: "defecto.disco.gib", Dato: "8", Origen: "perfil", Apartado: "por defecto", Archivo: "perfil.yaml", Que: "Un valor que usan las recetas."},
		{Clave: "ver_ordenes", Dato: "a petición", Origen: "serie", Apartado: "comportamiento", Vale: []string{"a petición", "siempre"}, Archivo: "preferencias.yaml", Que: "Cuándo salen las órdenes."},
		{Clave: "agente", Dato: "", Origen: "serie", Apartado: "ia", Archivo: "preferencias.yaml", Que: "Una orden escrita a mano."},
	}
}

// irA lleva el cursor de la vista de opciones a una clave.
func irA(t *testing.T, a *App, clave string) {
	t.Helper()
	v := a.arriba().(*Opciones)
	for i, o := range v.ops {
		if o.Clave == clave {
			v.cursor = i
			return
		}
	}
	t.Fatalf("no hay opción %q", clave)
}

func escribir(a *App, texto string) {
	for _, r := range texto {
		tecla(a, string(r))
	}
}

func TestOpcionesCambiaUnDatoEnSuSitio(t *testing.T) {
	f := &falsa{opciones: opcionesDePrueba()}
	a := abrir(t, f, "opciones")
	if !strings.Contains(pantalla(a), "// 015  OPCIONES") {
		t.Fatalf("no es la vista de opciones:\n%s", pantalla(a))
	}
	irA(t, a, "alumno")
	tecla(a, "enter")
	// Se escribe sobre el dato que había, con el cursor al final.
	if !strings.Contains(pantalla(a), "alumno            samuh▏") {
		t.Errorf("no se edita en su sitio:\n%s", pantalla(a))
	}
	for range "samuh" {
		tecla(a, "backspace")
	}
	escribir(a, "samuel_lopez")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"alumno", "samuel_lopez"} {
		t.Fatalf("cambios: %v", f.cambios)
	}
	if p := pantalla(a); !strings.Contains(p, "alumno            samuel_lopez") || strings.Contains(p, "▏") {
		t.Errorf("tras guardar:\n%s", p)
	}
	// esc deja de escribir sin guardar nada.
	tecla(a, "enter")
	escribir(a, "x")
	tecla(a, "esc")
	if len(f.cambios) != 1 || strings.Contains(pantalla(a), "▏") {
		t.Errorf("esc guardó o sigue escribiendo: %v\n%s", f.cambios, pantalla(a))
	}
	// Mientras se escribe, q y tab son letras.
	tecla(a, "enter")
	escribir(a, "q")
	tecla(a, "tab")
	if !strings.Contains(pantalla(a), "samuel_lopezq▏") {
		t.Errorf("q o tab se llevaron la vista:\n%s", pantalla(a))
	}
}

func TestOpcionesUnDatoQueNoValeSeDiceYSeSigueEscribiendo(t *testing.T) {
	f := &falsa{opciones: opcionesDePrueba(), noVale: errors.New("va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»")}
	a := abrir(t, f, "opciones")
	irA(t, a, "alumno")
	tecla(a, "enter")
	escribir(a, " x")
	tecla(a, "enter")
	if p := pantalla(a); !strings.Contains(p, "va dentro de los nombres de los recursos") || !strings.Contains(p, "samuh x▏") {
		t.Errorf("el fallo no se ve o se dejó de escribir:\n%s", p)
	}
}

func TestOpcionesEligeDeUnaLista(t *testing.T) {
	f := &falsa{opciones: opcionesDePrueba()}
	a := abrir(t, f, "opciones")
	irA(t, a, "ver_ordenes")
	tecla(a, "enter")
	// La lista sale con el cursor en el dato de ahora.
	if p := pantalla(a); !strings.Contains(p, "▸ a petición\n") || !strings.Contains(p, "  siempre\n") {
		t.Errorf("sin lista:\n%s", p)
	}
	tecla(a, "j")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"ver_ordenes", "siempre"} {
		t.Errorf("cambios: %v", f.cambios)
	}
	irA(t, a, "identidad")
	tecla(a, "enter")
	tecla(a, "j")
	tecla(a, "enter")
	if len(f.cambios) != 2 || f.cambios[1] != [2]string{"identidad", "examen"} {
		t.Errorf("cambios: %v", f.cambios)
	}
}

func TestOpcionesNuevaQuitarYRenombrar(t *testing.T) {
	f := &falsa{opciones: opcionesDePrueba()}
	a := abrir(t, f, "opciones")
	// n añade en el apartado del cursor: una etiqueta se escribe clave=valor.
	irA(t, a, "etiquetas.Owner")
	tecla(a, "n")
	if !strings.Contains(pantalla(a), "etiqueta nueva (clave=valor): ▏") {
		t.Fatalf("no pide la etiqueta:\n%s", pantalla(a))
	}
	escribir(a, "proyecto=examen")
	tecla(a, "enter")
	if len(f.cambios) != 1 || f.cambios[0] != [2]string{"etiquetas.proyecto", "examen"} {
		t.Fatalf("cambios: %v", f.cambios)
	}
	// El cursor se queda en la nueva.
	if v := a.arriba().(*Opciones); v.ops[v.cursor].Clave != "etiquetas.proyecto" {
		t.Errorf("el cursor está en %s", v.ops[v.cursor].Clave)
	}
	tecla(a, "r")
	escribir(a, "curso")
	tecla(a, "enter")
	if len(f.renombradas) != 1 || f.renombradas[0] != [2]string{"etiquetas.proyecto", "curso"} {
		t.Errorf("renombradas: %v", f.renombradas)
	}
	// Quitar pide la tecla dos veces; otra tecla en medio lo deja.
	tecla(a, "d")
	if len(f.quitadas) != 0 || !strings.Contains(pantalla(a), "d otra vez para quitar etiquetas.curso") {
		t.Fatalf("d una vez ya quita, o no avisa: %v\n%s", f.quitadas, pantalla(a))
	}
	tecla(a, "k")
	tecla(a, "j")
	tecla(a, "d")
	if len(f.quitadas) != 0 {
		t.Fatalf("d, otra tecla y d no es dos veces: %v", f.quitadas)
	}
	tecla(a, "d")
	if len(f.quitadas) != 1 || f.quitadas[0] != "etiquetas.curso" || !strings.Contains(pantalla(a), "quitada: etiquetas.curso (era «examen»)") {
		t.Errorf("quitadas: %v\n%s", f.quitadas, pantalla(a))
	}
	// Un patrón nuevo, tipo=patrón; y sin «=» se dice cómo se escribe.
	irA(t, a, "patrones.vpc")
	tecla(a, "n")
	escribir(a, "bucket")
	tecla(a, "enter")
	if !strings.Contains(pantalla(a), "se escribe tipo=patrón") || len(f.cambios) != 1 {
		t.Errorf("sin «=»:\n%s", pantalla(a))
	}
	escribir(a, "=cubo-{alumno}")
	tecla(a, "enter")
	if len(f.cambios) != 2 || f.cambios[1] != [2]string{"patrones.bucket", "cubo-{alumno}"} {
		t.Errorf("cambios: %v", f.cambios)
	}
	// Lo que no es de un grupo ni se quita ni cambia de nombre.
	irA(t, a, "alumno")
	tecla(a, "d")
	tecla(a, "d")
	tecla(a, "r")
	if len(f.quitadas) != 1 || len(f.renombradas) != 1 || a.arriba().(*Opciones).modo != "" {
		t.Errorf("quitadas %v, renombradas %v", f.quitadas, f.renombradas)
	}
}

func TestOpcionesUnaVez(t *testing.T) {
	var b strings.Builder
	if err := UnaVez(&b, &falsa{opciones: opcionesDePrueba()}, "opciones", 80, false); err != nil {
		t.Fatal(err)
	}
	want := `  nubeiro   opciones        academy · us-east-1 · 4712…8830 · 3 h 12 min
  recetas acciones calculadora explorar comprobar ejecuciones contexto opciones sistema

  // 015  OPCIONES

  identidad                         │  IDENTIDAD
  ▸ identidad         samuh         │  la identidad en uso.
    alumno            samuh         │
    nombre_completo   —             │  ahora   samuh
  etiquetas                         │  vale    samuh · examen
    Owner             {alumno}      │  origen  perfil · perfil.yaml
  nombres                           │
    vpc               VPC-{alumno}  │
  por defecto                       │
    region            us-east-1     │
    disco.gib         8             │
  comportamiento                    │
    ver_ordenes       a petición    │
  ia                                │
    agente            —             │

  j/k mover · enter cambiar · esc inicio · q salir

[terminal] vista única · sin TTY
`
	if b.String() != want {
		t.Errorf("opciones:\n%s\nquiero:\n%s", b.String(), want)
	}
}

// La ficha sigue al cursor: dice qué es cada opción, el dato entero, lo que
// vale y de dónde sale; y el pie, lo que se puede hacer con ella.
func TestOpcionesLaFichaYElPieSiguenAlCursor(t *testing.T) {
	f := &falsa{opciones: opcionesDePrueba()}
	f.opciones[3].Dato = "un-valor-de-etiqueta-demasiado-largo-para-la-lista"
	a := abrir(t, f, "opciones")
	a.recorta = true
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	irA(t, a, "etiquetas.Owner")
	p := pantalla(a)
	contiene(t, p,
		"│  ETIQUETAS.OWNER\n",
		"una etiqueta que lleva todo lo que crea nubeiro.",
		"▸ Owner             un-valor-de-etiquet…",
		"ahora   un-valor-de-etiqueta-demasiado-largo-para-la-lista",
		"origen  perfil · perfil.yaml",
		"  j/k mover · enter cambiar · n nueva · r renombrar · d quitar · esc inicio · q salir\n")
	irA(t, a, "ver_ordenes")
	contiene(t, pantalla(a), "vale    a petición · siempre", "origen  de serie: no está escrito en preferencias.yaml", "  j/k mover · enter cambiar · esc inicio · q salir\n")
	irA(t, a, "defecto.disco.gib")
	contiene(t, pantalla(a), "  j/k mover · enter cambiar · n nueva · d quitar · esc inicio · q salir\n")
	for _, l := range strings.Split(pantalla(a), "\n") {
		if ancho(l) > 120 {
			t.Errorf("línea de %d columnas: %q", ancho(l), l)
		}
	}
}

// Con nueve vistas las pestañas no caben en 80 columnas: se ven la actual y
// sus vecinas, y «…» por donde sigue.
func TestLasPestanasQueNoCabenVanEnVentana(t *testing.T) {
	a := abrir(t, &falsa{opciones: opcionesDePrueba()}, "opciones")
	a.recorta = true
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	contiene(t, pantalla(a), "\n  … calculadora explorar comprobar ejecuciones contexto opciones sistema\n")
	a = abrir(t, &falsa{}, "recetas")
	a.recorta = true
	a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	contiene(t, pantalla(a), "\n  recetas acciones calculadora explorar comprobar ejecuciones contexto …\n")
	a.Update(tea.WindowSizeMsg{Width: 40, Height: 24})
	for _, l := range strings.Split(pantalla(a), "\n") {
		if ancho(l) > 40 {
			t.Errorf("línea de %d columnas: %q", ancho(l), l)
		}
	}
	contiene(t, pantalla(a), "\n  recetas acciones calculadora …\n")
	// Con sitio, todas y con su punto.
	a.Update(tea.WindowSizeMsg{Width: 120, Height: 24})
	contiene(t, pantalla(a), "\n  recetas · acciones · calculadora · explorar · comprobar · ejecuciones · contexto · opciones · sistema\n")
}
