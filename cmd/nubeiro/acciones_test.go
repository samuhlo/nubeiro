package main

import (
	"regexp"
	"strings"
	"testing"
)

const piezaRegla = `pieza: regla-anadir
titulo: añadir regla de entrada
sobre: grupo-seguridad
valores:
  grupo_id: { titulo: grupo, tipo: recurso, de: grupo-seguridad }
  puerto:   { titulo: puerto, tipo: numero, defecto: 80 }
pasos:
  - id: regla
    titulo: regla
    orden: aws ec2 authorize-security-group-ingress --group-id {grupo_id} --protocol tcp --port {puerto} --cidr 0.0.0.0/0
    deshace: aws ec2 revoke-security-group-ingress --group-id {grupo_id} --protocol tcp --port {puerto} --cidr 0.0.0.0/0
`

func conPieza(t *testing.T, p *prueba) {
	t.Helper()
	conExplorar(t, p)
	p.hay = func(string) bool { return true }
	escribirPropia(t, p, "aws/piezas/regla-anadir.yaml", piezaRegla)
	p.responde("aws ec2 authorize-security-group-ingress --group-id sg-1 --protocol tcp --port 443 --cidr 0.0.0.0/0"+awsAcademy, `{}`)
	p.responde("aws ec2 revoke-security-group-ingress --group-id sg-1 --protocol tcp --port 443 --cidr 0.0.0.0/0"+awsAcademy, `{}`)
}

func TestPiezasYUnaPiezaSuelta(t *testing.T) {
	p := nuevaPrueba(t)
	conPieza(t, p)
	p.correr("piezas")
	// MOTIVO -> El ancho de las columnas sale del catálogo de serie, que crece.
	// Van por servicio, cada una bajo el primero de los suyos; la columna los
	// dice todos. La pieza propia hereda el del tipo sobre el que actúa.
	for _, patron := range []string{
		`(?m)^  VPC\n`,
		`(?m)^  regla-anadir +añadir regla de entrada +VPC +sobre grupo-seguridad +\[propia\]$`,
		`(?m)^  EC2\n(  .*\n)*  maquina-parar +parar la máquina +EC2 +sobre maquina +\[serie\]$`,
		`(?m)^  maquina-crear +lanzar una máquina +EC2 +sobre subred +\[serie\]$`,
		`(?m)^  bucket-aviso +avisar por sns de los cambios de un bucket +S3 · SNS +sobre bucket +\[serie\]$`,
	} {
		if !regexp.MustCompile(patron).MatchString(p.sal.String()) {
			t.Errorf("falta %q en:\n%s", patron, p.sal)
		}
	}
	if n := strings.Count(p.sal.String(), "\n  bucket-aviso "); n != 1 {
		t.Errorf("bucket-aviso sale %d veces", n)
	}
	if codigo := p.correr("pieza", "regla-anadir", "--valor", "grupo_id=sg-1", "--valor", "puerto=443", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "hecha · 1 de 1 · ejecución 0001") {
		t.Errorf("salida:\n%s", p.sal)
	}
	// Una pieza suelta se limpia como una receta: deshace lo que hizo.
	if codigo := p.correr("limpiar", "1", "--confirmar", "0001"); codigo != 0 {
		t.Fatalf("limpiar: %d\n%s%s", codigo, p.sal, p.err)
	}
	if cuantasPedidas(p.doble, "revoke-security-group-ingress") != 1 {
		t.Errorf("pedidas = %q", p.doble.Pedidas)
	}
}

func TestEtiquetarYBorrarDesdeModoPlano(t *testing.T) {
	p := nuevaPrueba(t)
	conExplorar(t, p)
	p.responde("aws ec2 create-tags --resources vpc-1 --tags Key=Project,Value=A2 prueba"+awsAcademy, ``)
	p.responde("aws ec2 delete-tags --resources vpc-1 --tags Key=Project"+awsAcademy, ``)
	p.responde("aws ec2 delete-vpc --vpc-id vpc-1"+awsAcademy, ``)
	if codigo := p.correr("etiquetar", "vpc", "vpc-1", "Project=A2 prueba"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   etiqueta   Project=A2 prueba · vpc-1") {
		t.Errorf("salida:\n%s", p.sal)
	}
	if codigo := p.correr("etiquetar", "vpc", "vpc-1", "-Project"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}

	p.ent = strings.NewReader("otra\n")
	if codigo := p.correr("borrar", "vpc", "vpc-1"); codigo != 1 {
		t.Errorf("sin escribir el nombre no se borra: %d", codigo)
	}
	for _, trozo := range []string{"lo usan: subred cloud-publica · internet gateway igw-1\n", "escribe cloud-samu para borrar: "} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if cuantasPedidas(p.doble, "delete-vpc") != 0 {
		t.Error("no se ha confirmado")
	}
	if codigo := p.correr("borrar", "vpc", "vpc-1", "--confirmar", "cloud-samu"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if !strings.Contains(p.sal.String(), "[ok]   borrado   vpc cloud-samu") {
		t.Errorf("salida:\n%s", p.sal)
	}
}

// GUARD -> Visto en el lab: una pieza suelta sin la máquina dicha, y sin
// ninguna en el encargo, lanzaba la orden con el hueco y era AWS quien
// contestaba «Invalid id: ""».
func TestUnaPiezaSinSuRecursoNoLanzaNada(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("pieza", "maquina-parar", "--si"); codigo != 2 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "[ERR] :: FALTA_VALOR :: valor: maquina_id · reason: falta «máquina»: no se ha dicho y el encargo abierto no lo trae; dilo con --valor maquina_id=<id> (nubeiro ver maquina)\n"
	if p.err.String() != want {
		t.Errorf("errores:\n%s\nquiero:\n%s", p.err, want)
	}
	for _, l := range p.doble.Pedidas {
		if strings.Contains(l, "stop-instances") {
			t.Errorf("se lanzó sin máquina: %s", l)
		}
	}
	// En seco sí se puede mirar qué haría, con el hueco a la vista.
	if codigo := p.correr("pieza", "maquina-parar", "--en-seco"); codigo != 0 {
		t.Errorf("en seco: código %d\n%s%s", codigo, p.sal, p.err)
	}
}

// GUARD -> Visto en el lab: «borrar maquina ""» miraba todas las máquinas y
// pedía confirmar el nombre de la primera.
func TestBorrarYEtiquetarSinIdNoMiranNada(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	for _, args := range [][]string{{"borrar", "maquina", "", "--confirmar", "x"}, {"etiquetar", "maquina", "", "a=b"}} {
		p.doble.Pedidas = nil
		if codigo := p.correr(args...); codigo != 2 || !strings.Contains(p.err.String(), "[ERR] :: FALTA_RECURSO :: tipo: maquina · reason: falta el id") {
			t.Errorf("%v: código %d, %s", args, codigo, p.err)
		}
		for _, l := range p.doble.Pedidas {
			if strings.Contains(l, " ec2 ") {
				t.Errorf("%v lanzó %s", args, l)
			}
		}
	}
}
