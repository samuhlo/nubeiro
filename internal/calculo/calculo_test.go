package calculo

import (
	"math"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

const tarifaS3 = `tarifa: s3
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
  almacenamiento.standard-ia: { unidad: GB-mes, precio: 0.0125 }
  entrada: { unidad: GB, precio: 0 }
  salida:
    unidad: GB
    de_la_cuenta: sí
    tramos:
      - { gb: 100,   precio: 0 }
      - { gb: 10240, precio: 0.09 }
      - { gb: 40960, precio: 0.085 }
  recuperacion.standard:    { unidad: GB, precio: 0 }
  recuperacion.standard-ia: { unidad: GB, precio: 0.01 }
`

func tarifa(t *testing.T) archivo.Tarifa {
	t.Helper()
	tf, err := archivo.LeerTarifa([]byte(tarifaS3))
	if err != nil {
		t.Fatal(err)
	}
	return tf
}

// lineas son las del ejercicio de MP5162 para un escenario.
func lineas(esc string, recuperacion bool) []Linea {
	ls := []Linea{
		{Grupo: "bucket 1", Region: "us-east-1", Concepto: "almacenamiento." + esc, GB: 500, Cantidad: "500 GB"},
		{Grupo: "bucket 1", Region: "us-east-1", Concepto: "entrada", GB: 50, Cantidad: "50 GB"},
		{Grupo: "bucket 1", Region: "us-east-1", Concepto: "salida", GB: 100, Cantidad: "100 GB"},
	}
	if recuperacion {
		ls = append(ls, Linea{Grupo: "bucket 1", Region: "us-east-1", Concepto: "recuperacion." + esc, GB: 100, Cantidad: "100 GB"})
	}
	ls = append(ls,
		Linea{Grupo: "bucket 2", Region: "us-west-2", Concepto: "almacenamiento." + esc, GB: 5 * 1024, Cantidad: "5 TB"},
		Linea{Grupo: "bucket 2", Region: "us-west-2", Concepto: "entrada", GB: 3 * 1024, Cantidad: "3 TB"},
		Linea{Grupo: "bucket 2", Region: "us-west-2", Concepto: "salida", GB: 10 * 1024, Cantidad: "10 TB"},
	)
	if recuperacion {
		ls = append(ls, Linea{Grupo: "bucket 2", Region: "us-west-2", Concepto: "recuperacion." + esc, GB: 10 * 1024, Cantidad: "10 TB"})
	}
	return ls
}

func calcular(t *testing.T, recuperacion, porGrupo bool) Resultado {
	t.Helper()
	porEsc := map[string][]Linea{}
	for _, e := range []string{"standard", "standard-ia"} {
		porEsc[e] = lineas(e, recuperacion)
	}
	r, err := Calcular(tarifa(t), []string{"standard", "standard-ia"}, porEsc, porGrupo)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func total(t *testing.T, r Resultado, grupo, esc string, want float64) {
	t.Helper()
	got, ok := r.Total(grupo, esc)
	if !ok || math.Abs(got-want) > 0.001 {
		t.Errorf("total %s · %s = %.2f (%v), quiero %.2f", grupo, esc, got, ok, want)
	}
}

func TestLasCifrasDelEjercicio(t *testing.T) {
	r := calcular(t, false, false)
	total(t, r, "bucket 1", "standard", 11.50)
	total(t, r, "bucket 1", "standard-ia", 6.25)
	total(t, r, "bucket 2", "standard", 1039.36)
	total(t, r, "bucket 2", "standard-ia", 985.60)
}

func TestConRecuperacion(t *testing.T) {
	r := calcular(t, true, false)
	total(t, r, "bucket 1", "standard-ia", 7.25)
	total(t, r, "bucket 2", "standard-ia", 1088.00)
	total(t, r, "bucket 1", "standard", 11.50)
}

func TestConFranquiciaPropia(t *testing.T) {
	r := calcular(t, false, true)
	total(t, r, "bucket 1", "standard", 11.50)
	total(t, r, "bucket 2", "standard", 1030.36)
	total(t, r, "bucket 2", "standard-ia", 976.60)
}

func TestLaTablaPorGrupoYConcepto(t *testing.T) {
	r := calcular(t, false, false)
	if len(r.Grupos) != 2 || r.Grupos[0].Nombre != "bucket 1" || r.Grupos[1].Region != "us-west-2" {
		t.Fatalf("grupos = %+v", r.Grupos)
	}
	g := r.Grupos[1]
	var conceptos []string
	for _, f := range g.Filas {
		conceptos = append(conceptos, f.Concepto)
	}
	if strings.Join(conceptos, ",") != "almacenamiento,entrada,salida" {
		t.Errorf("filas = %v", conceptos)
	}
	alm := g.Filas[0]
	if alm.GB != 5120 || alm.Cantidad != "5 TB" {
		t.Errorf("almacenamiento = %+v", alm)
	}
	c := alm.Celdas["standard"]
	if math.Abs(c.Coste-117.76) > 0.001 || strings.Join(c.Cuentas, " · ") != "5 TB = 5.120 GB · 5.120 × 0,023 = 117,76" {
		t.Errorf("celda = %+v", c)
	}
	sal := g.Filas[2].Celdas["standard"]
	if strings.Join(sal.Cuentas, " · ") != "10 TB = 10.240 GB · 10.240 × 0,09 = 921,60" {
		t.Errorf("cuentas de la salida = %q", sal.Cuentas)
	}
	sal1 := r.Grupos[0].Filas[2].Celdas["standard"]
	if strings.Join(sal1.Cuentas, " · ") != "100 × 0 = 0,00 (franquicia de la cuenta)" {
		t.Errorf("cuentas de la salida 1 = %q", sal1.Cuentas)
	}
	if len(r.Notas) != 1 || r.Notas[0] != "los 100 gb gratis de salida son de la cuenta: se gastaron en bucket 1" {
		t.Errorf("notas = %q", r.Notas)
	}
}

func TestUnaCantidadQueSeSaleDeLosTramosNoSeInventa(t *testing.T) {
	_, err := Calcular(tarifa(t), []string{"standard"}, map[string][]Linea{
		"standard": {{Grupo: "b", Region: "us-east-1", Concepto: "almacenamiento.standard", GB: 60000}},
	}, false)
	if err == nil || err.Error() != "almacenamiento.standard: 60.000 GB se salen de los tramos de la tarifa (llegan a 51.200 GB); nubeiro no inventa el precio" {
		t.Errorf("err = %v", err)
	}
}

func TestUnaRegionQueNoEstaEnLaTarifa(t *testing.T) {
	_, err := Calcular(tarifa(t), []string{"standard"}, map[string][]Linea{
		"standard": {{Grupo: "b", Region: "eu-west-1", Concepto: "entrada", GB: 1}},
	}, false)
	if err == nil || err.Error() != "la tarifa «s3» no tiene precios de eu-west-1 (tiene us-east-1, us-west-2)" {
		t.Errorf("err = %v", err)
	}
}

func TestUnConceptoQueNoEsta(t *testing.T) {
	_, err := Calcular(tarifa(t), []string{"glacier"}, map[string][]Linea{
		"glacier": {{Grupo: "b", Region: "us-east-1", Concepto: "almacenamiento.glacier", GB: 1}},
	}, false)
	if err == nil || err.Error() != "la tarifa «s3» no tiene el concepto «almacenamiento.glacier»" {
		t.Errorf("err = %v", err)
	}
}

func TestDinero(t *testing.T) {
	casos := map[float64]string{11.5: "11,50 $", 1039.36: "1.039,36 $", 0: "0,00 $", 1234567.891: "1.234.567,89 $"}
	for v, want := range casos {
		if got := Dinero(v, "USD"); got != want {
			t.Errorf("Dinero(%v) = %q, quiero %q", v, got, want)
		}
	}
}

func TestTablaComoEnTerminalMd(t *testing.T) {
	r := calcular(t, false, false)
	got := strings.Join(Tabla(r, false), "\n")
	want := `                                     standard     standard-ia
bucket 1 · us-east-1
  almacenamiento     500 GB           11,50 $          6,25 $
  entrada             50 GB            0,00 $          0,00 $
  salida             100 GB            0,00 $          0,00 $
  total                               11,50 $          6,25 $
bucket 2 · us-west-2
  almacenamiento       5 TB          117,76 $         64,00 $
  entrada              3 TB            0,00 $          0,00 $
  salida              10 TB          921,60 $        921,60 $
  total                            1.039,36 $        985,60 $`
	if got != want {
		t.Errorf("tabla:\n%s\nquiero:\n%s", got, want)
	}
	conCuentas := strings.Join(Tabla(r, true), "\n")
	if !strings.Contains(conCuentas, "  almacenamiento       5 TB          117,76 $         64,00 $\n      standard: 5 TB = 5.120 GB · 5.120 × 0,023 = 117,76\n      standard-ia: 5 TB = 5.120 GB · 5.120 × 0,0125 = 64,00") {
		t.Errorf("con cuentas:\n%s", conCuentas)
	}
}

func TestMarkdown(t *testing.T) {
	r := calcular(t, false, false)
	md := Markdown(r, "coste de s3")
	for _, trozo := range []string{
		"# coste de s3\n",
		"Tarifa «s3» del 2026-12-04, en USD. Las columnas son alternativas: no se suman.",
		"## bucket 1 · us-east-1\n\n| concepto | cantidad | standard | standard-ia |\n|---|---:|---:|---:|\n| almacenamiento | 500 GB | 11,50 $ | 6,25 $ |",
		"| **total** | | **1.039,36 $** | **985,60 $** |",
		"- los 100 gb gratis de salida son de la cuenta: se gastaron en bucket 1",
	} {
		if !strings.Contains(md, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, md)
		}
	}
}
