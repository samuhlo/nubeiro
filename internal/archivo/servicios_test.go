package archivo

import (
	"slices"
	"strings"
	"testing"
)

func nubeConServicios() *Nube {
	return &Nube{Proveedor: Proveedor{Programa: "aws", Servicios: []Servicio{
		{Nombre: "vpc", Titulo: "VPC", Grupo: "redes", QueEs: "tu red", Recursos: []string{"vpc", "subred"}},
		{Nombre: "ec2", Titulo: "EC2", Grupo: "cómputo", QueEs: "máquinas", Recursos: []string{"maquina"}},
	}}}
}

func TestServiciosDe(t *testing.T) {
	n := nubeConServicios()
	for _, c := range []struct {
		que       string
		servicios []string
		sobre     string
		quiero    []string
	}{
		{"hereda del tipo sobre el que actúa", nil, "subred", []string{"vpc"}},
		{"lo que declara gana a lo heredado", []string{"ec2"}, "subred", []string{"ec2"}},
		{"sin declarar y sin tipo, ninguno", nil, "", nil},
		{"un tipo que ningún servicio lleva", nil, "cosa", nil},
	} {
		got := n.ServiciosDe(&Cabecera{Servicios: c.servicios}, c.sobre)
		if !slices.Equal(got, c.quiero) {
			t.Errorf("%s: %v", c.que, got)
		}
	}
	if ts := n.TitulosDeServicios([]string{"ec2", "nada"}); !slices.Equal(ts, []string{"EC2", "nada"}) {
		t.Errorf("títulos: %v", ts)
	}
}

func TestValidarServicios(t *testing.T) {
	n := nubeConServicios()
	leer := func(texto string) []Aviso {
		t.Helper()
		r, err := LeerReceta([]byte(texto))
		if err != nil {
			t.Fatal(err)
		}
		n.Recetas = map[string]Entrada[Receta]{"r": {Nombre: "r", Ruta: "r.yaml", Valor: r}}
		return n.ValidarReceta("r", OpcionesValidar{})
	}
	base := "receta: r\ntitulo: r\nproveedor: aws\n"
	if as := leer(base + "servicios: [vpc, ec2]\n"); len(as) != 0 {
		t.Errorf("servicios que existen: %v", as)
	}
	as := leer(base + "servicios: [vpc, s4]\n")
	if len(as) != 1 || as[0].Nivel != NivelError || !strings.Contains(as[0].Texto, "el servicio «s4» no existe; los servicios son vpc, ec2") {
		t.Errorf("servicio que no existe: %v", as)
	}
	// Sin decir ninguno, un aviso: no saldría en ningún servicio.
	as = leer(base)
	if len(as) != 1 || as[0].Nivel != NivelAviso || !strings.Contains(as[0].Texto, "no dice qué servicios usa") {
		t.Errorf("sin servicios: %v", as)
	}
	// Una pieza los hereda del tipo sobre el que actúa.
	p, err := LeerPieza([]byte("pieza: p\ntitulo: p\ndescribe: hace algo\nsobre: subred\n"))
	if err != nil {
		t.Fatal(err)
	}
	n.Piezas = map[string]Entrada[Pieza]{"p": {Nombre: "p", Ruta: "p.yaml", Valor: p}}
	n.Recursos = map[string]Entrada[Recurso]{"subred": {Nombre: "subred"}}
	if as := n.ValidarPieza("p", OpcionesValidar{}); len(as) != 0 {
		t.Errorf("pieza que hereda el servicio: %v", as)
	}
	// Una pieza que no dice qué hace: aviso, que su ficha quedaría vacía.
	p.Describe = ""
	n.Piezas["p"] = Entrada[Pieza]{Nombre: "p", Ruta: "p.yaml", Valor: p}
	if as := n.ValidarPieza("p", OpcionesValidar{}); len(as) != 1 || as[0].Nivel != NivelAviso || !strings.Contains(as[0].Texto, "no tiene «describe»") {
		t.Errorf("pieza sin describe: %v", as)
	}
	// Un proveedor sin servicios no pide nada.
	if as := (&Nube{Recetas: n.Recetas}).ValidarReceta("r", OpcionesValidar{}); len(as) != 0 {
		t.Errorf("proveedor sin servicios: %v", as)
	}
}

func TestValidarLosServiciosDelProveedor(t *testing.T) {
	n := nubeConServicios()
	n.Proveedor.Proveedor = "aws"
	con := Entrada[Recurso]{Valor: Recurso{QueEs: "qué es"}}
	n.Recursos = map[string]Entrada[Recurso]{"vpc": con, "subred": con, "maquina": con}
	if as := n.ValidarTodo(OpcionesValidar{}); len(as) != 0 {
		t.Errorf("servicios bien escritos: %v", as)
	}
	n.Recursos["bucket"] = Entrada[Recurso]{Ruta: "bucket.yaml"}
	n.Proveedor.Servicios = append(n.Proveedor.Servicios,
		Servicio{Nombre: "ec2", Titulo: "EC2 otra vez", Grupo: "x", QueEs: "x", Recursos: []string{"subred", "nube"}},
		Servicio{Nombre: "s3"})
	var textos []string
	for _, a := range n.ValidarTodo(OpcionesValidar{}) {
		textos = append(textos, a.String())
	}
	todo := strings.Join(textos, "\n")
	for _, quiero := range []string{
		"aws/proveedor.yaml: el servicio «ec2» está dos veces",
		"el servicio «ec2» lleva «nube», que no es un tipo de recurso",
		"el tipo de recurso «subred» está en dos servicios: «vpc» y «ec2»",
		"el servicio «s3» no tiene «titulo»",
		"el servicio «s3» no tiene «que_es»",
		"ningún servicio lleva el tipo de recurso «bucket»",
		"bucket.yaml:1: no tiene «que_es»",
	} {
		if !strings.Contains(todo, quiero) {
			t.Errorf("falta %q en:\n%s", quiero, todo)
		}
	}
}

func TestValidarElEsquema(t *testing.T) {
	n := nubeConServicios()
	leer := func(texto string) []Aviso {
		t.Helper()
		r, err := LeerReceta([]byte(texto))
		if err != nil {
			t.Fatal(err)
		}
		n.Recetas = map[string]Entrada[Receta]{"r": {Nombre: "r", Ruta: "r.yaml", Valor: r}}
		return n.ValidarReceta("r", OpcionesValidar{})
	}
	paso := "pasos:\n  - id: vpc\n    orden: aws ec2 create-vpc\n    deshace: \"no\"\n"
	base := "receta: r\ntitulo: r\nservicios: [vpc]\n"
	if as := leer(base + "esquema: |2\n   internet ── igw\n" + paso); len(as) != 0 {
		t.Errorf("con esquema: %v", as)
	}
	// Una receta que monta algo y no lo dibuja: aviso.
	as := leer(base + paso)
	if len(as) != 1 || as[0].Nivel != NivelAviso || !strings.Contains(as[0].Texto, "no tiene «esquema»") {
		t.Errorf("sin esquema: %v", as)
	}
	// Una que solo calcula no tiene nada que dibujar.
	if as := leer(base); len(as) != 0 {
		t.Errorf("sin pasos: %v", as)
	}
	// Más ancho que la ficha: aviso; más de 72 columnas: error.
	as = leer(base + "esquema: |\n  " + strings.Repeat("─", 50) + "\n" + paso)
	if len(as) != 1 || as[0].Nivel != NivelAviso || !strings.Contains(as[0].Texto, "50 columnas") {
		t.Errorf("esquema ancho: %v", as)
	}
	as = leer(base + "esquema: |\n  " + strings.Repeat("─", 73) + "\n" + paso)
	if len(as) != 1 || as[0].Nivel != NivelError {
		t.Errorf("esquema demasiado ancho: %v", as)
	}
}
