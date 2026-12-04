package pantalla

import (
	"strings"
	"testing"
	"testing/fstest"

	"nubeiro/internal/archivo"
	"nubeiro/internal/explorar"
	"nubeiro/internal/orden"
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
`

const subredEx = `recurso: subred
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
}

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
		"aws ec2 describe-vpcs" + fin:                                       {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"}]},{"VpcId":"vpc-d","CidrBlock":"172.31.0.0/16"}]}`)},
		"aws ec2 describe-subnets" + fin:                                    {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","CidrBlock":"10.0.1.0/24","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 describe-vpcs --vpc-ids vpc-1" + fin:                       {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"}]}]}`)},
		"aws ec2 describe-subnets --filters Name=vpc-id,Values=vpc-1" + fin: {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 describe-subnets --subnet-ids subnet-1" + fin:              {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","VpcId":"vpc-1","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
	}}
	return &explorar.Explorador{Nube: nube, Lanzador: d, Perfil: "academy", Region: region, Mias: map[string]string{"vpc-1": "0007"}}, "academy · " + region, false, nil
}

func TestExplorarTiposListaYRecurso(t *testing.T) {
	f := &conCuenta{}
	a := abrir(t, f, "explorar")
	p := pantalla(a)
	for _, trozo := range []string{
		"  nubeiro   explorar        academy · us-east-1",
		"// 007  EXPLORAR · us-east-1",
		"    redes\n  ▸ vpc        2   1 mía · cloud-samu · vpc-d   [EC2]\n    subredes   1   cloud-publica                [EC2]\n",
		"mías = creadas en una ejecución de nubeiro",
		"enter ver · f buscar · r refrescar · R región · m solo las mías · v ver órdenes · q salir",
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
