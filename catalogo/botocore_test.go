//go:build aws

// =============================================================================
// [DATA] EL CATÁLOGO CONTRA EL AWS CLI INSTALADO
// Cada orden «aws …» del catálogo se mira contra los modelos de servicio que
// trae AWS CLI (botocore/data): que la operación exista, que cada opción sea
// un parámetro de esa operación y que no falte ninguno obligatorio. No usa la
// red. Se corre con: go test -tags aws ./catalogo
// =============================================================================

package catalogo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

type modelo struct {
	Operations map[string]struct {
		Input struct {
			Shape string `json:"shape"`
		} `json:"input"`
	} `json:"operations"`
	Shapes map[string]struct {
		Type     string                     `json:"type"`
		Required []string                   `json:"required"`
		Members  map[string]json.RawMessage `json:"members"`
	} `json:"shapes"`
}

// botocore busca la carpeta de modelos del AWS CLI instalado.
func botocore(t *testing.T) string {
	if d := os.Getenv("NUBEIRO_BOTOCORE"); d != "" {
		return d
	}
	ms, _ := filepath.Glob("/usr/lib/python3*/site-packages/awscli/botocore/data")
	if len(ms) == 0 {
		t.Skip("no se encuentra botocore/data del AWS CLI; pon NUBEIRO_BOTOCORE")
	}
	return ms[0]
}

var reMayus = regexp.MustCompile(`([a-z0-9])([A-Z])|([A-Z]+)([A-Z][a-z])`)

// guiones pasa CreateVpc a create-vpc, como hace botocore.
func guiones(s string) string {
	// MOTIVO -> botocore trata «ARNs» como una palabra (TargetGroupARNs →
	// target-group-arns).
	s = strings.ReplaceAll(s, "ARNs", "Arns")
	s = reMayus.ReplaceAllStringFunc(s, func(m string) string {
		r := []rune(m)
		for i := 1; i < len(r); i++ {
			if r[i] >= 'A' && r[i] <= 'Z' && (r[i-1] < 'A' || r[i-1] > 'Z' || (i+1 < len(r) && r[i+1] >= 'a')) {
				return string(r[:i]) + "-" + string(r[i:])
			}
		}
		return m
	})
	return strings.ToLower(s)
}

type servicio struct {
	ops     map[string]string // create-vpc → CreateVpcRequest
	formas  map[string]modelo // (una sola)
	esperas map[string]bool   // vpc-available
}

func cargarServicio(t *testing.T, raiz, nombre string) *servicio {
	dir := nombre
	if nombre == "s3api" {
		dir = "s3"
	}
	vs, _ := filepath.Glob(filepath.Join(raiz, dir, "*", "service-2.json"))
	if len(vs) == 0 {
		return nil
	}
	sort.Strings(vs)
	datos, err := os.ReadFile(vs[len(vs)-1])
	if err != nil {
		t.Fatal(err)
	}
	var m modelo
	if err := json.Unmarshal(datos, &m); err != nil {
		t.Fatal(err)
	}
	s := &servicio{ops: map[string]string{}, formas: map[string]modelo{"": m}, esperas: map[string]bool{}}
	for op, o := range m.Operations {
		s.ops[guiones(op)] = o.Input.Shape
	}
	if w, err := os.ReadFile(filepath.Join(filepath.Dir(vs[len(vs)-1]), "waiters-2.json")); err == nil {
		var ws struct {
			Waiters map[string]json.RawMessage `json:"waiters"`
		}
		json.Unmarshal(w, &ws)
		for n := range ws.Waiters {
			s.esperas[guiones(n)] = true
		}
	}
	return s
}

// globales son las opciones que vale en cualquier orden de aws.
var globales = map[string]bool{"--profile": true, "--region": true, "--output": true, "--query": true, "--no-cli-pager": true,
	"--endpoint-url": true, "--no-paginate": true, "--max-items": true, "--page-size": true, "--starting-token": true, "--cli-input-json": true}

// personalizadas son opciones que AWS CLI añade a una operación y no están
// en el modelo: awscli/customizations/ec2/secgroupsimplify.py (--protocol,
// --port, --cidr, --source-group, --group-owner), el sentido de una regla
// de nacl («--egress | --ingress»: --ingress es el no de Egress), la clave
// para descifrar la contraseña de windows (decryptpassword.py) y lo que
// runinstances.py y addcount.py añaden a run-instances.
var personalizadas = map[string][]string{
	"ec2 authorize-security-group-ingress": {"--protocol", "--port", "--cidr", "--source-group", "--group-owner"},
	"ec2 revoke-security-group-ingress":    {"--protocol", "--port", "--cidr", "--source-group", "--group-owner"},
	"ec2 authorize-security-group-egress":  {"--protocol", "--port", "--cidr", "--source-group", "--group-owner"},
	"ec2 revoke-security-group-egress":     {"--protocol", "--port", "--cidr", "--source-group", "--group-owner"},
	"ec2 create-network-acl-entry":         {"--ingress"},
	"ec2 delete-network-acl-entry":         {"--ingress"},
	"ec2 replace-network-acl-entry":        {"--ingress"},
	"ec2 get-password-data":                {"--priv-launch-key"},
	"sns subscribe":                        {"--notification-endpoint"},
	"ec2 run-instances":                    {"--count", "--associate-public-ip-address", "--no-associate-public-ip-address", "--secondary-private-ip-addresses", "--secondary-private-ip-address-count"},
}

// porDefecto son obligatorias del modelo que AWS CLI rellena solo
// (addcount.py: MinCount y MaxCount a 1).
var porDefecto = map[string]bool{"ec2 run-instances --min-count": true, "ec2 run-instances --max-count": true}

// equivale es una opción que cumple con una obligatoria.
var equivale = map[string]string{"--ingress": "--egress"}

// alto nivel o personalizaciones de AWS CLI que no salen del modelo.
var aMano = map[string]bool{"s3": true, "configure": true, "sso": true, "ecr get-login-password": true, "ssm start-session": true}

func TestElCatalogoCuadraConElAwsCliInstalado(t *testing.T) {
	raiz := botocore(t)
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	servicios := map[string]*servicio{}
	revisar := func(donde, linea string) {
		linea = strings.Join(strings.Fields(linea), " ")
		if !strings.HasPrefix(linea, "aws ") {
			return
		}
		args, err := orden.Partir(linea)
		if err != nil || len(args) < 3 {
			return
		}
		svc, op := args[1], args[2]
		if aMano[svc] || aMano[svc+" "+op] {
			return
		}
		s, ok := servicios[svc]
		if !ok {
			s = cargarServicio(t, raiz, svc)
			servicios[svc] = s
		}
		if s == nil {
			t.Errorf("%s: no hay ningún servicio «%s» en AWS CLI: %s", donde, svc, linea)
			return
		}
		if op == "wait" {
			if len(args) < 4 || !s.esperas[args[3]] {
				t.Errorf("%s: «%s wait» no tiene la espera «%s»", donde, svc, args[3])
			}
			return
		}
		forma, ok := s.ops[op]
		if !ok {
			t.Errorf("%s: «aws %s» no tiene la operación «%s»", donde, svc, op)
			return
		}
		m := s.formas[""]
		miembros := map[string]bool{}
		var obligatorios []string
		if sh, ok := m.Shapes[forma]; ok {
			for k := range sh.Members {
				miembros["--"+guiones(k)] = true
				miembros["--no-"+guiones(k)] = true
			}
			for _, r := range sh.Required {
				// MOTIVO -> Un idempotencyToken lo rellena AWS CLI solo.
				var miembro struct {
					Idem bool `json:"idempotencyToken"`
				}
				json.Unmarshal(sh.Members[r], &miembro)
				if !miembro.Idem {
					obligatorios = append(obligatorios, "--"+guiones(r))
				}
			}
		}
		for _, o := range personalizadas[svc+" "+op] {
			miembros[o] = true
		}
		puestas := map[string]bool{}
		for _, a := range args[3:] {
			if !strings.HasPrefix(a, "--") {
				continue
			}
			a, _, _ = strings.Cut(a, "=")
			puestas[a] = true
			if e, ok := equivale[a]; ok {
				puestas[e] = true
			}
			if !globales[a] && !miembros[a] {
				t.Errorf("%s: «aws %s %s» no tiene la opción «%s»", donde, svc, op, a)
			}
		}
		for _, r := range obligatorios {
			if !puestas[r] && !puestas["--cli-input-json"] && !porDefecto[svc+" "+op+" "+r] {
				t.Errorf("%s: «aws %s %s» necesita «%s»", donde, svc, op, r)
			}
		}
	}
	cabecera := func(ruta string, c archivo.Cabecera) {
		for _, p := range c.Pasos {
			donde := ruta + " · paso " + p.ID
			revisar(donde, p.Existe)
			revisar(donde, p.Entrada)
			// Con todas sus opciones puestas: cada una tiene que valer.
			revisar(donde, p.OrdenCon(func(string) bool { return true }))
			if p.Espera != nil {
				revisar(donde, p.Espera.Orden)
			}
			for _, d := range p.Deshace {
				revisar(donde, d)
			}
		}
		for _, c := range c.Comprobaciones {
			revisar(ruta+" · comprobación "+c.Titulo, c.Orden)
		}
	}
	for _, e := range nube.Recetas {
		cabecera(e.Ruta, e.Valor.Cabecera)
	}
	for _, e := range nube.Piezas {
		cabecera(e.Ruta, e.Valor.Cabecera)
	}
	for _, e := range nube.Recursos {
		r := e.Valor
		for _, l := range append([]string{r.Lista.Orden, r.Ver.Orden, r.Etiquetar, r.Desetiquetar}, r.Borrar...) {
			revisar(e.Ruta, l)
		}
	}
	for _, e := range nube.Listas {
		revisar(e.Ruta, e.Valor.Orden)
	}
	for _, e := range nube.Tarifas {
		if a := e.Valor.Actualiza; a != nil {
			revisar(e.Ruta, a.Orden)
		}
	}
	revisar("proveedor.yaml", nube.Proveedor.QuienSoy.Orden)
}

func TestGuiones(t *testing.T) {
	for in, want := range map[string]string{"CreateVpc": "create-vpc", "DescribeVpcs": "describe-vpcs", "CreateDBInstance": "create-db-instance",
		"GetCallerIdentity": "get-caller-identity", "CreateMultiRegionAccessPoint": "create-multi-region-access-point", "CidrBlock": "cidr-block",
		"TagSpecifications": "tag-specifications", "DryRun": "dry-run", "VpcIds": "vpc-ids", "MapPublicIpOnLaunch": "map-public-ip-on-launch",
		"TargetGroupARNs": "target-group-arns", "VPCZoneIdentifier": "vpc-zone-identifier"} {
		if got := guiones(in); got != want {
			t.Errorf("guiones(%q) = %q, quiero %q", in, got, want)
		}
	}
}
