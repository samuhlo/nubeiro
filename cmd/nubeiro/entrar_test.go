package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/clave"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// conMaquinas da una cuenta con una máquina pública, una privada y una
// parada, y las claves de las dos primeras en ~/.ssh (la del lab, abierta).
func conMaquinas(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde("aws ec2 describe-instances"+awsAcademy, `{"Reservations":[{"Instances":[
		{"InstanceId":"i-pub","State":{"Name":"running"},"PublicIpAddress":"54.1.2.3","PrivateIpAddress":"10.0.1.10","KeyName":"vockey","Tags":[{"Key":"Name","Value":"ec2-web"}]},
		{"InstanceId":"i-priv","State":{"Name":"running"},"PrivateIpAddress":"10.0.2.10","KeyName":"clave-privada","Tags":[{"Key":"Name","Value":"ec2-privada"}]},
		{"InstanceId":"i-parada","State":{"Name":"stopped"},"PrivateIpAddress":"10.0.1.11","KeyName":"vockey","Tags":[{"Key":"Name","Value":"ec2-parada"}]},
		{"InstanceId":"i-otra","State":{"Name":"running"},"PublicIpAddress":"54.9.9.9","PrivateIpAddress":"10.0.1.12","KeyName":"perdida","Tags":[{"Key":"Name","Value":"ec2-otra"}]},
		{"InstanceId":"i-gemela1","State":{"Name":"running"},"PublicIpAddress":"54.7.7.1","KeyName":"vockey","Tags":[{"Key":"Name","Value":"gemela"}]},
		{"InstanceId":"i-gemela2","State":{"Name":"running"},"PublicIpAddress":"54.7.7.2","KeyName":"vockey","Tags":[{"Key":"Name","Value":"gemela"}]}]}]}`)
	ssh := filepath.Join(p.home, ".ssh")
	os.MkdirAll(ssh, 0o700)
	os.WriteFile(filepath.Join(ssh, "labsuser.pem"), []byte("clave"), 0o644)
	os.WriteFile(filepath.Join(ssh, "clave-privada.pem"), []byte("clave"), 0o600)
}

// sshA es la orden de ssh que nubeiro arma para una máquina.
func sshA(p *prueba, clave, id, destino string) string {
	return "ssh -i " + filepath.Join(p.home, ".ssh", clave) + " -o IdentitiesOnly=yes -o HostKeyAlias=" + id +
		" -o UserKnownHostsFile=" + filepath.Join(p.rutas.Estado, "ssh", "hosts") + " -o StrictHostKeyChecking=accept-new " + destino
}

func TestEntrarEnUnaMaquinaPorSuNombre(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	linea := sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3")
	p.responde(linea, "")
	if codigo := p.correr("entrar", "ec2-web", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · academy · us-east-1 · 4712…8830 · entrar · ec2-web\n" +
		"[ok]   máquina   i-pub · 54.1.2.3                       [EC2]\n" +
		"[ok]   clave     ~/.ssh/labsuser.pem · permisos a 600   [vockey]\n" +
		"       $ " + linea + "\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if p.doble.Pedidas[len(p.doble.Pedidas)-1] != linea {
		t.Errorf("no se lanzó ssh: %v", p.doble.Pedidas)
	}
	// BLINDAJE -> ssh no acepta una clave que otros pueden leer.
	if info, _ := os.Stat(filepath.Join(p.home, ".ssh", "labsuser.pem")); info.Mode().Perm() != 0o600 {
		t.Errorf("permisos de la clave: %v", info.Mode().Perm())
	}
}

func TestEntrarConUnaOrdenLaLanzaDentro(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	linea := sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3") + " systemctl is-active httpd -l"
	p.responde(linea, "")
	if codigo := p.correr("entrar", "i-pub", "--", "systemctl", "is-active", "httpd", "-l"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.doble.Pedidas[len(p.doble.Pedidas)-1] != linea {
		t.Errorf("pedidas: %v", p.doble.Pedidas)
	}
	// Una orden que acaba mal dentro es un 1, con su salida.
	p.doble.Respuestas[linea] = orden.Respuesta{Codigo: 3}
	if codigo := p.correr("entrar", "i-pub", "--", "systemctl", "is-active", "httpd", "-l"); codigo != 1 ||
		!strings.Contains(p.err.String(), "[ERR] :: ORDEN_FALLA :: máquina: ec2-web · salida: 3") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestEntrarEnSecoNoLanzaNiTocaLaClave(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	if codigo := p.correr("entrar", "ec2-web", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "       $ "+sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3")+"\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
	for _, pedida := range p.doble.Pedidas {
		if strings.HasPrefix(pedida, "ssh") {
			t.Errorf("en seco no se entra: %s", pedida)
		}
	}
	if info, _ := os.Stat(filepath.Join(p.home, ".ssh", "labsuser.pem")); info.Mode().Perm() != 0o644 {
		t.Errorf("en seco no se toca la clave: %v", info.Mode().Perm())
	}
}

func TestEntrarEnUnaPrivadaPorOtra(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	if codigo := p.correr("entrar", "ec2-privada"); codigo != 1 {
		t.Errorf("código %d", codigo)
	}
	want := "[ERR] :: SIN_IP_PUBLICA :: máquina: ec2-privada · reason: no tiene ip pública; entra a través de otra que sí: nubeiro entrar ec2-privada --por <máquina>\n"
	if p.err.String() != want {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}

	if codigo := p.correr("entrar", "ec2-privada", "--por", "ec2-web", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	salto := "'ProxyCommand=" + sshA(p, "labsuser.pem", "i-pub", "-W %h:%p ec2-user@54.1.2.3") + "'"
	linea := "ssh -i " + filepath.Join(p.home, ".ssh", "clave-privada.pem") + " -o IdentitiesOnly=yes -o HostKeyAlias=i-priv" +
		" -o UserKnownHostsFile=" + filepath.Join(p.rutas.Estado, "ssh", "hosts") + " -o StrictHostKeyChecking=accept-new -o " + salto + " ec2-user@10.0.2.10"
	if !strings.Contains(p.sal.String(), "       $ "+linea+"\n") {
		t.Errorf("falta:\n%s\nen:\n%s", linea, p.sal)
	}
	if !strings.Contains(p.sal.String(), "[ok]   por       ec2-web · i-pub · 54.1.2.3") {
		t.Errorf("no dice por dónde salta:\n%s", p.sal)
	}
}

// BLINDAJE -> El ProxyCommand lo lee un shell: una clave en una carpeta con
// espacios no puede partir la orden del salto.
func TestElSaltoCitaUnaClaveConEspacios(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	// Las claves, en un home cuyo nombre lleva un espacio.
	casa := filepath.Join(t.TempDir(), "mi casa")
	os.MkdirAll(filepath.Join(casa, ".ssh"), 0o700)
	for _, clave := range []string{"labsuser.pem", "clave-privada.pem"} {
		os.WriteFile(filepath.Join(casa, ".ssh", clave), []byte("clave"), 0o600)
	}
	p.home = casa
	p.correr("entrar", "ec2-privada", "--por", "ec2-web")
	lanzada := p.doble.Pedidas[len(p.doble.Pedidas)-1]
	if !strings.Contains(lanzada, "ProxyCommand=ssh -i '"+filepath.Join(casa, ".ssh", "labsuser.pem")+"' -o IdentitiesOnly=yes") {
		t.Errorf("la clave del salto no va citada:\n%s", lanzada)
	}
}

func TestEntrarDiceLoQueFalta(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	casos := []struct {
		args  []string
		want  string
		salir int
	}{
		{[]string{"entrar", "ec2-parada"}, "[ERR] :: MAQUINA_PARADA :: máquina: ec2-parada · reason: está «stopped»; arráncala con: nubeiro pieza maquina-arrancar --valor maquina_id=i-parada --si", 1},
		{[]string{"entrar", "ec2-otra"}, "[ERR] :: SIN_CLAVE :: máquina: ec2-otra · clave: perdida · reason: no encuentro el fichero de la clave «perdida» (./perdida.pem, ~/.ssh/perdida.pem, ~/Downloads/perdida.pem, ~/Descargas/perdida.pem); dilo con --clave <fichero>", 1},
		{[]string{"entrar", "nadie"}, "[ERR] :: NO_EXISTE :: máquina: nadie · reason: no hay ninguna máquina «nadie»; mira «nubeiro ver maquina»", 1},
		{[]string{"entrar", "gemela"}, "[ERR] :: VARIAS :: máquina: gemela · reason: hay 2 que se llaman así: i-gemela1, i-gemela2; di cuál por su id", 1},
		{[]string{"entrar"}, "[ERR] :: FALTA_MAQUINA :: reason: di en cuál: nubeiro entrar <máquina> [--por <máquina>] [-- orden]", 2},
	}
	for _, c := range casos {
		if codigo := p.correr(c.args...); codigo != c.salir || strings.TrimSpace(p.err.String()) != c.want {
			t.Errorf("%v: código %d\n%s\nquiero:\n%s", c.args, codigo, p.err, c.want)
		}
	}
}

func TestEntrarConOtraClaveYOtroUsuario(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	mia := filepath.Join(t.TempDir(), "mia.pem")
	os.WriteFile(mia, []byte("clave"), 0o600)
	if codigo := p.correr("entrar", "ec2-otra", "--clave", mia, "--usuario", "ubuntu", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "$ ssh -i "+mia+" -o IdentitiesOnly=yes -o HostKeyAlias=i-otra ") || !strings.HasSuffix(p.sal.String(), " ubuntu@54.9.9.9\n") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

func TestSiSshNoConectaLoDice(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	p.doble.Respuestas[sshA(p, "labsuser.pem", "i-pub", "ec2-user@54.1.2.3")] = orden.Respuesta{Codigo: 255}
	if codigo := p.correr("entrar", "ec2-web"); codigo != 1 ||
		!strings.Contains(p.err.String(), "[ERR] :: NO_SE_ENTRA :: máquina: ec2-web · reason: ssh no ha podido conectar; mira que su grupo de seguridad deje el 22 desde tu ip") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestCopiarFicherosAUnaMaquinaYDesdeElla(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	base := "scp -i " + filepath.Join(p.home, ".ssh", "labsuser.pem") + " -o IdentitiesOnly=yes -o HostKeyAlias=i-pub" +
		" -o UserKnownHostsFile=" + filepath.Join(p.rutas.Estado, "ssh", "hosts") + " -o StrictHostKeyChecking=accept-new "
	subir := base + "index.html styles.css ec2-user@54.1.2.3:/home/ec2-user/"
	p.responde(subir, "")
	if codigo := p.correr("copiar", "ec2-web", "index.html", "styles.css", ":/home/ec2-user/", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.doble.Pedidas[len(p.doble.Pedidas)-1] != subir || !strings.Contains(p.sal.String(), "       $ "+subir+"\n") {
		t.Errorf("pedidas: %v\n%s", p.doble.Pedidas, p.sal)
	}
	bajar := base + "ec2-user@54.1.2.3:/var/log/cloud-init-output.log ."
	p.responde(bajar, "")
	if codigo := p.correr("copiar", "ec2-web", ":/var/log/cloud-init-output.log", "."); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.doble.Pedidas[len(p.doble.Pedidas)-1] != bajar {
		t.Errorf("pedidas: %v", p.doble.Pedidas)
	}
	if codigo := p.correr("copiar", "ec2-web", "index.html", "/home/ec2-user/"); codigo != 2 ||
		!strings.Contains(p.err.String(), "[ERR] :: FALTA_DESTINO :: reason: lo que está en la máquina empieza por «:»") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

// claveRSA escribe una clave privada de verdad en ruta y devuelve la huella
// que daría la nube de su par (sha1 de la clave en pkcs8).
func claveRSA(t *testing.T, ruta string) string {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Dir(ruta), 0o700)
	if err := os.WriteFile(ruta, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)}), 0o600); err != nil {
		t.Fatal(err)
	}
	pkcs8, _ := x509.MarshalPKCS8PrivateKey(k)
	return clave.ConDosPuntos(sha1.Sum(pkcs8))
}

const huellaDeVockey = "aws ec2 describe-key-pairs --key-names vockey" + awsAcademy

// GUARD -> Visto en el lab: en Descargas había un labsuser.pem de otro lab;
// ssh contestaba «Permission denied (publickey)» y nubeiro mandaba a mirar
// el grupo de seguridad.
func TestEntrarNoUsaUnaClaveQueNoEsLaDeLaMaquina(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	claveRSA(t, filepath.Join(p.home, ".ssh", "labsuser.pem"))
	p.responde(huellaDeVockey, `{"KeyPairs":[{"KeyName":"vockey","KeyFingerprint":"69:ce:7b:b6:d7:44:86:48:d8:0c:3f:4b:3c:3e:d0:6a:e1:9f:d3:7b"}]}`)
	if codigo := p.correr("entrar", "ec2-web"); codigo != 1 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "[ERR] :: CLAVE_NO_VALE :: máquina: ec2-web · clave: vockey · reason: ~/.ssh/labsuser.pem no es la clave «vockey» de esta cuenta: su huella no coincide; baja la de este lab (AWS Details › Download PEM) o di cuál es con --clave <fichero>\n"
	if p.err.String() != want {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}
	for _, l := range p.doble.Pedidas {
		if strings.HasPrefix(l, "ssh ") {
			t.Errorf("se lanzó ssh con una clave que no es: %s", l)
		}
	}

	// Dicha a mano tampoco vale si no es.
	otra := filepath.Join(t.TempDir(), "otra.pem")
	claveRSA(t, otra)
	if codigo := p.correr("entrar", "ec2-web", "--clave", otra); codigo != 1 || !strings.Contains(p.err.String(), "[ERR] :: CLAVE_NO_VALE :: máquina: ec2-web · clave: vockey · reason: "+otra+" no es la clave «vockey»") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestEntrarEligeElFicheroCuyaHuellaCoincide(t *testing.T) {
	p := nuevaPrueba(t)
	conMaquinas(t, p)
	claveRSA(t, filepath.Join(p.home, ".ssh", "labsuser.pem"))
	huella := claveRSA(t, filepath.Join(p.home, "Downloads", "labsuser.pem"))
	p.responde(huellaDeVockey, `{"KeyPairs":[{"KeyName":"vockey","KeyFingerprint":"`+huella+`"}]}`)
	if codigo := p.correr("entrar", "ec2-web", "--en-seco"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   clave     ~/Downloads/labsuser.pem · es la de vockey   [vockey]\n") ||
		!strings.Contains(p.sal.String(), "$ ssh -i "+filepath.Join(p.home, "Downloads", "labsuser.pem")+" ") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
