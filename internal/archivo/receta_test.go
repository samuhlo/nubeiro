package archivo

import (
	"strings"
	"testing"
	"time"
)

// recetaEjemplo es la de recetas.md, con un poco de todo.
const recetaEjemplo = `receta: red-publica-privada
titulo: red pública y privada
grupo: redes
proveedor: aws
origen: MP5163 · laboratorio VPC en 9 pasos
programas: [aws, curl]
describe: >
  Una VPC con una subred que sale a internet y otra que no,
  y una máquina en cada una.

valores:
  vpc_nombre:   { titulo: vpc · nombre,    defecto: "{patron:vpc}" }
  vpc_cidr:     { titulo: vpc · cidr,      tipo: cidr, defecto: 10.0.0.0/16 }
  publica_cidr: { titulo: pública · cidr,  tipo: cidr, dentro_de: vpc_cidr, defecto: 10.0.1.0/24 }
  zona:         { titulo: zona,            tipo: eleccion, de: zonas }
  nat:          { titulo: nat gateway,     tipo: si_no, defecto: no }
  clases:       { titulo: clases,          tipo: lista, defecto: [standard, standard-ia] }
  origen:       { titulo: origen,          tipo: eleccion, de: [todos, mi ip] }

variantes:
  lab-9-pasos:
    describe: los valores del laboratorio de MP5163
    vpc_nombre: cloud-samu
    clases: [standard]

pasos:
  - id: vpc
    titulo: vpc
    explica: >
      Una VPC es tu red privada dentro de AWS.
    existe: >
      aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: >
      aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    guarda: { vpc_id: Vpc.VpcId, vpc_cidr_real: Vpc.CidrBlock }
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
    consola: vpc
    si_falla:
      UnauthorizedOperation: { cambia: vpc_cidr, dice: este lab no deja ese cidr }

  - id: mrap
    titulo: punto de acceso multirregión
    region: us-west-2
    orden: aws s3control create-multi-region-access-point --account-id {cuenta}
    espera:
      orden: aws s3control get-multi-region-access-point --account-id {cuenta}
      extrae: AccessPoint.Status
      hasta: READY
      falla_si: FAILED
      cada: 30s
      maximo: 40m
      guarda: { mrap_alias: AccessPoint.Alias }

  - id: nat
    titulo: nat gateway
    cuando: nat
    usa: aws/piezas/nat-crear
    con: { subred_id: "{vpc_id}" }

comprobaciones:
  - titulo: la privada no tiene ip pública
    orden: aws ec2 describe-instances --instance-ids {vpc_id}
    extrae: "Reservations[0].Instances[0].PublicIpAddress"
    es: null
  - titulo: responde
    orden: curl -s http://x
    contiene: "{perfil.alumno}"
  - titulo: ssh a la privada
    manual: entra por ssh
`

func TestLeerRecetaEntera(t *testing.T) {
	r, err := LeerReceta([]byte(recetaEjemplo))
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if r.Nombre != "red-publica-privada" || r.Grupo != "redes" || len(r.Programas) != 2 {
		t.Errorf("cabecera = %+v", r.Cabecera)
	}
	if strings.Join(r.Valores.Claves, ",") != "vpc_nombre,vpc_cidr,publica_cidr,zona,nat,clases,origen" {
		t.Errorf("valores en orden = %v", r.Valores.Claves)
	}
	if v := r.Valores.Mapa["publica_cidr"]; v.Tipo != "cidr" || v.DentroDe != "vpc_cidr" || v.Defecto.Texto != "10.0.1.0/24" || v.Linea != 14 {
		t.Errorf("publica_cidr = %+v", v)
	}
	if v := r.Valores.Mapa["clases"]; !v.Defecto.EsLista || strings.Join(v.Defecto.Lista, ",") != "standard,standard-ia" {
		t.Errorf("clases = %+v", v)
	}
	if v := r.Valores.Mapa["origen"]; !v.De.EsLista || v.De.Lista[1] != "mi ip" {
		t.Errorf("origen.de = %+v", v.De)
	}
	if v := r.Valores.Mapa["zona"]; v.De.EsLista || v.De.Texto != "zonas" {
		t.Errorf("zona.de = %+v", v.De)
	}
	va := r.Variantes.Mapa["lab-9-pasos"]
	if va.Describe != "los valores del laboratorio de MP5163" || va.Valores.Mapa["vpc_nombre"].Texto != "cloud-samu" || !va.Valores.Mapa["clases"].EsLista {
		t.Errorf("variante = %+v", va)
	}

	if len(r.Pasos) != 3 {
		t.Fatalf("pasos = %d", len(r.Pasos))
	}
	vpc := r.Pasos[0]
	if vpc.ID != "vpc" || vpc.Linea != 27 || strings.TrimSpace(vpc.Orden) != "aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}" {
		t.Errorf("vpc = %+v", vpc)
	}
	if strings.Join(vpc.Guarda.Claves, ",") != "vpc_id,vpc_cidr_real" || vpc.GuardaSiExiste.Mapa["vpc_id"] != "Vpcs[0].VpcId" {
		t.Errorf("guarda = %+v · %+v", vpc.Guarda, vpc.GuardaSiExiste)
	}
	if vpc.Espera == nil || !vpc.Espera.EsWait || vpc.Espera.Orden != "aws ec2 wait vpc-available --vpc-ids {vpc_id}" {
		t.Errorf("espera = %+v", vpc.Espera)
	}
	if vpc.SiFalla["UnauthorizedOperation"].Cambia != "vpc_cidr" {
		t.Errorf("si_falla = %+v", vpc.SiFalla)
	}
	mrap := r.Pasos[1]
	if mrap.Region != "us-west-2" || mrap.Espera.EsWait || mrap.Espera.Hasta != "READY" || mrap.Espera.Cada != 30*time.Second || mrap.Espera.Maximo != 40*time.Minute || mrap.Espera.Guarda.Mapa["mrap_alias"] != "AccessPoint.Alias" {
		t.Errorf("mrap espera = %+v", mrap.Espera)
	}
	if nat := r.Pasos[2]; nat.Usa != "aws/piezas/nat-crear" || nat.Con.Mapa["subred_id"].Texto != "{vpc_id}" || nat.Cuando.String() != "nat" {
		t.Errorf("nat = %+v", nat)
	}

	c := r.Comprobaciones
	if len(c) != 3 || !c[0].HayEs || c[0].Es != nil || c[1].HayEs || c[1].Contiene != "{perfil.alumno}" || c[2].Manual != "entra por ssh" {
		t.Errorf("comprobaciones = %+v", c)
	}
}

func TestUnaClaveMalEscritaDentroDeUnPasoSeVe(t *testing.T) {
	_, err := LeerReceta([]byte(`receta: x
titulo: x
pasos:
  - id: a
    orden: aws x
    deshaz: aws y
`))
	if err == nil || err.Error() != "línea 6: clave desconocida «deshaz»" {
		t.Errorf("error = %v", err)
	}
}

func TestUnaClaveMalEscritaDentroDeUnValorYDeUnaEspera(t *testing.T) {
	_, err := LeerReceta([]byte(`receta: x
valores:
  a: { titulo: a, tipe: cidr }
`))
	if err == nil || err.Error() != "línea 3: clave desconocida «tipe»" {
		t.Errorf("error = %v", err)
	}
	_, err = LeerReceta([]byte(`receta: x
pasos:
  - id: a
    orden: aws x
    espera: { orden: aws y, hast: READY }
`))
	if err == nil || err.Error() != "línea 5: clave desconocida «hast»" {
		t.Errorf("error = %v", err)
	}
}

func TestLeerPieza(t *testing.T) {
	p, err := LeerPieza([]byte(`pieza: grupo-regla-anadir
titulo: añadir regla de entrada
sobre: grupo-seguridad
valores:
  grupo_id: { tipo: recurso, de: grupo-seguridad }
  puerto:   { tipo: numero, defecto: 80 }
pasos:
  - id: regla
    explica: Los grupos de seguridad tienen estado.
    orden: aws ec2 authorize-security-group-ingress --group-id {grupo_id} --port {puerto}
    deshace: aws ec2 revoke-security-group-ingress --group-id {grupo_id} --port {puerto}
`))
	if err != nil {
		t.Fatal(err)
	}
	if p.Nombre != "grupo-regla-anadir" || p.Sobre != "grupo-seguridad" || p.Valores.Mapa["puerto"].Defecto.Texto != "80" {
		t.Errorf("pieza = %+v", p)
	}
}

func TestLeerTipoDeRecurso(t *testing.T) {
	r, err := LeerRecurso([]byte(`recurso: vpc
titulo: vpc
plural: vpc
grupo: redes
servicio: EC2
lista:
  orden: aws ec2 describe-vpcs
  elementos: "Vpcs[]"
  id: VpcId
  nombre: "Tags[?Key=='Name']|[0].Value"
  columnas:
    cidr: CidrBlock
    por defecto: IsDefault
detalle:
  - titulo: subredes
    recurso: subred
    filtro: "Name=vpc-id,Values={id}"
consola: "vpcconsole/home?region={region}#VpcDetails:VpcId={id}"
borrar: aws ec2 delete-vpc --vpc-id {id}
`))
	if err != nil {
		t.Fatal(err)
	}
	if r.Nombre != "vpc" || r.Lista.Elementos != "Vpcs[]" || strings.Join(r.Lista.Columnas.Claves, ",") != "cidr,por defecto" || r.Detalle[0].Recurso != "subred" {
		t.Errorf("recurso = %+v", r)
	}
}

func TestLeerTarifa(t *testing.T) {
	tf, err := LeerTarifa([]byte(`tarifa: s3
titulo: precios de s3
moneda: USD
fecha: 2026-12-04
fuente: https://aws.amazon.com/s3/pricing/
tb_en_gb: 1024
regiones: [us-east-1, us-west-2]
conceptos:
  almacenamiento.standard:
    unidad: GB-mes
    tramos: [{ gb: 51200, precio: 0.023 }]
  entrada: { unidad: GB, precio: 0 }
  salida:
    unidad: GB
    de_la_cuenta: sí
    tramos:
      - { gb: 100,   precio: 0 }
      - { gb: 10240, precio: 0.09 }
`))
	if err != nil {
		t.Fatal(err)
	}
	if tf.Nombre != "s3" || tf.Fecha != "2026-12-04" || tf.TBenGB != 1024 {
		t.Errorf("tarifa = %+v", tf)
	}
	s := tf.Conceptos["salida"]
	if !bool(s.DeLaCuenta) || len(s.Tramos) != 2 || s.Tramos[1].Precio != 0.09 {
		t.Errorf("salida = %+v", s)
	}
	if e := tf.Conceptos["entrada"]; e.Precio == nil || *e.Precio != 0 {
		t.Errorf("entrada = %+v", e)
	}
}

func TestLeerLista(t *testing.T) {
	l, err := LeerLista([]byte(`lista: zonas
titulo: zonas de la región
orden: aws ec2 describe-availability-zones
elementos: "AvailabilityZones[]"
valor: ZoneName
`))
	if err != nil || l.Nombre != "zonas" || l.Valor != "ZoneName" {
		t.Errorf("lista = %+v, %v", l, err)
	}
}

func TestUnaOpcionPuedeDependerDeVariosSiNo(t *testing.T) {
	p := Paso{Orden: "aws x", Opciones: Ordenado[string]{
		Claves: []string{"a, no b", "a"},
		Mapa:   map[string]string{"a, no b": "--uno", "a": "--dos"},
	}}
	si := map[string]bool{"a": true, "b": true}
	cumple := func(c string) bool {
		valor, negada := Condicion(c)
		return si[valor] != negada
	}
	if got := p.OrdenCon(cumple); got != "aws x --dos" {
		t.Errorf("con b: %q", got)
	}
	si["b"] = false
	if got := p.OrdenCon(cumple); got != "aws x --uno --dos" {
		t.Errorf("sin b: %q", got)
	}
	if got := CuandoDeOpcion("a, no b"); len(got) != 2 || got[1] != "no b" {
		t.Errorf("cuando = %v", got)
	}
}

func TestUnaComaSinComillasSeExplica(t *testing.T) {
	_, err := LeerReceta([]byte("receta: r\ntitulo: r\nvalores:\n  vpc: { titulo: vpc (si no, la de por defecto), tipo: si_no }\npasos: []\n"))
	if err == nil || err.Error() != "línea 4: clave desconocida «la de por defecto)»: ¿una coma dentro de un texto sin comillas? ponlo entre comillas" {
		t.Errorf("err = %v", err)
	}
}
