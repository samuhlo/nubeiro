package archivo

import (
	"strings"
	"testing"
)

const tarifaParaEscribir = `# Precios de lista de S3.
tarifa: s3
titulo: precios de s3
moneda: USD
fecha: 2026-12-04
fuente: https://aws.amazon.com/s3/pricing/
regiones: [us-east-1, us-west-2]
conceptos:
  almacenamiento.standard:
    unidad: GB-mes
    tramos: [{ gb: 51200, precio: 0.023 }]      # los primeros 50 TB
  almacenamiento.standard-ia: { unidad: GB-mes, precio: 0.0125 }
  salida:
    unidad: GB
    de_la_cuenta: sí                            # de toda la cuenta
    tramos:
      - { gb: 100,   precio: 0 }
      - { gb: 10240, precio: 0.09 }
`

func TestEscribirTarifaCambiaLosPreciosYDejaLoDemas(t *testing.T) {
	ia := 0.0124
	nuevos := map[string]Concepto{
		"almacenamiento.standard":    {Unidad: "GB-mes", Tramos: []Tramo{{GB: 51200, Precio: 0.023}, {GB: 460800, Precio: 0.022}, {Precio: 0.021}}},
		"almacenamiento.standard-ia": {Unidad: "GB-mes", Precio: &ia},
	}
	datos, err := EscribirTarifa([]byte(tarifaParaEscribir), "2026-12-06", "aws pricing get-products", nuevos)
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	for _, quiero := range []string{"# Precios de lista de S3.", "fecha: 2026-12-06", "fuente: aws pricing get-products", "# de toda la cuenta", "{gb: 460800, precio: 0.022}", "{precio: 0.021}"} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("falta «%s» en:\n%s", quiero, texto)
		}
	}
	tf, err := LeerTarifa(datos)
	if err != nil {
		t.Fatalf("lo escrito no se lee: %v\n%s", err, texto)
	}
	if got := tf.Conceptos["almacenamiento.standard"].Tramos; len(got) != 3 || got[2].GB != 0 || got[2].Precio != 0.021 {
		t.Errorf("standard: %+v", got)
	}
	if p := tf.Conceptos["almacenamiento.standard-ia"].Precio; p == nil || *p != 0.0124 {
		t.Errorf("standard-ia: %v", p)
	}
	s := tf.Conceptos["salida"]
	if len(s.Tramos) != 2 || !s.DeLaCuenta {
		t.Errorf("salida no se pidió y tiene que quedar igual: %+v", s)
	}
}

func TestEscribirTarifaPasaDeTramosAPrecio(t *testing.T) {
	p := 0.023
	datos, err := EscribirTarifa([]byte(tarifaParaEscribir), "2026-12-06", "", map[string]Concepto{"almacenamiento.standard": {Unidad: "GB-mes", Precio: &p}})
	if err != nil {
		t.Fatal(err)
	}
	tf, err := LeerTarifa(datos)
	if err != nil {
		t.Fatal(err)
	}
	c := tf.Conceptos["almacenamiento.standard"]
	if c.Precio == nil || len(c.Tramos) != 0 {
		t.Errorf("standard: %+v\n%s", c, datos)
	}
	if tf.Fuente != "https://aws.amazon.com/s3/pricing/" {
		t.Errorf("sin fuente nueva se queda la que había: %q", tf.Fuente)
	}
}

func TestEscribirTarifaDejaElPrecioEnSuSitio(t *testing.T) {
	p := 0.0125
	datos, err := EscribirTarifa([]byte("tarifa: x\nconceptos:\n  a:\n    unidad: GB\n    precio: 0.01\n    pide: { servicio: S }\n"), "2026-12-06", "", map[string]Concepto{"a": {Precio: &p}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(datos), "unidad: GB\n    precio: 0.0125\n    pide:") {
		t.Errorf("el precio no está donde estaba:\n%s", datos)
	}
}
