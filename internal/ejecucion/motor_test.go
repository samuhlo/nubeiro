package ejecucion

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

const provAws = `proveedor: aws
programa: aws
regiones: [us-east-1, us-west-2]
anade:
  perfil: [--profile, "{perfil}"]
  region: [--region, "{region}"]
  siempre: [--output, json]
errores:
  forma: 'An error occurred \(([^)]+)\)(?: when calling the ([A-Za-z0-9]+) operation)?: ?(.*)'
  caducada: [ExpiredToken]
  no_existe: ["*.NotFound", NoSuchBucket]
  claros:
    UnauthorizedOperation: no tienes permiso para esto en esta cuenta
etiquetas:
  opcion: --tag-specifications
  forma: "ResourceType={tipo},Tags=[{lista}]"
  una: "{Key={clave},Value={valor}}"
`

const recetaRed = `receta: red
titulo: red
valores:
  vpc_nombre: { titulo: vpc, defecto: cloud-samu }
  vpc_cidr:   { titulo: cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  puertos:    { titulo: puertos, tipo: lista, defecto: [22, 80] }
  nat:        { titulo: nat, tipo: si_no, defecto: no }
  tipo:       { titulo: tipo, defecto: t3.micro }
  region_b:   { titulo: región b, tipo: region, defecto: us-west-2 }
pasos:
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr}
    guarda: { vpc_id: Vpc.VpcId }
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: reglas
    titulo: reglas
    repite: puertos
    orden: aws ec2 authorize --vpc {vpc_id} --port {elemento}
    guarda: { regla_id: Regla.Id }
    deshace: aws ec2 revoke --id {regla_id}
  - id: nat
    titulo: nat gateway
    cuando: nat
    usa: nat-crear
    con: { vpc_id: "{vpc_id}" }
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances --instance-type {tipo}
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace:
      - aws ec2 terminate-instances --instance-ids {maquina_id}
      - aws ec2 wait instance-terminated --instance-ids {maquina_id}
    si_falla:
      UnauthorizedOperation: { cambia: tipo, dice: este lab no deja usar ese tipo }
  - id: oregon
    titulo: punto en oregón
    region: "{region_b}"
    orden: aws s3control create --name p
    espera:
      orden: aws s3control get --name p
      extrae: Status
      hasta: READY
      falla_si: FAILED
      dice: Motivo
      cada: 30s
      maximo: 5m
      guarda: { alias: Alias }
    deshace: aws s3control delete --name p
`

const piezaNat = `pieza: nat-crear
titulo: nat
valores:
  vpc_id: { titulo: vpc }
pasos:
  - id: eip
    titulo: ip elástica
    orden: aws ec2 allocate-address
    guarda: { eip_id: AllocationId }
    deshace: aws ec2 release-address --allocation-id {eip_id}
  - id: nat
    titulo: nat
    orden: aws ec2 create-nat --vpc {vpc_id} --eip {eip_id}
    guarda: { nat_id: Nat.Id }
    deshace: aws ec2 delete-nat --id {nat_id}
`

const fin = " --profile academy --region us-east-1 --output json"
const finOregon = " --profile academy --region us-west-2 --output json"

type banco struct {
	motor   *Motor
	doble   *orden.Doble
	nube    *archivo.Nube
	dir     string
	dormir  []time.Duration
	eventos []Evento
}

func nuevoBanco(t *testing.T) *banco {
	t.Helper()
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte(provAws)},
		"aws/recetas/red/receta.yaml": {Data: []byte(recetaRed)},
		"aws/piezas/nat-crear.yaml":   {Data: []byte(piezaNat)},
	}})
	nube := cat.Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	b := &banco{doble: &orden.Doble{Respuestas: map[string]orden.Respuesta{}}, nube: nube, dir: t.TempDir()}
	b.motor = &Motor{
		Nube:     nube,
		Lanzador: b.doble,
		Contexto: Contexto{Nombre: "academy", Perfil: "academy", Region: "us-east-1", Cuenta: "471200008830"},
		Dir:      b.dir,
		Ahora:    func() time.Time { return time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC) },
		Dormir:   func(_ context.Context, d time.Duration) error { b.dormir = append(b.dormir, d); return nil },
		Hay:      func(string) bool { return true },
		Avisar:   func(e Evento) { b.eventos = append(b.eventos, e) },
	}
	return b
}

func (b *banco) responde(linea, json string) {
	b.doble.Respuestas[linea] = orden.Respuesta{Salida: []byte(json)}
}

func (b *banco) falla(linea string, codigo int, stderr string) {
	b.doble.Respuestas[linea] = orden.Respuesta{Codigo: codigo, Error: []byte(stderr)}
}

// cuentaVacia: no existe nada y todo se crea bien.
func (b *banco) cuentaVacia() {
	b.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+fin, `{"Vpcs":[]}`)
	b.responde("aws ec2 create-vpc --cidr-block 10.0.0.0/16"+fin, `{"Vpc":{"VpcId":"vpc-1"}}`)
	b.responde("aws ec2 wait vpc-available --vpc-ids vpc-1"+fin, ``)
	b.responde("aws ec2 authorize --vpc vpc-1 --port 22"+fin, `{"Regla":{"Id":"r-22"}}`)
	b.responde("aws ec2 authorize --vpc vpc-1 --port 80"+fin, `{"Regla":{"Id":"r-80"}}`)
	b.responde("aws ec2 run-instances --instance-type t3.micro"+fin, `{"Instances":[{"InstanceId":"i-1"}]}`)
	b.responde("aws s3control create --name p"+finOregon, `{}`)
	b.doble.Secuencias = map[string][]orden.Respuesta{
		"aws s3control get --name p" + finOregon: {
			{Salida: []byte(`{"Status":"CREATING"}`)},
			{Salida: []byte(`{"Status":"CREATING"}`)},
			{Salida: []byte(`{"Status":"READY","Alias":"m1.mrap"}`)},
		},
	}
}

func (b *banco) nueva(t *testing.T, cambiar func(*valores.Formulario)) (*Ejecucion, *valores.Formulario) {
	t.Helper()
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := b.nube.Recetas["red"]
	f, err := valores.Nuevo(&e.Valor.Cabecera, perfil, b.nube.Proveedor)
	if err != nil {
		t.Fatal(err)
	}
	if cambiar != nil {
		cambiar(f)
	}
	ej, err := b.motor.Nueva("red", f)
	if err != nil {
		t.Fatal(err)
	}
	return ej, f
}

func TestEjecutarEnteraCreaEnOrdenYLoApunta(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	ej, f := b.nueva(t, nil)
	if ej.Numero != "0001" {
		t.Errorf("número = %q", ej.Numero)
	}
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("error: %v\npedidas: %q", err, b.doble.Pedidas)
	}
	want := []string{
		"aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu" + fin,
		"aws ec2 create-vpc --cidr-block 10.0.0.0/16" + fin,
		"aws ec2 wait vpc-available --vpc-ids vpc-1" + fin,
		"aws ec2 authorize --vpc vpc-1 --port 22" + fin,
		"aws ec2 authorize --vpc vpc-1 --port 80" + fin,
		"aws ec2 run-instances --instance-type t3.micro" + fin,
		"aws s3control create --name p" + finOregon,
		"aws s3control get --name p" + finOregon,
		"aws s3control get --name p" + finOregon,
		"aws s3control get --name p" + finOregon,
	}
	if strings.Join(b.doble.Pedidas, "\n") != strings.Join(want, "\n") {
		t.Errorf("pedidas:\n%s", strings.Join(b.doble.Pedidas, "\n"))
	}
	if ej.Estado != Hecha {
		t.Errorf("estado = %q", ej.Estado)
	}
	if got := ej.Guardados["regla_id"]; !igualLista(got, "r-22", "r-80") {
		t.Errorf("en un repite se guarda una lista: %v", got)
	}
	if ej.Guardados["alias"] != "m1.mrap" || ej.Guardados["maquina_id"] != "i-1" {
		t.Errorf("guardados = %v", ej.Guardados)
	}
	if ej.Paso("nat").Estado != Saltado {
		t.Errorf("nat = %+v", ej.Paso("nat"))
	}
	if len(b.dormir) != 2 || b.dormir[0] != 30*time.Second {
		t.Errorf("dormir = %v", b.dormir)
	}

	deshacer := ej.Deshacer()
	var lineas []string
	for _, d := range deshacer {
		lineas = append(lineas, strings.Join(d.Ordenes, " && ")+" @"+d.Region)
	}
	wantD := []string{
		"aws s3control delete --name p @us-west-2",
		"aws ec2 terminate-instances --instance-ids i-1 && aws ec2 wait instance-terminated --instance-ids i-1 @us-east-1",
		"aws ec2 revoke --id r-80 @us-east-1",
		"aws ec2 revoke --id r-22 @us-east-1",
		"aws ec2 delete-vpc --vpc-id vpc-1 @us-east-1",
	}
	if strings.Join(lineas, "\n") != strings.Join(wantD, "\n") {
		t.Errorf("deshacer:\n%s", strings.Join(lineas, "\n"))
	}

	// En disco: ejecucion.json, ordenes.sh y una ejecución leída igual.
	dir := filepath.Join(b.dir, "0001")
	leida, err := Leer(dir)
	if err != nil {
		t.Fatal(err)
	}
	if leida.Estado != Hecha || leida.Receta != "red" || leida.Contexto != "academy" || len(leida.Deshacer()) != 5 {
		t.Errorf("leída = %+v", leida)
	}
	ordenes, _ := os.ReadFile(filepath.Join(dir, "ordenes.sh"))
	if !strings.Contains(string(ordenes), "# nubeiro · ejecución 0001 · red · academy") || !strings.Contains(string(ordenes), "aws ec2 create-vpc --cidr-block 10.0.0.0/16"+fin) {
		t.Errorf("ordenes.sh:\n%s", ordenes)
	}
}

func igualLista(v any, want ...string) bool {
	l, ok := v.([]any)
	if !ok || len(l) != len(want) {
		return false
	}
	for i := range l {
		if l[i] != want[i] {
			return false
		}
	}
	return true
}

func TestLoQueYaExisteSeReutilizaYNoSeBorra(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.responde("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+fin, `{"Vpcs":[{"VpcId":"vpc-viejo"}]}`)
	b.responde("aws ec2 wait vpc-available --vpc-ids vpc-viejo"+fin, ``)
	b.responde("aws ec2 authorize --vpc vpc-viejo --port 22"+fin, `{"Regla":{"Id":"r-22"}}`)
	b.responde("aws ec2 authorize --vpc vpc-viejo --port 80"+fin, `{"Regla":{"Id":"r-80"}}`)
	ej, f := b.nueva(t, nil)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	for _, p := range b.doble.Pedidas {
		if strings.Contains(p, "create-vpc") {
			t.Errorf("no debería crear la vpc: %s", p)
		}
	}
	if ej.Paso("vpc").Estado != Reutilizado || ej.Guardados["vpc_id"] != "vpc-viejo" {
		t.Errorf("vpc = %+v", ej.Paso("vpc"))
	}
	for _, d := range ej.Deshacer() {
		if strings.Contains(strings.Join(d.Ordenes, " "), "delete-vpc") {
			t.Errorf("no se borra lo que no se creó: %s", d.Ordenes)
		}
	}
}

func TestUnFalloNoBorraNadaYProponeElArreglo(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.falla("aws ec2 run-instances --instance-type t3.micro"+fin, 254,
		"An error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized")
	ej, f := b.nueva(t, nil)
	err := b.motor.Ejecutar(context.Background(), ej, f)
	var ep *ErrorPaso
	if !errors.As(err, &ep) || ep.Paso != "maquina" {
		t.Fatalf("err = %v", err)
	}
	if ej.Estado != AMedias {
		t.Errorf("estado = %q", ej.Estado)
	}
	tr := ej.Paso("maquina").Tramos[0]
	if tr.Estado != Fallado || tr.Error.Codigo != "UnauthorizedOperation" || tr.Error.Arreglo == nil || tr.Error.Arreglo.Cambia != "tipo" || tr.Error.Arreglo.Dice != "este lab no deja usar ese tipo" {
		t.Errorf("tramo = %+v · error %+v", tr, tr.Error)
	}
	for _, p := range b.doble.Pedidas {
		if strings.Contains(p, "delete") || strings.Contains(p, "revoke") || strings.Contains(p, "terminate") {
			t.Errorf("un fallo no borra nada: %s", p)
		}
	}
	leida, _ := Leer(filepath.Join(b.dir, ej.Numero))
	if leida.Estado != AMedias || leida.Paso("maquina").Tramos[0].Error == nil {
		t.Errorf("en disco: %+v", leida)
	}
}

func TestEsperaQueFalla(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.doble.Secuencias["aws s3control get --name p"+finOregon] = []orden.Respuesta{{Salida: []byte(`{"Status":"FAILED"}`)}}
	ej, f := b.nueva(t, nil)
	err := b.motor.Ejecutar(context.Background(), ej, f)
	tr := ej.Paso("oregon").Tramos[0]
	if err == nil || tr.Error.Codigo != "ESPERA_FALLA" || tr.Error.Claro != "la espera terminó en «FAILED»" {
		t.Errorf("err = %v · tramo = %+v", err, tr.Error)
	}
	if !tr.Esperando {
		t.Error("la orden ya se lanzó: al seguir se retoma la espera")
	}
}

// Si la espera dice qué pasó («dice»), el fallo lo cuenta: su primera línea
// en la razón y todo en el mensaje.
func TestEsperaQueFallaYDicePorQue(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.doble.Secuencias["aws s3control get --name p"+finOregon] = []orden.Respuesta{{Salida: []byte(`{"Status":"FAILED","Motivo":"\nno encuentro el disco /dev/sdf\nNAME SIZE\nxvda 8G\n"}`)}}
	ej, f := b.nueva(t, nil)
	b.motor.Ejecutar(context.Background(), ej, f)
	e := ej.Paso("oregon").Tramos[0].Error
	if e == nil || e.Claro != "la espera terminó en «FAILED»: no encuentro el disco /dev/sdf" || e.Mensaje != "no encuentro el disco /dev/sdf\nNAME SIZE\nxvda 8G" {
		t.Errorf("error = %+v", e)
	}
}

// En el lab, el punto de acceso multirregión recién creado aún no se veía:
// get-multi-region-access-point daba NoSuchMultiRegionAccessPoint y la
// espera fallaba. Mientras se espera, «no existe» es «todavía no».
func TestEsperaQueTodaviaNoVeLoCreado(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.doble.Secuencias["aws s3control get --name p"+finOregon] = []orden.Respuesta{
		{Codigo: 254, Error: []byte("An error occurred (NoSuchBucket) when calling the GetMultiRegionAccessPoint operation: The specified Multi-Region Access Point does not exist.")},
		{Salida: []byte(`{"Status":"CREATING"}`)},
		{Salida: []byte(`{"Status":"READY"}`)},
	}
	ej, f := b.nueva(t, nil)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if tr := ej.Paso("oregon").Tramos[0]; tr.Estado != Hecho {
		t.Errorf("tramo = %+v", tr)
	}
}

func TestEsperaQueSeAgota(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	creando := make([]orden.Respuesta, 20)
	for i := range creando {
		creando[i] = orden.Respuesta{Salida: []byte(`{"Status":"CREATING"}`)}
	}
	b.doble.Secuencias["aws s3control get --name p"+finOregon] = creando
	ej, f := b.nueva(t, nil)
	b.motor.Ejecutar(context.Background(), ej, f)
	tr := ej.Paso("oregon").Tramos[0]
	if tr.Error == nil || tr.Error.Codigo != "ESPERA_AGOTADA" || tr.Error.Claro != "tras 5 min sigue en «CREATING» y se buscaba «READY»" {
		t.Errorf("tramo = %+v", tr.Error)
	}
	if len(b.dormir) != 10 {
		t.Errorf("5 min cada 30 s son 10 esperas: %d", len(b.dormir))
	}
}

func TestUsaUnaPiezaConSusValores(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.responde("aws ec2 allocate-address"+fin, `{"AllocationId":"eip-1"}`)
	b.responde("aws ec2 create-nat --vpc vpc-1 --eip eip-1"+fin, `{"Nat":{"Id":"nat-1"}}`)
	ej, f := b.nueva(t, func(f *valores.Formulario) { f.Cambiar("nat", "sí") })
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	nat := ej.Paso("nat")
	if nat.Estado != Hecho || len(nat.Tramos) != 2 || nat.Tramos[1].Clave != "nat" {
		t.Errorf("nat = %+v", nat)
	}
	if ej.Guardados["nat_id"] != "nat-1" {
		t.Errorf("lo que guarda la pieza sirve después: %v", ej.Guardados)
	}
	var lineas []string
	for _, d := range ej.Deshacer() {
		lineas = append(lineas, d.Ordenes...)
	}
	if !strings.Contains(strings.Join(lineas, "\n"), "aws ec2 delete-nat --id nat-1\naws ec2 release-address --allocation-id eip-1") {
		t.Errorf("deshacer:\n%s", strings.Join(lineas, "\n"))
	}
}

func TestUnProgramaQueNoEstaNoEmpiezaNada(t *testing.T) {
	b := nuevoBanco(t)
	b.motor.Hay = func(p string) bool { return p != "aws" }
	ej, f := b.nueva(t, nil)
	err := b.motor.Ejecutar(context.Background(), ej, f)
	if err == nil || err.Error() != "la receta usa «aws» y no está instalado" || len(b.doble.Pedidas) != 0 {
		t.Errorf("err = %v, pedidas = %q", err, b.doble.Pedidas)
	}
}

func TestLasEjecucionesSeNumeran(t *testing.T) {
	b := nuevoBanco(t)
	uno, _ := b.nueva(t, nil)
	dos, _ := b.nueva(t, nil)
	if uno.Numero != "0001" || dos.Numero != "0002" {
		t.Errorf("números = %s, %s", uno.Numero, dos.Numero)
	}
	if _, err := os.Stat(filepath.Join(b.dir, "0002", "ejecucion.json")); err != nil {
		t.Errorf("la ejecución nueva ya está en disco: %v", err)
	}
}

func TestAvisaDeCadaPaso(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	ej, f := b.nueva(t, nil)
	b.motor.Ejecutar(context.Background(), ej, f)
	var tipos []string
	for _, e := range b.eventos {
		if e.Paso == "vpc" {
			tipos = append(tipos, string(e.Tipo))
		}
	}
	if strings.Join(tipos, ",") != "empieza,orden,orden,esperando,orden,hecho" {
		t.Errorf("eventos de vpc = %v", tipos)
	}
}

func TestRepiteSobreUnaListaGuardada(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/etiquetas/receta.yaml": {Data: []byte(`receta: etiquetas
titulo: etiquetas
pasos:
  - id: leer
    orden: aws ec2 describe-tags
    guarda: { etiquetas: "Tags[]" }
    deshace: "no"
  - id: copiar
    repite: etiquetas
    orden: aws ec2 create-tags --key {elemento.Key} --value {elemento.Value}
    deshace: aws ec2 delete-tags --key {elemento.Key}
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 describe-tags"+fin, `{"Tags":[{"Key":"Owner","Value":"samuel_l"},{"Key":"Project","Value":"A2"}]}`)
	b.responde("aws ec2 create-tags --key Owner --value samuel_l"+fin, `{}`)
	b.responde("aws ec2 create-tags --key Project --value A2"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["etiquetas"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("etiquetas", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	var lineas []string
	for _, d := range ej.Deshacer() {
		lineas = append(lineas, d.Ordenes...)
	}
	if strings.Join(lineas, "|") != "aws ec2 delete-tags --key Project|aws ec2 delete-tags --key Owner" {
		t.Errorf("deshacer = %v", lineas)
	}
}

func TestUnaSesionCaducadaAMitadSeReconectaYSigue(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.doble.Secuencias["aws ec2 run-instances --instance-type t3.micro"+fin] = []orden.Respuesta{
		{Codigo: 254, Error: []byte("An error occurred (ExpiredToken) when calling the RunInstances operation: expired")},
		{Salida: []byte(`{"Instances":[{"InstanceId":"i-2"}]}`)},
	}
	reconexiones := 0
	b.motor.Reconectar = func(context.Context, *orden.Fallo) bool { reconexiones++; return true }
	ej, f := b.nueva(t, nil)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if reconexiones != 1 || ej.Guardados["maquina_id"] != "i-2" || ej.Estado != Hecha {
		t.Errorf("reconexiones %d, guardados %v, estado %s", reconexiones, ej.Guardados, ej.Estado)
	}
}

func TestUnaSesionCaducadaSinReconectarQuedaAMedias(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.falla("aws ec2 describe-vpcs --filters Name=tag:Name,Values=cloud-samu"+fin, 254,
		"An error occurred (ExpiredToken) when calling the DescribeVpcs operation: expired")
	ej, f := b.nueva(t, nil)
	err := b.motor.Ejecutar(context.Background(), ej, f)
	tr := ej.Paso("vpc").Tramos[0]
	if err == nil || !tr.Error.Caducada || ej.Estado != AMedias {
		t.Errorf("err %v, tramo %+v", err, tr.Error)
	}
	for _, p := range b.doble.Pedidas {
		if strings.Contains(p, "create-vpc") {
			t.Error("con la sesión caducada no se sabe si existe: no se crea")
		}
	}
}

func TestUnaPiezaDosVecesConSusNombresYCuandoNegado(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/piezas/subred.yaml": {Data: []byte(`pieza: subred
titulo: subred
valores:
  cidr: { titulo: cidr, tipo: cidr }
pasos:
  - id: subred
    orden: aws ec2 create-subnet --cidr-block {cidr}
    guarda: { subred_id: Subnet.SubnetId }
    deshace: aws ec2 delete-subnet --subnet-id {subred_id}
`)},
		"aws/recetas/dos/receta.yaml": {Data: []byte(`receta: dos
titulo: dos subredes
valores:
  nat: { titulo: nat, tipo: si_no, defecto: no }
pasos:
  - id: publica
    usa: subred
    con: { cidr: 10.0.1.0/24 }
    guarda: { publica_id: subred_id }
  - id: privada
    usa: subred
    con: { cidr: 10.0.2.0/24 }
    guarda: { privada_id: subred_id }
  - id: sin_nat
    cuando: no nat
    orden: aws ec2 ruta --a {privada_id} --desde {publica_id}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("dos", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatalf("avisos = %v", avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 create-subnet --cidr-block 10.0.1.0/24"+fin, `{"Subnet":{"SubnetId":"subnet-pub"}}`)
	b.responde("aws ec2 create-subnet --cidr-block 10.0.2.0/24"+fin, `{"Subnet":{"SubnetId":"subnet-priv"}}`)
	b.responde("aws ec2 ruta --a subnet-priv --desde subnet-pub"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["dos"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("dos", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	if ej.Guardados["publica_id"] != "subnet-pub" || ej.Guardados["privada_id"] != "subnet-priv" {
		t.Errorf("guardados = %v", ej.Guardados)
	}
	if ej.Paso("sin_nat").Estado != Hecho {
		t.Errorf("con nat a no, el paso «no nat» se hace: %s", ej.Paso("sin_nat").Estado)
	}
}

func TestGuardaEnFicheroNoDejaElSecretoEnLaEjecucion(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/clave/receta.yaml": {Data: []byte(`receta: clave
titulo: clave
valores:
  clave_nombre: { titulo: clave, defecto: mi-clave }
pasos:
  - id: clave
    orden: aws ec2 create-key-pair --key-name {clave_nombre}
    guarda: { clave_id: KeyPairId }
    guarda_en_fichero:
      ruta: "~/.ssh/{clave_nombre}.pem"
      extrae: KeyMaterial
    deshace: aws ec2 delete-key-pair --key-name {clave_nombre}
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("clave", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 create-key-pair --key-name mi-clave"+fin, `{"KeyPairId":"key-1","KeyMaterial":"-----BEGIN RSA PRIVATE KEY-----\nSECRETO\n-----END RSA PRIVATE KEY-----"}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["clave"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("clave", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(home, ".ssh", "mi-clave.pem")
	datos, err := os.ReadFile(ruta)
	if err != nil || !strings.Contains(string(datos), "SECRETO") {
		t.Fatalf("pem = %q, %v", datos, err)
	}
	if info, _ := os.Stat(ruta); info.Mode().Perm() != 0o600 {
		t.Errorf("permisos = %v", info.Mode().Perm())
	}
	estado, _ := os.ReadFile(filepath.Join(b.dir, ej.Numero, "ejecucion.json"))
	if strings.Contains(string(estado), "SECRETO") {
		t.Error("el secreto está en ejecucion.json")
	}
	for _, ev := range b.eventos {
		if strings.Contains(ev.Texto+ev.Orden, "SECRETO") {
			t.Errorf("el secreto sale en un evento: %+v", ev)
		}
	}
	if ej.Guardados["clave_id"] != "key-1" || ej.Paso("clave").Tramos[0].Ficheros[0] != ruta {
		t.Errorf("guardados %v, ficheros %v", ej.Guardados, ej.Paso("clave").Tramos[0].Ficheros)
	}
	if r := ej.Paso("clave").Tramos[0].Resumen; r != "key-1 · en ~/.ssh/mi-clave.pem" {
		t.Errorf("resumen = %q", r)
	}

	// Si aún no hay nada que guardar (la contraseña de windows tarda), falla
	// sin dejar un fichero vacío y se puede volver a intentar.
	os.Remove(ruta)
	b.responde("aws ec2 create-key-pair --key-name mi-clave"+fin, `{"KeyPairId":"key-1","KeyMaterial":""}`)
	ej, _ = b.motor.Nueva("clave", f)
	err = b.motor.Ejecutar(context.Background(), ej, f)
	var ep *ErrorPaso
	if !errors.As(err, &ep) || ep.Fallo.Codigo != "FICHERO_VACIO" || !strings.Contains(ep.Fallo.Claro, "aún no hay nada que guardar") {
		t.Errorf("error = %v", err)
	}
	if _, err := os.Stat(ruta); err == nil {
		t.Error("dejó un fichero vacío")
	}
}

func TestElPlanDiceLoQueNoSePuedeSustituir(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/rota/receta.yaml": {Data: []byte(`receta: rota
titulo: rota
pasos:
  - id: plantilla
    orden: aws ec2 create-launch-template --launch-template-data file://{fichero:no-esta.json}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["rota"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	_, err := b.motor.Plan("rota", f)
	if err == nil || err.Error() != "paso plantilla: no hay ningún fichero «no-esta.json» junto a la receta" {
		t.Errorf("error = %v", err)
	}
}

// Un paso que solo lee (su «existe» es su misma orden) sale una vez en el
// plan, como en el guion y en «receta leer».
func TestElPlanNoRepiteLaOrdenDeUnPasoQueSoloLee(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/ip/receta.yaml": {Data: []byte(`receta: ip
titulo: ip
pasos:
  - id: ip
    existe: aws ec2 describe-instances --instance-ids i-1
    guarda_si_existe: { ip: "Reservations[0].Instances[0].PublicIpAddress" }
    orden: aws ec2 describe-instances --instance-ids i-1
    guarda: { ip: "Reservations[0].Instances[0].PublicIpAddress" }
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["ip"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	plan, err := b.motor.Plan("ip", f)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan) != 1 || len(plan[0].Ordenes) != 1 {
		t.Errorf("órdenes: %q", plan[0].Ordenes)
	}
}

const recetaNacl = `receta: nacl
titulo: nacl
valores:
  subred_id: { titulo: subred, defecto: subnet-2 }
pasos:
  - id: actual
    orden: aws ec2 describe-network-acls --filters Name=association.subnet-id,Values={subred_id}
    guarda: { asociacion_id: "NetworkAcls[0].Associations[?SubnetId=='{subred_id}'].NetworkAclAssociationId | [0]" }
    deshace: "no"
`

func TestLaExpresionDeGuardaLlevaValores(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":           {Data: []byte(provAws)},
		"aws/recetas/nacl/receta.yaml": {Data: []byte(recetaNacl)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("nacl", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 describe-network-acls --filters Name=association.subnet-id,Values=subnet-2"+fin,
		`{"NetworkAcls":[{"NetworkAclId":"acl-0","Associations":[{"SubnetId":"subnet-1","NetworkAclAssociationId":"aclassoc-1"},{"SubnetId":"subnet-2","NetworkAclAssociationId":"aclassoc-2"}]}]}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["nacl"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("nacl", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if ej.Guardados["asociacion_id"] != "aclassoc-2" {
		t.Errorf("guardados = %v", ej.Guardados)
	}
}

const recetaOpciones = `receta: maq
titulo: maq
valores:
  ip_fija:    { titulo: ip fija, tipo: si_no, defecto: no }
  ip_privada: { titulo: ip privada, defecto: 10.0.1.10, cuando: ip_fija }
  perfil_lab: { titulo: perfil del lab, tipo: si_no, defecto: sí }
pasos:
  - id: maquina
    orden: aws ec2 run-instances --instance-type t3.micro
    opciones:
      ip_fija: --private-ip-address {ip_privada}
      perfil_lab: --iam-instance-profile Name=LabInstanceProfile
      no perfil_lab: --metadata-options HttpTokens=required
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
`

func TestLasOpcionesSeAnadenSegunSusSiNo(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":          {Data: []byte(provAws)},
		"aws/recetas/maq/receta.yaml": {Data: []byte(recetaOpciones)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("maq", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["maq"]
	for _, c := range []struct {
		ip, perfil string
		linea      string
	}{
		{"no", "sí", "aws ec2 run-instances --instance-type t3.micro --iam-instance-profile Name=LabInstanceProfile"},
		{"sí", "no", "aws ec2 run-instances --instance-type t3.micro --private-ip-address 10.0.1.10 --metadata-options HttpTokens=required"},
	} {
		b := nuevoBanco(t)
		b.motor.Nube = nube
		b.responde(c.linea+fin, `{"Instances":[{"InstanceId":"i-1"}]}`)
		f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
		f.Cambiar("ip_fija", c.ip)
		f.Cambiar("perfil_lab", c.perfil)
		plan, err := b.motor.Plan("maq", f)
		if err != nil || len(plan) != 1 || plan[0].Ordenes[0] != c.linea+" --profile academy --region us-east-1 --output json" {
			t.Errorf("plan = %+v, %v", plan, err)
		}
		ej, _ := b.motor.Nueva("maq", f)
		if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
			t.Errorf("ip %s, perfil %s: %v", c.ip, c.perfil, err)
		}
	}
}

func TestUnaPiezaLeeSusFicherosYElPlanNoEscribeNada(t *testing.T) {
	t.Chdir(t.TempDir())
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/web/receta.yaml": {Data: []byte(`receta: web
titulo: web
pasos:
  - id: maquina
    usa: maq
    con: { texto: hola }
`)},
		"aws/piezas/maq.yaml": {Data: []byte(`pieza: maq
titulo: maq
valores:
  texto: { titulo: texto, defecto: x }
pasos:
  - id: maquina
    orden: aws ec2 run-instances --user-data file://{fichero:ud.sh}
    deshace: "no"
`)},
		"aws/piezas/ud.sh": {Data: []byte("echo {texto}\n")},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("web", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["web"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	plan, err := b.motor.Plan("web", f)
	if err != nil || !strings.Contains(plan[0].Ordenes[0], "--user-data file://ficheros/ud.sh") {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	if _, err := os.Stat("ficheros"); err == nil {
		t.Error("el plan escribió ficheros")
	}
	ej, _ := b.motor.Nueva("web", f)
	ruta := filepath.Join(b.dir, ej.Numero, "ficheros", "ud.sh")
	b.responde("aws ec2 run-instances --user-data file://"+ruta+fin, `{}`)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != "echo hola\n" {
		t.Errorf("ud.sh = %q", datos)
	}
}

func TestUnaPiezaUsaSuConAunqueAlgoGuardadoSeLlameIgual(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/dos/receta.yaml": {Data: []byte(`receta: dos
titulo: dos
pasos:
  - id: publica
    usa: subred
    con: { cidr: 10.0.1.0/24 }
    guarda: { publica_id: subred_id }
  - id: privada
    usa: subred
    con: { cidr: 10.0.2.0/24 }
    guarda: { privada_id: subred_id }
  - id: maquina
    usa: maquina
    con: { subred_id: "{publica_id}" }
`)},
		"aws/piezas/subred.yaml": {Data: []byte(`pieza: subred
titulo: subred
valores:
  cidr: { titulo: cidr }
pasos:
  - id: subred
    orden: aws ec2 create-subnet --cidr-block {cidr}
    guarda: { subred_id: Subnet.SubnetId }
    deshace: "no"
`)},
		"aws/piezas/maquina.yaml": {Data: []byte(`pieza: maquina
titulo: maquina
valores:
  subred_id: { titulo: subred }
pasos:
  - id: maquina
    orden: aws ec2 run-instances --subnet-id {subred_id}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("dos", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 create-subnet --cidr-block 10.0.1.0/24"+fin, `{"Subnet":{"SubnetId":"subnet-pub"}}`)
	b.responde("aws ec2 create-subnet --cidr-block 10.0.2.0/24"+fin, `{"Subnet":{"SubnetId":"subnet-priv"}}`)
	b.responde("aws ec2 run-instances --subnet-id subnet-pub"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["dos"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("dos", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
}

func TestLasEtiquetasDeLaRecetaYDelPasoLleganALaPieza(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/web/receta.yaml": {Data: []byte(`receta: web
titulo: web
valores:
  proyecto:    { titulo: proyecto, defecto: MP5161-UD2 }
  responsable: { titulo: responsable, defecto: "" }
etiquetas:
  proyecto: "{proyecto}"
  responsable: "{responsable}"
pasos:
  - id: base
    usa: maq
    con: { maquina_nombre: ec2-base }
    etiquetas: { funcion: base }
  - id: suelto
    orden: aws ec2 create-volume {etiquetas:volume}
    etiquetas: { funcion: datos }
    deshace: "no"
`)},
		"aws/piezas/maq.yaml": {Data: []byte(`pieza: maq
titulo: maq
valores:
  maquina_nombre: { titulo: nombre }
pasos:
  - id: maquina
    orden: aws ec2 run-instances {etiquetas:instance:maquina_nombre}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("web", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ec2 run-instances --tag-specifications ResourceType=instance,Tags=[{Key=Name,Value=ec2-base},{Key=proyecto,Value=MP5161-UD2},{Key=funcion,Value=base}]"+fin, `{}`)
	b.responde("aws ec2 create-volume --tag-specifications ResourceType=volume,Tags=[{Key=proyecto,Value=MP5161-UD2},{Key=funcion,Value=datos}]"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["web"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("web", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
}

func TestAlLimpiarSePreguntaHastaQueEsta(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/cola/receta.yaml": {Data: []byte(`receta: cola
titulo: cola
pasos:
  - id: cola
    orden: aws batch create-job-queue --job-queue-name q
    guarda: { cola: jobQueueArn }
    deshace:
      - aws batch update-job-queue --job-queue {cola} --state DISABLED
      - orden: aws batch describe-job-queues --job-queues {cola}
        extrae: "jobQueues[0].state"
        hasta: DISABLED
        cada: 1s
        maximo: 1m
      - aws batch delete-job-queue --job-queue {cola}
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("cola", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws batch create-job-queue --job-queue-name q"+fin, `{"jobQueueArn":"arn:q"}`)
	b.responde("aws batch update-job-queue --job-queue arn:q --state DISABLED"+fin, `{}`)
	b.responde("aws batch delete-job-queue --job-queue arn:q"+fin, `{}`)
	b.doble.Secuencias = map[string][]orden.Respuesta{
		"aws batch describe-job-queues --job-queues arn:q" + fin: {
			{Salida: []byte(`{"jobQueues":[{"state":"ENABLED"}]}`)},
			{Salida: []byte(`{"jobQueues":[{"state":"DISABLED"}]}`)},
		},
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["cola"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("cola", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if err := b.motor.Limpiar(context.Background(), ej, ej.Numero); err != nil {
		t.Fatal(err)
	}
	var lanzadas []string
	for _, l := range b.doble.Pedidas {
		lanzadas = append(lanzadas, strings.Fields(l)[2])
	}
	if got := strings.Join(lanzadas, " "); got != "create-job-queue update-job-queue describe-job-queues describe-job-queues delete-job-queue" {
		t.Errorf("lanzadas: %s", got)
	}
	if len(b.dormir) != 1 || b.dormir[0] != time.Second {
		t.Errorf("dormir = %v", b.dormir)
	}
}

func TestAlLimpiarQueYaNoExistaCuentaComoRespuesta(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/mrap/receta.yaml": {Data: []byte(`receta: mrap
titulo: mrap
pasos:
  - id: mrap
    orden: aws s3control create --name m
    deshace:
      - aws s3control delete --name m
      - orden: aws s3control get --name m
        extrae: Status
        hasta: BORRADO
`)},
	}})
	b := nuevoBanco(t)
	b.motor.Nube = cat.Nubes["aws"]
	b.responde("aws s3control create --name m"+fin, `{}`)
	b.responde("aws s3control delete --name m"+fin, `{}`)
	b.falla("aws s3control get --name m"+fin, 254, "An error occurred (NoSuchBucket) when calling the Get operation: no está")
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := b.motor.Nube.Recetas["mrap"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, b.motor.Nube.Proveedor)
	ej, _ := b.motor.Nueva("mrap", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if err := b.motor.Limpiar(context.Background(), ej, ej.Numero); err != nil {
		t.Fatal(err)
	}
}

func TestLaEntradaDeUnaOrdenSaleDeOtraYNoSeEnsena(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/ecr/receta.yaml": {Data: []byte(`receta: ecr
titulo: ecr
programas: [aws, docker]
pasos:
  - id: login
    entrada: aws ecr get-login-password
    orden: docker login --username AWS --password-stdin r.example
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("ecr", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ecr get-login-password"+fin, "TOKEN-SECRETO\n")
	b.responde("docker login --username AWS --password-stdin r.example", "Login Succeeded\n")
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["ecr"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("ecr", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if got := b.doble.Entradas["docker login --username AWS --password-stdin r.example"]; got != "TOKEN-SECRETO" {
		t.Errorf("entrada = %q", got)
	}
	for _, ev := range b.eventos {
		if strings.Contains(ev.Texto+ev.Orden, "TOKEN") {
			t.Errorf("el secreto sale en un evento: %+v", ev)
		}
	}
	for _, ruta := range []string{"ejecucion.json", "ordenes.sh"} {
		if datos, _ := os.ReadFile(filepath.Join(b.dir, ej.Numero, ruta)); strings.Contains(string(datos), "TOKEN") {
			t.Errorf("el secreto está en %s", ruta)
		}
	}
}

func TestLaEsperaPuedeBuscarUnValor(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/job/receta.yaml": {Data: []byte(`receta: job
titulo: job
valores:
  final:  { titulo: final, tipo: eleccion, de: [SUCCEEDED, FAILED], defecto: FAILED }
  contra: { titulo: contra, defecto: SUCCEEDED }
pasos:
  - id: job
    orden: aws batch submit-job --job-name j
    guarda: { job_id: jobId }
    espera:
      orden: aws batch describe-jobs --jobs {job_id}
      extrae: "jobs[0].status"
      hasta: "{final}"
      falla_si: "{contra}"
      cada: 1s
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("job", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws batch submit-job --job-name j"+fin, `{"jobId":"j-1"}`)
	b.responde("aws batch describe-jobs --jobs j-1"+fin, `{"jobs":[{"status":"FAILED"}]}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["job"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("job", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
}

func TestConGuardaSoloLlegaALaRecetaLoRenombrado(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/dos/receta.yaml": {Data: []byte(`receta: dos
titulo: dos
pasos:
  - id: bien
    usa: enviar
    con: { nombre: bien }
  - id: mal
    usa: enviar
    con: { nombre: mal }
    guarda: { mal_id: trabajo_id }
  - id: mirar
    orden: aws batch describe-jobs --jobs {trabajo_id}
    deshace: "no"
`)},
		"aws/piezas/enviar.yaml": {Data: []byte(`pieza: enviar
titulo: enviar
valores:
  nombre: { titulo: nombre }
pasos:
  - id: enviar
    orden: aws batch submit-job --job-name {nombre}
    guarda: { trabajo_id: jobId }
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("dos", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws batch submit-job --job-name bien"+fin, `{"jobId":"job-bien"}`)
	b.responde("aws batch submit-job --job-name mal"+fin, `{"jobId":"job-mal"}`)
	b.responde("aws batch describe-jobs --jobs job-bien"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["dos"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("dos", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if ej.Guardados["mal_id"] != "job-mal" || ej.Guardados["trabajo_id"] != "job-bien" {
		t.Errorf("guardados = %v", ej.Guardados)
	}
}

func TestUnConQueLaPiezaNoPreguntaNoHaceFalta(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/tarea/receta.yaml": {Data: []byte(`receta: tarea
titulo: tarea
valores:
  efs: { titulo: efs, tipo: si_no, defecto: no }
pasos:
  - id: efs
    cuando: efs
    orden: aws efs create-file-system
    guarda: { efs_id: FileSystemId }
    deshace: "no"
  - id: definicion
    usa: definir
    con: { con_efs: "{efs}", efs_id: "{efs_id}" }
`)},
		"aws/piezas/definir.yaml": {Data: []byte(`pieza: definir
titulo: definir
valores:
  con_efs: { titulo: con efs, tipo: si_no, defecto: no }
  efs_id:  { titulo: efs, cuando: con_efs }
pasos:
  - id: definir
    orden: aws ecs register-task-definition --family f
    opciones:
      con_efs: --efs {efs_id}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("tarea", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.responde("aws ecs register-task-definition --family f"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["tarea"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("tarea", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
}

func TestUnPasoDeUnaPiezaPuedeIrAOtraRegion(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/m/receta.yaml": {Data: []byte(`receta: m
titulo: m
pasos:
  - id: mrap
    usa: mrap
`)},
		"aws/piezas/mrap.yaml": {Data: []byte(`pieza: mrap
titulo: mrap
pasos:
  - id: crear
    region: us-west-2
    orden: aws s3control create --name m
    deshace: "no"
  - id: mirar
    orden: aws s3control get --name m
    deshace: "no"
`)},
	}})
	b := nuevoBanco(t)
	b.motor.Nube = cat.Nubes["aws"]
	b.responde("aws s3control create --name m"+finOregon, `{}`)
	b.responde("aws s3control get --name m"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := b.motor.Nube.Recetas["m"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, b.motor.Nube.Proveedor)
	plan, err := b.motor.Plan("m", f)
	if err != nil || !strings.Contains(plan[0].Ordenes[0], "--region us-west-2") || !strings.Contains(plan[0].Ordenes[1], "--region us-east-1") {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	ej, _ := b.motor.Nueva("m", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
}

// En el lab, la definición de Batch llevaba «arn:aws:iam::<cuenta>:role/LabRole»:
// el formulario de la pieza no sabía la cuenta ni la región del contexto.
func TestUnValorDeUnaPiezaSabeLaCuentaYLaRegion(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/lotes/receta.yaml": {Data: []byte(`receta: lotes
titulo: lotes
pasos:
  - id: definicion
    usa: def
`)},
		"aws/piezas/def.yaml": {Data: []byte(`pieza: def
titulo: def
valores:
  rol_arn: { titulo: rol, defecto: "arn:aws:iam::{cuenta}:role/LabRole" }
  sitio:   { titulo: sitio, defecto: "logs-{region}" }
pasos:
  - id: definicion
    orden: aws batch register-job-definition --sitio {sitio} --container-properties file://{fichero:def.json}
    deshace: "no"
`)},
		"aws/piezas/def.json": {Data: []byte(`{"executionRoleArn": "{rol_arn}"}`)},
	}})
	nube := cat.Nubes["aws"]
	if avisos := nube.ValidarReceta("lotes", archivo.OpcionesValidar{}); len(avisos) > 0 {
		t.Fatal(avisos)
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["lotes"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	f.PonerContexto("471200008830", "us-east-1")
	ej, _ := b.motor.Nueva("lotes", f)
	ruta := filepath.Join(b.dir, ej.Numero, "ficheros", "def.json")
	b.responde("aws batch register-job-definition --sitio logs-us-east-1 --container-properties file://"+ruta+fin, `{}`)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("%v · pedidas %v", err, b.doble.Pedidas)
	}
	if datos, _ := os.ReadFile(ruta); string(datos) != `{"executionRoleArn": "arn:aws:iam::471200008830:role/LabRole"}` {
		t.Errorf("def.json = %s", datos)
	}
}

// Las ips de una máquina se leen con la misma orden en «existe» y en
// «orden»: no hay nada reutilizado, y decir «ya existía» confundía.
func TestUnPasoQueSoloLeeNoSeDaPorReutilizado(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/ip/receta.yaml": {Data: []byte(`receta: ip
titulo: ip
pasos:
  - id: ip
    titulo: ip privada
    existe: aws ec2 describe-instances --instance-ids i-1
    guarda_si_existe: { ip: "Ip" }
    orden: aws ec2 describe-instances --instance-ids i-1
    guarda: { ip: "Ip" }
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["ip"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("ip", f)
	b.responde("aws ec2 describe-instances --instance-ids i-1"+fin, `{"Ip":"10.0.1.10"}`)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	ultimo := b.eventos[len(b.eventos)-1]
	if ultimo.Tipo != HechoTipo || ultimo.Texto != "10.0.1.10" {
		t.Errorf("evento = %+v", ultimo)
	}
	if n := len(b.doble.Pedidas); n != 1 {
		t.Errorf("se lanzó %d veces: %v", n, b.doble.Pedidas)
	}
}

// Visto en el lab: las tablas de una vpc salían como ["rtb-1","rtb-2"] y el
// ETag de un fichero, entre comillas.
func TestElResumenDeUnPasoSeLee(t *testing.T) {
	for v, quiere := range map[string]string{
		`["rtb-1","rtb-2"]`:    "rtb-1 · rtb-2",
		`"\"b5ab18368d5ef4\""`: "b5ab18368d5ef4",
		`"vpc-1"`:              "vpc-1",
		`12`:                   "12",
	} {
		var x any
		if err := json.Unmarshal([]byte(v), &x); err != nil {
			t.Fatal(err)
		}
		if got := textoResumen(x); got != quiere {
			t.Errorf("%s → %q, se esperaba %q", v, got, quiere)
		}
	}
}

// Visto en el lab: «máquina privada · ip pública» salía sin nada, como si
// faltara algo. Un paso que guarda y no recibe nada lo dice.
func TestUnPasoQueNoRecibeLoQueGuardaLoDice(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/ip/receta.yaml": {Data: []byte(`receta: ip
titulo: ip
pasos:
  - id: ip
    titulo: ip pública
    orden: aws ec2 describe-instances --instance-ids i-1
    guarda: { ip: "PublicIp" }
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["ip"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	ej, _ := b.motor.Nueva("ip", f)
	b.responde("aws ec2 describe-instances --instance-ids i-1"+fin, `{"PublicIp":null}`)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if ultimo := b.eventos[len(b.eventos)-1]; ultimo.Texto != "no hay" {
		t.Errorf("evento = %+v", ultimo)
	}
}

// comprobar ejecuta piezas (leer por ssm) fuera de una ejecución: sus
// ficheros caían en ./ficheros del directorio desde el que se lanzaba, y
// uno acabó en el repositorio.
func TestUnaPiezaSueltaNoDejaFicherosDondeEstas(t *testing.T) {
	t.Chdir(t.TempDir())
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/piezas/ssm.yaml": {Data: []byte(`pieza: ssm
titulo: ssm
pasos:
  - id: enviar
    orden: aws ssm send-command --parameters file://{fichero:orden.json}
    guarda: { id: Command.CommandId }
    deshace: "no"
`)},
		"aws/piezas/orden.json": {Data: []byte(`{"commands": ["hostname"]}`)},
	}})
	b := nuevoBanco(t)
	b.motor.Nube = cat.Nubes["aws"]
	b.motor.Lanzador = &orden.Doble{Respuestas: map[string]orden.Respuesta{}}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	f, _ := valores.Nuevo(&archivo.Cabecera{}, perfil, b.motor.Nube.Proveedor)
	b.motor.EjecutarPieza(context.Background(), "ssm", archivo.Ordenado[archivo.Dato]{}, f, nil, "")
	if _, err := os.Stat("ficheros"); err == nil {
		t.Error("ha dejado ./ficheros")
	}
}

// Samu, 2026-12-05: «Borralas al limpiar». Las .pem que dejaba limpiar
// impedían repetir la receta con los mismos nombres (FICHERO_EXISTE).
func TestLimpiarBorraLosFicherosSecretos(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/clave/receta.yaml": {Data: []byte(`receta: clave
titulo: clave
pasos:
  - id: clave
    titulo: par de claves
    orden: aws ec2 create-key-pair --key-name k
    guarda: { clave_id: KeyPairId }
    guarda_en_fichero: { ruta: "~/.ssh/k.pem", extrae: KeyMaterial }
    deshace: aws ec2 delete-key-pair --key-name k
`)},
	}})
	b := nuevoBanco(t)
	b.motor.Nube = cat.Nubes["aws"]
	b.responde("aws ec2 create-key-pair --key-name k"+fin, `{"KeyPairId":"key-1","KeyMaterial":"SECRETO"}`)
	b.responde("aws ec2 delete-key-pair --key-name k"+fin, `{}`)
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := b.motor.Nube.Recetas["clave"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, b.motor.Nube.Proveedor)
	ej, _ := b.motor.Nueva("clave", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(home, ".ssh", "k.pem")
	if fs := ej.FicherosABorrar(); len(fs) != 1 || fs[0] != ruta {
		t.Errorf("a borrar = %v", fs)
	}
	b.eventos = nil
	if err := b.motor.Limpiar(context.Background(), ej, ej.Numero); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ruta); err == nil {
		t.Error("la .pem sigue ahí")
	}
	ultimo := b.eventos[len(b.eventos)-1]
	if ultimo.Tipo != Borrado || ultimo.Titulo != "~/.ssh/k.pem" {
		t.Errorf("evento = %+v", ultimo)
	}
	// Limpiar otra vez, sin el fichero, no falla.
	if err := b.motor.Limpiar(context.Background(), ej, ej.Numero); err != nil {
		t.Error(err)
	}
}

// En el plan, el campo de un elemento que aún no se sabe sale como
// «<elemento.Key>», no vacío.
func TestElPlanEnsenaElCampoDeUnElementoPendiente(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(provAws)},
		"aws/recetas/v/receta.yaml": {Data: []byte(`receta: v
titulo: v
pasos:
  - id: lista
    orden: aws s3api list-object-versions --bucket b
    guarda: { vs: "Versions[]" }
    deshace: "no"
  - id: cada
    repite: vs
    orden: aws s3api head-object --bucket b --key {elemento.Key}
    deshace: "no"
`)},
	}})
	nube := cat.Nubes["aws"]
	b := nuevoBanco(t)
	b.motor.Nube = nube
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["v"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	plan, err := b.motor.Plan("v", f)
	if err != nil {
		t.Fatal(err)
	}
	if o := plan[1].Ordenes[0]; !strings.Contains(o, "--key '<elemento.Key>'") {
		t.Errorf("orden: %s", o)
	}
}

// GUARD -> Visto en el lab: la pieza proponía cambiar «subred_cidr», que es
// como ella llama al valor, y la receta lo llama «subred_a_cidr»: seguir con
// el nombre de la pieza no valía.
func TestElArregloNombraElValorDeLaReceta(t *testing.T) {
	var con archivo.Ordenado[archivo.Dato]
	con.Claves = []string{"subred_cidr", "zona", "descripcion"}
	con.Mapa = map[string]archivo.Dato{
		"subred_cidr": {Texto: "{subred_a_cidr}", Hay: true},
		"zona":        {Texto: "us-east-1a", Hay: true},
		"descripcion": {Texto: "ssh a {maquina_nombre}", Hay: true},
	}
	p := archivo.Paso{Usa: "subred-crear", Con: con}
	for cambia, quiero := range map[string]string{
		"subred_cidr": "subred_a_cidr", // el valor de la receta que se le pasa tal cual
		"zona":        "zona",          // escrito a mano en la receta: no hay valor que nombrar
		"descripcion": "descripcion",   // mezcla de texto y valor: tampoco
		"tipo":        "tipo",          // la receta no lo pasa: vale el de la pieza
	} {
		if got := valorDeLaReceta(p, cambia); got != quiero {
			t.Errorf("%s: %q, quiero %q", cambia, got, quiero)
		}
	}
}

// GUARD -> Visto en el lab: una receta falló por un sí/no mal puesto
// (vpc_nueva), se siguió con el sí/no cambiado y el paso que antes se había
// saltado no se hizo: la ejecución volvía a fallar en el mismo sitio.
func TestAlSeguirSeHaceLoQueSeSaltoSiAhoraToca(t *testing.T) {
	b := nuevoBanco(t)
	b.cuentaVacia()
	b.responde("aws ec2 allocate-address"+fin, `{"AllocationId":"eip-1"}`)
	b.responde("aws ec2 create-nat --vpc vpc-1 --eip eip-1"+fin, `{"Nat":{"Id":"nat-1"}}`)
	b.falla("aws ec2 run-instances --instance-type t3.micro"+fin, 254,
		"An error occurred (UnauthorizedOperation) when calling the RunInstances operation: You are not authorized")
	ej, f := b.nueva(t, nil)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err == nil {
		t.Fatal("tenía que fallar en la máquina")
	}
	if ej.Paso("nat").Estado != Saltado {
		t.Fatalf("sin nat, el paso se salta: %+v", ej.Paso("nat"))
	}

	// Se sigue con el nat puesto y la máquina ya permitida.
	b.responde("aws ec2 run-instances --instance-type t3.micro"+fin, `{"Instances":[{"InstanceId":"i-1"}]}`)
	if err := f.Cambiar("nat", "sí"); err != nil {
		t.Fatal(err)
	}
	b.doble.Pedidas = nil
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatalf("%v\n%q", err, b.doble.Pedidas)
	}
	if nat := ej.Paso("nat"); nat.Estado != Hecho || ej.Guardados["nat_id"] != "nat-1" {
		t.Errorf("el nat no se hizo al seguir: %+v · guardados %v", nat, ej.Guardados)
	}
	// Lo que ya estaba hecho no se repite.
	for _, p := range b.doble.Pedidas {
		if strings.Contains(p, "create-vpc") {
			t.Errorf("se repitió un paso terminado: %s", p)
		}
	}
	if ej.Estado != Hecha {
		t.Errorf("estado = %q", ej.Estado)
	}
}
