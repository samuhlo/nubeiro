package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const tarifaPropia = `# de prueba
tarifa: prueba
titulo: precios de prueba
moneda: USD
fecha: 2026-01-01
fuente: a mano
regiones: [us-east-1]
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
  guardar:
    unidad: GB-mes
    precio: 0.025
    pide: { servicio: AmazonS3, filtros: ["Type=TERM_MATCH,Field=regionCode,Value={region}", "Type=TERM_MATCH,Field=volumeType,Value=Standard"] }
  entrada: { unidad: GB, precio: 0 }
`

func conTarifa(t *testing.T, p *prueba) {
	t.Helper()
	conPerfiles(p)
	escribirPropia(t, p, "aws/tarifas/prueba.yaml", tarifaPropia)
	prod, _ := json.Marshal(map[string]any{"terms": map[string]any{"OnDemand": map[string]any{"X": map[string]any{"priceDimensions": map[string]any{
		"a": map[string]any{"beginRange": "0", "endRange": "51200", "pricePerUnit": map[string]any{"USD": "0.0230000000"}},
		"b": map[string]any{"beginRange": "51200", "endRange": "Inf", "pricePerUnit": map[string]any{"USD": "0.0220000000"}},
	}}}}})
	salida, _ := json.Marshal(map[string]any{"PriceList": []string{string(prod)}})
	p.responde("aws pricing get-products --service-code AmazonS3 --filters Type=TERM_MATCH,Field=regionCode,Value=us-east-1 Type=TERM_MATCH,Field=volumeType,Value=Standard"+awsAcademy, string(salida))
}

func TestActualizarTarifaEnsenaQueCambiaYPregunta(t *testing.T) {
	p := nuevaPrueba(t)
	conTarifa(t, p)
	p.ent = strings.NewReader("no\n")
	if codigo := p.correr("tarifa", "actualizar", "prueba", "--ordenes"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	for _, trozo := range []string{
		"nubeiro · tarifa prueba · precios de prueba · precios del 2026-01-01\n",
		"[--]   entrada   no se pide a la nube · 0\n",
		"[!!]   guardar   antes · 0,025\n",
		"ahora · 51.200 GB a 0,023 · el resto a 0,022\n",
		"$ aws pricing get-products --service-code AmazonS3 --filters Type=TERM_MATCH,Field=regionCode,Value=us-east-1 Type=TERM_MATCH,Field=volumeType,Value=Standard --profile academy",
		"escribe sí para guardarlo: no se guarda nada\n",
	} {
		if !strings.Contains(p.sal.String(), trozo) {
			t.Errorf("falta %q en:\n%s", trozo, p.sal)
		}
	}
	if !strings.Contains(p.leer(t, "aws/tarifas/prueba.yaml"), "fecha: 2026-01-01") {
		t.Error("sin confirmar no se escribe")
	}
}

func TestActualizarTarifaEscribeLaPropia(t *testing.T) {
	p := nuevaPrueba(t)
	conTarifa(t, p)
	p.ent = strings.NewReader("sí\n")
	if codigo := p.correr("tarifa", "actualizar", "prueba"); codigo != 0 {
		t.Fatalf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	texto := p.leer(t, "aws/tarifas/prueba.yaml")
	for _, trozo := range []string{"# de prueba", "fecha: 2026-12-04", "fuente: aws pricing get-products", "{gb: 51200, precio: 0.023}", "{precio: 0.022}", "entrada: {unidad: GB, precio: 0}"} {
		if !strings.Contains(texto, trozo) {
			t.Errorf("falta %q en:\n%s", trozo, texto)
		}
	}
	// Lo escrito se vuelve a cargar y vale para calcular.
	if codigo := p.correr("receta", "comprobar"); codigo != 0 || !strings.Contains(p.sal.String(), "sin errores") {
		t.Errorf("la tarifa escrita no pasa comprobar: %d\n%s%s", codigo, p.sal, p.err)
	}
}

func TestActualizarTarifaDeSerieEscribeUnaCopiaPropia(t *testing.T) {
	p := nuevaPrueba(t)
	conPerfiles(p)
	// MOTIVO -> Sin respuestas grabadas, cada orden falla: no se guarda nada y
	// el archivo de serie no se toca.
	if codigo := p.correr("tarifa", "actualizar", "s3", "--si"); codigo != 1 {
		t.Errorf("código %d\n%s%s", codigo, p.sal, p.err)
	}
	if _, err := os.Stat(filepath.Join(p.rutas.Config, "aws/tarifas/s3.yaml")); !os.IsNotExist(err) {
		t.Errorf("no tiene que escribir nada: %v", err)
	}
	if !strings.Contains(p.sal.String(), "no se pudo preguntar ningún precio") {
		t.Errorf("salida:\n%s", p.sal)
	}
}
