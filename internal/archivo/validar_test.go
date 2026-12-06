package archivo

import (
	"strings"
	"testing"
	"testing/fstest"
)

const recetaBuena = `receta: red
titulo: red
programas: [aws, curl]
valores:
  vpc_nombre:   { titulo: vpc · nombre, defecto: "{patron:vpc}" }
  vpc_cidr:     { titulo: vpc · cidr, tipo: cidr, defecto: 10.0.0.0/16 }
  publica_cidr: { titulo: pública · cidr, tipo: cidr, dentro_de: vpc_cidr, defecto: 10.0.1.0/24 }
  zona:         { titulo: zona, tipo: eleccion, de: aws/zonas }
  nat:          { titulo: nat, tipo: si_no, defecto: no }
  region_b:     { titulo: región b, tipo: region, defecto: us-west-2 }
  puertos:      { titulo: puertos, tipo: lista, defecto: [22, 80] }
  guardado:     { titulo: guardado, tipo: tamaño, defecto: 500 GB }
variantes:
  lab:
    describe: el lab
    vpc_nombre: cloud-samu
pasos:
  - id: vpc
    titulo: vpc
    existe: aws ec2 describe-vpcs --filters Name=tag:Name,Values={vpc_nombre}
    guarda_si_existe: { vpc_id: "Vpcs[0].VpcId" }
    orden: aws ec2 create-vpc --cidr-block {vpc_cidr} {etiquetas:vpc}
    guarda: { vpc_id: Vpc.VpcId }
    espera: aws ec2 wait vpc-available --vpc-ids {vpc_id}
    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}
    consola: vpc
    si_falla:
      InvalidVpc.Range: { cambia: vpc_cidr, dice: el cidr no vale }
  - id: reglas
    titulo: reglas
    repite: puertos
    orden: aws ec2 authorize-security-group-ingress --group-id {vpc_id} --port {elemento}
    deshace: "no"
  - id: user
    titulo: user-data
    orden: aws ec2 run-instances --user-data file://{fichero:user-data.sh} --region {region} --x {cuenta.fin} --ip {mi_ip}
    deshace: "no"
  - id: bucket_b
    titulo: bucket b
    region: "{region_b}"
    orden: aws s3api create-bucket --bucket b-{cuenta}
    deshace: "no"
  - id: oregon
    titulo: oregón
    region: us-west-2
    orden: aws ec2 describe-vpcs
    deshace: "no"
  - id: nat
    titulo: nat
    cuando: nat
    usa: aws/piezas/nat-crear
    con: { subred_id: "{vpc_id}" }
  - id: coste
    titulo: coste
    calcula:
      tarifa: aws/tarifas/s3
      escenarios: "{puertos}"
      lineas:
        - { grupo: b1, region: us-east-1, concepto: "almacenamiento.{escenario}", cantidad: "{guardado}" }
        - { grupo: b1, region: us-east-1, concepto: salida, cantidad: "{guardado}", cuando: nat }
comprobaciones:
  - titulo: responde
    orden: curl -s http://{nat_id}
    contiene: "{perfil.alumno}"
  - titulo: a mano
    manual: entra por ssh
`

func nubeCon(receta string) *Nube {
	fsys := fstest.MapFS{
		"aws/proveedor.yaml": {Data: []byte("proveedor: aws\nprograma: aws\nregiones: [us-east-1, us-west-2]\n")},
		"aws/piezas/nat-crear.yaml": {Data: []byte(`pieza: nat-crear
titulo: nat
valores:
  subred_id: { tipo: recurso, de: vpc }
  eip:       { tipo: si_no, defecto: sí }
pasos:
  - id: nat
    orden: aws ec2 create-nat-gateway --subnet-id {subred_id}
    guarda: { nat_id: NatGateway.NatGatewayId }
    deshace: aws ec2 delete-nat-gateway --nat-gateway-id {nat_id}
`)},
		"aws/listas/zonas.yaml":        {Data: []byte("lista: zonas\norden: aws ec2 describe-availability-zones\n")},
		"aws/recursos/vpc.yaml":        {Data: []byte("recurso: vpc\nconsola: \"vpc?region={region}#{id}\"\n")},
		"aws/tarifas/s3.yaml":          {Data: []byte("tarifa: s3\nfecha: 2026-12-04\nconceptos:\n  almacenamiento.standard: { precio: 0.023 }\n  salida: { precio: 0.09 }\n")},
		"aws/recetas/red/receta.yaml":  {Data: []byte(receta)},
		"aws/recetas/red/user-data.sh": {Data: []byte("#!/bin/bash\necho {perfil.alumno} > /var/www/html/index.html\n")},
	}
	return Cargar(Fuente{Nombre: "serie", FS: fsys}).Nubes["aws"]
}

var opciones = OpcionesValidar{Patrones: []string{"vpc", "subred"}}

func TestUnaRecetaBienEscritaNoTieneErrores(t *testing.T) {
	n := nubeCon(recetaBuena)
	if len(n.Errores) > 0 {
		t.Fatalf("no se lee: %v", n.Errores)
	}
	for _, a := range n.ValidarReceta("red", opciones) {
		t.Errorf("%s", a)
	}
}

func TestReglasDelValidador(t *testing.T) {
	casos := []struct {
		nombre, viejo, nuevo, aviso string
		esAviso                     bool
	}{
		{"sustitución que no existe", "{vpc_cidr} {etiquetas:vpc}", "{vpc_cidrr} {etiquetas:vpc}",
			"paso «vpc»: «{vpc_cidrr}» no es un valor ni algo guardado antes", false},
		{"algo guardado más tarde", "--port {elemento}", "--port {elemento} --nat {nat_id}",
			"paso «reglas»: «{nat_id}» no es un valor ni algo guardado antes", false},
		{"paso sin deshace", "    deshace: aws ec2 delete-vpc --vpc-id {vpc_id}\n", "",
			"paso «vpc»: no dice cómo se deshace; si no hay nada que deshacer, pon «deshace: \"no\"»", true},
		{"región desconocida", "region: us-west-2", "region: eu-west-9",
			"paso «oregon»: «eu-west-9» no es una región de aws", false},
		{"región que no es un valor de tipo región", `region: "{region_b}"`, `region: "{vpc_cidr}"`,
			"paso «bucket_b»: «vpc_cidr» no es un valor de tipo region", false},
		{"llaves sueltas", "--port {elemento}", "--port {elemento",
			"paso «reglas»: llave «{» sin cerrar", false},
		{"programa no declarado", "orden: aws ec2 describe-vpcs", "orden: docker images",
			"paso «oregon»: usa «docker» y la receta no lo declara en «programas»", false},
		{"pieza que no existe", "usa: aws/piezas/nat-crear", "usa: aws/piezas/nat-crar",
			"paso «nat»: no hay ninguna pieza «aws/piezas/nat-crar»", false},
		{"con algo que la pieza no tiene", `con: { subred_id: "{vpc_id}" }`, `con: { subred_id: "{vpc_id}", sub: x }`,
			"paso «nat»: la pieza «nat-crear» no tiene ningún valor «sub»", false},
		{"falta un valor sin defecto de la pieza", `con: { subred_id: "{vpc_id}" }`, `con: { eip: "no" }`,
			"paso «nat»: la pieza «nat-crear» necesita «subred_id» y el paso no se lo da", false},
		{"cuando sobre algo que no es sí/no", "cuando: nat\n    usa", "cuando: vpc_cidr\n    usa",
			"paso «nat»: «cuando: vpc_cidr» tiene que ser un valor de tipo si_no", false},
		{"variante con un valor que no existe", "vpc_nombre: cloud-samu", "vpc_nombr: cloud-samu",
			"variante «lab»: «vpc_nombr» no es un valor de la receta", false},
		{"tipo desconocido", "tipo: cidr, defecto: 10.0.0.0/16", "tipo: cidrr, defecto: 10.0.0.0/16",
			"valor «vpc_cidr»: el tipo «cidrr» no existe", false},
		{"dentro_de que no es cidr", "dentro_de: vpc_cidr", "dentro_de: zona",
			"valor «publica_cidr»: «dentro_de: zona» tiene que ser un valor de tipo cidr", false},
		{"de que no existe", "de: aws/zonas", "de: aws/zona",
			"valor «zona»: «de: aws/zona» no es una lista ni un tipo de recurso", false},
		{"fichero que no existe", "{fichero:user-data.sh}", "{fichero:userdata.sh}",
			"paso «user»: no hay ningún fichero «userdata.sh» junto a la receta", false},
		{"consola de un recurso que no existe", "consola: vpc", "consola: vpcc",
			"paso «vpc»: «consola: vpcc» no es un tipo de recurso", false},
		{"nombre distinto de la carpeta", "receta: red\n", "receta: roja\n",
			"la receta se llama «roja» y su carpeta «red»", false},
		{"paso sin nada que hacer", "    orden: aws ec2 describe-vpcs\n    deshace: \"no\"\n  - id: nat", "    deshace: \"no\"\n  - id: nat",
			"paso «oregon»: no tiene orden, ni usa, ni calcula, ni manual, ni espera", false},
		{"ids repetidos", "- id: oregon", "- id: vpc",
			"paso «vpc»: hay otro paso con ese id", false},
		{"patrón desconocido", "{patron:vpc}", "{patron:vcp}",
			"valor «vpc_nombre»: no hay ningún patrón «vcp» en el perfil ni en la receta", false},
		{"comprobación vacía", "    manual: entra por ssh\n", "",
			"comprobación «a mano»: no tiene orden, ni manual, ni usa, ni total", false},
		{"elemento fuera de repite", "--group-id {vpc_id} --port {elemento}\n    deshace: \"no\"\n  - id: user", "--group-id {vpc_id}\n    deshace: \"no\"\n  - id: user",
			"", false},
		{"elemento sin repite", "create-bucket --bucket b-{cuenta}", "create-bucket --bucket b-{elemento}",
			"paso «bucket_b»: «{elemento}» solo vale en un paso con «repite»", false},
		{"repite sobre algo que no es lista", "repite: puertos", "repite: vpc_cidr",
			"paso «reglas»: «repite: vpc_cidr» tiene que ser un valor de tipo lista o algo guardado antes", false},
		{"tarifa que no existe", "tarifa: aws/tarifas/s3", "tarifa: aws/tarifas/s4",
			"paso «coste»: no hay ninguna tarifa «aws/tarifas/s4»", false},
		{"concepto que no está en la tarifa", "concepto: salida", "concepto: salidas",
			"paso «coste»: la tarifa «s3» no tiene el concepto «salidas»", false},
		{"si_falla sobre un valor que no existe", "cambia: vpc_cidr", "cambia: cidr",
			"paso «vpc»: «si_falla» cambia «cidr», que no es un valor", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if c.viejo != "" && !strings.Contains(recetaBuena, c.viejo) {
				t.Fatalf("la receta de prueba no tiene %q", c.viejo)
			}
			n := nubeCon(strings.Replace(recetaBuena, c.viejo, c.nuevo, 1))
			if len(n.Errores) > 0 {
				t.Fatalf("no se lee: %v", n.Errores)
			}
			avisos := n.ValidarReceta("red", opciones)
			if c.aviso == "" {
				for _, a := range avisos {
					t.Errorf("no esperaba nada: %s", a)
				}
				return
			}
			for _, a := range avisos {
				if strings.Contains(a.Texto, c.aviso) {
					if (a.Nivel == NivelAviso) != c.esAviso {
						t.Errorf("nivel de %q = %v", a.Texto, a.Nivel)
					}
					if a.Linea == 0 {
						t.Errorf("%q no dice la línea", a.Texto)
					}
					return
				}
			}
			t.Errorf("esperaba %q y salió %v", c.aviso, avisos)
		})
	}
}

func TestElFicheroTambienSeValida(t *testing.T) {
	n := nubeCon(recetaBuena)
	e := n.Recetas["red"]
	e.fsys.(fstest.MapFS)["aws/recetas/red/user-data.sh"] = &fstest.MapFile{Data: []byte("echo {perfil.alumno} {vpc_idd}\n")}
	avisos := n.ValidarReceta("red", opciones)
	if len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "fichero «user-data.sh»: «{vpc_idd}» no es un valor ni algo guardado antes") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestValidarTodoIncluyeLoQueNoSeLee(t *testing.T) {
	n := nubeCon(recetaBuena)
	n.Errores = append(n.Errores, ErrorArchivo{Ruta: "aws/recetas/rota/receta.yaml", Err: errString("línea 2: clave desconocida «x»")})
	avisos := n.ValidarTodo(opciones)
	if len(avisos) != 1 || avisos[0].Ruta != "aws/recetas/rota/receta.yaml" || avisos[0].Nivel != NivelError {
		t.Errorf("avisos = %v", avisos)
	}
}

type errString string

func (e errString) Error() string { return string(e) }

func TestDentroDeUnFicheroSoloOtroEnBase64(t *testing.T) {
	for marca, vale := range map[string]bool{"{fichero64:otro.sh}": true, "{fichero:otro.sh}": false, "{etiquetas:vpc}": false} {
		n := nubeCon(recetaBuena)
		e := n.Recetas["red"]
		fs := e.fsys.(fstest.MapFS)
		fs["aws/recetas/red/user-data.sh"] = &fstest.MapFile{Data: []byte("echo " + marca + "\n")}
		fs["aws/recetas/red/otro.sh"] = &fstest.MapFile{Data: []byte("echo hola\n")}
		avisos := n.ValidarReceta("red", opciones)
		if vale && len(avisos) > 0 {
			t.Errorf("%s: avisos = %v", marca, avisos)
		}
		if !vale && (len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "fichero «user-data.sh»: dentro de un fichero solo vale «{fichero64:…}», no «"+marca+"»")) {
			t.Errorf("%s: avisos = %v", marca, avisos)
		}
	}
}

func TestLasExpresionesDeGuardaSeRevisan(t *testing.T) {
	casos := map[string]string{
		`"Vpcs[?Tags[?Value=='{vpc_nombre}']].VpcId | [0]"`: "",
		`"Vpcs[?Tags[?Value=='{vpc_nombr}']].VpcId | [0]"`:  "«{vpc_nombr}» no es un valor ni algo guardado antes",
		`"Vpcs[0].{id: VpcId"`:                              "«Vpcs[0].{id: VpcId» no es una expresión válida",
	}
	for expr, aviso := range casos {
		n := nubeCon(strings.Replace(recetaBuena, "guarda: { vpc_id: Vpc.VpcId }", "guarda: { vpc_id: "+expr+" }", 1))
		avisos := n.ValidarReceta("red", opciones)
		switch {
		case aviso == "" && len(avisos) > 0:
			t.Errorf("%s: avisos = %v", expr, avisos)
		case aviso != "" && (len(avisos) != 1 || !strings.Contains(avisos[0].Texto, aviso)):
			t.Errorf("%s: avisos = %v, quiero %q", expr, avisos, aviso)
		}
	}
}

func TestLasOpcionesSeRevisan(t *testing.T) {
	casos := map[string]string{
		"opciones: { nat: \"--x {vpc_nombre}\" }": "",
		"opciones: { no nat: --x 1 }":             "",
		"opciones: { vpc_nombre: --x 1 }":         "«opciones» de «vpc_nombre»: tiene que ser un valor de tipo si_no",
		"opciones: { nat: \"--x {vpc_nombr}\" }":  "«{vpc_nombr}» no es un valor ni algo guardado antes",
	}
	for extra, aviso := range casos {
		n := nubeCon(strings.Replace(recetaBuena, "    guarda: { vpc_id: Vpc.VpcId }", "    "+extra+"\n    guarda: { vpc_id: Vpc.VpcId }", 1))
		avisos := n.ValidarReceta("red", opciones)
		switch {
		case aviso == "" && len(avisos) > 0:
			t.Errorf("%s: avisos = %v", extra, avisos)
		case aviso != "" && (len(avisos) != 1 || !strings.Contains(avisos[0].Texto, aviso)):
			t.Errorf("%s: avisos = %v, quiero %q", extra, avisos, aviso)
		}
	}
}

func TestCuandoPuedeSerUnaLista(t *testing.T) {
	n := nubeCon(strings.Replace(recetaBuena, "    guarda: { vpc_id: Vpc.VpcId }", "    cuando: [nat, no nat]\n    guarda: { vpc_id: Vpc.VpcId }", 1))
	if avisos := n.ValidarReceta("red", opciones); len(avisos) > 0 {
		t.Errorf("avisos = %v", avisos)
	}
	if got := n.Recetas["red"].Valor.Pasos[0].Cuando; len(got) != 2 || got[1] != "no nat" {
		t.Errorf("cuando = %v", got)
	}
	n = nubeCon(strings.Replace(recetaBuena, "    guarda: { vpc_id: Vpc.VpcId }", "    cuando: [nat, vpc_nombre]\n    guarda: { vpc_id: Vpc.VpcId }", 1))
	if avisos := n.ValidarReceta("red", opciones); len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "«cuando: vpc_nombre» tiene que ser un valor de tipo si_no") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestEnUnValorPorDefectoNoValeMiIP(t *testing.T) {
	n := nubeCon(strings.Replace(recetaBuena, "valores:\n", "valores:\n  origen: { titulo: origen, defecto: \"{mi_ip}\" }\n", 1))
	if avisos := n.ValidarReceta("red", opciones); len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "«{mi_ip}» no vale en un valor por defecto") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestLasEtiquetasDeUnPasoSeRevisan(t *testing.T) {
	n := nubeCon(strings.Replace(recetaBuena, "    guarda: { vpc_id: Vpc.VpcId }", "    etiquetas: { funcion: \"{vpc_nombr}\" }\n    guarda: { vpc_id: Vpc.VpcId }", 1))
	if avisos := n.ValidarReceta("red", opciones); len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "«{vpc_nombr}» no es un valor") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestUnValorConCuandoNoHaceFaltaEnElCon(t *testing.T) {
	n := nubeCon(recetaBuena)
	e := n.Recetas["red"]
	pz := n.Piezas["nat-crear"]
	pz.Valor.Valores.Claves = append(pz.Valor.Valores.Claves, "eip_ip")
	pz.Valor.Valores.Mapa["eip_ip"] = Valor{Titulo: "ip", Cuando: "eip"}
	n.Piezas["nat-crear"] = pz
	if avisos := n.ValidarReceta(e.Nombre, opciones); len(avisos) > 0 {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestUnaPiezaConRepiteNoSeUsaDesdeUnaReceta(t *testing.T) {
	n := nubeCon(recetaBuena)
	pz := n.Piezas["nat-crear"]
	pz.Valor.Pasos[0].Repite = "eip"
	n.Piezas["nat-crear"] = pz
	avisos := n.ValidarReceta("red", opciones)
	if len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "la pieza «nat-crear» repite un paso; desde una receta, pon el «repite» en el paso que la usa") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestGuardaDeUnaPiezaRenombraLoQueGuarda(t *testing.T) {
	n := nubeCon(strings.Replace(recetaBuena, "    usa: aws/piezas/nat-crear\n", "    usa: aws/piezas/nat-crear\n    guarda: { otro_nat: nat_idd }\n", 1))
	avisos := n.ValidarReceta("red", opciones)
	// El segundo aviso también es cierto: con guarda, «nat_id» ya no llega a la receta.
	if len(avisos) != 2 || !strings.Contains(avisos[0].Texto, "la pieza «aws/piezas/nat-crear» no guarda «nat_idd»") || !strings.Contains(avisos[1].Texto, "«{nat_id}» no es un valor") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestUnTituloNoSeSustituye(t *testing.T) {
	n := nubeCon(strings.Replace(recetaBuena, "    titulo: vpc\n", "    titulo: vpc de {vpc_nombre}\n", 1))
	avisos := n.ValidarReceta("red", opciones)
	if len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "el título no se sustituye: «{vpc_nombre}» saldría tal cual") {
		t.Errorf("avisos = %v", avisos)
	}
}

func TestUnTipoQueSeListaDesdeOtroNecesitaSuDetalle(t *testing.T) {
	n := nubeCon(recetaBuena)
	n.Recursos["tarea"] = Entrada[Recurso]{Nombre: "tarea", Ruta: "aws/recursos/tarea.yaml",
		Valor: Recurso{Nombre: "tarea", Lista: ListaRecurso{Orden: "aws ecs list-tasks", Desde: "vpc"}}}
	avisos := n.validarRecurso(n.Recursos["tarea"])
	if len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "«lista.desde: vpc»: «vpc» no tiene un detalle con «recurso: tarea»") {
		t.Errorf("sin detalle, avisos = %v", avisos)
	}
	v := n.Recursos["vpc"]
	v.Valor.Detalle = []DetalleRecurso{{Titulo: "tareas", Recurso: "tarea", Filtro: "--cluster {id}"}}
	n.Recursos["vpc"] = v
	if avisos := n.validarRecurso(n.Recursos["tarea"]); len(avisos) != 0 {
		t.Errorf("con detalle, avisos = %v", avisos)
	}
	t2 := n.Recursos["tarea"]
	t2.Valor.Lista.Desde = "clusterr"
	if avisos := n.validarRecurso(t2); len(avisos) != 1 || !strings.Contains(avisos[0].Texto, "«lista.desde: clusterr» no es un tipo de recurso") {
		t.Errorf("tipo que no existe, avisos = %v", avisos)
	}
}
