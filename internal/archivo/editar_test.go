package archivo

import (
	"strings"
	"testing"
)

const yamlEditable = `# perfil de prueba: los comentarios no se tocan
alumno: samuh   # el sufijo
nombre_completo: ""
region: us-east-1

# etiquetas de todo lo que se crea
etiquetas:
  Owner: "{alumno}"

# patrones
patrones:
  vpc: "VPC-{alumno}"

defecto:
  tipo: t3.micro
  disco: { gib: 8, tipo: gp3 }
vacio:
`

func ponerEn(t *testing.T, datos string, ruta, dato string) string {
	t.Helper()
	fuera, err := Poner([]byte(datos), strings.Split(ruta, "."), dato)
	if err != nil {
		t.Fatalf("poner %s=%s: %v", ruta, dato, err)
	}
	return string(fuera)
}

func TestPonerCambiaSoloEseDato(t *testing.T) {
	casos := []struct{ ruta, dato, antes, despues string }{
		{"alumno", "samuel_lopez", "alumno: samuh   # el sufijo", "alumno: samuel_lopez   # el sufijo"},
		{"nombre_completo", "Samuel-Lopez-Lopez", `nombre_completo: ""`, `nombre_completo: "Samuel-Lopez-Lopez"`},
		{"etiquetas.Owner", "samu", `Owner: "{alumno}"`, `Owner: "samu"`},
		{"patrones.vpc", "Red-{alumno}", `vpc: "VPC-{alumno}"`, `vpc: "Red-{alumno}"`},
		{"defecto.tipo", "t3.small", "tipo: t3.micro", "tipo: t3.small"},
		{"defecto.disco.gib", "20", "{ gib: 8, tipo: gp3 }", "{ gib: 20, tipo: gp3 }"},
		{"defecto.disco.tipo", "io2", "{ gib: 8, tipo: gp3 }", "{ gib: 8, tipo: io2 }"},
		{"region", "eu-north-1", "region: us-east-1", "region: eu-north-1"},
		{"vacio", "lleno", "vacio:\n", "vacio: lleno\n"},
		// Lo que yaml leería como otra cosa, o cortaría, va entre comillas.
		{"alumno", "a: b #c", "alumno: samuh   # el sufijo", `alumno: "a: b #c"   # el sufijo`},
		{"defecto.tipo", `di "hola"`, "tipo: t3.micro", `tipo: "di \"hola\""`},
	}
	for _, c := range casos {
		fuera := ponerEn(t, yamlEditable, c.ruta, c.dato)
		if want := strings.Replace(yamlEditable, c.antes, c.despues, 1); fuera != want {
			t.Errorf("%s=%s:\n%s\nquiero:\n%s", c.ruta, c.dato, fuera, want)
		}
	}
}

func TestPonerAñadeLaClaveQueFalta(t *testing.T) {
	casos := []struct{ ruta, dato, antes, despues string }{
		// Dentro de un grupo, al final de sus líneas y con su sangría.
		{"etiquetas.proyecto", "examen", "  Owner: \"{alumno}\"\n", "  Owner: \"{alumno}\"\n  proyecto: examen\n"},
		{"defecto.clave", "vockey", "  disco: { gib: 8, tipo: gp3 }\n", "  disco: { gib: 8, tipo: gp3 }\n  clave: vockey\n"},
		// En un grupo entre llaves, dentro de las llaves.
		{"defecto.disco.iops", "3000", "{ gib: 8, tipo: gp3 }", "{ gib: 8, tipo: gp3, iops: 3000 }"},
		// Un grupo vacío se llena debajo.
		{"vacio.uno", "1", "vacio:\n", "vacio:\n  uno: 1\n"},
		// Lo que no existe en ningún nivel se escribe al final, entero.
		{"ia.motor", "claude", "vacio:\n", "vacio:\n\nia:\n  motor: claude\n"},
		{"identidades.examen.alumno", "samuel_lopez", "vacio:\n", "vacio:\n\nidentidades:\n  examen:\n    alumno: samuel_lopez\n"},
	}
	for _, c := range casos {
		fuera := ponerEn(t, yamlEditable, c.ruta, c.dato)
		if want := strings.Replace(yamlEditable, c.antes, c.despues, 1); fuera != want {
			t.Errorf("%s=%s:\n%s\nquiero:\n%s", c.ruta, c.dato, fuera, want)
		}
	}
}

func TestPonerEnUnArchivoVacioOSinFinDeLinea(t *testing.T) {
	if fuera := ponerEn(t, "", "ia.motor", "claude"); fuera != "ia:\n  motor: claude\n" {
		t.Errorf("vacío:\n%q", fuera)
	}
	if fuera := ponerEn(t, "# solo un comentario\n", "agente", ""); fuera != "# solo un comentario\n\nagente: \"\"\n" {
		t.Errorf("solo comentario:\n%q", fuera)
	}
	if fuera := ponerEn(t, "a: 1", "b", "2"); fuera != "a: 1\n\nb: 2\n" {
		t.Errorf("sin fin de línea:\n%q", fuera)
	}
	if fuera := ponerEn(t, "a: 1", "a", "2"); fuera != "a: 2" {
		t.Errorf("sin fin de línea, cambio:\n%q", fuera)
	}
}

func TestPonerNoEstropeaLoQueNoSabeCambiar(t *testing.T) {
	for _, c := range []struct{ datos, ruta, dato, falta string }{
		{yamlEditable, "etiquetas", "x", "grupo"},
		{yamlEditable, "alumno.dentro", "x", "no es un grupo"},
		{"texto: |\n  dos\n  líneas\n", "texto", "x", "varias líneas"},
		{"lista:\n  - a\n", "lista.uno", "x", "no es un grupo"},
		{yamlEditable, "alumno", "dos\nlíneas", "una sola línea"},
		{"a: [1, 2\n", "a", "x", "no se entiende"},
	} {
		fuera, err := Poner([]byte(c.datos), strings.Split(c.ruta, "."), c.dato)
		if err == nil || !strings.Contains(err.Error(), c.falta) {
			t.Errorf("%s: error %v, quiero uno con %q (salida %q)", c.ruta, err, c.falta, fuera)
		}
	}
}

func TestQuitarBorraLaClaveYLoSuyo(t *testing.T) {
	casos := []struct{ ruta, antes, despues string }{
		{"patrones.vpc", "  vpc: \"VPC-{alumno}\"\n", ""},
		{"region", "region: us-east-1\n", ""},
		// Un grupo se va con todas sus líneas; el comentario de encima se queda.
		{"defecto", "defecto:\n  tipo: t3.micro\n  disco: { gib: 8, tipo: gp3 }\n", ""},
		{"defecto.disco.gib", "{ gib: 8, tipo: gp3 }", "{ tipo: gp3 }"},
		{"defecto.disco.tipo", "{ gib: 8, tipo: gp3 }", "{ gib: 8 }"},
	}
	for _, c := range casos {
		fuera, err := Quitar([]byte(yamlEditable), strings.Split(c.ruta, "."))
		if err != nil {
			t.Errorf("%s: %v", c.ruta, err)
			continue
		}
		if want := strings.Replace(yamlEditable, c.antes, c.despues, 1); string(fuera) != want {
			t.Errorf("%s:\n%s\nquiero:\n%s", c.ruta, fuera, want)
		}
	}
	// Lo que no está no es un error: el archivo queda igual.
	if fuera, err := Quitar([]byte(yamlEditable), []string{"etiquetas", "nadie"}); err != nil || string(fuera) != yamlEditable {
		t.Errorf("quitar lo que no hay: %v\n%s", err, fuera)
	}
}

func TestRenombrarCambiaLaClaveYDejaSuDato(t *testing.T) {
	fuera, err := Renombrar([]byte(yamlEditable), []string{"etiquetas", "Owner"}, "Propietario")
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(yamlEditable, `Owner: "{alumno}"`, `Propietario: "{alumno}"`, 1); string(fuera) != want {
		t.Errorf("salida:\n%s", fuera)
	}
	if _, err := Renombrar([]byte(yamlEditable), []string{"etiquetas", "nadie"}, "x"); err == nil {
		t.Error("renombrar lo que no hay tiene que fallar")
	}
	if _, err := Renombrar([]byte(yamlEditable), []string{"defecto", "tipo"}, "disco"); err == nil || !strings.Contains(err.Error(), "ya hay") {
		t.Errorf("renombrar encima de otra: %v", err)
	}
}

// Poner una clave al final y quitarla deja el archivo como estaba: ir y
// volver muchas veces no lo llena de líneas en blanco.
func TestPonerYQuitarAlFinalDejaElArchivoComoEstaba(t *testing.T) {
	datos := []byte(yamlEditable)
	for range 3 {
		con, err := Poner(datos, []string{"identidad"}, "examen")
		if err != nil {
			t.Fatal(err)
		}
		if datos, err = Quitar(con, []string{"identidad"}); err != nil {
			t.Fatal(err)
		}
	}
	if string(datos) != yamlEditable {
		t.Errorf("tras tres idas y vueltas:\n%q", datos)
	}
	// La línea en blanco que separa dos grupos que se quedan no se toca.
	fuera, err := Quitar([]byte("a: 1\n\nb: 2\n\nc: 3\n"), []string{"b"})
	if err != nil || string(fuera) != "a: 1\n\nc: 3\n" {
		t.Errorf("quitar el de en medio: %q %v", fuera, err)
	}
}
