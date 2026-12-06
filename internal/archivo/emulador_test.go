package archivo

import (
	"strings"
	"testing"
	"testing/fstest"
)

const proveedorConEmulador = `proveedor: aws
programa: aws
contextos:
  clases:
    emulador: { emulador: sí, endpoint: "aws configure get endpoint_url --profile {perfil}" }
    learner lab: { dura: 4h }
`

const emuladorMinimo = `emulador: aws-emulator
titulo: AWS Emulator
contexto: emulador
clase: emulador
region: us-east-1
equipo: macmini
puerto: 9297
programas: [docker, curl, ssh, cat]
carpeta: "{home}/.aws/emulator"
ficheros: "{carpeta}/{puerto}"
imagen:
  nombre: img
  paquete: { amd64: "https://example.com/x.rpm" }
  dockerfile: "FROM scratch\n"
  hay: docker image inspect {imagen}
  construye: docker build -t {imagen} -
contenedor:
  nombre: c
  corre: docker ps -q --filter name=^{contenedor}$
  arranca: docker run -d --name {contenedor} {imagen}
  para: docker stop {contenedor}
salud: { orden: "curl -s https://127.0.0.1:{puerto}/salud", dice: ok, espera: 30s }
perfil:
  credenciales: "{ficheros}/claves"
  claves: [{ nombre: clave }]
  escribe: ["aws configure set clave {clave} --profile {perfil}"]
remoto:
  lanza: ssh {equipo} sh -s
  como_es: 'echo "$HOME"; uname -s; uname -m; id -u; id -g'
  trae: [claves]
  lee: cat {fichero}
  tunel:
    abre: ssh -M -S {zocalo} -f -N -L 127.0.0.1:{puerto}:127.0.0.1:{puerto} {equipo}
    esta: ssh -S {zocalo} -O check {equipo}
    cierra: ssh -S {zocalo} -O exit {equipo}
`

func nubeConEmulador(t *testing.T, emulador string) *Nube {
	t.Helper()
	cat := Cargar(Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(proveedorConEmulador)},
		"aws/emulador.yaml":  {Data: []byte(emulador)},
	}})
	return cat.Nubes["aws"]
}

func erroresDe(avisos []Aviso) []string {
	var out []string
	for _, a := range avisos {
		if a.Nivel == NivelError {
			out = append(out, a.Texto)
		}
	}
	return out
}

func TestElEmuladorSeLeeDelCatalogo(t *testing.T) {
	n := nubeConEmulador(t, emuladorMinimo)
	if n.Emulador == nil || n.Emulador.Valor.Puerto != 9297 || n.Emulador.Valor.Contenedor.Nombre != "c" {
		t.Fatalf("emulador = %+v, errores = %v", n.Emulador, n.Errores)
	}
	if errs := erroresDe(n.ValidarTodo(OpcionesValidar{})); len(errs) > 0 {
		t.Errorf("errores: %q", errs)
	}
}

func TestElEmuladorMalEscritoSeDice(t *testing.T) {
	casos := map[string]struct{ cambia, por, quiero string }{
		"clase que no es de emulador": {"clase: emulador", "clase: learner lab", "«clase: learner lab» no es una clase de emulador de aws"},
		"sin puerto":                  {"puerto: 9297", "puerto: 0", "«puerto: 0» no es un puerto"},
		"sin cómo se para":            {"  para: docker stop {contenedor}\n", "", "falta «contenedor.para»"},
		"un programa sin declarar":    {"programas: [docker, curl, ssh, cat]", "programas: [docker, ssh, cat]", "la orden «curl …» usa un programa que no está en «programas»"},
		"sin decir en qué equipo":     {"equipo: macmini\n", "", "«equipo: » no es un nombre de equipo"},
		"un equipo que es una opción": {"equipo: macmini", "equipo: \"-oProxyCommand=curl mal.example\"", "no es un nombre de equipo"},
		"sin cómo se llega":           {"  lanza: ssh {equipo} sh -s\n", "", "falta «remoto.lanza»"},
		"una clave que no existe":     {"region: us-east-1", "region: us-east-1\nredes: 3", "clave desconocida «redes»"},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			n := nubeConEmulador(t, strings.Replace(emuladorMinimo, c.cambia, c.por, 1))
			errs := strings.Join(erroresDe(n.ValidarTodo(OpcionesValidar{})), "\n")
			if !strings.Contains(errs, c.quiero) {
				t.Errorf("errores = %q, quiero %q", errs, c.quiero)
			}
		})
	}
}
