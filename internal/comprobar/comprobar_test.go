package comprobar

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

const prov = `proveedor: aws
programa: aws
anade:
  perfil: [--profile, "{perfil}"]
  region: [--region, "{region}"]
  siempre: [--output, json]
errores:
  forma: 'An error occurred \(([^)]+)\)(?: when calling the ([A-Za-z0-9]+) operation)?: ?(.*)'
`

const receta = `receta: red
titulo: red
programas: [aws, curl]
valores:
  vpc_nombre: { titulo: vpc, defecto: cloud-samu }
  nat:        { titulo: nat, tipo: si_no, defecto: no }
  clases:     { titulo: clases, tipo: lista, defecto: [standard] }
variantes:
  lab: { describe: el lab, vpc_nombre: cloud-samu }
pasos:
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId", vpc_cidr: "Vpcs[0].CidrBlock" }
    orden: aws ec2 create-vpc
    guarda: { vpc_id: Vpc.VpcId }
    deshace: "no"
  - id: maquina
    titulo: máquina pública
    existe: aws ec2 describe-instances --filters Name=vpc-id,Values={vpc_id}
    guarda_si_existe: { ip: "Reservations[0].Instances[0].PublicIpAddress", privada_id: "Reservations[0].Instances[0].InstanceId" }
    orden: aws ec2 run-instances
    deshace: "no"
  - id: nat
    titulo: nat gateway
    cuando: nat
    existe: aws ec2 describe-nat-gateways
    guarda_si_existe: { nat_id: "NatGateways[0].NatGatewayId" }
    orden: aws ec2 create-nat-gateway
    deshace: "no"
comprobaciones:
  - titulo: la pública responde por http
    orden: curl -s -m 5 http://{ip}
    contiene: "{vpc_nombre}"
  - titulo: la privada no tiene ip pública
    orden: aws ec2 describe-instances --instance-ids {privada_id}
    extrae: "Reservations[0].Instances[0].PrivateIpAddress"
    es: null
  - titulo: la vpc tiene su cidr
    orden: aws ec2 describe-vpcs --vpc-ids {vpc_id}
    extrae: "Vpcs[0].CidrBlock"
    es: 10.0.0.0/16
  - titulo: el nat existe
    cuando: nat
    orden: aws ec2 describe-nat-gateways --nat-gateway-ids {nat_id}
  - titulo: ssh a la privada desde la pública
    manual: entra por ssh a la pública y desde ahí a la privada
  - titulo: solo en el lab
    variante: lab
    manual: mira la consola
  - titulo: lee por ssm
    usa: leer
    con: { id: "{privada_id}" }
    extrae: salida
    contiene: hola
  - titulo: total del bucket
    total: { grupo: bucket 1, escenario: standard }
    es: 11.50
`

const piezaLeer = `pieza: leer
titulo: leer por ssm
valores:
  id: { titulo: máquina }
pasos:
  - id: leer
    orden: aws ssm get --id {id}
    guarda: { salida: Salida }
    deshace: "no"
`

const fin = " --profile academy --region us-east-1 --output json"

func montar(t *testing.T) (*Comprobador, *orden.Doble, *valores.Formulario, archivo.Entrada[archivo.Receta]) {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte(prov)},
		"aws/recetas/red/receta.yaml": {Data: []byte(receta)},
		"aws/piezas/leer.yaml":        {Data: []byte(piezaLeer)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu" + fin: {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-1","CidrBlock":"10.0.0.0/16"}]}`)},
		"aws ec2 describe-instances --filters Name=vpc-id,Values=vpc-1" + fin:   {Salida: []byte(`{"Reservations":[{"Instances":[{"InstanceId":"i-1","PublicIpAddress":"54.1.2.3"}]}]}`)},
		"curl -s -m 5 http://54.1.2.3":                                          {Salida: []byte("<h1>cloud-samu</h1>")},
		"aws ec2 describe-instances --instance-ids i-1" + fin:                   {Salida: []byte(`{"Reservations":[{"Instances":[{"PrivateIpAddress":"10.0.2.10"}]}]}`)},
		"aws ec2 describe-vpcs --vpc-ids vpc-1" + fin:                           {Salida: []byte(`{"Vpcs":[{"CidrBlock":"10.0.0.0/16"}]}`)},
		"aws ssm get --id i-1" + fin:                                            {Salida: []byte(`{"Salida":"hola desde dentro"}`)},
	}}
	m := &ejecucion.Motor{Nube: nube, Lanzador: d, Contexto: ejecucion.Contexto{Nombre: "academy", Perfil: "academy", Region: "us-east-1"}}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["red"]
	f, err := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	if err != nil {
		t.Fatal(err)
	}
	return &Comprobador{Motor: m}, d, f, e
}

func lineas(ls []Linea) string {
	var out []string
	for _, l := range ls {
		out = append(out, string(l.Estado)+" "+l.Titulo+" | "+l.Detalle)
	}
	return strings.Join(out, "\n")
}

func TestComprobarUnaRecetaContraLoQueHay(t *testing.T) {
	c, _, f, e := montar(t)
	calc := &calculo.Resultado{Moneda: "USD", Grupos: []calculo.Grupo{{Nombre: "bucket 1", Totales: map[string]float64{"standard": 11.5}}}}
	ls := c.Receta(context.Background(), e, f, nil, []*calculo.Resultado{calc})
	want := strings.Join([]string{
		"bien vpc | vpc-1",
		"bien máquina pública | i-1",
		"bien la pública responde por http | contiene «cloud-samu»",
		"mal la privada no tiene ip pública | es «10.0.2.10» y se esperaba que no hubiera nada",
		"bien la vpc tiene su cidr | 10.0.0.0/16",
		"a mano ssh a la privada desde la pública | entra por ssh a la pública y desde ahí a la privada",
		"bien lee por ssm | contiene «hola»",
		"bien total del bucket | 11,50 $",
	}, "\n")
	if got := lineas(ls); got != want {
		t.Errorf("líneas:\n%s\nquiero:\n%s", got, want)
	}
	b, m, am, ns := Cuenta(ls)
	if b != 6 || m != 1 || am != 1 || ns != 0 {
		t.Errorf("cuenta = %d %d %d %d", b, m, am, ns)
	}
}

func TestLoQueNoEstaNoSePuedeComprobar(t *testing.T) {
	c, d, f, e := montar(t)
	d.Respuestas["aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+fin] = orden.Respuesta{Salida: []byte(`{"Vpcs":[]}`)}
	ls := c.Receta(context.Background(), e, f, nil, nil)
	got := lineas(ls)
	for _, trozo := range []string{
		"mal vpc | no está",
		"no se puede máquina pública | depende de «vpc_id», que no se ha encontrado",
		"no se puede la pública responde por http | depende de «ip», que no se ha encontrado",
		"no se puede total del bucket | no hay ningún cálculo",
	} {
		if !strings.Contains(got, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, got)
		}
	}
}

func TestLaVarianteYCuando(t *testing.T) {
	c, d, f, e := montar(t)
	f.ElegirVariante("lab")
	f.Cambiar("nat", "sí")
	d.Respuestas["aws ec2 describe-nat-gateways"+fin] = orden.Respuesta{Salida: []byte(`{"NatGateways":[{"NatGatewayId":"nat-1"}]}`)}
	d.Respuestas["aws ec2 describe-nat-gateways --nat-gateway-ids nat-1"+fin] = orden.Respuesta{Salida: []byte(`{}`)}
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	for _, trozo := range []string{"bien nat gateway | nat-1", "bien el nat existe | responde", "a mano solo en el lab | mira la consola"} {
		if !strings.Contains(got, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, got)
		}
	}
}

func TestUnaOrdenQueFalla(t *testing.T) {
	c, d, f, e := montar(t)
	d.Respuestas["aws ec2 describe-vpcs --vpc-ids vpc-1"+fin] = orden.Respuesta{Codigo: 254, Error: []byte("An error occurred (InvalidVpcID.NotFound) when calling the DescribeVpcs operation: no está")}
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	if !strings.Contains(got, "mal la vpc tiene su cidr | no está · InvalidVpcID.NotFound") {
		t.Errorf("líneas:\n%s", got)
	}
}

func TestResumenYMarkdown(t *testing.T) {
	ls := []Linea{
		{Estado: Bien, Titulo: "vpc", Detalle: "vpc-1", Ordenes: []string{"aws ec2 describe-vpcs"}},
		{Estado: Mal, Titulo: "ruta privada", Detalle: "tiene salida | y no debería"},
		{Estado: AMano, Titulo: "ssh", Detalle: "entra por ssh"},
	}
	if got := Resumen(ls); got != "1 bien · 1 mal · 1 a mano" {
		t.Errorf("resumen = %q", got)
	}
	md := Markdown("red", "academy · us-east-1", "2026-12-04 18:00", ls)
	for _, trozo := range []string{
		"# Comprobar · red\n\nacademy · us-east-1 · 2026-12-04 18:00 · 1 bien · 1 mal · 1 a mano\n",
		"| ✓ | vpc | vpc-1 |\n| ✗ | ruta privada | tiene salida \\| y no debería |\n| · | ssh | entra por ssh |\n",
		"## Órdenes\n\n```bash\n# vpc\naws ec2 describe-vpcs\n```",
	} {
		if !strings.Contains(md, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, md)
		}
	}
}

func TestLaExpresionLlevaValores(t *testing.T) {
	c, d, f, e := montar(t)
	d.Respuestas["aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+fin] = orden.Respuesta{Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-0","CidrBlock":"10.0.0.0/16","Tags":[{"Value":"otra"}]},{"VpcId":"vpc-1","Tags":[{"Value":"cloud-samu"}]}]}`)}
	e.Valor.Pasos[0].GuardaSiExiste.Mapa["vpc_id"] = "Vpcs[?Tags[?Value == '{vpc_nombre}']].VpcId | [0]"
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	if !strings.Contains(got, "bien vpc | vpc-1") {
		t.Errorf("líneas:\n%s", got)
	}
}

func TestUnPasoConPiezaSeComprueba(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/red/receta.yaml": {Data: []byte(`receta: red
titulo: red
valores:
  publica_nombre: { titulo: pública, defecto: cloud-publica }
pasos:
  - id: publica
    titulo: subred pública
    usa: subred
    con: { subred_nombre: "{publica_nombre}" }
    guarda: { publica_id: subred_id }
comprobaciones:
  - titulo: la pública tiene su cidr
    orden: aws ec2 describe-subnets --subnet-ids {publica_id}
    extrae: "Subnets[0].CidrBlock"
    es: 10.0.1.0/24
  - titulo: la máquina tiene ip pública
    orden: aws ec2 describe-addresses --public-ips {ip_publica}
`)},
		"aws/piezas/subred.yaml": {Data: []byte(`pieza: subred
titulo: subred
valores:
  subred_nombre: { titulo: nombre }
  subred_id:     { titulo: otra subred, defecto: no-es-esta }
pasos:
  - id: subred
    titulo: subred
    existe: aws ec2 describe-subnets --filters Name=tag:Name,Values={subred_nombre}
    guarda_si_existe: { subred_id: "Subnets[0].SubnetId" }
    orden: aws ec2 create-subnet
    guarda: { subred_id: Subnet.SubnetId }
    deshace: aws ec2 delete-subnet --subnet-id {subred_id}
  - id: ip
    titulo: ip pública
    existe: aws ec2 describe-instances --filters Name=subnet-id,Values={subred_id}
    guarda_si_existe: { ip_publica: "Reservations[0].Instances[0].PublicIpAddress" }
    orden: aws ec2 describe-instances --filters Name=subnet-id,Values={subred_id}
    guarda: { ip_publica: "Reservations[0].Instances[0].PublicIpAddress" }
    deshace: "no"
`)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-subnets --filters Name=tag:Name,Values=cloud-publica" + fin: {Salida: []byte(`{"Subnets":[{"SubnetId":"subnet-pub"}]}`)},
		"aws ec2 describe-instances --filters Name=subnet-id,Values=subnet-pub" + fin: {Salida: []byte(`{"Reservations":[]}`)},
		"aws ec2 describe-subnets --subnet-ids subnet-pub" + fin:                      {Salida: []byte(`{"Subnets":[{"CidrBlock":"10.0.1.0/24"}]}`)},
	}}
	m := &ejecucion.Motor{Nube: nube, Lanzador: d, Contexto: ejecucion.Contexto{Nombre: "academy", Perfil: "academy", Region: "us-east-1"}}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["red"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	got := lineas((&Comprobador{Motor: m}).Receta(context.Background(), e, f, nil, nil))
	want := strings.Join([]string{
		"bien subred pública | subnet-pub",
		"bien la pública tiene su cidr | 10.0.1.0/24",
		"no se puede la máquina tiene ip pública | depende de «ip_publica», que no se ha encontrado",
	}, "\n")
	if got != want {
		t.Errorf("líneas:\n%s\nquiero:\n%s", got, want)
	}
}

func TestLoQueSeMiraAManoLlevaSusDatos(t *testing.T) {
	c, _, f, e := montar(t)
	for i, cp := range e.Valor.Comprobaciones {
		if cp.Manual != "" && cp.Variante == "" {
			e.Valor.Comprobaciones[i].Manual = "entra por ssh a {ip}\ny luego a {privada_ip}\n"
		}
	}
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	if !strings.Contains(got, "a mano ssh a la privada desde la pública | entra por ssh a 54.1.2.3 y luego a <privada_ip>\n") {
		t.Errorf("líneas:\n%s", got)
	}
}

// En el lab, la receta de dos regiones creó la vpc b en us-west-2 con un
// paso «region: {region_b}» que usa una pieza, y comprobar la buscaba en
// us-east-1: «no está».
func TestUnPasoConRegionQueUsaUnaPiezaSeMiraEnSuRegion(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov + "regiones: [us-east-1, us-west-2]\n")},
		"aws/recetas/b/receta.yaml": {Data: []byte(`receta: b
titulo: b
valores:
  region_b: { titulo: región b, tipo: region, defecto: us-west-2 }
pasos:
  - id: vpc_b
    titulo: vpc de la región b
    region: "{region_b}"
    usa: vpc
`)},
		"aws/piezas/vpc.yaml": {Data: []byte(`pieza: vpc
titulo: vpc
pasos:
  - id: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values=b
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc
    deshace: aws ec2 delete-vpc
`)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-vpcs --filters Name=tag:Name,Values=b --profile academy --region us-west-2 --output json": {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-b"}]}`)},
		"aws ec2 describe-vpcs --filters Name=tag:Name,Values=b" + fin:                                              {Salida: []byte(`{"Vpcs":[]}`)},
	}}
	m := &ejecucion.Motor{Nube: nube, Lanzador: d, Contexto: ejecucion.Contexto{Nombre: "academy", Perfil: "academy", Region: "us-east-1"}}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["b"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ls := (&Comprobador{Motor: m}).Receta(context.Background(), e, f, nil, nil)
	if len(ls) != 1 || ls[0].Estado != Bien || ls[0].ID != "vpc-b" {
		t.Errorf("líneas:\n%s\npedidas %v", lineas(ls), d.Pedidas)
	}
}

// GUARD -> Visto en el lab: «simulacro --corregir» no encontraba la vpc por
// defecto, que la receta solo lee, y todo lo demás salía «no se puede».
const recetaQueLee = `receta: defecto
titulo: en la vpc por defecto
programas: [aws]
valores:
  nombre: { titulo: máquina, defecto: web }
pasos:
  - id: vpc
    titulo: vpc por defecto
    orden: aws ec2 describe-vpcs --filters Name=is-default,Values=true
    guarda: { vpc_id: "Vpcs[0].VpcId" }
    deshace: "no"
  - id: aviso
    titulo: avisar por correo
    orden: aws sns publish --message hola
    guarda: { mensaje_id: MessageId }
    deshace: "no"
  - id: maquina
    titulo: máquina
    existe: aws ec2 describe-instances --filters Name=vpc-id,Values={vpc_id}
    guarda_si_existe: { maquina_id: "Reservations[0].Instances[0].InstanceId" }
    orden: aws ec2 run-instances
    deshace: "no"
`

func montarLaQueLee(t *testing.T, proveedor string) (*Comprobador, *orden.Doble, *valores.Formulario, archivo.Entrada[archivo.Receta]) {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":              {Data: []byte(proveedor)},
		"aws/recetas/defecto/receta.yaml": {Data: []byte(recetaQueLee)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-vpcs --filters Name=is-default,Values=true" + fin:       {Salida: []byte(`{"Vpcs":[{"VpcId":"vpc-serie"}]}`)},
		"aws ec2 describe-instances --filters Name=vpc-id,Values=vpc-serie" + fin: {Salida: []byte(`{"Reservations":[{"Instances":[{"InstanceId":"i-9"}]}]}`)},
	}}
	m := &ejecucion.Motor{Nube: nube, Lanzador: d, Contexto: ejecucion.Contexto{Nombre: "academy", Perfil: "academy", Region: "us-east-1"}}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["defecto"]
	f, err := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	if err != nil {
		t.Fatal(err)
	}
	return &Comprobador{Motor: m}, d, f, e
}

func TestUnPasoQueSoloLeeSeRepiteParaEncontrarLoQueGuarda(t *testing.T) {
	c, d, f, e := montarLaQueLee(t, prov+"solo_lee: '^aws \\S+ (describe|get|list)-'\n")
	ls := c.Receta(context.Background(), e, f, nil, nil)
	// El paso que solo lee recoge su dato y no sale como línea: no es algo
	// montado. El que publica no se lanza: no solo lee.
	if got, want := lineas(ls), "bien máquina | i-9"; got != want {
		t.Errorf("líneas:\n%s\nquiero:\n%s", got, want)
	}
	for _, l := range d.Pedidas {
		if strings.Contains(l, "sns publish") {
			t.Errorf("se lanzó una orden que no solo lee: %s", l)
		}
	}

	// Con lo guardado de una ejecución no hace falta volver a preguntar.
	d.Pedidas = nil
	c.Receta(context.Background(), e, f, map[string]any{"vpc_id": "vpc-serie"}, nil)
	for _, l := range d.Pedidas {
		if strings.Contains(l, "describe-vpcs") {
			t.Errorf("se repitió una lectura que ya se sabía: %s", l)
		}
	}

	// Si lo que lee no está, se dice, y lo que depende de ello no se puede.
	d.Respuestas["aws ec2 describe-vpcs --filters Name=is-default,Values=true"+fin] = orden.Respuesta{Salida: []byte(`{"Vpcs":[]}`)}
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	want := "mal vpc por defecto | no está\nno se puede máquina | depende de «vpc_id», que no se ha encontrado"
	if got != want {
		t.Errorf("líneas:\n%s\nquiero:\n%s", got, want)
	}
}

func TestSinSoloLeeEnElProveedorNoSeRepiteNingunPaso(t *testing.T) {
	c, d, f, e := montarLaQueLee(t, prov)
	got := lineas(c.Receta(context.Background(), e, f, nil, nil))
	if want := "no se puede máquina | depende de «vpc_id», que no se ha encontrado"; got != want {
		t.Errorf("líneas:\n%s\nquiero:\n%s", got, want)
	}
	if len(d.Pedidas) != 0 {
		t.Errorf("lanzadas = %q", d.Pedidas)
	}
}
