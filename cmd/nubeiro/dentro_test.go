package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// conSSM contesta a una pieza que lanza un guion dentro de i-1 por ssm.
func conSSM(p *prueba, pieza, estado, dicho string) {
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde("aws ssm describe-instance-information --filters Key=InstanceIds,Values=i-1"+awsAcademy, `{"InstanceInformationList":[{"PingStatus":"Online"}]}`)
	fichero := filepath.Join(p.rutas.Ejecuciones, "0001", "ficheros", pieza+".json")
	p.responde("aws ssm send-command --instance-ids i-1 --document-name AWS-RunShellScript --parameters file://"+fichero+awsAcademy, `{"Command":{"CommandId":"c-1"}}`)
	r, _ := json.Marshal(map[string]string{"Status": estado, "StandardOutputContent": dicho, "StandardErrorContent": ""})
	p.doble.Respuestas["aws ssm get-command-invocation --command-id c-1 --instance-id i-1"+awsAcademy] = orden.Respuesta{Salida: r}
}

// guionEnviado descifra el guion que la pieza mandó a la máquina.
func guionEnviado(t *testing.T, p *prueba, pieza string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(p.rutas.Ejecuciones, "0001", "ficheros", pieza+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ Commands []string }
	if err := json.Unmarshal(b, &m); err != nil || len(m.Commands) != 1 {
		t.Fatalf("parámetros de ssm: %v\n%s", err, b)
	}
	campos := strings.Fields(m.Commands[0])
	if len(campos) != 7 || campos[0] != "echo" || strings.Join(campos[2:], " ") != "| base64 -d | bash" {
		t.Fatalf("orden de ssm: %q", m.Commands[0])
	}
	guion, err := base64.StdEncoding.DecodeString(campos[1])
	if err != nil {
		t.Fatal(err)
	}
	return string(guion)
}

func TestMontarUnDiscoDentroDeLaMaquina(t *testing.T) {
	p := nuevaPrueba(t)
	conSSM(p, "disco-montar", "Success", "--- lsblk -f\nxvdf ext4\n--- df -h /mnt/disco_aux\n/dev/xvdf  7.8G  /mnt/disco_aux\n")
	if codigo := p.correr("pieza", "disco-montar", "--valor", "maquina_id=i-1", "--valor", "punto=/mnt/disco_aux", "--valor", "fs=ext4", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	// Lo que dijo la máquina sale entero: la primera línea en su fila y el
	// resto debajo.
	want := "" +
		"[ok]   lo que dijo              --- lsblk -f\n" +
		"       xvdf ext4\n" +
		"       --- df -h /mnt/disco_aux\n" +
		"       /dev/xvdf  7.8G  /mnt/disco_aux\n" +
		"hecha · 3 de 3 · ejecución 0001\n"
	if !strings.HasSuffix(p.sal.String(), want) {
		t.Errorf("salida:\n%s\nquiero al final:\n%s", p.sal, want)
	}
	guion := guionEnviado(t, p, "disco-montar")
	for _, trozo := range []string{`for d in "/dev/sdf" /dev/sdf /dev/xvdf /dev/nvme1n1; do`, "mkfs.ext4 \"$DISCO\"", `mkdir -p "/mnt/disco_aux"`, "defaults,nofail 0 2"} {
		if !strings.Contains(guion, trozo) {
			t.Errorf("falta %q en el guion:\n%s", trozo, guion)
		}
	}
	if strings.Contains(guion, "{") && !strings.Contains(guion, "${") {
		t.Errorf("queda algo sin sustituir:\n%s", guion)
	}
}

func TestSiLoDeDentroFallaSeDiceLoQueDijo(t *testing.T) {
	p := nuevaPrueba(t)
	conSSM(p, "disco-montar", "Failed", "no encuentro el disco /dev/sdf: mira que esté adjuntado a la máquina\nNAME SIZE\nxvda 8G\n")
	if codigo := p.correr("pieza", "disco-montar", "--valor", "maquina_id=i-1", "--si"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ERR] :: PASO_FALLO :: paso: formatear y montar · reason: la espera terminó en «Failed»: no encuentro el disco /dev/sdf: mira que esté adjuntado a la máquina") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestLasPiezasDeMaquinaMandanSuGuion(t *testing.T) {
	casos := map[string]struct {
		valores []string
		trozos  []string
	}{
		"disco-crecer":       {[]string{"punto=/"}, []string{`PUNTO="/"`, "xfs_growfs", "resize2fs", "growpart"}},
		"maquina-por-dentro": {[]string{"servicios=httpd sshd"}, []string{"for s in httpd sshd; do", "nproc", "free -h", "lsblk"}},
		"maquina-carga":      {[]string{"segundos=120"}, []string{"SEGUNDOS=120", "timeout \"$SEGUNDOS\"", "yes > /dev/null"}},
	}
	for pieza, c := range casos {
		p := nuevaPrueba(t)
		conSSM(p, pieza, "Success", "hecho\n")
		args := []string{"pieza", pieza, "--valor", "maquina_id=i-1", "--si"}
		for _, v := range c.valores {
			args = append(args, "--valor", v)
		}
		if codigo := p.correr(args...); codigo != 0 {
			t.Errorf("%s: código %d\n%s%s", pieza, codigo, p.sal, p.err)
			continue
		}
		guion := guionEnviado(t, p, pieza)
		for _, trozo := range c.trozos {
			if !strings.Contains(guion, trozo) {
				t.Errorf("%s: falta %q en el guion:\n%s", pieza, trozo, guion)
			}
		}
		// El guion, ya con sus valores, es bash que se entiende.
		ruta := filepath.Join(t.TempDir(), pieza+".sh")
		os.WriteFile(ruta, []byte(guion), 0o600)
		if out, err := bashN(ruta); err != nil {
			t.Errorf("%s: no pasa bash -n: %v\n%s", pieza, err, out)
		}
	}
}

func bashN(ruta string) ([]byte, error) { return exec.Command("bash", "-n", ruta).CombinedOutput() }

// Por ssh, lo mismo que por ssm: el guion de la pieza, con sus valores, entra
// por la entrada estándar y corre como root.
func TestEntrarConElGuionDeUnaPieza(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	linea := sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3") + " sudo bash -s"
	p.responde(linea, "--- lsblk -f\nxvdf ext4\n")
	if codigo := p.correr("entrar", "ec2-web", "--pieza", "disco-montar", "--valor", "punto=/mnt/disco_aux", "--valor", "fs=ext4"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.HasSuffix(p.sal.String(), "--- lsblk -f\nxvdf ext4\n") {
		t.Errorf("no sale lo que dijo la máquina:\n%s", p.sal)
	}
	guion := p.doble.Entradas[linea]
	for _, trozo := range []string{"mkfs.ext4 \"$DISCO\"", `mkdir -p "/mnt/disco_aux"`} {
		if !strings.Contains(guion, trozo) {
			t.Errorf("falta %q en lo que entró por ssh:\n%s", trozo, guion)
		}
	}

	if codigo := p.correr("entrar", "ec2-web", "--pieza", "vpc-crear"); codigo != 1 ||
		!strings.Contains(p.err.String(), "[ERR] :: SIN_GUION :: pieza: vpc-crear · reason: esa pieza no lleva un guion para dentro de una máquina (vpc-crear.sh)") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("entrar", "ec2-web", "--pieza", "disco-montar", "--valor", "fs=fat"); codigo != 2 || !strings.Contains(p.err.String(), "VALOR_NO_VALE") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestEntrarConUnGuionTuyo(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	linea := sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3") + " sudo bash -s"
	p.doble.Respuestas[linea] = orden.Respuesta{Salida: []byte("hola\n"), Codigo: 2}
	mio := filepath.Join(t.TempDir(), "mio.sh")
	os.WriteFile(mio, []byte("echo hola; exit 2\n"), 0o600)
	if codigo := p.correr("entrar", "ec2-web", "--guion", mio); codigo != 1 {
		t.Fatalf("un guion que acaba mal es un 1: código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.doble.Entradas[linea] != "echo hola; exit 2\n" || !strings.Contains(p.sal.String(), "hola\n") ||
		!strings.Contains(p.err.String(), "[ERR] :: ORDEN_FALLA :: máquina: ec2-web · salida: 2") {
		t.Errorf("entrada %q\n%s%s", p.doble.Entradas[linea], p.sal, p.err)
	}
}
