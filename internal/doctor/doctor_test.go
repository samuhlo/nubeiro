package doctor

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nubeiro/internal/archivo"
	"nubeiro/internal/hogar"
	"nubeiro/internal/orden"
)

var aws = archivo.Proveedor{
	Proveedor:     "aws",
	Programa:      "aws",
	VersionMinima: "2.15",
	Version:       archivo.VersionOrden{Orden: "aws --version", Patron: `aws-cli/([0-9.]+)`},
}

// entornoSano monta un sistema en el que todo está bien: aws al día, reloj
// sincronizado, configuración creada y estado todavía sin crear.
func entornoSano(t *testing.T) (Entorno, *orden.Doble) {
	t.Helper()
	home := t.TempDir()
	rutas := hogar.RutasDe(func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	})
	if err := os.MkdirAll(rutas.Config, 0o755); err != nil {
		t.Fatal(err)
	}
	d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
		"aws --version": {Salida: []byte("aws-cli/2.37.9 Python/3.14.8 Linux/7.2.15 source/x86_64\n")},
		relojOrden:      {Salida: []byte("yes\n")},
	}}
	return Entorno{
		Lanzador:    d,
		Proveedores: []archivo.Proveedor{aws},
		Rutas:       rutas,
		Home:        home,
		Ahora:       time.Date(2026, 12, 4, 17, 52, 0, 0, time.Local),
	}, d
}

func fila(t *testing.T, filas []Fila, clave string) Fila {
	t.Helper()
	for _, f := range filas {
		if f.Clave == clave {
			return f
		}
	}
	t.Fatalf("no hay fila %q en %+v", clave, filas)
	return Fila{}
}

func TestTodoBien(t *testing.T) {
	e, _ := entornoSano(t)
	filas := Comprobar(context.Background(), e)

	want := []Fila{
		{Estado: Bien, Clave: "aws", Valor: "2.37.9 · mínima 2.15", Origen: "aws --version"},
		{Estado: Bien, Clave: "reloj", Valor: "sincronizado · 17:52", Origen: "timedatectl"},
		{Estado: Bien, Clave: "configuración", Valor: "~/.config/nubeiro", Origen: "hogar"},
		{Estado: Bien, Clave: "estado", Valor: "~/.local/state/nubeiro · se crea al usarla", Origen: "hogar"},
	}
	if len(filas) != len(want) {
		t.Fatalf("filas = %+v", filas)
	}
	for i := range want {
		if filas[i] != want[i] {
			t.Errorf("fila %d = %+v, quiero %+v", i, filas[i], want[i])
		}
	}
	if HayFallos(filas) {
		t.Error("no debería haber fallos")
	}
}

func TestVersionAntigua(t *testing.T) {
	e, d := entornoSano(t)
	d.Respuestas["aws --version"] = orden.Respuesta{Salida: []byte("aws-cli/2.9.20 Python/3.9\n")}
	f := fila(t, Comprobar(context.Background(), e), "aws")
	if f.Estado != Mal || f.Codigo != "VERSION_ANTIGUA" || f.Razon != "2.9.20 es anterior a 2.15" {
		t.Errorf("fila = %+v", f)
	}
}

func TestProgramaNoInstalado(t *testing.T) {
	e, d := entornoSano(t)
	delete(d.Respuestas, "aws --version")
	filas := Comprobar(context.Background(), e)
	f := fila(t, filas, "aws")
	if f.Estado != Mal || f.Codigo != "PROGRAMA_NO_ENCONTRADO" || f.Razon != "aws no está instalado o no está en PATH" {
		t.Errorf("fila = %+v", f)
	}
	if !HayFallos(filas) {
		t.Error("debería haber fallos")
	}
}

func TestVersionIlegible(t *testing.T) {
	e, d := entornoSano(t)
	d.Respuestas["aws --version"] = orden.Respuesta{Salida: []byte("algo raro\n")}
	f := fila(t, Comprobar(context.Background(), e), "aws")
	if f.Estado != Desconocido || f.Valor != "versión desconocida" {
		t.Errorf("fila = %+v", f)
	}
}

func TestRelojSinSincronizar(t *testing.T) {
	e, d := entornoSano(t)
	d.Respuestas[relojOrden] = orden.Respuesta{Salida: []byte("no\n")}
	f := fila(t, Comprobar(context.Background(), e), "reloj")
	if f.Estado != Mal || f.Codigo != "RELOJ_SIN_SINCRONIZAR" {
		t.Errorf("fila = %+v", f)
	}
}

func TestRelojDesconocidoSinTimedatectl(t *testing.T) {
	e, d := entornoSano(t)
	delete(d.Respuestas, relojOrden)
	f := fila(t, Comprobar(context.Background(), e), "reloj")
	if f.Estado != Desconocido || f.Valor != "desconocido · 17:52" {
		t.Errorf("fila = %+v", f)
	}
}

func TestCarpetaQueEsUnFichero(t *testing.T) {
	e, _ := entornoSano(t)
	if err := os.MkdirAll(filepath.Dir(e.Rutas.Estado), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.Rutas.Estado, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	f := fila(t, Comprobar(context.Background(), e), "estado")
	if f.Estado != Mal || f.Codigo != "CARPETA_NO_VALE" {
		t.Errorf("fila = %+v", f)
	}
}
