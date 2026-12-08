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

// -----------------------------------------------------------------------------
// Una carpeta que la receta pide llenar: «crea: sí» y la orden que se sugiere
// -----------------------------------------------------------------------------

const recetaConCarpeta = `receta: taller
titulo: con una carpeta que llenar
valores:
  proyecto: { titulo: carpeta del proyecto, tipo: carpeta, crea: sí, defecto: "~/taller-batch" }
  zip:      { titulo: el .zip de la actividad, defecto: "~/Descargas/taller4.zip" }
pasos:
  - id: ficheros
    titulo: copiar los ficheros
    explica: La aplicación viene en el adjunto de la actividad.
    manual: descomprime en {proyecto} el .zip de la actividad
    sugiere: unzip {zip} -d {proyecto}
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
`

// conRecetaConCarpeta deja la receta y un home vacío; devuelve la carpeta
// que la receta pide llenar, que todavía no existe.
func conRecetaConCarpeta(t *testing.T, p *prueba) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	conPerfiles(p)
	escribirPropia(t, p, "aws/recetas/taller/receta.yaml", recetaConCarpeta)
	p.hay = func(string) bool { return true }
	p.cuentaVacia("cloud-samu")
	return filepath.Join(home, "taller-batch")
}

func TestUnaCarpetaQueSeCreaNoBloqueaYElPasoAManoSugiereLaOrden(t *testing.T) {
	p := nuevaPrueba(t)
	carpeta := conRecetaConCarpeta(t, p)
	if codigo := p.correr("receta", "taller", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001\n" +
		"[--]   copiar los ficheros   a mano: descomprime en " + carpeta + " el .zip de la actividad\n" +
		"       $ unzip ~/Descargas/taller4.zip -d " + carpeta + "\n" +
		"parada en «copiar los ficheros» · hazlo y sigue con: nubeiro seguir 0001\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if info, err := os.Stat(carpeta); err != nil || !info.IsDir() {
		t.Errorf("al llegar al paso a mano la carpeta ya está: %v", err)
	}
	if codigo := p.correr("seguir", "1"); codigo != 0 || !strings.Contains(p.sal.String(), "hecha · 2 de 2 · ejecución 0001\n") {
		t.Errorf("seguir: código %d\n%s%s", codigo, p.sal, p.err)
	}
	// Limpiar no toca la carpeta: lo de dentro es de quien lo copió.
	p.responde("aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"+awsAcademy, "")
	if codigo := p.correr("limpiar", "1", "--confirmar", "0001"); codigo != 0 {
		t.Fatalf("limpiar: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if _, err := os.Stat(carpeta); err != nil {
		t.Errorf("limpiar se llevó la carpeta: %v", err)
	}
}

func TestLaOrdenSugeridaEnJSON(t *testing.T) {
	p := nuevaPrueba(t)
	carpeta := conRecetaConCarpeta(t, p)
	p.correr("receta", "taller", "--si", "--json")
	ls := lineasJSON(t, p.sal.String())
	parada, _ := ls[len(ls)-1]["parada"].(map[string]any)
	if parada["sugiere"] != "unzip ~/Descargas/taller4.zip -d "+carpeta {
		t.Errorf("fin: %v", ls[len(ls)-1])
	}
	if l := laDe(t, ls, "a mano", "paso", "ficheros"); l["sugiere"] != "unzip ~/Descargas/taller4.zip -d "+carpeta {
		t.Errorf("evento: %v", l)
	}
}

func TestLaOrdenSugeridaEnSecoAlLeerYEnElGuion(t *testing.T) {
	p := nuevaPrueba(t)
	carpeta := conRecetaConCarpeta(t, p)
	if codigo := p.correr("receta", "taller", "--en-seco"); codigo != 0 {
		t.Fatalf("en seco: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "       a mano: descomprime en "+carpeta+" el .zip de la actividad\n       $ unzip ~/Descargas/taller4.zip -d "+carpeta+"\n") {
		t.Errorf("en seco:\n%s", p.sal)
	}
	p.correr("receta", "taller", "--en-seco", "--json")
	if l := laDe(t, lineasJSON(t, p.sal.String()), "plan", "paso", "ficheros"); l["sugiere"] != "unzip ~/Descargas/taller4.zip -d "+carpeta {
		t.Errorf("plan: %v", l)
	}
	// En seco no se lanza ni se crea nada.
	if _, err := os.Stat(carpeta); err == nil {
		t.Error("en seco no se crea la carpeta")
	}
	p.correr("receta", "leer", "taller")
	if !strings.Contains(p.sal.String(), "a mano: descomprime en {proyecto} el .zip de la actividad\n") || !strings.Contains(p.sal.String(), "$ unzip {zip} -d {proyecto}\n") {
		t.Errorf("leer:\n%s", p.sal)
	}
	if codigo := p.correr("receta", "guion", "taller"); codigo != 0 {
		t.Fatalf("guion: código %d\n%s%s", codigo, p.sal, p.err)
	}
	guion := p.sal.String()
	for _, trozo := range []string{`mkdir -p "${PROYECTO}"`, `a mano: descomprime en ${PROYECTO} el .zip de la actividad`, `echo "  unzip ${ZIP} -d ${PROYECTO}"`} {
		if !strings.Contains(guion, trozo) {
			t.Errorf("falta %q en el guion:\n%s", trozo, guion)
		}
	}
	ruta := filepath.Join(t.TempDir(), "taller.sh")
	os.WriteFile(ruta, []byte(guion), 0o600)
	if out, err := exec.Command("bash", "-n", ruta).CombinedOutput(); err != nil {
		t.Errorf("el guion no pasa bash -n: %v\n%s", err, out)
	}
}

func TestElValidadorConoceCreaYSugiere(t *testing.T) {
	p := nuevaPrueba(t)
	conRecetaConCarpeta(t, p)
	if codigo := p.correr("receta", "comprobar", "taller"); codigo != 0 || !strings.Contains(p.sal.String(), "sin errores") {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, c := range []struct{ viejo, nuevo, dice string }{
		{`zip:      { titulo: el .zip de la actividad,`, `zip:      { titulo: el .zip de la actividad, crea: sí,`, "«crea» solo vale en un valor de tipo carpeta"},
		{"    manual: descomprime en {proyecto} el .zip de la actividad\n", "    orden: aws ec2 describe-vpcs\n", "«sugiere» solo va en un paso a mano"},
		{"unzip {zip} -d {proyecto}", "unzip {nada}", "«{nada}» no es un valor ni algo guardado antes"},
	} {
		escribirPropia(t, p, "aws/recetas/taller/receta.yaml", strings.Replace(recetaConCarpeta, c.viejo, c.nuevo, 1))
		if codigo := p.correr("receta", "comprobar", "taller"); codigo != 1 || !strings.Contains(p.sal.String(), c.dice) {
			t.Errorf("%s: código %d\n%s%s", c.dice, codigo, p.sal, p.err)
		}
	}
}

// -----------------------------------------------------------------------------
// Dentro de una receta, los pasos de una pieza respetan su «cuando»
// -----------------------------------------------------------------------------

const piezaDosCaminos = `pieza: red-de-una-forma
titulo: crear una red de una de dos formas
valores:
  red_nombre: { titulo: red · nombre, defecto: red }
  grande:     { titulo: grande, tipo: si_no, defecto: no }
pasos:
  - id: normal
    titulo: red normal
    cuando: no grande
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={red_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/24
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: grande
    titulo: red grande
    cuando: grande
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={red_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block 10.0.0.0/16
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
`

const recetaConPiezaDeDosCaminos = `receta: red-grande
titulo: una red grande
pasos:
  - id: red
    titulo: red
    usa: red-de-una-forma
    con: { red_nombre: cloud-samu, grande: sí }
`

// La pieza registra o crea de una forma o de otra según un sí/no: dentro de
// una receta se hace solo la que toca, como cuando la pieza se lanza sola.
func TestDentroDeUnaRecetaLosPasosDeUnaPiezaRespetanSuCuando(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	escribirPropia(t, p, "aws/piezas/red-de-una-forma.yaml", piezaDosCaminos)
	escribirPropia(t, p, "aws/recetas/red-grande/receta.yaml", recetaConPiezaDeDosCaminos)
	p.hay = func(string) bool { return true }
	p.cuentaVacia("cloud-samu")
	p.responde("aws ec2 create-vpc --cidr-block 10.0.0.0/16"+awsAcademy, `{"Vpc":{"VpcId":"vpc-grande"}}`)

	if codigo := p.correr("receta", "red-grande", "--en-seco"); codigo != 0 {
		t.Fatalf("en seco: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if strings.Contains(p.sal.String(), "10.0.0.0/24") || !strings.Contains(p.sal.String(), "aws ec2 create-vpc --cidr-block 10.0.0.0/16") {
		t.Errorf("en seco sale la forma que no toca:\n%s", p.sal)
	}

	if codigo := p.correr("receta", "red-grande", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "10.0.0.0/24") != 0 || cuantasPedidas(p.doble, "create-vpc --cidr-block 10.0.0.0/16") != 1 {
		t.Errorf("se lanzó la forma que no toca:\n%s", p.sal)
	}
	if !strings.Contains(p.sal.String(), "vpc-grande") || strings.Contains(p.sal.String(), "red normal") {
		t.Errorf("salida:\n%s", p.sal)
	}

	if codigo := p.correr("receta", "guion", "red-grande"); codigo != 0 {
		t.Fatalf("guion: código %d\n%s%s", codigo, p.sal, p.err)
	}
	// El guion lo decide al correr, con el sí/no que le da la receta.
	guion := p.sal.String()
	for _, trozo := range []string{"GRANDE=\"sí\"\n", "if [ \"$GRANDE\" != 'sí' ]; then\n", "if [ \"$GRANDE\" = 'sí' ]; then\n"} {
		if !strings.Contains(guion, trozo) {
			t.Errorf("falta %q en el guion:\n%s", trozo, guion)
		}
	}
	ruta := filepath.Join(t.TempDir(), "red.sh")
	os.WriteFile(ruta, []byte(guion), 0o600)
	if out, err := exec.Command("bash", "-n", ruta).CombinedOutput(); err != nil {
		t.Errorf("el guion no pasa bash -n: %v\n%s", err, out)
	}
}
