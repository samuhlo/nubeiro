package documento

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

const receta = `receta: red
titulo: red pública y privada
origen: MP5163 · laboratorio en 9 pasos
describe: >
  Una VPC con una subred que sale a internet y otra que no,
  y una máquina en cada una.
valores:
  vpc_cidr: { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  nat:      { titulo: nat gateway, tipo: si_no, defecto: no }
  puertos:  { titulo: puertos, tipo: lista, defecto: [22, 80] }
  region_b: { titulo: región b, tipo: region, defecto: us-west-2 }
pasos:
  - id: vpc
    titulo: vpc
    explica: >
      Una VPC es tu red privada dentro de AWS. El bloque CIDR dice cuántas
      direcciones tiene; de él salen después las subredes.
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: reglas
    titulo: reglas
    repite: puertos
    region: "{region_b}"
    orden: aws ec2 authorize --port {elemento}
    deshace: "no"
  - id: nat
    titulo: nat gateway
    cuando: nat
    usa: nat-crear
    con: { subred_id: "{publica_id}" }
comprobaciones:
  - titulo: la pública responde por http
    orden: curl -s http://{ip}
  - titulo: ssh a la privada
    manual: entra por ssh
`

const pieza = `pieza: nat-crear
titulo: nat gateway
pasos:
  - id: nat
    explica: Un NAT deja salir a internet a lo que no tiene ip pública.
    orden: aws ec2 create-nat-gateway --subnet-id {subred_id}
    deshace: aws ec2 delete-nat-gateway --nat-gateway-id {nat_id}
`

func TestUnaRecetaComoDocumento(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/red/receta.yaml": {Data: []byte(receta)},
		"aws/piezas/nat-crear.yaml":   {Data: []byte(pieza)},
	}}).Nubes["aws"]
	ls := Receta(nube, nube.Recetas["red"])
	got := Texto(ls)
	want := `una vpc con una subred que sale a internet y otra que no, y una máquina
en cada una.

1 · vpc
    una vpc es tu red privada dentro de aws. el bloque cidr dice cuántas
    direcciones tiene; de él salen después las subredes.

    $ aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
      (mira si ya existe; si existe, se reutiliza)
    $ aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    $ aws ec2 wait vpc-available --vpc-ids {vpc_id}
    para borrarlo: aws ec2 delete-vpc --vpc-id {vpc_id}

2 · reglas
    una vez por cada uno de «puertos» · en {region_b}

    $ aws ec2 authorize --port {elemento}

3 · nat gateway
    solo si «nat gateway» está a sí · usa la pieza «nat gateway» con subred_id = {publica_id}

    un nat deja salir a internet a lo que no tiene ip pública.
    $ aws ec2 create-nat-gateway --subnet-id {subred_id}
    para borrarlo: aws ec2 delete-nat-gateway --nat-gateway-id {nat_id}

comprobaciones
    · la pública responde por http
      $ curl -s http://{ip}
    · ssh a la privada: a mano
`
	if got != want {
		t.Errorf("documento:\n%s\nquiero:\n%s", got, want)
	}
	if ls[0].Tipo != Parrafo || ls[3].Tipo != Paso {
		t.Errorf("tipos = %v %v", ls[0].Tipo, ls[3].Tipo)
	}
}

func TestLasOpcionesSeLeenConSuSiNo(t *testing.T) {
	r := strings.Replace(receta, "    espera: aws ec2 wait vpc-available", "    opciones:\n      nat: --x 1\n      no nat: --y 2\n    espera: aws ec2 wait vpc-available", 1)
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/red/receta.yaml": {Data: []byte(r)},
		"aws/piezas/nat-crear.yaml":   {Data: []byte(pieza)},
	}}).Nubes["aws"]
	got := Texto(Receta(nube, nube.Recetas["red"]))
	want := "    $ aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}\n      + --x 1   (con «nat gateway»)\n      + --y 2   (sin «nat gateway»)\n"
	if !strings.Contains(got, want) {
		t.Errorf("falta %q en:\n%s", want, got)
	}
}

func TestElEsquemaVaTrasLaDescripcion(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte("proveedor: aws\nprograma: aws\n")},
		"aws/recetas/red/receta.yaml": {Data: []byte("receta: red\ntitulo: red\ndescribe: Una VPC.\nesquema: |2\n   internet ── igw\n      └ vpc\n")},
	}}).Nubes["aws"]
	if got, want := Texto(Receta(nube, nube.Recetas["red"])), "una vpc.\n\n internet ── igw\n    └ vpc\n"; !strings.HasPrefix(got, want) {
		t.Errorf("documento:\n%s\nquiero que empiece por:\n%s", got, want)
	}
}
