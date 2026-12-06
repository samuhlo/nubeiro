package valores

import (
	"errors"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

var etiquetasAws = archivo.Etiquetas{
	Opcion: "--tag-specifications",
	Forma:  "ResourceType={tipo},Tags=[{lista}]",
	Una:    "{Key={clave},Value={valor}}",
}

func entorno(t *testing.T) *Entorno {
	t.Helper()
	f := nuevo(t)
	f.prov.Etiquetas = etiquetasAws
	return &Entorno{
		Form:      f,
		Guardados: map[string]any{"vpc_id": "vpc-0a1b", "etiqueta": map[string]any{"Key": "Owner", "Value": "samuel_l"}},
		Cuenta:    "471200008830",
		Region:    "us-east-1",
	}
}

func sustituir(t *testing.T, e *Entorno, texto string) string {
	t.Helper()
	r, err := e.Sustituir(texto)
	if err != nil {
		t.Fatalf("Sustituir(%q): %v", texto, err)
	}
	return r
}

func TestSustituirValoresGuardadosYPropias(t *testing.T) {
	e := entorno(t)
	casos := map[string]string{
		"aws ec2 create-vpc --cidr-block {vpc_cidr}":                   "aws ec2 create-vpc --cidr-block 10.0.0.0/16",
		"aws ec2 wait vpc-available --vpc-ids {vpc_id}":                "aws ec2 wait vpc-available --vpc-ids vpc-0a1b",
		"aws s3api create-bucket --bucket b-{cuenta.fin} --x {cuenta}": "aws s3api create-bucket --bucket b-8830 --x 471200008830",
		"echo {perfil.alumno} {region}":                                "echo samuel_l us-east-1",
		"echo {patron:subred:Privada}":                                 "echo Subred-Privada-samuel_l",
		"aws ec2 authorize --port {puertos}":                           "aws ec2 authorize --port 22 80",
		"aws x --filters Name=tag:Name,Values={vpc_nombre}":            "aws x --filters Name=tag:Name,Values=VPC-samuel_l",
	}
	for texto, want := range casos {
		if got := sustituir(t, e, texto); got != want {
			t.Errorf("%q →\n %q\nquiero\n %q", texto, got, want)
		}
	}
}

func TestSustituirCitaLoQueLleva(t *testing.T) {
	e := entorno(t)
	e.Form.Cambiar("vpc_nombre", "cloud samu")
	casos := map[string]string{
		"aws x --filters Name=tag:Name,Values={vpc_nombre}": "aws x --filters Name=tag:Name,Values='cloud samu'",
		"aws x --description '{vpc_nombre} de prueba'":      "aws x --description 'cloud samu de prueba'",
		`aws x --d "{vpc_nombre}"`:                          `aws x --d "cloud samu"`,
		"aws x --ports '{puertos}'":                         "aws x --ports '22,80'",
	}
	for texto, want := range casos {
		if got := sustituir(t, e, texto); got != want {
			t.Errorf("%q →\n %q\nquiero\n %q", texto, got, want)
		}
	}
	e.Form.Cambiar("vpc_nombre", "it's")
	if got := sustituir(t, e, "echo '{vpc_nombre}'"); got != `echo 'it'\''s'` {
		t.Errorf("comilla dentro de comillas: %q", got)
	}
}

func TestSustituirElementoYEscenario(t *testing.T) {
	e := entorno(t)
	e.Elemento, e.HayElemento = map[string]any{"Key": "Owner", "Value": "samuel_l"}, true
	if got := sustituir(t, e, "aws x --k {elemento.Key} --v {elemento.Value}"); got != "aws x --k Owner --v samuel_l" {
		t.Errorf("elemento: %q", got)
	}
	e.Elemento = "80"
	if got := sustituir(t, e, "aws x --port {elemento}"); got != "aws x --port 80" {
		t.Errorf("elemento: %q", got)
	}
	e.Escenario = "standard-ia"
	if got := sustituir(t, e, "almacenamiento.{escenario}"); got != "almacenamiento.standard-ia" {
		t.Errorf("escenario: %q", got)
	}
}

func TestSustituirEtiquetas(t *testing.T) {
	e := entorno(t)
	e.Form.ElegirVariante("lab-9-pasos")
	got := sustituir(t, e, "aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}")
	want := "aws ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=cloud-samu},{Key=Owner,Value=samuel_l}]'"
	if got != want {
		t.Errorf("etiquetas:\n %q\nquiero\n %q", got, want)
	}
	got = sustituir(t, e, "aws ec2 create-subnet {etiquetas:subnet:publica_nombre}")
	if !strings.Contains(got, "ResourceType=subnet,Tags=[{Key=Name,Value=cloud-publica},{Key=Owner,Value=samuel_l}]") {
		t.Errorf("etiquetas con nombre: %q", got)
	}
	got = sustituir(t, e, "aws ec2 create-route-table {etiquetas:route-table}")
	if !strings.Contains(got, "ResourceType=route-table,Tags=[{Key=Owner,Value=samuel_l}]") {
		t.Errorf("etiquetas sin nombre: %q", got)
	}
}

func TestSustituirFichero(t *testing.T) {
	e := entorno(t)
	escritos := map[string]string{}
	e.LeerFichero = func(nombre string) ([]byte, error) {
		switch nombre {
		case "user-data.sh":
			return []byte("#!/bin/bash\necho \"${HOME} {perfil.alumno}\" > /var/www/html/index.html\n"), nil
		case "mrap.json":
			return []byte(`{"Name": "{vpc_nombre}", "Regions": [{"Bucket": "b-{cuenta.fin}"}]}`), nil
		}
		return nil, errors.New("no existe")
	}
	e.EscribirFichero = func(nombre string, datos []byte) (string, error) {
		escritos[nombre] = string(datos)
		return "/estado/ejecuciones/0007/ficheros/" + nombre, nil
	}
	got := sustituir(t, e, "aws ec2 run-instances --user-data file://{fichero:user-data.sh}")
	if got != "aws ec2 run-instances --user-data file:///estado/ejecuciones/0007/ficheros/user-data.sh" {
		t.Errorf("fichero: %q", got)
	}
	if escritos["user-data.sh"] != "#!/bin/bash\necho \"${HOME} samuel_l\" > /var/www/html/index.html\n" {
		t.Errorf("user-data escrito: %q", escritos["user-data.sh"])
	}
	sustituir(t, e, "aws s3control x --details file://{fichero:mrap.json}")
	if escritos["mrap.json"] != `{"Name": "VPC-samuel_l", "Regions": [{"Bucket": "b-8830"}]}` {
		t.Errorf("json escrito: %q", escritos["mrap.json"])
	}
}

func TestSustituirMiIPSoloSiHaceFaltaYUnaVez(t *testing.T) {
	e := entorno(t)
	llamadas := 0
	e.MiIP = func() (string, error) { llamadas++; return "83.44.12.7", nil }
	sustituir(t, e, "aws x --vpc {vpc_id}")
	if llamadas != 0 {
		t.Error("no hacía falta la ip")
	}
	got := sustituir(t, e, "aws ec2 authorize --cidr {mi_ip}")
	sustituir(t, e, "aws ec2 authorize --cidr {mi_ip}")
	if got != "aws ec2 authorize --cidr 83.44.12.7/32" || llamadas != 1 {
		t.Errorf("got %q, llamadas %d", got, llamadas)
	}
}

func TestSustituirLoQueNoSeSabeTodavia(t *testing.T) {
	e := entorno(t)
	if _, err := e.Sustituir("aws ec2 x --subnet {subred_id}"); err == nil || err.Error() != "«{subred_id}» no se sabe todavía: ningún paso anterior lo ha guardado" {
		t.Errorf("error = %v", err)
	}
	e.Pendiente = true
	e.Cuenta = ""
	if got := sustituir(t, e, "aws ec2 x --subnet {subred_id} --b b-{cuenta.fin}"); got != "aws ec2 x --subnet <subred_id> --b b-<cuenta.fin>" {
		t.Errorf("pendiente: %q", got)
	}
}

func TestFicheroEnBase64(t *testing.T) {
	e := entorno(t)
	e.LeerFichero = func(nombre string) ([]byte, error) { return []byte("echo {perfil.alumno}\n"), nil }
	e.EscribirFichero = func(nombre string, datos []byte) (string, error) { return "/x/" + nombre, nil }
	got := sustituir(t, e, "aws ec2 x --datos {fichero64:user-data.sh}")
	if got != "aws ec2 x --datos ZWNobyBzYW11ZWxfbAo=" {
		t.Errorf("base64: %q", got)
	}
}

func TestFicheroQueLlevaOtroEnBase64(t *testing.T) {
	e := entorno(t)
	e.LeerFichero = func(nombre string) ([]byte, error) {
		switch nombre {
		case "plantilla.json":
			return []byte(`{"Name": "{vpc_nombre}", "UserData": "{fichero64:user-data.sh}"}`), nil
		case "user-data.sh":
			return []byte("echo {perfil.alumno}\n"), nil
		case "bucle.json":
			return []byte(`{"x": "{fichero64:bucle.json}"}`), nil
		}
		return nil, errors.New("no existe")
	}
	escritos := map[string]string{}
	e.EscribirFichero = func(nombre string, datos []byte) (string, error) {
		escritos[nombre] = string(datos)
		return "/x/" + nombre, nil
	}
	sustituir(t, e, "aws ec2 x --datos file://{fichero:plantilla.json}")
	if want := `{"Name": "VPC-samuel_l", "UserData": "ZWNobyBzYW11ZWxfbAo="}`; escritos["plantilla.json"] != want {
		t.Errorf("plantilla:\n %q\nquiero\n %q", escritos["plantilla.json"], want)
	}
	if _, err := e.Sustituir("aws x file://{fichero:bucle.json}"); err == nil || !strings.Contains(err.Error(), "se usa a sí mismo") {
		t.Errorf("bucle: %v", err)
	}
}
