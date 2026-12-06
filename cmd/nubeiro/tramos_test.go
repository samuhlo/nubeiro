package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// recetaAMano tiene, entre la vpc y la máquina, un paso que hace una persona.
const recetaAMano = `receta: mano
titulo: con un paso a mano
valores:
  punto: { titulo: dónde se monta, defecto: /datos }
pasos:
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: montar
    titulo: montar el disco
    explica: Lo de dentro de la máquina no lo hace la nube.
    manual: entra en la máquina y monta el disco en {punto} (vpc {vpc_id})
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances --instance-type t3.micro --subnet {vpc_id}
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
`

func conRecetaAMano(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	escribirPropia(t, p, "aws/recetas/mano/receta.yaml", recetaAMano)
	p.hay = func(string) bool { return true }
	p.cuentaVacia("cloud-samu")
}

func TestHastaParaTrasEsePasoYSeguirTermina(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--hasta", "vpc"); codigo != 0 {
		t.Fatalf("parar donde se pide no es un fallo: código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001\n" +
		"[ok]   vpc       vpc-0a1b2c3d\n" +
		"parada tras «vpc» · 1 de 2 · sigue con: nubeiro seguir 0001\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if cuantasPedidas(p.doble, "run-instances") != 0 {
		t.Error("la máquina va después de donde se paró")
	}
	p.correr("ejecuciones")
	if !strings.Contains(p.sal.String(), "a medias · 1 de 2") {
		t.Errorf("ejecuciones:\n%s", p.sal)
	}

	if codigo := p.correr("seguir", "1"); codigo != 0 {
		t.Fatalf("seguir: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   máquina   i-0ab1\nhecha · 2 de 2 · ejecución 0001\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if n := cuantasPedidas(p.doble, "create-vpc"); n != 1 {
		t.Errorf("la vpc se creó %d veces", n)
	}
}

func TestHastaElUltimoPasoTermina(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--hasta", "maquina"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.HasSuffix(p.sal.String(), "hecha · 2 de 2 · ejecución 0001\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestHastaUnPasoQueNoExiste(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--hasta", "nada"); codigo != 2 {
		t.Errorf("código %d", codigo)
	}
	want := "[ERR] :: PASO_NO_EXISTE :: paso: nada · reason: la receta no tiene ningún paso «nada»; tiene: vpc, maquina\n"
	if p.err.String() != want {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Ejecuciones, "0001")); !os.IsNotExist(err) {
		t.Error("no se crea una ejecución que no va a correr")
	}
}

func TestHastaEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	if codigo := p.correr("receta", "red", "--variante", "lab", "--si", "--json", "--hasta", "vpc"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	ls := lineasJSON(t, p.sal.String())
	fin := ls[len(ls)-1]
	parada, _ := fin["parada"].(map[string]any)
	if fin["estado"] != "a medias" || parada["paso"] != "vpc" || fin["hechos"] != float64(1) || fin["error"] != nil {
		t.Errorf("fin: %v", fin)
	}
}

func TestUnPasoAManoParaYSeguirLoDaPorHecho(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaAMano(t, p)
	if codigo := p.correr("receta", "mano", "--si"); codigo != 0 {
		t.Fatalf("un paso a mano no es un fallo: código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001\n" +
		"[ok]   vpc               vpc-0a1b2c3d\n" +
		"[--]   montar el disco   a mano: entra en la máquina y monta el disco en /datos (vpc vpc-0a1b2c3d)\n" +
		"parada en «montar el disco» · hazlo y sigue con: nubeiro seguir 0001\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if cuantasPedidas(p.doble, "run-instances") != 0 {
		t.Error("la máquina va después del paso a mano")
	}

	if codigo := p.correr("seguir", "1"); codigo != 0 {
		t.Fatalf("seguir: código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"[ok]   montar el disco   hecho a mano\n",
		"[ok]   máquina           i-0ab1\n",
		"hecha · 3 de 3 · ejecución 0001\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}

	// Limpiar no encuentra nada que deshacer en el paso a mano.
	p.responde("aws ec2 terminate-instances --instance-ids i-0ab1"+awsAcademy, "{}")
	p.responde("aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"+awsAcademy, "")
	if codigo := p.correr("limpiar", "1", "--confirmar", "0001"); codigo != 0 {
		t.Fatalf("limpiar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if strings.Contains(p.sal.String(), "montar") {
		t.Errorf("un paso a mano no se borra:\n%s", p.sal)
	}
}

func TestUnPasoAManoEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaAMano(t, p)
	p.correr("receta", "mano", "--si", "--json")
	ls := lineasJSON(t, p.sal.String())
	fin := ls[len(ls)-1]
	parada, _ := fin["parada"].(map[string]any)
	if fin["estado"] != "a medias" || parada["paso"] != "montar" ||
		parada["manual"] != "entra en la máquina y monta el disco en /datos (vpc vpc-0a1b2c3d)" {
		t.Errorf("fin: %v", fin)
	}
}

func TestUnPasoAManoEnSecoEnElGuionYAlLeer(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaAMano(t, p)
	p.correr("receta", "mano", "--en-seco")
	if !strings.Contains(p.sal.String(), "    2  montar el disco\n       a mano: entra en la máquina y monta el disco en /datos (vpc <vpc_id>)\n") {
		t.Errorf("en seco:\n%s", p.sal)
	}
	p.correr("receta", "mano", "--en-seco", "--json")
	if l := laDe(t, lineasJSON(t, p.sal.String()), "plan", "paso", "montar"); l["manual"] == nil || l["ordenes"] != nil {
		t.Errorf("plan: %v", l)
	}
	p.correr("receta", "leer", "mano")
	if !strings.Contains(p.sal.String(), "a mano: entra en la máquina y monta el disco en {punto}") {
		t.Errorf("leer:\n%s", p.sal)
	}

	if codigo := p.correr("receta", "guion", "mano"); codigo != 0 {
		t.Fatalf("guion: código %d\n%s%s", codigo, p.sal, p.err)
	}
	guion := p.sal.String()
	for _, trozo := range []string{`a mano: entra en la máquina y monta el disco en ${PUNTO} (vpc ${VPC_ID})`, "read -r"} {
		if !strings.Contains(guion, trozo) {
			t.Errorf("falta %q en el guion:\n%s", trozo, guion)
		}
	}
	ruta := filepath.Join(t.TempDir(), "mano.sh")
	os.WriteFile(ruta, []byte(guion), 0o600)
	if out, err := exec.Command("bash", "-n", ruta).CombinedOutput(); err != nil {
		t.Errorf("el guion no pasa bash -n: %v\n%s", err, out)
	}
}

func TestComprobarDiceLosPasosAMano(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaAMano(t, p)
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-0a1b2c3d"}]}`)
	p.correr("comprobar", "mano")
	if !strings.Contains(p.sal.String(), "[--]   montar el disco   a mano: entra en la máquina y monta el disco en /datos (vpc vpc-0a1b2c3d)\n") {
		t.Errorf("comprobar:\n%s", p.sal)
	}
}

func TestElValidadorConoceLosPasosAMano(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaAMano(t, p)
	if codigo := p.correr("receta", "comprobar", "mano"); codigo != 0 || !strings.Contains(p.sal.String(), "sin errores") || strings.Contains(p.sal.String(), "montar") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	escribirPropia(t, p, "aws/recetas/mano/receta.yaml", strings.Replace(recetaAMano,
		"    manual: entra", "    orden: aws ec2 describe-vpcs\n    manual: entra", 1))
	if codigo := p.correr("receta", "comprobar", "mano"); codigo != 1 || !strings.Contains(p.sal.String(), "tiene más de una de orden, usa, calcula y manual") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	escribirPropia(t, p, "aws/recetas/mano/receta.yaml", strings.Replace(recetaAMano, "{punto} (vpc {vpc_id})", "{nada}", 1))
	if codigo := p.correr("receta", "comprobar", "mano"); codigo != 1 || !strings.Contains(p.sal.String(), "«{nada}» no es un valor ni algo guardado antes") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
}
