package catalogo

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/jmespath/go-jmespath"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/calculo"
	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

func TestElCatalogoTraeProveedoresValidos(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS})
	if len(cat.Nubes) == 0 {
		t.Fatal("el catálogo no trae ningún proveedor")
	}
	for _, nombre := range cat.Nombres() {
		p := cat.Nubes[nombre].Proveedor
		if p.Programa == "" || p.Version.Orden == "" || p.Version.Patron == "" || p.Etiquetas.Opcion == "" || p.MiIP == "" {
			t.Errorf("proveedor %q incompleto: %+v", p.Proveedor, p)
		}
	}
}

func TestLasPlantillasDanUnHogarValido(t *testing.T) {
	home := t.TempDir()
	r := hogar.RutasDe(func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	})
	h, err := hogar.Abrir(r, hogar.Plantillas{Perfil: PlantillaPerfil, Preferencias: PlantillaPreferencias}, "samuh")
	if err != nil {
		t.Fatalf("las plantillas no valen: %v", err)
	}
	if h.Perfil.Alumno != "samuh" || h.Preferencias.VerOrdenes != hogar.APeticion {
		t.Errorf("hogar = %+v", h)
	}
	if v, ok := h.Perfil.Dato("patrones.vpc"); !ok || v != "VPC-{alumno}" {
		t.Errorf("patrones.vpc = %q", v)
	}
	if len(h.Perfil.Etiquetas) != 1 || h.Perfil.Etiquetas[0] != (hogar.Par{Clave: "Owner", Valor: "{alumno}"}) {
		t.Errorf("etiquetas = %+v", h.Perfil.Etiquetas)
	}
}

// Textos de error copiados de AWS CLI 2.37.9.
func TestLosErroresDeAwsSeLeen(t *testing.T) {
	aws := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"].Proveedor
	casos := []struct {
		stderr, codigo, operacion string
		caducada                  bool
	}{
		{"\naws: [ERROR]: An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: The security token included in the request is invalid.\n", "InvalidClientTokenId", "GetCallerIdentity", false},
		{"\naws: [ERROR]: An error occurred (NoCredentials): Unable to locate credentials. You can configure credentials by running \"aws login\".\n", "NoCredentials", "", false},
		{"\naws: [ERROR]: Waiter VpcAvailable failed: An error occurred (RequestExpired): Request has expired.\n", "RequestExpired", "", true},
		{"\naws: [ERROR]: The config profile (no-existe) could not be found\n", "PerfilNoExiste", "", false},
		{"\nError when retrieving token from sso: Token has expired and refresh failed\n", "SesionSSOCaducada", "", true},
	}
	for _, c := range casos {
		d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
			"aws sts get-caller-identity --profile p --region us-east-1 --output json --no-cli-pager": {Codigo: 254, Error: []byte(c.stderr)},
		}}
		e := &orden.Ejecutor{Lanzador: d, Proveedor: aws, Perfil: "p", Region: "us-east-1"}
		_, err := e.Lanzar(context.Background(), orden.Orden{Linea: "aws sts get-caller-identity"})
		var f *orden.Fallo
		if !errors.As(err, &f) {
			t.Fatalf("%q: esperaba *Fallo, es %v (pedidas %q)", c.stderr, err, d.Pedidas)
		}
		if f.Codigo != c.codigo || f.Operacion != c.operacion || f.Caducada != c.caducada {
			t.Errorf("%q: fallo = %+v", c.stderr, f)
		}
		if f.Claro == f.Mensaje {
			t.Errorf("%q: %s no tiene texto claro", c.stderr, f.Codigo)
		}
	}
}

// GUARD -> Cada archivo del catálogo pasa «receta comprobar» sin errores ni
// avisos, con los patrones de la plantilla de perfil.
func TestTodoElCatalogoPasaComprobar(t *testing.T) {
	h, err := hogar.Abrir(hogar.RutasDe(func(k string) string {
		if k == "HOME" {
			return t.TempDir()
		}
		return ""
	}), hogar.Plantillas{Perfil: PlantillaPerfil, Preferencias: PlantillaPreferencias}, "samuh")
	if err != nil {
		t.Fatal(err)
	}
	var op archivo.OpcionesValidar
	for p := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, p)
	}
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS, Raiz: "catalogo"})
	for _, nombre := range cat.Nombres() {
		for _, a := range cat.Nubes[nombre].ValidarTodo(op) {
			t.Errorf("%s", a)
		}
	}
}

// GUARD -> La receta 12 da las cifras del ejercicio de MP5162 con sus tres
// variantes: base, con recuperación y con franquicia por bucket.
func TestCosteDeS3DaLasCifrasDelEjercicio(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS})
	nube := cat.Nubes["aws"]
	entrada := nube.Recetas["coste-s3"]
	casos := map[string]map[[2]string]float64{
		"ud2-costes": {
			{"bucket 1", "standard"}: 11.50, {"bucket 1", "standard-ia"}: 6.25,
			{"bucket 2", "standard"}: 1039.36, {"bucket 2", "standard-ia"}: 985.60,
		},
		"ud2-costes-recuperacion": {{"bucket 1", "standard-ia"}: 7.25, {"bucket 2", "standard-ia"}: 1088.00},
		"ud2-costes-franquicia":   {{"bucket 2", "standard"}: 1030.36, {"bucket 2", "standard-ia"}: 976.60},
	}
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuh\nregion: eu-west-1\n"))
	for variante, totales := range casos {
		f, err := valores.Nuevo(&entrada.Valor.Cabecera, perfil, nube.Proveedor)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.ElegirVariante(variante); err != nil {
			t.Fatal(err)
		}
		m := &ejecucion.Motor{Nube: nube, Lanzador: &orden.Doble{}, Dir: t.TempDir(), Hay: func(string) bool { return false }}
		ej, err := m.Nueva("coste-s3", f)
		if err != nil {
			t.Fatal(err)
		}
		if err := m.Ejecutar(context.Background(), ej, f); err != nil {
			t.Fatalf("%s: %v", variante, err)
		}
		r := ej.Paso("coste").Tramos[0].Calculo
		ls := (&comprobar.Comprobador{Motor: m}).Receta(context.Background(), entrada, f, ej.Guardados, []*calculo.Resultado{r})
		bien, mal, _, nsp := comprobar.Cuenta(ls)
		if bien != len(totales) || mal+nsp > 0 {
			t.Errorf("%s: comprobaciones de la receta: %+v", variante, ls)
		}
		for k, want := range totales {
			if got, ok := r.Total(k[0], k[1]); !ok || math.Abs(got-want) > 0.001 {
				t.Errorf("%s · %s · %s = %.2f, quiero %.2f", variante, k[0], k[1], got, want)
			}
		}
	}
}

// GUARD -> Cada expresión de los tipos de recurso compila: una errata en un
// JMESPath dejaría el explorador vacío sin decir por qué.
func TestLasExpresionesDeLosRecursosCompilan(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	if len(nube.Recursos) < 33 {
		t.Errorf("tipos de recurso = %d", len(nube.Recursos))
	}
	for nombre, e := range nube.Recursos {
		r := e.Valor
		exprs := []string{r.Lista.Elementos, r.Lista.ID, r.Lista.Nombre, r.Ver.Elemento}
		for _, k := range r.Lista.Columnas.Claves {
			exprs = append(exprs, r.Lista.Columnas.Mapa[k])
		}
		for _, c := range r.Ver.Campos {
			exprs = append(exprs, c.Valor)
		}
		for _, l := range r.Ver.Listas {
			exprs = append(exprs, l.Elementos, l.Texto)
		}
		if en := r.Entrar; en != nil {
			exprs = append(exprs, en.Direccion, en.Privada, en.Clave, en.Estado)
			if en.Usuario == "" || en.Direccion == "" || len(en.Ficheros) == 0 {
				t.Errorf("%s: a «entrar» le falta el usuario, la dirección o dónde buscar la clave", nombre)
			}
		}
		for _, x := range exprs {
			if x == "" {
				continue
			}
			if _, err := jmespath.Compile(x); err != nil {
				t.Errorf("%s: «%s» no compila: %v", nombre, x, err)
			}
		}
		if r.Lista.Orden == "" || r.Lista.Elementos == "" || r.Lista.ID == "" {
			t.Errorf("%s: le falta cómo listarlo", nombre)
		}
	}
}

func TestUnGrupoDeSeguridadYUnaTablaDeRutasSeLeenBien(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	fin := " --profile academy --region us-east-1 --output json --no-cli-pager"
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws ec2 describe-security-groups --group-ids sg-1" + fin: {Salida: []byte(`{"SecurityGroups":[{"GroupId":"sg-1","GroupName":"SG-cloud-publica","VpcId":"vpc-1","Description":"web",
			"IpPermissions":[{"IpProtocol":"tcp","FromPort":22,"ToPort":22,"IpRanges":[{"CidrIp":"83.44.12.7/32"}],"UserIdGroupPairs":[]},
			                 {"IpProtocol":"tcp","FromPort":80,"ToPort":80,"IpRanges":[{"CidrIp":"0.0.0.0/0"}],"UserIdGroupPairs":[{"GroupId":"sg-alb"}]}],
			"IpPermissionsEgress":[{"IpProtocol":"-1","IpRanges":[{"CidrIp":"0.0.0.0/0"}]}],
			"Tags":[{"Key":"Owner","Value":"samuel_l"}]}]}`)},
		"aws ec2 describe-instances --filters Name=instance.group-id,Values=sg-1" + fin: {Salida: []byte(`{"Reservations":[]}`)},
		"aws ec2 describe-route-tables --route-table-ids rtb-1" + fin: {Salida: []byte(`{"RouteTables":[{"RouteTableId":"rtb-1","VpcId":"vpc-1",
			"Routes":[{"DestinationCidrBlock":"10.0.0.0/16","GatewayId":"local"},{"DestinationCidrBlock":"0.0.0.0/0","GatewayId":"igw-1"}],
			"Associations":[{"Main":false,"SubnetId":"subnet-1"}]}]}`)},
	}}
	x := &explorar.Explorador{Nube: nube, Lanzador: d, Perfil: "academy", Region: "us-east-1"}
	sg, err := x.Ver(context.Background(), "grupo-seguridad", "sg-1")
	if err != nil {
		t.Fatal(err)
	}
	if sg.Nombre != "SG-cloud-publica" || strings.Join(sg.Listas[0].Elementos, " | ") != "tcp 22 desde 83.44.12.7/32 | tcp 80 desde 0.0.0.0/0,sg-alb" || sg.Listas[1].Elementos[0] != "-1 todos hacia 0.0.0.0/0" {
		t.Errorf("grupo = %+v", sg)
	}
	rt, err := x.Ver(context.Background(), "tabla-rutas", "rtb-1")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(rt.Listas[0].Elementos, " | ") != "10.0.0.0/16 → local | 0.0.0.0/0 → igw-1" || rt.Listas[1].Elementos[0] != "subnet-1" {
		t.Errorf("tabla = %+v", rt.Listas)
	}
}

// En el lab, dos vpc con una máquina del mismo nombre: la segunda receta
// encontró la máquina de la otra vpc y la dio por suya. Lo que se crea en
// una subred se busca dentro de ella.
func TestLoQueSeCreaEnUnaSubredSeBuscaDentroDeElla(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	for nombre, e := range nube.Piezas {
		if _, ok := e.Valor.Valores.Mapa["subred_id"]; !ok {
			continue
		}
		for _, p := range e.Valor.Pasos {
			if strings.Contains(p.Existe, "tag:Name") && !strings.Contains(p.Existe, "{subred_id}") &&
				(strings.Contains(p.Orden, "--subnet-id {subred_id}") || strings.Contains(p.Orden, "--subnet-ids {subred_id}")) {
				t.Errorf("%s · %s: «existe» busca solo por nombre: %s", nombre, p.ID, p.Existe)
			}
		}
	}
}

// En el guion, los valores y lo guardado son variables de bash del mismo
// espacio: la pieza de versionado guardaba «versionado», como el sí/no de la
// receta bucket, y el guion lo dejaba vacío antes de mirarlo.
func TestLoQueGuardaUnaPiezaNoSeLlamaComoUnValorDeLaReceta(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	for nombre, e := range nube.Recetas {
		for _, p := range e.Valor.Pasos {
			pz, ok := nube.Piezas[p.Usa]
			if p.Usa == "" || !ok || len(p.Guarda.Claves) > 0 {
				continue
			}
			for _, sp := range pz.Valor.Pasos {
				for _, k := range append(append([]string{}, sp.Guarda.Claves...), sp.GuardaSiExiste.Claves...) {
					if _, choca := e.Valor.Valores.Mapa[k]; choca {
						t.Errorf("%s · %s: la pieza %s guarda «%s», que es un valor de la receta", nombre, p.ID, p.Usa, k)
					}
				}
			}
		}
	}
}

// Con «?» o --explica, cada paso dice por qué se hace: el de una receta lo
// dice él o, si usa una pieza, alguno de los pasos de la pieza.
func TestCadaPasoDeUnaRecetaSeExplica(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	for nombre, e := range nube.Recetas {
		for _, p := range e.Valor.Pasos {
			if p.Explica != "" {
				continue
			}
			explicado := false
			if pz, ok := nube.Piezas[p.Usa]; ok {
				for _, sp := range pz.Valor.Pasos {
					explicado = explicado || sp.Explica != ""
				}
			}
			if !explicado {
				t.Errorf("%s · %s: el paso no se explica", nombre, p.ID)
			}
		}
	}
	// Una pieza se lanza también sola: cada paso suyo dice su porqué.
	for nombre, e := range nube.Piezas {
		for _, p := range e.Valor.Pasos {
			if p.Explica == "" {
				t.Errorf("pieza %s · %s: el paso no se explica", nombre, p.ID)
			}
		}
	}
}

// En la cuenta del instituto (eu-south-2), la subred se buscaba en
// us-east-1a: la zona por defecto salía de la región del perfil y no de la
// del contexto.
func TestLaZonaPorDefectoSigueLaRegionDelContexto(t *testing.T) {
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	mirar := func(donde string, vs archivo.Ordenado[archivo.Valor]) {
		for _, k := range vs.Claves {
			v := vs.Mapa[k]
			if v.De.Texto == "zonas" && strings.Contains(v.Defecto.Texto, "perfil.region") {
				t.Errorf("%s · %s: la zona sale de la región del perfil: %s", donde, k, v.Defecto.Texto)
			}
		}
	}
	for n, e := range nube.Recetas {
		mirar(n, e.Valor.Valores)
	}
	for n, e := range nube.Piezas {
		mirar(n, e.Valor.Valores)
	}
}

// ultimoNombre es el último nombre de una expresión: «Vpc.VpcId» → «VpcId».
func ultimoNombre(expresion string) string {
	campos := strings.FieldsFunc(expresion, func(r rune) bool {
		return !(r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
	})
	if len(campos) == 0 {
		return ""
	}
	return campos[len(campos)-1]
}

// Lo que una pieza crea se reconoce después por su id: así el explorador lo
// marca como «mío» y, dentro de un encargo, la acción siguiente lo trae
// puesto. Para eso el paso que crea un tipo de recurso tiene que guardar lo
// mismo que ese tipo usa de id en su lista. Visto con batch-cola, que no
// encontraba el entorno recién creado: se guardaba su ARN y el tipo se lista
// por nombre.
func TestLaPiezaQueCreaUnRecursoGuardaSuId(t *testing.T) {
	// Los tipos cuya lista es de textos sueltos (id «@»): qué texto es.
	listaDa := map[string]string{"cluster-ecs": "clusterArn", "definicion-tarea": "taskDefinitionArn", "tarea": "taskArn", "tabla-dynamodb": "TableName"}
	// Pendientes: su orden de crear no devuelve nada de lo que sacar el
	// nombre, y un «guarda» con el nombre dado cambiaría su guion. Hasta que
	// un paso pueda decir el id de lo que crea, no salen como «mío».
	pendientes := map[string]bool{"bucket-crear": true, "alarma-cpu": true, "presupuesto-crear": true, "auto-scaling-crear": true}
	n := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	for nombre, pz := range n.Piezas {
		for _, p := range pz.Valor.Pasos {
			if p.Consola == "" || p.Orden == "" || len(p.Deshace) == 0 || p.Deshace[0] == "no" {
				continue
			}
			tipo, ok := n.BuscarRecurso(p.Consola)
			if !ok {
				continue
			}
			id := ultimoNombre(tipo.Valor.Lista.ID)
			if tipo.Valor.Lista.ID == "@" {
				id = listaDa[p.Consola]
			}
			var expresiones []string
			for _, k := range p.Guarda.Claves {
				expresiones = append(expresiones, p.Guarda.Mapa[k])
			}
			if p.Espera != nil {
				for _, k := range p.Espera.Guarda.Claves {
					expresiones = append(expresiones, p.Espera.Guarda.Mapa[k])
				}
			}
			casa := false
			for _, e := range expresiones {
				// Un literal con un valor entre llaves es el nombre que se dio.
				literal := strings.HasPrefix(e, "'{") && strings.HasSuffix(e, "}'")
				casa = casa || literal || (id != "" && ultimoNombre(e) == id)
			}
			switch {
			case casa && pendientes[nombre]:
				t.Errorf("pieza %s: ya guarda el id de lo que crea; quítala de pendientes", nombre)
			case !casa && !pendientes[nombre]:
				t.Errorf("pieza %s, paso %s: crea un «%s», que se identifica por %s, y guarda %v", nombre, p.ID, p.Consola, tipo.Valor.Lista.ID, expresiones)
			}
		}
	}
}
