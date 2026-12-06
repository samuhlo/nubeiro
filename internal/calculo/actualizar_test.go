package calculo

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

const tarifaQuePide = `tarifa: s3
titulo: precios de s3
moneda: USD
fecha: 2026-12-04
fuente: a mano
regiones: [us-east-1, us-west-2]
actualiza:
  orden: aws pricing get-products --service-code {servicio} --filters
  region: us-east-1
  fuente: aws pricing get-products
  productos: PriceList
  tramos: "values(terms.OnDemand)[].values(priceDimensions)[]"
  desde: beginRange
  hasta: endRange
  precio: pricePerUnit.USD
conceptos:
  almacenamiento.standard:
    unidad: GB-mes
    tramos: [{ gb: 51200, precio: 0.023 }]
    pide: { servicio: AmazonS3, filtros: ["Type=TERM_MATCH,Field=regionCode,Value={region}", "Type=TERM_MATCH,Field=volumeType,Value=Standard"] }
  salida:
    unidad: GB
    de_la_cuenta: sí
    tramos:
      - { gb: 100, precio: 0 }
      - { gb: 10240, precio: 0.09 }
    pide:
      servicio: AWSDataTransfer
      filtros: ["Type=TERM_MATCH,Field=fromRegionCode,Value={region}", "Type=TERM_MATCH,Field=transferType,Value=AWS Outbound"]
      antes: [{ gb: 100, precio: 0 }]
  entrada: { unidad: GB, precio: 0 }
`

// producto es un producto como lo da la API de precios: un texto con JSON.
func producto(t *testing.T, dims ...[3]string) string {
	t.Helper()
	pd := map[string]any{}
	for i, d := range dims {
		pd["SKU.TERM."+string(rune('A'+i))] = map[string]any{"beginRange": d[0], "endRange": d[1], "unit": "GB-Mo", "pricePerUnit": map[string]any{"USD": d[2]}}
	}
	b, err := json.Marshal(map[string]any{"product": map[string]any{"sku": "SKU"}, "terms": map[string]any{"OnDemand": map[string]any{"SKU.TERM": map[string]any{"priceDimensions": pd}}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func respuesta(t *testing.T, productos ...string) orden.Respuesta {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"FormatVersion": "aws_v1", "PriceList": productos})
	return orden.Respuesta{Salida: b}
}

const (
	pideStandard = "aws pricing get-products --service-code AmazonS3 --filters Type=TERM_MATCH,Field=regionCode,Value=%s Type=TERM_MATCH,Field=volumeType,Value=Standard"
	pideSalida   = "aws pricing get-products --service-code AWSDataTransfer --filters Type=TERM_MATCH,Field=fromRegionCode,Value=%s Type=TERM_MATCH,Field=transferType,Value=AWS Outbound"
)

func en(f, region string) string { return strings.Replace(f, "%s", region, 1) }

func actualizar(t *testing.T, d *orden.Doble) Actualizacion {
	t.Helper()
	tf, err := archivo.LeerTarifa([]byte(tarifaQuePide))
	if err != nil {
		t.Fatal(err)
	}
	e := &orden.Ejecutor{Lanzador: d, Proveedor: archivo.Proveedor{Programa: "aws"}}
	a, err := Actualizar(context.Background(), e, tf)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func cambio(t *testing.T, a Actualizacion, concepto string) Cambio {
	t.Helper()
	for _, c := range a.Cambios {
		if c.Concepto == concepto {
			return c
		}
	}
	t.Fatalf("no hay cambio de «%s»: %+v", concepto, a.Cambios)
	return Cambio{}
}

func TestActualizarLeeLosTramosYDiceQueCambia(t *testing.T) {
	std := producto(t, [3]string{"0", "51200", "0.0230000000"}, [3]string{"51200", "512000", "0.0220000000"}, [3]string{"512000", "Inf", "0.0210000000"})
	sal := producto(t, [3]string{"0", "10240", "0.0900000000"}, [3]string{"10240", "Inf", "0.0850000000"})
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		en(pideStandard, "us-east-1"): respuesta(t, std),
		en(pideStandard, "us-west-2"): respuesta(t, std),
		en(pideSalida, "us-east-1"):   respuesta(t, sal),
		en(pideSalida, "us-west-2"):   respuesta(t, sal),
	}}
	a := actualizar(t, d)

	c := cambio(t, a, "almacenamiento.standard")
	if c.Estado != Cambia {
		t.Fatalf("standard: %+v", c)
	}
	want := []archivo.Tramo{{GB: 51200, Precio: 0.023}, {GB: 460800, Precio: 0.022}, {GB: 0, Precio: 0.021}}
	if got := a.Conceptos["almacenamiento.standard"].Tramos; !igualesTramos(got, want) {
		t.Errorf("standard: tramos %+v, quiero %+v", got, want)
	}
	if !strings.Contains(c.Antes, "51.200 GB a 0,023") || !strings.Contains(c.Despues, "el resto a 0,021") {
		t.Errorf("standard: antes «%s» · después «%s»", c.Antes, c.Despues)
	}

	// Los 100 GB gratis van delante, y lo demás del concepto se queda.
	s := a.Conceptos["salida"]
	if want := []archivo.Tramo{{GB: 100}, {GB: 10240, Precio: 0.09}, {GB: 0, Precio: 0.085}}; !igualesTramos(s.Tramos, want) {
		t.Errorf("salida: tramos %+v, quiero %+v", s.Tramos, want)
	}
	if !s.DeLaCuenta || s.Unidad != "GB" {
		t.Errorf("salida pierde lo que no se pide: %+v", s)
	}

	if c := cambio(t, a, "entrada"); c.Estado != SeQueda {
		t.Errorf("entrada no pide nada y se tiene que quedar: %+v", c)
	}
	if len(a.Ordenes) != 4 {
		t.Errorf("órdenes: %v", a.Ordenes)
	}
}

func TestUnPrecioSinTramosQuedaFijoYSiNoCambiaLoDice(t *testing.T) {
	std := producto(t, [3]string{"0", "51200", "0.023"})
	sal := producto(t, [3]string{"0", "10240", "0.09"})
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		en(pideStandard, "us-east-1"): respuesta(t, std),
		en(pideStandard, "us-west-2"): respuesta(t, std),
		en(pideSalida, "us-east-1"):   respuesta(t, sal),
		en(pideSalida, "us-west-2"):   respuesta(t, sal),
	}}
	a := actualizar(t, d)
	if c := cambio(t, a, "almacenamiento.standard"); c.Estado != Igual {
		t.Errorf("standard: %+v", c)
	}
	if c := cambio(t, a, "salida"); c.Estado != Igual {
		t.Errorf("salida: %+v", c)
	}
}

func TestDosRegionesQueNoCuestanIgualNoSeJuntan(t *testing.T) {
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		en(pideStandard, "us-east-1"): respuesta(t, producto(t, [3]string{"0", "Inf", "0.023"})),
		en(pideStandard, "us-west-2"): respuesta(t, producto(t, [3]string{"0", "Inf", "0.025"})),
		en(pideSalida, "us-east-1"):   respuesta(t),
		en(pideSalida, "us-west-2"):   respuesta(t, producto(t, [3]string{"0", "Inf", "0.09"}), producto(t, [3]string{"0", "Inf", "0.02"})),
	}}
	a := actualizar(t, d)
	c := cambio(t, a, "almacenamiento.standard")
	if c.Estado != Falla || !strings.Contains(c.Razon, "us-west-2") {
		t.Errorf("standard: %+v", c)
	}
	if _, ok := a.Conceptos["almacenamiento.standard"]; ok {
		t.Error("un concepto que falla no se puede escribir")
	}
	if c := cambio(t, a, "salida"); c.Estado != Falla || !strings.Contains(c.Razon, "ningún producto") {
		t.Errorf("salida sin productos: %+v", c)
	}
}

func TestVariosProductosPidenOtroFiltro(t *testing.T) {
	uno := producto(t, [3]string{"0", "Inf", "0.023"})
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		en(pideStandard, "us-east-1"): respuesta(t, uno, uno),
		en(pideSalida, "us-east-1"):   {Codigo: 254, Error: []byte("An error occurred (AccessDeniedException) when calling the GetProducts operation: no")},
	}}
	a := actualizar(t, d)
	if c := cambio(t, a, "almacenamiento.standard"); c.Estado != Falla || !strings.Contains(c.Razon, "2 productos") {
		t.Errorf("standard: %+v", c)
	}
	if c := cambio(t, a, "salida"); c.Estado != Falla {
		t.Errorf("salida con la orden fallando: %+v", c)
	}
}

func TestUnTramoSinLimiteCuestaTodoLoQueQueda(t *testing.T) {
	tf := tarifa(t)
	tf.Conceptos["almacenamiento.standard"] = archivo.Concepto{Unidad: "GB-mes", Tramos: []archivo.Tramo{{GB: 51200, Precio: 0.023}, {Precio: 0.022}}}
	r, err := Calcular(tf, []string{"standard"}, map[string][]Linea{"standard": {{Grupo: "b", Region: "us-east-1", Concepto: "almacenamiento.standard", GB: 102400}}}, false)
	if err != nil {
		t.Fatal(err)
	}
	total(t, r, "b", "standard", 51200*0.023+51200*0.022)
}

func igualesTramos(a, b []archivo.Tramo) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
