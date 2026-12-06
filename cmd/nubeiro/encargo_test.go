package main

import (
	"strings"
	"testing"
)

// conDosRecetas prepara la receta «red» y la receta «mano» (sin su paso a
// mano no hace falta: aquí solo importa que sean dos ejecuciones).
func conDosRecetas(t *testing.T, p *prueba) {
	t.Helper()
	conReceta(t, p)
	escribirPropia(t, p, "aws/recetas/otra/receta.yaml", `receta: otra
titulo: otra cosa
pasos:
  - id: disco
    titulo: disco
    orden: aws ec2 create-volume --size 8
    guarda: { disco_id: VolumeId }
    deshace: aws ec2 delete-volume --volume-id {disco_id}
`)
	p.cuentaVacia("cloud-samu")
	p.responde("aws ec2 create-volume --size 8"+awsAcademy, `{"VolumeId":"vol-1"}`)
	p.responde("aws ec2 delete-volume --volume-id vol-1"+awsAcademy, "")
	p.responde("aws ec2 terminate-instances --instance-ids i-0ab1"+awsAcademy, "{}")
	p.responde("aws ec2 delete-vpc --vpc-id vpc-0a1b2c3d"+awsAcademy, "")
}

func TestEncargoAgrupaLoQueSeLanzaMientrasEstaAbierto(t *testing.T) {
	p := nuevaPrueba(t)
	conDosRecetas(t, p)
	if codigo := p.correr("encargo", "abrir", "a1"); codigo != 0 || p.sal.String() != "[ok]   encargo   a1 · abierto: lo que lances ahora queda dentro\n" {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("receta", "red", "--variante", "lab", "--si")
	if !strings.HasPrefix(p.sal.String(), "nubeiro · academy · us-east-1 · 4712…8830 · ejecución 0001 · encargo a1\n") {
		t.Errorf("la cabecera dice el encargo:\n%s", p.sal)
	}
	p.correr("receta", "otra", "--si")

	if codigo := p.correr("encargo"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if p.sal.String() != "nubeiro · encargos\n▸ a1   2 ejecuciones   abierto\n" {
		t.Errorf("encargos:\n%s", p.sal)
	}
	if codigo := p.correr("encargo", "ver"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · encargo a1 · abierto\n" +
		"  0001   red de prueba   hoy 18:00   hecha · 2 de 2   academy\n" +
		"  0002   otra cosa       hoy 18:00   hecha · 1 de 1   academy\n"
	if p.sal.String() != want {
		t.Errorf("ver:\n%s\nquiero:\n%s", p.sal, want)
	}
	p.correr("ejecuciones", "--json")
	if l := laDe(t, lineasJSON(t, p.sal.String()), "ejecucion", "numero", "0002"); l["encargo"] != "a1" {
		t.Errorf("ejecución: %v", l)
	}

	// Cerrado, lo siguiente ya no es suyo.
	if codigo := p.correr("encargo", "cerrar"); codigo != 0 || p.sal.String() != "[ok]   encargo   a1 · cerrado: sus ejecuciones siguen juntas\n" {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("receta", "otra", "--si")
	if strings.Contains(p.sal.String(), "encargo") {
		t.Errorf("sin encargo abierto:\n%s", p.sal)
	}
	p.correr("encargo", "ver", "a1")
	if strings.Contains(p.sal.String(), "0003") || !strings.HasPrefix(p.sal.String(), "nubeiro · encargo a1\n") {
		t.Errorf("ver:\n%s", p.sal)
	}
}

func TestEncargoLimpiaTodoLoSuyoDeLoUltimoALoPrimero(t *testing.T) {
	p := nuevaPrueba(t)
	conDosRecetas(t, p)
	p.correr("encargo", "abrir", "a1")
	p.correr("receta", "red", "--variante", "lab", "--si")
	p.correr("receta", "otra", "--si")

	if codigo := p.correr("encargo", "limpiar", "--confirmar", "otro"); codigo != 1 ||
		!strings.Contains(p.err.String(), "[ERR] :: SIN_CONFIRMAR :: encargo: a1 · reason: no se ha escrito a1; no se borra nada") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if cuantasPedidas(p.doble, "delete-") != 0 {
		t.Error("sin confirmar no se borra")
	}
	if codigo := p.correr("encargo", "limpiar", "--confirmar", "a1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · limpiar encargo a1 · 2 ejecuciones\n",
		"[ok]   limpiada · ejecución 0002\n",
		"[ok]   limpiada · ejecución 0001\n",
		"[ok]   limpiado · encargo a1\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	// Lo último que se creó es lo primero que se borra.
	var borrados []string
	for _, pedida := range p.doble.Pedidas {
		for _, que := range []string{"delete-volume", "terminate-instances", "delete-vpc"} {
			if strings.Contains(pedida, que) {
				borrados = append(borrados, que)
			}
		}
	}
	if strings.Join(borrados, " ") != "delete-volume terminate-instances delete-vpc" {
		t.Errorf("orden de borrado: %v", borrados)
	}
	p.correr("encargo")
	if !strings.Contains(p.sal.String(), "a1   2 ejecuciones   abierto · limpiado") {
		t.Errorf("encargos:\n%s", p.sal)
	}
}

func TestEncargoGuionJuntaLasOrdenesDeTodo(t *testing.T) {
	p := nuevaPrueba(t)
	conDosRecetas(t, p)
	p.correr("encargo", "abrir", "a1")
	p.correr("receta", "red", "--variante", "lab", "--si")
	p.correr("receta", "otra", "--si")
	if codigo := p.correr("encargo", "guion"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	g := p.sal.String()
	vpc, disco := strings.Index(g, "aws ec2 create-vpc --cidr-block 10.0.0.0/16"), strings.Index(g, "aws ec2 create-volume --size 8")
	if !strings.HasPrefix(g, "#!/usr/bin/env bash\n# nubeiro · encargo a1 ·") || vpc < 0 || disco < vpc ||
		!strings.Contains(g, "# --- ejecución 0001 · red de prueba") || !strings.Contains(g, "# --- ejecución 0002 · otra cosa") {
		t.Errorf("guion:\n%s", g)
	}
}

func TestEncargoComprobarPasaLasDeTodasSusEjecuciones(t *testing.T) {
	p := nuevaPrueba(t)
	conDosRecetas(t, p)
	p.correr("encargo", "abrir", "a1")
	p.correr("receta", "red", "--variante", "lab", "--si")
	p.correr("receta", "otra", "--si")
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-0a1b2c3d"}]}`)
	if codigo := p.correr("encargo", "comprobar"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{"comprobar · ejecución 0001 · red de prueba", "[ok]   vpc   vpc-0a1b2c3d", "comprobar · ejecución 0002 · otra cosa"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
}

func TestEncargoLlevaSusEtiquetasALoQueSeCrea(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	if codigo := p.correr("encargo", "abrir", "a1", "--etiqueta", "proyecto=MP5161-UD2", "--etiqueta", "responsable=Samuel-Lopez-Lopez"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("pieza", "vpc-crear", "--en-seco")
	if !strings.Contains(p.sal.String(), "{Key=proyecto,Value=MP5161-UD2},{Key=responsable,Value=Samuel-Lopez-Lopez}") {
		t.Errorf("las etiquetas del encargo no llegan:\n%s", p.sal)
	}
	p.correr("encargo", "cerrar")
	p.correr("pieza", "vpc-crear", "--en-seco")
	if strings.Contains(p.sal.String(), "MP5161-UD2") {
		t.Errorf("cerrado, ya no:\n%s", p.sal)
	}
}

func TestEncargoDiceLoQueFalta(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	casos := []struct {
		args  []string
		salir int
		want  string
	}{
		{[]string{"encargo", "ver"}, 1, "[ERR] :: FALTA_ENCARGO :: reason: no hay ningún encargo abierto; di cuál o abre uno: nubeiro encargo abrir <nombre>"},
		{[]string{"encargo", "ver", "nada"}, 1, "[ERR] :: NO_EXISTE :: encargo: nada · reason: no hay ningún encargo «nada»; mira «nubeiro encargo»"},
		{[]string{"encargo", "abrir", "Mi Encargo"}, 2, "[ERR] :: NOMBRE_NO_VALE :: encargo: Mi Encargo · reason: el nombre va en minúsculas, con cifras y guiones: a1, examen-redes"},
		{[]string{"encargo", "abrir"}, 2, "[ERR] :: FALTA_ENCARGO :: reason: di cómo se llama: nubeiro encargo abrir <nombre> [--etiqueta clave=valor]"},
		{[]string{"encargo", "nada"}, 2, "[ERR] :: ORDEN_DESCONOCIDA :: orden: encargo nada · reason: nubeiro encargo [abrir <nombre>|cerrar|ver|comprobar|limpiar|guion]"},
	}
	for _, c := range casos {
		if codigo := p.correr(c.args...); codigo != c.salir || strings.TrimSpace(p.err.String()) != c.want {
			t.Errorf("%v: código %d\n%s\nquiero:\n%s", c.args, codigo, p.err, c.want)
		}
	}
	p.correr("encargo")
	if p.sal.String() != "nubeiro · encargos\n  ninguno · abre uno con: nubeiro encargo abrir <nombre>\n" {
		t.Errorf("sin encargos:\n%s", p.sal)
	}
}

// Dentro de un encargo, una acción trae puesto lo último que el encargo creó
// del tipo que pide: no hay que copiar el id.
func TestEnUnEncargoLaAccionTraeLoRecienCreado(t *testing.T) {
	p := nuevaPrueba(t)
	conDosRecetas(t, p)
	escribirPropia(t, p, "aws/recursos/vpc.yaml", `recurso: vpc
titulo: vpc
plural: vpc
lista:
  orden: aws ec2 describe-vpcs
  elementos: "Vpcs[]"
  id: VpcId
  nombre: "Tags[?Key=='Name']|[0].Value"
consola: "vpcconsole/home?region={region}#VpcDetails:VpcId={id}"
`)
	escribirPropia(t, p, "aws/piezas/subred-en.yaml", `pieza: subred-en
titulo: una subred en una vpc
sobre: vpc
valores:
  vpc_id: { titulo: vpc, tipo: recurso, de: vpc }
pasos:
  - id: subred
    titulo: subred
    orden: aws ec2 create-subnet --vpc-id {vpc_id}
    deshace: "no"
`)
	p.responde("aws ec2 describe-vpcs"+awsAcademy, `{"Vpcs":[{"VpcId":"vpc-vieja"},{"VpcId":"vpc-0a1b2c3d"},{"VpcId":"vpc-de-otro"}]}`)

	// Sin encargo no se propone nada: la orden sale sin vpc.
	p.correr("receta", "red", "--variante", "lab", "--si")
	p.correr("pieza", "subred-en", "--en-seco")
	if !strings.Contains(p.sal.String(), "aws ec2 create-subnet --vpc-id ''") {
		t.Errorf("sin encargo:\n%s", p.sal)
	}

	p.correr("encargo", "abrir", "a1")
	p.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=otra"+awsAcademy, `{"Vpcs":[]}`)
	if codigo := p.correr("receta", "red", "--variante", "lab", "--valor", "vpc_nombre=otra", "--si"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	p.correr("pieza", "subred-en", "--en-seco")
	if !strings.Contains(p.sal.String(), "aws ec2 create-subnet --vpc-id vpc-0a1b2c3d"+awsAcademy) {
		t.Errorf("con el encargo abierto trae su vpc:\n%s%s", p.sal, p.err)
	}
	p.correr("receta", "hoja", "subred-en")
	if !strings.Contains(p.sal.String(), "vpc_id: vpc-0a1b2c3d # vpc [encargo]\n") {
		t.Errorf("la hoja dice de dónde sale:\n%s", p.sal)
	}
	// Lo que se dice a mano gana.
	p.correr("pieza", "subred-en", "--valor", "vpc_id=vpc-de-otro", "--en-seco")
	if !strings.Contains(p.sal.String(), "--vpc-id vpc-de-otro") {
		t.Errorf("--valor gana:\n%s", p.sal)
	}
}
