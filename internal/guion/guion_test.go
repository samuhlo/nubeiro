package guion

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/valores"
)

const prov = `proveedor: aws
programa: aws
anade:
  perfil: [--profile, "{perfil}"]
  region: [--region, "{region}"]
  siempre: [--output, json, --no-cli-pager]
etiquetas:
  opcion: --tag-specifications
  forma: "ResourceType={tipo},Tags=[{lista}]"
  una: "{Key={clave},Value={valor}}"
mi_ip: curl -s https://checkip.amazonaws.com
quien_soy:
  orden: aws sts get-caller-identity
  cuenta: Account
guion:
  extrae: [--query, "{consulta}", --output, text]
  quita: [--output, json]
  nulo: None
`

const receta = `receta: red
titulo: red pública y privada
origen: MP5163
programas: [aws]
valores:
  vpc_nombre: { titulo: vpc · nombre, defecto: "cloud samu" }
  vpc_cidr:   { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  puertos:    { titulo: puertos, tipo: lista, defecto: [22, 80] }
  nat:        { titulo: nat, tipo: si_no, defecto: no }
  region_b:   { titulo: región b, tipo: region, defecto: us-west-2 }
pasos:
  - id: vpc
    titulo: vpc
    explica: Una VPC es tu red privada dentro de AWS.
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    guarda: { vpc_id: Vpc.VpcId, vpc_arn: Vpc.Arn }
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
  - id: reglas
    titulo: reglas
    repite: puertos
    orden: aws ec2 authorize --vpc {vpc_id} --port {elemento} --desde {mi_ip}
    deshace: "no"
  - id: nat
    titulo: nat
    cuando: nat
    orden: aws ec2 create-nat --vpc {vpc_id}
    deshace: "no"
  - id: web
    titulo: máquina web
    orden: aws ec2 run-instances --user-data file://{fichero:user-data.sh}
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
  - id: mrap
    titulo: punto multirregión
    region: "{region_b}"
    orden: aws s3control create --account-id {cuenta} --name b-{cuenta.fin}
    espera:
      orden: aws s3control get --account-id {cuenta}
      extrae: Status
      hasta: READY
      falla_si: FAILED
      cada: 1s
      maximo: 5s
      guarda: { alias: Alias }
    deshace: aws s3control delete --name b-{cuenta.fin}
`

const userData = "#!/bin/bash\necho \"${HOME} $USER {vpc_nombre}\" > /tmp/index.html\n"

// awsFalso responde como aws a lo que hace falta y apunta cada llamada.
const awsFalso = `#!/usr/bin/env bash
echo "$*" >> "$LLAMADAS"
case "$*" in
  *"sts get-caller-identity"*) echo 471200008830 ;;
  *"describe-vpcs"*) echo None ;;
  *"create-vpc"*) printf 'vpc-0a1b\tarn:aws:ec2:vpc/vpc-0a1b\n' ;;
  *"run-instances"*) echo i-0ab1 ;;
  *"s3control get"*) printf 'READY\n' ;;
  *"s3control get"*"Alias"*) echo m1.mrap ;;
esac
exit 0
`

func exportar(t *testing.T) string {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":           {Data: []byte(prov)},
		"aws/recetas/red/receta.yaml":  {Data: []byte(receta)},
		"aws/recetas/red/user-data.sh": {Data: []byte(userData)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\netiquetas:\n  Owner: \"{alumno}\"\n"))
	e := nube.Recetas["red"]
	f, err := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	if err != nil {
		t.Fatal(err)
	}
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1", Version: "0.1.0", Fecha: "2026-12-04"})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestElGuionEsBashValido(t *testing.T) {
	g := exportar(t)
	dir := t.TempDir()
	ruta := filepath.Join(dir, "red.sh")
	os.WriteFile(ruta, []byte(g), 0o755)
	if out, err := exec.Command("bash", "-n", ruta).CombinedOutput(); err != nil {
		t.Fatalf("bash -n: %v\n%s\n%s", err, out, g)
	}
	for _, trozo := range []string{
		"#!/usr/bin/env bash\n# red pública y privada · MP5163\n",
		"set -euo pipefail\n",
		"PERFIL='academy'\nREGION='us-east-1'\n",
		"VPC_NOMBRE='cloud samu'\nVPC_CIDR='10.0.0.0/16'\nPUERTOS=('22' '80')\nPUERTOS_COMAS='22,80'\nNAT='no'\nREGION_B='us-west-2'\n",
		"# una vpc es tu red privada dentro de aws.\n",
		"--tag-specifications \"ResourceType=vpc,Tags=[{Key=Name,Value=${VPC_NOMBRE}},{Key=Owner,Value=samuel_l}]\"",
		"for ELEMENTO in \"${PUERTOS[@]}\"; do\n",
		"if [ \"$NAT\" = 'sí' ]; then\n",
		"# para borrar lo creado, en orden inverso:\n# aws s3control delete --name b-\"${CUENTA_FIN}\" --profile \"${PERFIL}\" --region \"${REGION_B}\"",
		"# aws ec2 delete-vpc --vpc-id \"${VPC_ID}\" --profile \"${PERFIL}\" --region \"${REGION}\"",
	} {
		if !strings.Contains(g, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, g)
		}
	}
}

func TestElGuionCorreConUnAwsFalso(t *testing.T) {
	g := exportar(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	os.WriteFile(filepath.Join(bin, "aws"), []byte(awsFalso), 0o755)
	os.WriteFile(filepath.Join(bin, "curl"), []byte("#!/usr/bin/env bash\necho 83.44.12.7\n"), 0o755)
	ruta := filepath.Join(dir, "red.sh")
	os.WriteFile(ruta, []byte(g), 0o755)
	llamadas := filepath.Join(dir, "llamadas")
	cmd := exec.Command("bash", ruta)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+bin+":/usr/bin:/bin", "LLAMADAS="+llamadas)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("el guion falla: %v\n%s\n--- guion:\n%s", err, out, g)
	}
	hechas, _ := os.ReadFile(llamadas)
	h := string(hechas)
	for _, trozo := range []string{
		"ec2 describe-vpcs --filters Name=tag:Name,Values=cloud samu --profile academy --region us-east-1 --no-cli-pager --query Vpcs[0].VpcId --output text",
		"ec2 create-vpc --cidr-block 10.0.0.0/16 --tag-specifications ResourceType=vpc,Tags=[{Key=Name,Value=cloud samu},{Key=Owner,Value=samuel_l}] --profile academy --region us-east-1 --no-cli-pager --query [Vpc.VpcId,Vpc.Arn] --output text",
		"ec2 wait vpc-available --vpc-ids vpc-0a1b --profile academy --region us-east-1 --output json --no-cli-pager",
		"ec2 authorize --vpc vpc-0a1b --port 22 --desde 83.44.12.7/32",
		"ec2 authorize --vpc vpc-0a1b --port 80 --desde 83.44.12.7/32",
		"s3control create --account-id 471200008830 --name b-8830 --profile academy --region us-west-2",
	} {
		if !strings.Contains(h, trozo) {
			t.Errorf("falta la llamada %q en:\n%s", trozo, h)
		}
	}
	if strings.Contains(h, "create-nat") {
		t.Error("con nat a no, no se crea")
	}
	ud, err := os.ReadFile(filepath.Join(dir, "red-ficheros", "user-data.sh"))
	if err != nil || string(ud) != "#!/bin/bash\necho \"${HOME} $USER cloud samu\" > /tmp/index.html\n" {
		t.Errorf("user-data = %q, %v", ud, err)
	}
	if !strings.Contains(string(out), "[ok]   vpc   vpc-0a1b") {
		t.Errorf("salida:\n%s", out)
	}
}

func TestUnFicheroQueSeUsaASiMismoNoCuelga(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/bucle/receta.yaml": {Data: []byte(`receta: bucle
titulo: bucle
pasos:
  - id: x
    orden: aws ec2 create-launch-template --launch-template-data file://{fichero:bucle.json}
    deshace: "no"
`)},
		"aws/recetas/bucle/bucle.json": {Data: []byte(`{"UserData": "{fichero64:bucle.json}"}`)},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["bucle"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	if _, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"}); err == nil || !strings.Contains(err.Error(), "se usa a sí mismo") {
		t.Errorf("error = %v", err)
	}
}

func TestLaConsultaLlevaLaVariable(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/nacl/receta.yaml": {Data: []byte(`receta: nacl
titulo: nacl
valores:
  subred_id: { titulo: subred, defecto: subnet-2 }
pasos:
  - id: actual
    orden: aws ec2 describe-network-acls --filters Name=association.subnet-id,Values={subred_id}
    guarda: { asociacion_id: "NetworkAcls[0].Associations[?SubnetId=='{subred_id}'].NetworkAclAssociationId | [0]" }
    deshace: "no"
`)},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["nacl"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	want := `--query 'NetworkAcls[0].Associations[?SubnetId=='\'"${SUBRED_ID}"\''].NetworkAclAssociationId | [0]' --output text`
	if !strings.Contains(g, want) {
		t.Errorf("falta %q en:\n%s", want, g)
	}
	out, err := exec.Command("bash", "-c", "SUBRED_ID=subnet-2; printf '%s' "+want[len("--query "):len(want)-len(" --output text")]).Output()
	if err != nil || string(out) != "NetworkAcls[0].Associations[?SubnetId=='subnet-2'].NetworkAclAssociationId | [0]" {
		t.Errorf("bash da %q, %v", out, err)
	}
}

func TestLasOpcionesVanEnUnArray(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/maq/receta.yaml": {Data: []byte(`receta: maq
titulo: maq
valores:
  ip_fija:    { titulo: ip fija, tipo: si_no, defecto: sí }
  ip_privada: { titulo: ip privada, defecto: 10.0.1.10, cuando: ip_fija }
  perfil_lab: { titulo: perfil del lab, tipo: si_no, defecto: sí }
pasos:
  - id: maquina
    titulo: máquina
    orden: aws ec2 run-instances --instance-type t3.micro
    opciones:
      ip_fija: --private-ip-address {ip_privada}
      no perfil_lab: --metadata-options HttpTokens=required
    guarda: { maquina_id: "Instances[0].InstanceId" }
    deshace: aws ec2 terminate-instances --instance-ids {maquina_id}
`)},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["maq"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, trozo := range []string{
		"OPCIONES=()\n",
		"if [ \"$IP_FIJA\" = 'sí' ]; then OPCIONES+=(--private-ip-address \"${IP_PRIVADA}\"); fi\n",
		"if [ \"$PERFIL_LAB\" != 'sí' ]; then OPCIONES+=(--metadata-options HttpTokens=required); fi\n",
		"aws ec2 run-instances --instance-type t3.micro --profile \"${PERFIL}\"",
		"--output text \"${OPCIONES[@]}\")\"",
	} {
		if !strings.Contains(g, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, g)
		}
	}
	dir := t.TempDir()
	llamadas := filepath.Join(dir, "llamadas")
	os.WriteFile(filepath.Join(dir, "aws"), []byte("#!/usr/bin/env bash\nprintf '%s|' \"$@\" >> \"$LLAMADAS\"; echo >> \"$LLAMADAS\"; echo i-1\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "maq.sh"), []byte(g), 0o755)
	cmd := exec.Command("bash", filepath.Join(dir, "maq.sh"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "LLAMADAS="+llamadas)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	datos, _ := os.ReadFile(llamadas)
	if !strings.Contains(string(datos), "|--private-ip-address|10.0.1.10|") || strings.Contains(string(datos), "metadata-options") {
		t.Errorf("llamadas:\n%s", datos)
	}
}

func TestCuandoConVariosSiNo(t *testing.T) {
	if got := prueba(archivo.Cuando{"privada", "no nat"}...); got != `[ "$PRIVADA" = 'sí' ] && [ "$NAT" != 'sí' ]` {
		t.Errorf("prueba = %s", got)
	}
}

func TestUnaPiezaLlevaSusFicheros(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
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
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["web"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g, "cat > \"${DIR_FICHEROS}/ud.sh\" <<NUBEIRO_UD\necho ${TEXTO}\nNUBEIRO_UD\n") {
		t.Errorf("guion:\n%s", g)
	}
}

func TestUnSiNoEscondidoCuentaComoNoEnElGuion(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/red/receta.yaml": {Data: []byte(`receta: red
titulo: red
valores:
  privada: { titulo: privada, tipo: si_no, defecto: no }
  nat:     { titulo: nat, tipo: si_no, defecto: sí, cuando: privada }
pasos:
  - id: nat
    cuando: nat
    orden: aws ec2 create-nat-gateway
    deshace: "no"
`)},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["red"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g, "PRIVADA='no'\nNAT='sí'\n# un sí/no que no se pregunta cuenta como no\n[ \"$PRIVADA\" = 'sí' ] || NAT='no'\n") {
		t.Errorf("guion:\n%s", g)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "aws"), []byte("#!/usr/bin/env bash\necho \"$*\" >> \"$LLAMADAS\"\n"), 0o755)
	os.WriteFile(filepath.Join(dir, "red.sh"), []byte(g), 0o755)
	cmd := exec.Command("bash", filepath.Join(dir, "red.sh"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "LLAMADAS="+filepath.Join(dir, "llamadas"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if datos, _ := os.ReadFile(filepath.Join(dir, "llamadas")); strings.Contains(string(datos), "create-nat-gateway") {
		t.Errorf("hizo el nat sin privada:\n%s", datos)
	}
}

func TestEtiquetasDeLaPiezaYDelPasoEnElGuion(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/web/receta.yaml": {Data: []byte(`receta: web
titulo: web
valores:
  proyecto: { titulo: proyecto, defecto: MP5161-UD2 }
etiquetas:
  proyecto: "{proyecto}"
pasos:
  - id: base
    usa: maq
    con: { maquina_nombre: ec2-base }
    etiquetas: { funcion: base }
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
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["web"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	// GUARD -> Visto en el lab: con «proyecto» sin dar, el guion mandaba
	// «Value=» y aws se negaba a leer las etiquetas. Una etiqueta que es un
	// valor solo va si tiene algo, y va detrás de las que van siempre.
	want := `--tag-specifications "ResourceType=instance,Tags=[{Key=Name,Value=${MAQUINA_NOMBRE}},{Key=funcion,Value=base}${PROYECTO:+,{Key=proyecto,Value=${PROYECTO}\}}]"`
	if !strings.Contains(g, want) {
		t.Errorf("falta %s en:\n%s", want, g)
	}
}

func TestUnPasoDeUnaPiezaEnOtraRegion(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":        {Data: []byte(prov)},
		"aws/recetas/m/receta.yaml": {Data: []byte("receta: m\ntitulo: m\npasos:\n  - id: mrap\n    usa: mrap\n")},
		"aws/piezas/mrap.yaml":      {Data: []byte("pieza: mrap\ntitulo: mrap\npasos:\n  - id: crear\n    region: us-west-2\n    orden: aws s3control create --name m\n    deshace: \"no\"\n  - id: mirar\n    orden: aws s3control get --name m\n    deshace: \"no\"\n")},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["m"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g, "aws s3control create --name m --profile \"${PERFIL}\" --region us-west-2") || !strings.Contains(g, "aws s3control get --name m --profile \"${PERFIL}\" --region \"${REGION}\"") {
		t.Errorf("guion:\n%s", g)
	}
}

// Visto al exportar las recetas del lab: «BUCKET='proba-<cuenta>-<region>'» y
// «ROL='arn:aws:iam::<cuenta>:role/LabRole'». Lo que usa la cuenta o la región
// se calcula en el guion.
func TestLosValoresConCuentaYRegionSeCalculan(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/b/receta.yaml": {Data: []byte(`receta: b
titulo: b
valores:
  bucket: { titulo: bucket, defecto: "proba-{cuenta}-{region}" }
pasos:
  - id: bucket
    orden: aws s3 mb s3://{bucket}
    deshace: "no"
  - id: rol
    usa: rol
`)},
		"aws/piezas/rol.yaml": {Data: []byte(`pieza: rol
titulo: rol
valores:
  rol_arn: { titulo: rol, defecto: "arn:aws:iam::{cuenta}:role/LabRole" }
pasos:
  - id: rol
    orden: aws batch register --rol {rol_arn}
    deshace: "no"
`)},
	}}).Nubes["aws"]
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["b"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(g, "<cuenta>") || strings.Contains(g, "<region>") {
		t.Errorf("queda algo sin calcular:\n%s", g)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	os.WriteFile(filepath.Join(bin, "aws"), []byte(awsFalso), 0o755)
	ruta := filepath.Join(dir, "b.sh")
	os.WriteFile(ruta, []byte(g), 0o755)
	llamadas := filepath.Join(dir, "llamadas")
	cmd := exec.Command("bash", ruta)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+bin+":/usr/bin:/bin", "LLAMADAS="+llamadas)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("el guion falla: %v\n%s\n--- guion:\n%s", err, out, g)
	}
	hechas, _ := os.ReadFile(llamadas)
	for _, trozo := range []string{"s3 mb s3://proba-471200008830-us-east-1 ", "batch register --rol arn:aws:iam::471200008830:role/LabRole "} {
		if !strings.Contains(string(hechas), trozo) {
			t.Errorf("falta %q en:\n%s\n--- guion:\n%s", trozo, hechas, g)
		}
	}
}

// Un paso que repite sobre algo guardado se hace en el guion: sobre una lista
// de ids, con un for; sobre una lista con campos ({elemento.Key}), leyendo
// cada fila con sus campos en orden.
func TestRepetirSobreUnaListaGuardada(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte(prov)},
		"aws/recetas/rep/receta.yaml": {Data: []byte(`receta: rep
titulo: rep
pasos:
  - id: nacls
    orden: aws ec2 describe-network-acls
    guarda: { nacls: "NetworkAcls[].NetworkAclId" }
    deshace: "no"
  - id: regla
    repite: nacls
    orden: aws ec2 create-network-acl-entry --network-acl-id {elemento}
    deshace: "no"
  - id: versiones
    orden: aws s3api list-object-versions --bucket b
    guarda: { vs: "Versions[].{Key: Key, VersionId: VersionId}" }
    deshace: "no"
  - id: cada
    repite: vs
    orden: aws s3api head-object --bucket b --key {elemento.Key} --version-id {elemento.VersionId}
    deshace: aws s3api delete-object --bucket b --key {elemento.Key} --version-id {elemento.VersionId}
`)},
	}}).Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	e := nube.Recetas["rep"]
	f, _ := valores.Nuevo(&e.Valor.Cabecera, perfil, nube.Proveedor)
	g, err := Escribir(nube, e, f, Opciones{Perfil: "academy", Region: "us-east-1", Version: "0.1.0", Fecha: "2026-12-06"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(g, "no se puede hacer desde un guion") {
		t.Fatalf("el guion se para:\n%s", g)
	}
	if !strings.Contains(g, "--query 'Versions[].{Key: Key, VersionId: VersionId} | [].[Key, VersionId]'") {
		t.Errorf("la consulta tiene que dar los campos en orden:\n%s", g)
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	os.MkdirAll(bin, 0o755)
	os.WriteFile(filepath.Join(bin, "aws"), []byte(`#!/usr/bin/env bash
echo "$*" >> "$LLAMADAS"
case "$*" in
  *"describe-network-acls"*) printf 'acl-1\tacl-2\n' ;;
  *"list-object-versions"*) printf 'index.html\tv1\nimages/a b.jpg\tnull\n' ;;
esac
exit 0
`), 0o755)
	ruta := filepath.Join(dir, "rep.sh")
	os.WriteFile(ruta, []byte(g), 0o755)
	llamadas := filepath.Join(dir, "llamadas")
	cmd := exec.Command("bash", ruta)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "PATH="+bin+":/usr/bin:/bin", "LLAMADAS="+llamadas)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("el guion falla: %v\n%s\n--- guion:\n%s", err, out, g)
	}
	hechas, _ := os.ReadFile(llamadas)
	for _, trozo := range []string{
		"create-network-acl-entry --network-acl-id acl-1 ",
		"create-network-acl-entry --network-acl-id acl-2 ",
		"head-object --bucket b --key index.html --version-id v1 ",
		"head-object --bucket b --key images/a b.jpg --version-id null ",
	} {
		if !strings.Contains(string(hechas), trozo) {
			t.Errorf("falta la llamada %q en:\n%s", trozo, hechas)
		}
	}
}

// GUARD -> aws escribe «True» con su salida de texto: una espera que busca
// «true» no acababa nunca en el guion exportado.
func TestUnaEsperaDeSiONoBuscaLoQueEscribeElPrograma(t *testing.T) {
	g := archivo.Guion{Si: "True", No: "False"}
	for valor, quiero := range map[string]string{"true": "True", "false": "False", "READY": "READY", "1": "1"} {
		if got := g.EnTexto(valor); got != quiero {
			t.Errorf("%s: %q, quiero %q", valor, got, quiero)
		}
	}
	// Un programa que no dice cómo los escribe: tal cual.
	if got := (archivo.Guion{}).EnTexto("true"); got != "true" {
		t.Errorf("sin si/no: %q", got)
	}
}
