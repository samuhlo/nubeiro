package ejecucion

import (
	"context"
	"math"
	"testing"
	"testing/fstest"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/valores"
)

const recetaCoste = `receta: coste
titulo: coste de s3
valores:
  b1_nombre:     { titulo: bucket 1, defecto: bucket 1 }
  b1_region:     { titulo: bucket 1 · región, tipo: region, defecto: us-east-1 }
  b1_almacenado: { titulo: bucket 1 · guardado, tipo: tamaño, defecto: 500 GB }
  b1_salida:     { titulo: bucket 1 · salida, tipo: tamaño, defecto: 100 GB }
  clases:        { titulo: clases, tipo: lista, defecto: [standard, standard-ia] }
  recuperacion:  { titulo: con recuperación, tipo: si_no, defecto: no }
  propia:        { titulo: franquicia propia, tipo: si_no, defecto: no }
pasos:
  - id: coste
    titulo: coste al mes
    calcula:
      tarifa: aws/tarifas/s3
      escenarios: "{clases}"
      cuenta_por_grupo: "{propia}"
      lineas:
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: "almacenamiento.{escenario}", cantidad: "{b1_almacenado}" }
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: salida, cantidad: "{b1_salida}" }
        - { grupo: "{b1_nombre}", region: "{b1_region}", concepto: "recuperacion.{escenario}", cantidad: "{b1_salida}", cuando: recuperacion }
`

const tarifaS3 = `tarifa: s3
moneda: USD
fecha: 2026-12-04
tb_en_gb: 1024
regiones: [us-east-1, us-west-2]
conceptos:
  almacenamiento.standard: { precio: 0.023 }
  almacenamiento.standard-ia: { precio: 0.0125 }
  salida:
    de_la_cuenta: sí
    tramos: [{ gb: 100, precio: 0 }, { gb: 10240, precio: 0.09 }]
  recuperacion.standard: { precio: 0 }
  recuperacion.standard-ia: { precio: 0.01 }
`

func TestUnaRecetaQueSoloCalculaNoNecesitaNube(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: fstest.MapFS{
		"aws/proveedor.yaml":            {Data: []byte("proveedor: aws\nprograma: aws\nregiones: [us-east-1, us-west-2]\n")},
		"aws/recetas/coste/receta.yaml": {Data: []byte(recetaCoste)},
		"aws/tarifas/s3.yaml":           {Data: []byte(tarifaS3)},
	}})
	nube := cat.Nubes["aws"]
	if len(nube.Errores) > 0 {
		t.Fatal(nube.Errores)
	}
	if !SoloCalcula(nube.Recetas["coste"].Valor) {
		t.Error("la receta solo calcula")
	}
	b := nuevoBanco(t)
	b.motor.Nube = nube
	b.motor.Hay = func(string) bool { return false }
	perfil, _ := hogar.LeerPerfilDe([]byte("alumno: samuel_l\n"))
	entrada := nube.Recetas["coste"]
	f, _ := valores.Nuevo(&entrada.Valor.Cabecera, perfil, nube.Proveedor)
	f.Cambiar("recuperacion", "sí")
	f.Cambiar("b1_almacenado", "1 TB")
	ej, _ := b.motor.Nueva("coste", f)
	if err := b.motor.Ejecutar(context.Background(), ej, f); err != nil {
		t.Fatal(err)
	}
	if len(b.doble.Pedidas) != 0 {
		t.Errorf("no toca la nube: %q", b.doble.Pedidas)
	}
	r := ej.Paso("coste").Tramos[0].Calculo
	if r == nil {
		t.Fatal("sin resultado")
	}
	// 1 TB = 1024 GB × 0,0125 = 12,80 · salida 100 GB gratis · recuperación 100 × 0,01 = 1,00
	if v, ok := r.Total("bucket 1", "standard-ia"); !ok || math.Abs(v-13.80) > 0.001 {
		t.Errorf("total = %v %v", v, ok)
	}
	if v, _ := r.Total("bucket 1", "standard"); math.Abs(v-23.55) > 0.001 {
		t.Errorf("total standard = %v", v)
	}
	if r.Grupos[0].Filas[0].Cantidad != "1 TB" {
		t.Errorf("cantidad = %q", r.Grupos[0].Filas[0].Cantidad)
	}
}
