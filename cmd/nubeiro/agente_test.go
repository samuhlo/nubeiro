package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// conAgente deja en las preferencias un agente de prueba: un programa que
// recibe la petición por la entrada y contesta por la salida.
func conAgente(t *testing.T, p *prueba) {
	t.Helper()
	p.hay = func(string) bool { return true }
	if _, err := p.hogar(); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(p.rutas.Config, "preferencias.yaml")
	b, _ := os.ReadFile(ruta)
	if err := os.WriteFile(ruta, []byte(strings.Replace(string(b), `agente: ""`, "agente: mi-agente --texto", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
}

const lineaAgente = "mi-agente --texto"

func TestPreguntaLlevaElCatalogoYEnseñaLaRespuesta(t *testing.T) {
	p := nuevaPrueba(t)
	conAgente(t, p)
	p.responde(lineaAgente, "Con la receta bucket:\n  nubeiro receta bucket --valor versionado=sí\n")
	if codigo := p.correr("pregunta", "cómo", "monto", "un", "bucket", "con", "versiones"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "Con la receta bucket:\n  nubeiro receta bucket --valor versionado=sí\n" {
		t.Errorf("salida:\n%s", p.sal)
	}
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{
		"cómo monto un bucket con versiones", // la pregunta
		"servidor-web",                       // las recetas que hay
		"disco-montar",                       // y las piezas
		"nubeiro receta hoja",                // cómo se usa nubeiro
	} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}
}

// BLINDAJE -> Al agente no le llegan credenciales: ni las del entorno ni lo
// que hay en ~/.aws.
func TestAlAgenteNoLeLleganCredenciales(t *testing.T) {
	p := nuevaPrueba(t)
	conAgente(t, p)
	os.MkdirAll(filepath.Join(p.home, ".aws"), 0o700)
	os.WriteFile(filepath.Join(p.home, ".aws", "credentials"), []byte("[academy]\naws_secret_access_key = SECRETO-DEL-LAB\naws_session_token = TOKEN-DEL-LAB\n"), 0o600)
	t.Setenv("AWS_SECRET_ACCESS_KEY", "SECRETO-DEL-ENTORNO")
	p.responde(lineaAgente, "ok\n")
	p.correr("pregunta", "hola")
	for _, secreto := range []string{"SECRETO-DEL-LAB", "TOKEN-DEL-LAB", "SECRETO-DEL-ENTORNO"} {
		if strings.Contains(p.doble.Entradas[lineaAgente], secreto) {
			t.Errorf("al agente le llegó %s", secreto)
		}
	}
}

// Sin motor elegido ni agente escrito a mano no se llama a nadie, y se dice
// cómo entrar con los programas que haya instalados.
func TestSinAgenteSeDiceComoEntrar(t *testing.T) {
	p := nuevaPrueba(t)
	for _, c := range []struct {
		hay  func(string) bool
		want string
	}{
		{func(programa string) bool { return programa == "claude" }, "[ERR] :: SIN_AGENTE :: reason: no hay ninguna ia elegida; elige una con «nubeiro ia entrar claude-code», o mira las que hay con «nubeiro ia»\n"},
		{func(string) bool { return true }, "[ERR] :: SIN_AGENTE :: reason: no hay ninguna ia elegida; elige una con «nubeiro ia entrar claude», o mira las que hay con «nubeiro ia»\n"},
		{func(string) bool { return false }, "[ERR] :: SIN_AGENTE :: reason: no hay ninguna ia elegida ni programa con el que entrar (nein, claude, pi); mira «nubeiro ia»\n"},
	} {
		p.hay = c.hay
		if codigo := p.correr("pregunta", "hola"); codigo != 1 || p.err.String() != c.want {
			t.Errorf("código %d\nerrores: %squiero:  %s", codigo, p.err, c.want)
		}
	}
	if len(p.doble.Pedidas) != 0 {
		t.Errorf("sin agente no se lanza nada: %v", p.doble.Pedidas)
	}
}

func TestSiElAgenteFallaSeDice(t *testing.T) {
	p := nuevaPrueba(t)
	conAgente(t, p)
	p.doble.Respuestas[lineaAgente] = orden.Respuesta{Codigo: 1, Error: []byte("sin sesión\n")}
	if codigo := p.correr("pregunta", "hola"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: AGENTE_FALLA :: agente: mi-agente · reason: terminó con salida 1: sin sesión") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestArregloProponeYNubeiroMiraQueValga(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	conAgente(t, p)
	p.cuentaVacia("cloud-samu")
	p.falla("aws ec2 run-instances --instance-type t9.enorme --subnet vpc-0a1b2c3d"+awsAcademy, 254,
		"An error occurred (InvalidParameterValue) when calling the RunInstances operation: Invalid value 't9.enorme' for InstanceType.")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--valor", "tipo=t9.enorme", "--si"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// La receta no trae arreglo para este código: se dice a quién preguntar.
	if !strings.Contains(p.sal.String(), "la receta no trae arreglo para esto · pregunta: nubeiro arreglo 0001\n") {
		t.Errorf("salida:\n%s", p.sal)
	}

	p.responde(lineaAgente, "CAUSA: ese tipo de instancia no existe.\nARREGLO: usa un tipo que el lab permita.\nVALOR: tipo=t3.micro\n")
	if codigo := p.correr("arreglo", "1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · arreglo · ejecución 0001 · paso «máquina»\n" +
		"causa: ese tipo de instancia no existe.\n" +
		"arreglo: usa un tipo que el lab permita.\n" +
		"[ok]   valor   tipo=t3.micro · vale para la receta\n" +
		"si te convence: nubeiro seguir 0001 --valor tipo=t3.micro\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	pedido := p.doble.Entradas[lineaAgente]
	for _, trozo := range []string{"InvalidParameterValue", "Invalid value 't9.enorme'", "aws ec2 run-instances --instance-type t9.enorme", "tipo", "VALOR:"} {
		if !strings.Contains(pedido, trozo) {
			t.Errorf("falta %q en lo que se le manda al agente", trozo)
		}
	}
	// nubeiro no sigue por su cuenta.
	if cuantasPedidas(p.doble, "run-instances") != 1 {
		t.Error("el arreglo no se aplica solo")
	}

	// Un valor que la receta no tiene, o que no vale, se dice y no se ofrece.
	p.responde(lineaAgente, "CAUSA: x.\nARREGLO: y.\nVALOR: vpc_cidr=nada\n")
	p.correr("arreglo", "1")
	if !strings.Contains(p.sal.String(), "[--]   valor   vpc_cidr=nada · no vale:") || strings.Contains(p.sal.String(), "nubeiro seguir") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestArregloDeAlgoQueNoHaFallado(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	conAgente(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si")
	if codigo := p.correr("arreglo", "1"); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: NADA_QUE_ARREGLAR :: ejecución: 0001 · reason: está «hecha»: no tiene ningún paso que haya fallado") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if cuantasPedidas(p.doble, "mi-agente") != 0 {
		t.Error("sin fallo no se pregunta al agente")
	}
}
