package explorar

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/orden"
)

const prov = `proveedor: aws
programa: aws
consola: "https://{region}.console.aws.amazon.com/"
anade:
  perfil: [--profile, "{perfil}"]
  region: [--region, "{region}"]
  siempre: [--output, json]
errores:
  forma: 'An error occurred \(([^)]+)\)(?: when calling the ([A-Za-z0-9]+) operation)?: ?(.*)'
grupos: [redes]
`

const vpc = `recurso: vpc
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
  columnas:
    cidr: CidrBlock
ver:
  orden: aws ec2 describe-vpcs --vpc-ids {id}
  elemento: "Vpcs[0]"
  campos:
    - { titulo: cidr, valor: CidrBlock }
    - { titulo: etiquetas, valor: "join(' · ', Tags[].join('=', [Key, Value]))" }
detalle:
  - titulo: subredes
    recurso: subred
    filtro: "--filters Name=vpc-id,Values={id}"
borrar: aws ec2 delete-vpc --vpc-id {id}
etiquetar: aws ec2 create-tags --resources {id} --tags Key={clave},Value={valor}
desetiquetar: aws ec2 delete-tags --resources {id} --tags Key={clave}
consola: "vpcconsole/home?region={region}#VpcDetails:VpcId={id}"
`

const subred = `recurso: subred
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
  columnas:
    cidr: CidrBlock
    zona: AvailabilityZone
ver:
  orden: aws ec2 describe-subnets --subnet-ids {id}
  elemento: "Subnets[0]"
  campos:
    - { titulo: vpc, valor: VpcId, recurso: vpc }
  listas:
    - { titulo: cidr, elementos: "[CidrBlock]", texto: "@" }
`

const fin = " --profile academy --region us-east-1 --output json"

func montar(t *testing.T) (*Explorador, *orden.Doble) {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":       {Data: []byte(prov)},
		"aws/recursos/vpc.yaml":    {Data: []byte(vpc)},
		"aws/recursos/subred.yaml": {Data: []byte(subred)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-vpcs" + fin: {Salida: []byte(`{"Vpcs":[
			{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"}]},
			{"VpcId":"vpc-d","CidrBlock":"172.31.0.0/16","IsDefault":true}]}`)},
		"aws ec2 describe-subnets" + fin: {Salida: []byte(`{"Subnets":[
			{"SubnetId":"subnet-1","VpcId":"vpc-1","CidrBlock":"10.0.1.0/24","AvailabilityZone":"us-east-1a","Tags":[{"Key":"Name","Value":"cloud-publica"}]},
			{"SubnetId":"subnet-d","VpcId":"vpc-d","CidrBlock":"172.31.0.0/20","AvailabilityZone":"us-east-1b"}]}`)},
		"aws ec2 describe-vpcs --vpc-ids vpc-1" + fin:                       {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16","Tags":[{"Key":"Name","Value":"cloud-samu"},{"Key":"Owner","Value":"samuel_l"}]}]}`)},
		"aws ec2 describe-subnets --filters Name=vpc-id,Values=vpc-1" + fin: {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","CidrBlock":"10.0.1.0/24","AvailabilityZone":"us-east-1a","Tags":[{"Key":"Name","Value":"cloud-publica"}]}]}`)},
		"aws ec2 describe-subnets --subnet-ids subnet-1" + fin:              {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-1","VpcId":"vpc-1","CidrBlock":"10.0.1.0/24"}]}`)},
	}}
	return &Explorador{Nube: nube, Lanzador: d, Perfil: "academy", Region: "us-east-1", Mias: map[string]string{"vpc-1": "0007", "subnet-1": "0007"}}, d
}

func TestTipos(t *testing.T) {
	x, _ := montar(t)
	ts := x.Tipos(context.Background())
	if len(ts) != 2 || ts[0].Nombre != "vpc" || ts[1].Nombre != "subred" {
		t.Fatalf("tipos = %+v", ts)
	}
	if ts[0].Cuenta != 2 || ts[0].Resumen != "1 mía · cloud-samu · vpc-d" || ts[0].Servicio != "EC2" {
		t.Errorf("vpc = %+v", ts[0])
	}
}

// Las tareas de ECS solo se listan dentro de un clúster: sin clúster
// «default», `aws ecs list-tasks` falla con ClusterNotFoundException.
const cluster = `recurso: cluster-ecs
titulo: clúster ecs
grupo: redes
orden: 3
lista:
  orden: aws ecs list-clusters
  elementos: "clusterArns[]"
  id: "@"
  nombre: "@"
detalle:
  - { titulo: tareas, recurso: tarea, filtro: "--cluster {id}" }
`

const tarea = `recurso: tarea
titulo: tarea
grupo: redes
orden: 4
lista:
  orden: aws ecs list-tasks
  desde: cluster-ecs
  elementos: "taskArns[]"
  id: "@"
  nombre: "@"
`

func montarConPadre(t *testing.T, clusteres string) (*Explorador, *orden.Doble) {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":            {Data: []byte(prov)},
		"aws/recursos/cluster-ecs.yaml": {Data: []byte(cluster)},
		"aws/recursos/tarea.yaml":       {Data: []byte(tarea)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ecs list-clusters" + fin:           {Salida: []byte(clusteres)},
		"aws ecs list-tasks --cluster c1" + fin: {Salida: []byte(`{"taskArns":["t1","t2"]}`)},
		"aws ecs list-tasks --cluster c2" + fin: {Salida: []byte(`{"taskArns":["t3"]}`)},
		"aws ecs list-tasks" + fin:              {Codigo: 254, Error: []byte("An error occurred (ClusterNotFoundException) when calling the ListTasks operation: Cluster not found.")},
	}}
	return &Explorador{Nube: nube, Lanzador: d, Perfil: "academy", Region: "us-east-1"}, d
}

func TestUnTipoQueSoloSeListaDesdeOtro(t *testing.T) {
	x, _ := montarConPadre(t, `{"clusterArns":["c1","c2"]}`)
	l, err := x.Lista(context.Background(), "tarea", "")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, e := range l.Elementos {
		ids = append(ids, e.ID)
	}
	if strings.Join(ids, ",") != "t1,t2,t3" {
		t.Errorf("tareas = %v", ids)
	}
	if !strings.Contains(l.Orden, "--cluster c1") || !strings.Contains(l.Orden, "--cluster c2") {
		t.Errorf("orden = %q", l.Orden)
	}

	x, _ = montarConPadre(t, `{"clusterArns":[]}`)
	ts := x.Tipos(context.Background())
	if ts[1].Nombre != "tarea" || ts[1].Err != "" || ts[1].Cuenta != 0 || ts[1].Resumen != "ninguno" {
		t.Errorf("sin clústeres, tarea = %+v", ts[1])
	}

	// Desde un clúster, solo las suyas, con una sola orden.
	x, d := montarConPadre(t, `{"clusterArns":["c1","c2"]}`)
	l, err = x.Lista(context.Background(), "tarea", "--cluster c2")
	if err != nil || len(l.Elementos) != 1 || len(d.Pedidas) != 1 {
		t.Errorf("con filtro = %+v, %v, pedidas %v", l, err, d.Pedidas)
	}
}

func TestLista(t *testing.T) {
	x, _ := montar(t)
	l, err := x.Lista(context.Background(), "subred", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(l.Columnas, ",") != "cidr,zona" || len(l.Elementos) != 2 {
		t.Fatalf("lista = %+v", l)
	}
	e := l.Elementos[0]
	if e.ID != "subnet-1" || e.Nombre != "cloud-publica" || strings.Join(e.Columnas, ",") != "10.0.1.0/24,us-east-1a" || e.Mia != "0007" {
		t.Errorf("elemento = %+v", e)
	}
	if l.Elementos[1].Nombre != "" || l.Elementos[1].Mia != "" {
		t.Errorf("elemento 2 = %+v", l.Elementos[1])
	}
	if !strings.HasPrefix(l.Orden, "aws ec2 describe-subnets --profile academy") {
		t.Errorf("orden = %q", l.Orden)
	}
}

func TestVerUnRecurso(t *testing.T) {
	x, _ := montar(t)
	d, err := x.Ver(context.Background(), "vpc", "vpc-1")
	if err != nil {
		t.Fatal(err)
	}
	if d.Nombre != "cloud-samu" || d.Mia != "0007" {
		t.Errorf("detalle = %+v", d)
	}
	if len(d.Campos) != 2 || d.Campos[0].Valor != "10.0.0.0/16" || d.Campos[1].Valor != "Name=cloud-samu · Owner=samuel_l" {
		t.Errorf("campos = %+v", d.Campos)
	}
	if len(d.Relacionados) != 1 || d.Relacionados[0].Titulo != "subredes" || len(d.Relacionados[0].Elementos) != 1 || d.Relacionados[0].Elementos[0].Nombre != "cloud-publica" {
		t.Errorf("relacionados = %+v", d.Relacionados)
	}
	if d.Enlace != "https://us-east-1.console.aws.amazon.com/vpcconsole/home?region=us-east-1#VpcDetails:VpcId=vpc-1" {
		t.Errorf("enlace = %q", d.Enlace)
	}
}

func TestUnCampoQueLlevaAOtroRecurso(t *testing.T) {
	x, _ := montar(t)
	d, err := x.Ver(context.Background(), "subred", "subnet-1")
	if err != nil {
		t.Fatal(err)
	}
	c := d.Campos[0]
	if c.Titulo != "vpc" || c.Valor != "vpc-1" || c.Recurso != "vpc" {
		t.Errorf("campo = %+v", c)
	}
	if len(d.Listas) != 1 || d.Listas[0].Elementos[0] != "10.0.1.0/24" {
		t.Errorf("listas = %+v", d.Listas)
	}
}

func TestEtiquetarYBorrar(t *testing.T) {
	x, d := montar(t)
	d.Respuestas["aws ec2 create-tags --resources vpc-1 --tags Key=Project,Value=A2 prueba"+fin] = orden.Respuesta{}
	d.Respuestas["aws ec2 delete-tags --resources vpc-1 --tags Key=Project"+fin] = orden.Respuesta{}
	d.Respuestas["aws ec2 delete-vpc --vpc-id vpc-1"+fin] = orden.Respuesta{}
	ctx := context.Background()
	if err := x.Etiquetar(ctx, "vpc", "vpc-1", "Project", "A2 prueba"); err != nil {
		t.Fatal(err)
	}
	if err := x.Desetiquetar(ctx, "vpc", "vpc-1", "Project"); err != nil {
		t.Fatal(err)
	}
	if err := x.Borrar(ctx, "vpc", "vpc-1"); err != nil {
		t.Fatal(err)
	}
	if err := x.Borrar(ctx, "subred", "subnet-1"); err == nil || err.Error() != "el tipo «subred» no dice cómo se borra" {
		t.Errorf("err = %v", err)
	}
}

func TestQuienLoUsa(t *testing.T) {
	x, _ := montar(t)
	us := x.QuienLoUsa(context.Background(), "vpc", "vpc-1")
	if len(us) != 1 || us[0] != "subred cloud-publica" {
		t.Errorf("lo usan = %v", us)
	}
}

func TestMias(t *testing.T) {
	borrar := []ejecucion.Deshacer{{Ordenes: []string{"aws ec2 delete-vpc"}}}
	// En el lab, la vpc por defecto que una receta solo consultó salía como mía.
	ej := ejecucion.NuevaEn("", "0007", []*ejecucion.Paso{
		{ID: "vpc", Tramos: []*ejecucion.Tramo{{Resumen: "vpc-1", Deshacer: borrar, Guardados: map[string]any{"vpc_id": "vpc-1", "lista": []any{"sg-1", "sg-2"}}}}},
		{ID: "defecto", Tramos: []*ejecucion.Tramo{{Resumen: "vpc-defecto", Guardados: map[string]any{"vpc_defecto": "vpc-defecto"}}}},
		{ID: "grupo", Tramos: []*ejecucion.Tramo{{Estado: ejecucion.Reutilizado, Resumen: "sg-tuyo", Guardados: map[string]any{"grupo_id": "sg-tuyo"}}}},
	})
	ej.Estado = ejecucion.Hecha
	limpia := ejecucion.NuevaEn("", "0003", []*ejecucion.Paso{{ID: "vpc", Tramos: []*ejecucion.Tramo{{Resumen: "vpc-viejo"}}}})
	limpia.Estado = ejecucion.Limpiada
	m := Mias([]*ejecucion.Ejecucion{ej, limpia})
	if m["vpc-1"] != "0007" || m["sg-2"] != "0007" || m["vpc-viejo"] != "" || m["vpc-defecto"] != "" || m["sg-tuyo"] != "" {
		t.Errorf("mías = %v", m)
	}
}
