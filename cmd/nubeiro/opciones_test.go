package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/catalogo"
)

// enSecoDeLaRed lanza en seco la receta de serie de la red y devuelve lo que
// enseña: los nombres y las etiquetas que llevaría cada recurso.
func enSecoDeLaRed(t *testing.T, p *prueba, mas ...string) string {
	t.Helper()
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	p.responde("curl -s -m 5 https://checkip.amazonaws.com", "203.0.113.7\n")
	if codigo := p.correr(append([]string{"receta", "red-publica-privada", "--en-seco"}, mas...)...); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	return p.sal.String()
}

func perfilDeSerie() string {
	return strings.ReplaceAll(string(catalogo.PlantillaPerfil), "{usuario}", "samuh")
}

func TestOpcionesEnseñaLoQueHayPorApartados(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("opciones"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	want := "" +
		"nubeiro · opciones\n" +
		"// identidad\n" +
		"[ok]   identidad                  samuh                     [perfil]\n" +
		"[ok]   alumno                     samuh                     [perfil]\n" +
		"[ok]   nombre_completo            \"\"                        [perfil]\n" +
		"// etiquetas\n" +
		"[ok]   etiquetas.Owner            {alumno}                  [perfil]\n" +
		"// nombres\n" +
		"[ok]   patrones.grupo-seguridad   SG-{papel}-{alumno}       [perfil]\n" +
		"[ok]   patrones.instancia         EC2-{papel}-{alumno}      [perfil]\n" +
		"[ok]   patrones.subred            Subred-{papel}-{alumno}   [perfil]\n" +
		"[ok]   patrones.vpc               VPC-{alumno}              [perfil]\n" +
		"// por defecto\n" +
		"[ok]   region                     us-east-1                 [perfil]\n" +
		"[ok]   defecto.ami                al2023                    [perfil]\n" +
		"[ok]   defecto.clave              vockey                    [perfil]\n" +
		"[ok]   defecto.disco.gib          8                         [perfil]\n" +
		"[ok]   defecto.disco.tipo         gp3                       [perfil]\n" +
		"[ok]   defecto.tipo               t3.micro                  [perfil]\n" +
		"// comportamiento\n" +
		"[ok]   ver_ordenes                a petición                [preferencias]\n" +
		"[ok]   recetas_por                tema                      [preferencias]\n" +
		"[ok]   mirar_versiones            sí                        [preferencias]\n" +
		"// ia\n" +
		"[ok]   ia.motor                   \"\"                        [serie]\n" +
		"[ok]   ia.modelo                  \"\"                        [serie]\n" +
		"[ok]   ia.esfuerzo                \"\"                        [serie]\n" +
		"[ok]   agente                     \"\"                        [preferencias]\n" +
		"cambia una: nubeiro opciones <clave> <dato>\n"
	if p.sal.String() != want {
		t.Errorf("salida:\n%s\nquiero:\n%s", p.sal, want)
	}
}

func TestOpcionesCambiaElSufijoYLlegaALosNombres(t *testing.T) {
	p := nuevaPrueba(t)
	if antes := enSecoDeLaRed(t, p); !strings.Contains(antes, "Value=VPC-samuh},{Key=Owner,Value=samuh}") {
		t.Fatalf("de serie:\n%s", antes)
	}
	if codigo := p.correr("opciones", "alumno", "samuel_lopez"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if want := "[ok]   alumno   samuel_lopez   [perfil]\n"; p.sal.String() != want {
		t.Errorf("salida %q, quiero %q", p.sal, want)
	}
	// El archivo es el de antes con esa línea cambiada: comentarios y orden, intactos.
	if want := strings.Replace(perfilDeSerie(), "alumno: samuh", "alumno: samuel_lopez", 1); p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	despues := enSecoDeLaRed(t, p)
	for _, trozo := range []string{"Value=VPC-samuel_lopez},{Key=Owner,Value=samuel_lopez}", "Values=Subred-Publica-samuel_lopez"} {
		if !strings.Contains(despues, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, despues)
		}
	}
	if strings.Contains(despues, "samuh") {
		t.Errorf("queda el sufijo de antes:\n%s", despues)
	}
}

func TestOpcionesEnseñaUnaSola(t *testing.T) {
	p := nuevaPrueba(t)
	if codigo := p.correr("opciones", "defecto.disco.gib"); codigo != 0 || p.sal.String() != "[ok]   defecto.disco.gib   8   [perfil]\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if codigo := p.correr("opciones", "--json", "ver_ordenes"); codigo != 0 ||
		p.sal.String() != `{"clave":"ver_ordenes","dato":"a petición","origen":"preferencias","apartado":"comportamiento","vale":["a petición","siempre"]}`+"\n" {
		t.Errorf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
}

func TestOpcionesCambiaLasPreferenciasYConservaSusComentarios(t *testing.T) {
	p := nuevaPrueba(t)
	for _, c := range []struct{ clave, dato, antes, despues string }{
		{"ver_ordenes", "siempre", "ver_ordenes: a petición", "ver_ordenes: siempre"},
		{"recetas_por", "modulo", "recetas_por: tema", "recetas_por: módulo"},
		{"agente", `claude -p --tools ""`, `agente: ""`, `agente: "claude -p --tools \"\""`},
	} {
		p.correr("opciones")
		antes := p.leer(t, "preferencias.yaml")
		if codigo := p.correr("opciones", c.clave, c.dato); codigo != 0 {
			t.Fatalf("%s: código %d\n%s%s", c.clave, codigo, p.sal, p.err)
		}
		if want := strings.Replace(antes, c.antes, c.despues, 1); p.leer(t, "preferencias.yaml") != want || antes == want {
			t.Errorf("%s: preferencias.yaml:\n%s", c.clave, p.leer(t, "preferencias.yaml"))
		}
	}
	// Y se usan: con «siempre», las órdenes salen sin pedirlas.
	conReceta(t, p)
	p.cuentaVacia("cloud-samu")
	p.correr("receta", "red", "--variante", "lab", "--si")
	if !strings.Contains(p.sal.String(), "$ aws ec2 create-vpc") {
		t.Errorf("con ver_ordenes siempre faltan las órdenes:\n%s%s", p.sal, p.err)
	}
}

func TestOpcionesNoGuardaLoQueNoVale(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("opciones")
	perfil, prefs := p.leer(t, "perfil.yaml"), p.leer(t, "preferencias.yaml")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"ver_ordenes", "nunca"}, "[ERR] :: OPCION_NO_VALE :: opción: ver_ordenes · dato: nunca · reason: vale «a petición» o «siempre»\n"},
		{[]string{"recetas_por", "color"}, "[ERR] :: OPCION_NO_VALE :: opción: recetas_por · dato: color · reason: vale «tema», «módulo» o «servicio»\n"},
		{[]string{"alumno", ""}, "[ERR] :: OPCION_NO_VALE :: opción: alumno · dato:  · reason: no puede quedar vacío: es la base de los nombres\n"},
		{[]string{"alumno", "samuel lopez"}, "[ERR] :: OPCION_NO_VALE :: opción: alumno · dato: samuel lopez · reason: va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»\n"},
		{[]string{"defecto.disco.gib", "mucho"}, "[ERR] :: OPCION_NO_VALE :: opción: defecto.disco.gib · dato: mucho · reason: aquí va un número\n"},
		{[]string{"patrones.vpc", ""}, "[ERR] :: OPCION_NO_VALE :: opción: patrones.vpc · dato:  · reason: un patrón no puede quedar vacío\n"},
		{[]string{"patrones.vpc", "VPC-{alumno"}, "[ERR] :: OPCION_NO_VALE :: opción: patrones.vpc · dato: VPC-{alumno · reason: hay una llave sin cerrar\n"},
		{[]string{"alumnos", "x"}, "[ERR] :: OPCION_DESCONOCIDA :: opción: alumnos · reason: no hay ninguna opción con ese nombre; mira «nubeiro opciones»\n"},
		{[]string{"defecto", "x"}, "[ERR] :: OPCION_NO_VALE :: opción: defecto · dato: x · reason: es un grupo: di cuál de sus claves (defecto.ami, defecto.clave, defecto.disco.gib, defecto.disco.tipo, defecto.tipo)\n"},
		{[]string{"alumno", "a", "b"}, "[ERR] :: OPCION_NO_VALE :: reason: nubeiro opciones [<clave> [<dato>|--quitar|--renombrar <nombre>]] [--json]\n"},
	} {
		if codigo := p.correr(append([]string{"opciones"}, c.args...)...); codigo != 2 || p.err.String() != c.want || p.sal.String() != "" {
			t.Errorf("%v: código %d, salida %q\nerrores: %squiero:  %s", c.args, codigo, p.sal, p.err, c.want)
		}
	}
	if p.leer(t, "perfil.yaml") != perfil || p.leer(t, "preferencias.yaml") != prefs {
		t.Error("un dato que no vale no puede tocar los archivos")
	}
}

// Lo escrito a mano se lee igual que antes, con sus comentarios, y un cambio
// desde opciones toca solo su clave.
func TestOpcionesRespetaUnPerfilEscritoAMano(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("opciones")
	mio := "# mi perfil, a mi manera\nalumno:   samu   # yo\nregion: eu-north-1\npatrones: {vpc: \"red-{alumno}\"}\n\n# lo de siempre\ndefecto:\n    tipo: t3.nano # pequeña\n"
	escribirPropia(t, p, "perfil.yaml", mio)
	if codigo := p.correr("opciones", "defecto.tipo", "t3.small"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if want := strings.Replace(mio, "t3.nano", "t3.small", 1); p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	p.correr("opciones", "patrones.vpc")
	if p.sal.String() != "[ok]   patrones.vpc   red-{alumno}   [perfil]\n" {
		t.Errorf("salida %q%s", p.sal, p.err)
	}
}

func TestOpcionesPonerQuitarYRenombrarEtiquetas(t *testing.T) {
	p := nuevaPrueba(t)
	// Una etiqueta por defecto nueva llega a todo lo que se crea.
	if codigo := p.correr("opciones", "etiquetas.proyecto", "examen"); codigo != 0 || p.sal.String() != "[ok]   etiquetas.proyecto   examen   [perfil]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if want := strings.Replace(perfilDeSerie(), "  Owner: \"{alumno}\"\n", "  Owner: \"{alumno}\"\n  proyecto: examen\n", 1); p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	seco := enSecoDeLaRed(t, p)
	if n := strings.Count(seco, "{Key=Owner,Value=samuh},{Key=proyecto,Value=examen}]"); n != strings.Count(seco, "--tag-specifications") || n == 0 {
		t.Errorf("la etiqueta no llega a todo lo que se crea (%d):\n%s", n, seco)
	}
	// Cambiarle el nombre deja su dato.
	if codigo := p.correr("opciones", "etiquetas.Owner", "--renombrar", "Propietario"); codigo != 0 || p.sal.String() != "[ok]   etiquetas.Propietario   {alumno}   [perfil]\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if seco := enSecoDeLaRed(t, p); !strings.Contains(seco, "{Key=Propietario,Value=samuh},{Key=proyecto,Value=examen}]") || strings.Contains(seco, "Key=Owner") {
		t.Errorf("tras renombrar:\n%s", seco)
	}
	// Y quitarla la quita de lo que se cree después.
	if codigo := p.correr("opciones", "etiquetas.proyecto", "--quitar"); codigo != 0 || p.sal.String() != "[ok]   etiquetas.proyecto   quitada\n" {
		t.Fatalf("código %d, salida %q%s", codigo, p.sal, p.err)
	}
	if want := strings.Replace(perfilDeSerie(), "Owner:", "Propietario:", 1); p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	if seco := enSecoDeLaRed(t, p); strings.Contains(seco, "proyecto") {
		t.Errorf("tras quitar:\n%s", seco)
	}
}

func TestOpcionesCambiaPatronesYValoresPorDefecto(t *testing.T) {
	p := nuevaPrueba(t)
	for _, par := range [][2]string{{"patrones.vpc", "red-{alumno}"}, {"patrones.subred", "sub-{papel}-{alumno}"}, {"region", "eu-west-1"}} {
		if codigo := p.correr("opciones", par[0], par[1]); codigo != 0 {
			t.Fatalf("%s: código %d\n%s%s", par[0], codigo, p.sal, p.err)
		}
	}
	seco := enSecoDeLaRed(t, p)
	for _, trozo := range []string{"Value=red-samuh}", "Value=sub-Publica-samuh}", "Value=sub-Privada-samuh}"} {
		if !strings.Contains(seco, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, seco)
		}
	}
	// Un patrón nuevo para un tipo que el perfil no traía, y fuera otra vez.
	if codigo := p.correr("opciones", "patrones.bucket", "cubo-{alumno}"); codigo != 0 || !strings.Contains(p.leer(t, "perfil.yaml"), "  grupo-seguridad: \"SG-{papel}-{alumno}\"\n  bucket: \"cubo-{alumno}\"\n") {
		t.Errorf("código %d\n%s%s", codigo, p.err, p.leer(t, "perfil.yaml"))
	}
	if codigo := p.correr("opciones", "patrones.bucket", "--quitar"); codigo != 0 || strings.Contains(p.leer(t, "perfil.yaml"), "bucket") {
		t.Errorf("código %d\n%s%s", codigo, p.err, p.leer(t, "perfil.yaml"))
	}
	// Los valores por defecto los leen las recetas con {perfil.defecto.…}.
	for _, par := range [][2]string{{"defecto.tipo", "t3.small"}, {"defecto.clave", "mi-clave"}, {"defecto.disco.gib", "20"}} {
		if codigo := p.correr("opciones", par[0], par[1]); codigo != 0 {
			t.Fatalf("%s: código %d\n%s%s", par[0], codigo, p.sal, p.err)
		}
	}
	p.responde("aws ec2 describe-images --owners amazon --filters Name=name,Values=al2023-ami-2023.*-x86_64 Name=state,Values=available --query 'sort_by(Images,&CreationDate)[-1].ImageId'"+awsAcademy, `"ami-0abc"`)
	p.correr("receta", "servidor-web", "--en-seco")
	for _, trozo := range []string{"--instance-type t3.small", "--key-name mi-clave"} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en el servidor web en seco:\n%.3000s%s", trozo, p.sal, p.err)
		}
	}
	// Lo que no se puede: quitar el sufijo, o renombrar lo que no es etiqueta ni patrón.
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"alumno", "--quitar"}, "[ERR] :: OPCION_NO_VALE :: opción: alumno · dato:  · reason: no se puede quitar\n"},
		{[]string{"defecto.tipo", "--renombrar", "clase"}, "[ERR] :: OPCION_NO_VALE :: opción: defecto.tipo · dato: clase · reason: solo cambian de nombre las etiquetas y los patrones\n"},
		{[]string{"patrones.vpc", "--renombrar", "subred"}, "[ERR] :: OPCION_NO_VALE :: opción: patrones.vpc · dato: subred · reason: ya hay «patrones.subred»\n"},
		{[]string{"patrones.vpc", "x", "--quitar"}, "[ERR] :: OPCION_NO_VALE :: reason: nubeiro opciones [<clave> [<dato>|--quitar|--renombrar <nombre>]] [--json]\n"},
	} {
		if codigo := p.correr(append([]string{"opciones"}, c.args...)...); codigo != 2 || p.err.String() != c.want {
			t.Errorf("%v: código %d\nerrores: %squiero:  %s", c.args, codigo, p.err, c.want)
		}
	}
}

// La vista de opciones enseña lo mismo que la orden, y lo que se cambia en
// ella queda en el archivo igual que con la orden.
func TestLaVistaDeOpcionesLeeYCambiaLoMismoQueLaOrden(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	p.hay = func(string) bool { return true }
	if codigo := p.correr("-once", "-vista", "opciones"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"// 015  OPCIONES",
		"  identidad  ",
		"  ▸ identidad         samuh ",
		"    grupo-seguridad   SG-{papel}-{alumno} ",
		"    disco.gib         8 ",
		"    ver_ordenes       a petición ",
		"  ia  ",
		"    motor             — ",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	f := &fuente{a: p.app}
	if err := f.CambiarOpcion("alumno", "samuel_lopez"); err != nil {
		t.Fatal(err)
	}
	if err := f.CambiarOpcion("etiquetas.proyecto", "examen"); err != nil {
		t.Fatal(err)
	}
	if err := f.RenombrarOpcion("etiquetas.proyecto", "curso"); err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(strings.Replace(perfilDeSerie(), "alumno: samuh", "alumno: samuel_lopez", 1), "  Owner: \"{alumno}\"\n", "  Owner: \"{alumno}\"\n  curso: examen\n", 1)
	if p.leer(t, "perfil.yaml") != want {
		t.Errorf("perfil.yaml:\n%s", p.leer(t, "perfil.yaml"))
	}
	if err := f.QuitarOpcion("etiquetas.curso"); err != nil || strings.Contains(p.leer(t, "perfil.yaml"), "curso:") {
		t.Errorf("quitar: %v\n%s", err, p.leer(t, "perfil.yaml"))
	}
	// De un dato que no vale, la pantalla recibe solo la razón.
	if err := f.CambiarOpcion("alumno", "con espacio"); err == nil || err.Error() != "va dentro de los nombres de los recursos: solo letras, números, «-», «_» y «.»" {
		t.Errorf("error: %v", err)
	}
	if err := f.CambiarOpcion("ia.motor", "nadie"); err == nil || err.Error() != "no hay ningún motor con ese nombre; están claude, openai, claude-code, openai-pi" {
		t.Errorf("error: %v", err)
	}
	// Y el inicio dice quién eres ahora y con qué ia se pregunta.
	p.correr("-once")
	if !strings.Contains(p.sal.String(), "o  Opciones      samuel_lopez · sin") {
		t.Errorf("inicio:\n%s", p.sal)
	}
}

// Un perfil que es un enlace (dotfiles) se cambia en su sitio: el enlace
// sigue siendo un enlace y el archivo de verdad conserva sus permisos.
func TestOpcionesCambiaUnPerfilEnlazadoEnSuSitio(t *testing.T) {
	p := nuevaPrueba(t)
	p.correr("opciones")
	enlace := filepath.Join(p.rutas.Config, "perfil.yaml")
	deVerdad := filepath.Join(t.TempDir(), "perfil.yaml")
	if err := os.Rename(enlace, deVerdad); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(deVerdad, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(deVerdad, enlace); err != nil {
		t.Fatal(err)
	}
	if codigo := p.correr("opciones", "alumno", "samuel_lopez"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if info, err := os.Lstat(enlace); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("el enlace ya no es un enlace: %v %v", info, err)
	}
	b, _ := os.ReadFile(deVerdad)
	if !strings.Contains(string(b), "alumno: samuel_lopez") {
		t.Errorf("el archivo de verdad no cambió:\n%s", b)
	}
	if info, _ := os.Stat(deVerdad); info.Mode().Perm() != 0o640 {
		t.Errorf("permisos: %v", info.Mode().Perm())
	}
}
