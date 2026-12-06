package pantalla

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/orden"
)

const provEx = "proveedor: aws\nprograma: aws\nconsola: \"https://{region}.console.aws.amazon.com/\"\nregiones: [us-east-1, us-west-2]\ngrupos: [redes]\nanade:\n  perfil: [--profile, \"{perfil}\"]\n  region: [--region, \"{region}\"]\n"

const vpcEx = `recurso: vpc
titulo: vpc
plural: vpc
grupo: redes
orden: 1
servicio: EC2
lista:
  orden: aws ec2 describe-vpcs
  elementos: "Vpcs[]"
  id: VpcId
  nombre: "Tags[?Key=='Name']|[0].Value"
  columnas: { cidr: CidrBlock }
ver:
  orden: aws ec2 describe-vpcs --vpc-ids {id}
  elemento: "Vpcs[0]"
  campos:
    - { titulo: cidr, valor: CidrBlock }
detalle:
  - { titulo: subredes, recurso: subred, filtro: "--filters Name=vpc-id,Values={id}" }
consola: "vpc/{id}"
borrar: aws ec2 delete-vpc --vpc-id {id}
etiquetar: aws ec2 create-tags --resources {id} --tags Key={clave},Value={valor}
`

// La subred hace aquí de tipo al que se entra por ssh (en el catálogo es la
// máquina): lo que cuenta es que su archivo diga cómo.
const subredEx = `recurso: subred
entrar: { usuario: ec2-user, direccion: CidrBlock, ficheros: ["~/.ssh/{clave}.pem"] }
titulo: subred
plural: subredes
grupo: redes
orden: 2
servicio: EC2
lista:
  orden: aws ec2 describe-subnets
  elementos: "Subnets[]"
  id: SubnetId
  nombre: "Tags[?Key=='Name']|[0].Value"
  columnas: { cidr: CidrBlock }
ver:
  orden: aws ec2 describe-subnets --subnet-ids {id}
  elemento: "Subnets[0]"
  campos:
    - { titulo: vpc, valor: VpcId, recurso: vpc }
`

// conCuenta es una fuente con un explorador sobre una cuenta de mentira.
type conCuenta struct {
	falsa
	regionPedida string
	doble        *orden.Doble
	receta       *recetaFalsa
}

func (f *conCuenta) Piezas(tipo string) ([]FilaReceta, error) {
	if tipo != "vpc" {
		return nil, nil
	}
	return []FilaReceta{{Nombre: "vpc-dns", Titulo: "activar nombres dns"}}, nil
}
func (f *conCuenta) Receta(string) (Receta, error) { return f.receta, nil }

func (f *conCuenta) Regiones() []string { return []string{"us-east-1", "us-west-2"} }
func (f *conCuenta) Explorador(region string) (*explorar.Explorador, string, bool, error) {
	f.regionPedida = region
	if region == "" {
		region = "us-east-1"
	}
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":       {Data: []byte(provEx)},
		"aws/recursos/vpc.yaml":    {Data: []byte(vpcEx)},
		"aws/recursos/subred.yaml": {Data: []byte(subredEx)},
	}}).Nubes["aws"]
	fin := " --profile academy --region " + region
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-vpcs" + fin:                                             {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"}]},{"VpcId":"vpc-d","CidrBlock":"172.31.0.0/16"}]}`)},
		"aws ec2 describe-subnets" + fin:                                          {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","CidrBlock":"10.0.1.0/24","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 describe-vpcs --vpc-ids vpc-1" + fin:                             {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"}]}]}`)},
		"aws ec2 describe-subnets --filters Name=vpc-id,Values=vpc-1" + fin:       {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 describe-subnets --subnet-ids subnet-1" + fin:                    {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","VpcId":"vpc-1","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 create-tags --resources vpc-1 --tags Key=Project,Value=A2" + fin: {},
		"aws ec2 delete-vpc --vpc-id vpc-1" + fin:                                 {},
	}}
	if f.doble != nil {
		d.Pedidas = f.doble.Pedidas
	}
	f.doble = d
	return &explorar.Explorador{Nube: nube, Lanzador: d, Perfil: "academy", Region: region, Mias: map[string]string{"vpc-1": "0007"}}, "academy · " + region, false, nil
}

func TestExplorarTiposListaYRecurso(t *testing.T) {
	f := &conCuenta{}
	a := abrir(t, f, "explorar")
	p := pantalla(a)
	for _, trozo := range []string{
		"  nubeiro   explorar        academy · us-east-1",
		"// 007  EXPLORAR · us-east-1",
		// la lista, corta; a su lado, la ficha del tipo señalado: cuántos hay,
		// cuáles y quién contesta
		"    redes         │  VPC\n  ▸ vpc        2  │\n    subredes   1  │  hay        2\n",
		"│  1 mía · cloud-samu · vpc-d\n",
		"│  origen     [EC2]\n",
		"mías = creadas en una ejecución de nubeiro",
		"enter ver · f buscar · r refrescar · R región · m solo las mías · v ver órdenes · esc inicio · q salir",
	} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "enter")
	p = pantalla(a)
	if !strings.Contains(p, "// 007  EXPLORAR · vpc") || !strings.Contains(p, "  ▸ vpc-1   cloud-samu   10.0.0.0/16     mía · 0007") || !strings.Contains(p, "    vpc-d                172.31.0.0/16") {
		t.Errorf("lista:\n%s", p)
	}
	teclaTodo(a, "m")
	if strings.Contains(pantalla(a), "vpc-d") {
		t.Errorf("solo las mías:\n%s", pantalla(a))
	}
	teclaTodo(a, "enter")
	p = pantalla(a)
	for _, trozo := range []string{"// 007  EXPLORAR · vpc · cloud-samu", "    id           vpc-1", "    creado por   ejecución 0007   [nubeiro]", "    subredes\n  ▸ cloud-publica  subnet-1  →"} {
		if !strings.Contains(p, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p)
		}
	}
	teclaTodo(a, "enter")
	p = pantalla(a)
	if !strings.Contains(p, "// 007  EXPLORAR · subred · cloud-publica") || !strings.Contains(p, "  ▸ vpc   vpc-1  →") {
		t.Errorf("salto a la subred:\n%s", p)
	}
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "// 007  EXPLORAR · vpc · cloud-samu") {
		t.Errorf("→ vuelve a la vpc:\n%s", pantalla(a))
	}
}

func TestEntrarDesdeUnRecurso(t *testing.T) {
	f := &conCuenta{}
	a := abrir(t, f, "explorar")
	teclaTodo(a, "enter")
	teclaTodo(a, "enter")
	// Una vpc no dice cómo se entra: ni lo ofrece ni lo intenta.
	if strings.Contains(pantalla(a), "e entrar") {
		t.Errorf("a una vpc no se entra:\n%s", pantalla(a))
	}
	teclaTodo(a, "e")
	if !strings.Contains(pantalla(a), "a esto no se entra") || f.entrado != "" {
		t.Errorf("e en una vpc:\n%s", pantalla(a))
	}
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "e entrar por ssh · B borrar · esc volver") {
		t.Fatalf("la subred sí:\n%s", pantalla(a))
	}
	teclaTodo(a, "e")
	if f.entrado != "|subnet-1" {
		t.Errorf("entrado = %q", f.entrado)
	}
}

func TestExplorarCambiarDeRegion(t *testing.T) {
	f := &conCuenta{}
	a := abrir(t, f, "explorar")
	teclaTodo(a, "R")
	if !strings.Contains(pantalla(a), "región que se mira") {
		t.Fatalf("pantalla:\n%s", pantalla(a))
	}
	teclaTodo(a, "j")
	teclaTodo(a, "enter")
	if f.regionPedida != "us-west-2" || !strings.Contains(pantalla(a), "// 007  EXPLORAR · us-west-2") {
		t.Errorf("región %q\n%s", f.regionPedida, pantalla(a))
	}
}

func TestAccionesEtiquetasYBorrarDesdeUnRecurso(t *testing.T) {
	f := &conCuenta{receta: nuevaRecetaFalsa(t)}
	a := abrir(t, f, "explorar")
	teclaTodo(a, "enter")
	teclaTodo(a, "enter")
	teclaTodo(a, "t")
	for _, l := range []string{"P", "r", "o", "j", "e", "c", "t", "=", "A", "2", "enter"} {
		teclaTodo(a, l)
	}
	if !strings.Contains(pantalla(a), "etiqueta Project=A2 puesta") {
		t.Errorf("t:\n%s", pantalla(a))
	}
	teclaTodo(a, "B")
	if !strings.Contains(pantalla(a), "lo usan: subred cloud-publica") || !strings.Contains(pantalla(a), "escribe cloud-samu para borrar:") {
		t.Errorf("B:\n%s", pantalla(a))
	}
	for _, l := range []string{"n", "o", "enter"} {
		teclaTodo(a, l)
	}
	if !strings.Contains(pantalla(a), "no se ha escrito «cloud-samu»; no se borra nada") {
		t.Errorf("sin nombre no se borra:\n%s", pantalla(a))
	}
	teclaTodo(a, "B")
	for _, l := range strings.Split("cloud-samu", "") {
		teclaTodo(a, l)
	}
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "borrado «cloud-samu»") || !strings.Contains(pantalla(a), "// 007  EXPLORAR · vpc") {
		t.Errorf("borrado:\n%s", pantalla(a))
	}
	teclaTodo(a, "enter")
	teclaTodo(a, "a")
	if !strings.Contains(pantalla(a), "activar nombres dns") {
		t.Fatalf("a:\n%s", pantalla(a))
	}
	teclaTodo(a, "enter")
	if !strings.Contains(pantalla(a), "// 003  RECETA") {
		t.Errorf("la acción abre sus valores:\n%s", pantalla(a))
	}
}
