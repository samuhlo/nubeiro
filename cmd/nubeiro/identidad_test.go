package main

import (
	"strings"
	"testing"
)

func guardarExamen(t *testing.T, p *prueba) {
	t.Helper()
	if codigo := p.correr("identidad", "guardar", "examen", "--alumno", "samuel_lopez", "--nombre-completo", "Samuel-Lopez-Lopez", "--etiqueta", "proyecto=examen"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
}

func TestIdentidadesGuardarVerYCambiar(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("identidad"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "nubeiro · identidades\n" +
		"▸ samuh   alumno samuh · Owner={alumno}\n" +
		"guarda otra: nubeiro identidad guardar <nombre> --alumno <sufijo>\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}

	guardarExamen(t, p)
	if want := "[ok]   identidad   examen · alumno samuel_lopez · Samuel-Lopez-Lopez · Owner={alumno} · proyecto=examen\n" +
		"ponla en uso: nubeiro identidad examen\n"; p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	// Lo escrito arriba sigue como estaba, y la guardada va al final.
	if want := perfilDeSerie() + "\nidentidades:\n  examen:\n    alumno: samuel_lopez\n    nombre_completo: Samuel-Lopez-Lopez\n    etiquetas:\n      proyecto: examen\n"; p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	// Guardada no es puesta: los nombres siguen siendo los de antes.
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuh},{Key=Owner,Value=samuh}]") {
		t.Errorf("guardar no pone en uso:\n%s", seco)
	}

	if codigo := p.correr("identidad", "examen"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if want := "[ok]   identidad   examen · alumno samuel_lopez · Samuel-Lopez-Lopez · Owner={alumno} · proyecto=examen\n"; p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuel_lopez},{Key=Owner,Value=samuel_lopez},{Key=proyecto,Value=examen}]") || strings.Contains(seco, "samuh") {
		t.Errorf("con la identidad del examen:\n%s", seco)
	}
	p.correr("identidad")
	if want := "nubeiro · identidades\n" +
		"  samuh    alumno samuh · Owner={alumno}\n" +
		"▸ examen   alumno samuel_lopez · Samuel-Lopez-Lopez · Owner={alumno} · proyecto=examen\n"; p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
	p.correr("identidad", "--json")
	if want := `{"nombre":"samuh","alumno":"samuh","etiquetas":{"Owner":"{alumno}"}}` + "\n" +
		`{"nombre":"examen","en_uso":true,"alumno":"samuel_lopez","nombre_completo":"Samuel-Lopez-Lopez","etiquetas":{"Owner":"{alumno}","proyecto":"examen"}}` + "\n"; p.sal.String() != want {
		t.Errorf("json:\n%s", p.sal)
	}

	// Volver a la de antes es una orden.
	if codigo := p.correr("identidad", "samuh"); codigo != 0 || p.sal.String() != "[ok]   identidad   samuh · alumno samuh · Owner={alumno}\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuh},{Key=Owner,Value=samuh}]") || strings.Contains(seco, "samuel_lopez") {
		t.Errorf("de vuelta:\n%s", seco)
	}
}

func TestIdentidadParaUnaSolaOrden(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	if seco := enSecoDeLaRed(t, p, "--identidad", "examen"); !strings.Contains(seco, "Value=VPC-samuel_lopez},{Key=Owner,Value=samuel_lopez},{Key=proyecto,Value=examen}]") {
		t.Errorf("con --identidad:\n%s", seco)
	}
	for _, forma := range []string{"--identidad=examen", "-identidad=examen", "-identidad"} {
		args := []string{forma}
		if !strings.Contains(forma, "=") {
			args = append(args, "examen")
		}
		if seco := enSecoDeLaRed(t, p, args...); !strings.Contains(seco, "Value=VPC-samuel_lopez}") {
			t.Errorf("con %s:\n%s", forma, seco)
		}
	}
	// Solo esa vez: la siguiente vuelve a la que está en uso, y el archivo no cambia.
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuh}") {
		t.Errorf("la siguiente orden:\n%s", seco)
	}
	if strings.Contains(p.leer(t, "perfil.yaml"), "identidad: ") {
		t.Errorf("--identidad no se guarda:\n%s", p.leer(t, "perfil.yaml"))
	}
	if codigo := p.correr("receta", "red-publica-privada", "--en-seco", "--identidad", "nadie"); codigo != 2 ||
		p.err.String() != "[ERR] :: IDENTIDAD_DESCONOCIDA :: identidad: nadie · reason: no hay ninguna identidad «nadie»; están samuh, examen\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Lo que va detrás de «--» es de la orden de dentro, no de nubeiro.
	if codigo := p.correr("orden", "--", "aws", "s3", "ls", "--identidad", "nadie"); strings.Contains(p.err.String(), "IDENTIDAD_DESCONOCIDA") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

func TestOpcionesCambiaLoDeLaIdentidadEnUso(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	p.correr("identidad", "examen")
	p.correr("opciones", "alumno")
	if p.sal.String() != "[ok]   alumno   samuel_lopez   [identidad examen]\n" {
		t.Errorf("salida %q%s", p.sal, p.err)
	}
	if codigo := p.correr("opciones", "alumno", "s_lopez"); codigo != 0 || p.sal.String() != "[ok]   alumno   s_lopez   [identidad examen]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	// La de base no se ha tocado: al volver, es la de siempre.
	p.correr("identidad", "samuh")
	p.correr("opciones", "alumno")
	if p.sal.String() != "[ok]   alumno   samuh   [perfil]\n" {
		t.Errorf("salida %q%s", p.sal, p.err)
	}
	p.correr("opciones", "identidad")
	if p.sal.String() != "[ok]   identidad   samuh   [perfil]\n" {
		t.Errorf("salida %q%s", p.sal, p.err)
	}
	// Y desde opciones también se cambia de identidad.
	if codigo := p.correr("opciones", "identidad", "examen"); codigo != 0 || p.sal.String() != "[ok]   identidad   examen   [perfil]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-s_lopez}") {
		t.Errorf("en seco:\n%s", seco)
	}
}

func TestIdentidadQuitarYLoQueNoVale(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	p.correr("identidad", "examen")
	for _, c := range []struct {
		args   []string
		codigo int
		want   string
	}{
		{[]string{"nadie"}, 2, "[ERR] :: IDENTIDAD_DESCONOCIDA :: identidad: nadie · reason: no hay ninguna identidad «nadie»; están samuh, examen\n"},
		{[]string{"quitar", "examen"}, 1, "[ERR] :: IDENTIDAD_EN_USO :: identidad: examen · reason: está en uso; cambia antes a otra: nubeiro identidad samuh\n"},
		{[]string{"quitar", "samuh"}, 2, "[ERR] :: OPCION_NO_VALE :: identidad: samuh · reason: es la de base, la escrita arriba en perfil.yaml: no se quita\n"},
		{[]string{"guardar", "otra"}, 2, "[ERR] :: OPCION_NO_VALE :: identidad: otra · reason: di qué cambia en ella: --alumno, --nombre-completo o --etiqueta clave=valor\n"},
		{[]string{"guardar", "otra", "--alumno", "con espacio"}, 2, "[ERR] :: OPCION_NO_VALE :: opción: alumno · dato: con espacio · reason: va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»\n"},
		{[]string{"guardar", "guardar", "--alumno", "x"}, 2, "[ERR] :: OPCION_NO_VALE :: identidad: guardar · reason: ese nombre no vale: letras, números, «-» y «_», y ni «guardar» ni «quitar»\n"},
		{[]string{"guardar", "otra", "--etiqueta", "sin-igual"}, 2, "[ERR] :: OPCION_NO_VALE :: reason: nubeiro identidad [<nombre>|guardar <nombre> --alumno a --nombre-completo n --etiqueta k=v|quitar <nombre>] [--json]\n"},
	} {
		if codigo := p.correr(append([]string{"identidad"}, c.args...)...); codigo != c.codigo || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
	p.correr("identidad", "samuh")
	if codigo := p.correr("identidad", "quitar", "examen"); codigo != 0 || p.sal.String() != "[ok]   identidad   examen · quitada\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if strings.Contains(p.leer(t, "perfil.yaml"), "samuel_lopez") {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	// Un perfil que nombra una identidad que no está guardada lo dice al abrirse.
	escribirPropia(t, p, "perfil.yaml", "alumno: samuh\nidentidad: nadie\n")
	if codigo := p.correr("opciones"); codigo != 1 || !strings.Contains(p.err.String(), "no hay ninguna identidad «nadie»; están samuh") {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

const recetaConDueño = `receta: dueño
titulo: red con dueño
grupo: redes
valores:
  vpc_cidr: { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
pasos:
  - id: vpc
    titulo: vpc
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr}
    guarda: { vpc_id: Vpc.VpcId }
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: dueño
    titulo: dueño
    orden: aws ec2 create-tags --resources {vpc_id} --tags Key=Dueño,Value={perfil.alumno}
    deshace: "no"
`

// Una ejecución sigue con la identidad con la que empezó, aunque después se
// haya puesto otra: lo que le queda por crear no cambia de nombre a medias.
func TestSeguirUsaLaIdentidadConLaQueSeLanzo(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	escribirPropia(t, p, "aws/recetas/dueño/receta.yaml", recetaConDueño)
	p.responde("aws ec2 create-vpc --cidr-block 10.0.0.0/16"+awsAcademy, `{"Vpc":{"VpcId":"vpc-0a1b2c3d"}}`)
	delExamen := "aws ec2 create-tags --resources vpc-0a1b2c3d --tags Key=Dueño,Value=samuel_lopez" + awsAcademy
	p.falla(delExamen, 254, "An error occurred (RequestLimitExceeded) when calling the CreateTags operation: espera")
	if codigo := p.correr("receta", "dueño", "--si", "--identidad", "examen"); codigo != 1 {
		t.Fatalf("el segundo paso falla: código %d\n%s%s", codigo, p.sal, p.err)
	}
	// La identidad en uso sigue siendo la de casa; la ejecución era del examen.
	p.responde(delExamen, `{}`)
	if codigo := p.correr("seguir", "1"); codigo != 0 {
		t.Fatalf("código %d\n%s%s\n%s", codigo, p.sal, p.err, strings.Join(p.doble.Pedidas, "\n"))
	}
	if cuantasPedidas(p.doble, "Value=samuh") != 0 {
		t.Errorf("al seguir se usó otra identidad:\n%s", strings.Join(p.doble.Pedidas, "\n"))
	}
}

// Un encargo puede fijar su identidad: lo que se lance dentro usa ese sufijo
// y esas etiquetas aunque la identidad en uso sea otra.
func TestEncargoConSuIdentidad(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	if codigo := p.correr("encargo", "abrir", "examen-redes", "--identidad", "nadie"); codigo != 2 ||
		p.err.String() != "[ERR] :: IDENTIDAD_DESCONOCIDA :: identidad: nadie · reason: no hay ninguna identidad «nadie»; están samuh, examen\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if p.correr("encargo"); strings.Contains(p.sal.String(), "examen-redes") {
		t.Errorf("con una identidad que no existe no se abre nada:\n%s", p.sal)
	}
	if codigo := p.correr("encargo", "abrir", "examen-redes", "--identidad", "examen", "--etiqueta", "practica=a1"); codigo != 0 ||
		p.sal.String() != "[ok]   encargo   examen-redes · abierto: lo que lances ahora queda dentro · identidad examen · etiquetas practica=a1\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuel_lopez},{Key=Owner,Value=samuel_lopez},{Key=proyecto,Value=examen},{Key=practica,Value=a1}]") || strings.Contains(seco, "samuh") {
		t.Errorf("dentro del encargo:\n%s", seco)
	}
	// La identidad en uso no ha cambiado en el perfil, y se ve cuál manda ahora.
	if strings.Contains(p.leer(t, "perfil.yaml"), "identidad: ") {
		t.Errorf("abrir el encargo no toca el perfil:\n%s", p.leer(t, "perfil.yaml"))
	}
	p.correr("opciones", "identidad")
	if p.sal.String() != "[ok]   identidad   examen   [encargo]\n" {
		t.Errorf("salida %q%s", p.sal, p.err)
	}
	p.correr("encargo")
	if p.sal.String() != "nubeiro · encargos\n▸ examen-redes   0 ejecuciones   abierto · identidad examen\n" {
		t.Errorf("salida %q", p.sal)
	}
	// Pedir otra para una sola orden gana al encargo.
	if seco := enSecoDeLaRed(t, p, "--identidad", "samuh"); !strings.Contains(seco, "Value=VPC-samuh}") {
		t.Errorf("con --identidad dentro del encargo:\n%s", seco)
	}
	// La identidad que usa el encargo abierto no se puede quitar.
	if codigo := p.correr("identidad", "quitar", "examen"); codigo != 1 ||
		p.err.String() != "[ERR] :: IDENTIDAD_EN_USO :: identidad: examen · reason: la usa el encargo abierto «examen-redes»; ciérralo antes: nubeiro encargo cerrar\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Cerrado el encargo, vuelve la de siempre; al reabrirlo, la suya.
	p.correr("encargo", "cerrar")
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuh},{Key=Owner,Value=samuh}]") {
		t.Errorf("fuera del encargo:\n%s", seco)
	}
	if codigo := p.correr("encargo", "abrir", "examen-redes"); codigo != 0 || !strings.Contains(p.sal.String(), "· identidad examen · etiquetas practica=a1") {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuel_lopez}") {
		t.Errorf("reabierto:\n%s", seco)
	}
}

// Un encargo sin identidad sigue como antes: usa la que esté en uso.
func TestEncargoSinIdentidadUsaLaQueEsteEnUso(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	p.correr("encargo", "abrir", "a1")
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuh}") {
		t.Errorf("con la de base:\n%s", seco)
	}
	p.correr("identidad", "examen")
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "Value=VPC-samuel_lopez}") {
		t.Errorf("con la del examen en uso:\n%s", seco)
	}
}

// Una identidad guardada no puede llamarse como la de base, ni la de base
// tomar el nombre de una guardada: la taparía y no habría cómo volver a ella.
func TestUnaIdentidadGuardadaNoTapaALaDeBase(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	if codigo := p.correr("identidad", "guardar", "samuh", "--alumno", "otro"); codigo != 2 ||
		p.err.String() != "[ERR] :: OPCION_NO_VALE :: identidad: samuh · reason: es la de base: se cambia con «nubeiro opciones alumno <sufijo>», o guarda otra con otro nombre\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	if codigo := p.correr("opciones", "alumno", "examen"); codigo != 2 ||
		p.err.String() != "[ERR] :: OPCION_NO_VALE :: opción: alumno · dato: examen · reason: ya hay una identidad guardada que se llama «examen», y la de base se llama como su alumno\n" {
		t.Errorf("código %d, %s", codigo, p.err)
	}
	// Con la guardada en uso, su sufijo sí puede ser cualquiera.
	p.correr("identidad", "examen")
	if codigo := p.correr("opciones", "alumno", "examen"); codigo != 0 {
		t.Errorf("código %d, %s", codigo, p.err)
	}
}

// Ir y volver de identidad deja perfil.yaml byte a byte como estaba.
func TestCambiarDeIdentidadYVolverNoEnsuciaElPerfil(t *testing.T) {
	p := nuevaPrueba(t)
	guardarExamen(t, p)
	antes := p.leer(t, "perfil.yaml")
	for range 3 {
		p.correr("identidad", "examen")
		p.correr("identidad", "samuh")
	}
	if p.leer(t, "perfil.yaml") != antes {
		t.Errorf("perfil.yaml:\n%q\nantes:\n%q", p.leer(t, "perfil.yaml"), antes)
	}
}
