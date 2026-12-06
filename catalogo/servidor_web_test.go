package catalogo

import (
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/guion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// planDe da el plan de una receta de serie con una variante y unos cambios.
func planDe(t *testing.T, receta, variante string, cambios map[string]string) (*archivo.Nube, *valores.Formulario, []ejecucion.PasoPlan) {
	t.Helper()
	nube := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"]
	home := t.TempDir()
	h, err := hogar.Abrir(hogar.RutasDe(func(k string) string {
		if k == "HOME" {
			return home
		}
		return ""
	}), hogar.Plantillas{Perfil: PlantillaPerfil, Preferencias: PlantillaPreferencias}, "samuh")
	if err != nil {
		t.Fatal(err)
	}
	entrada := nube.Recetas[receta]
	f, err := valores.Nuevo(&entrada.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		t.Fatal(err)
	}
	if variante != "" {
		if err := f.ElegirVariante(variante); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range cambios {
		if err := f.Cambiar(k, v); err != nil {
			t.Fatal(err)
		}
	}
	m := &ejecucion.Motor{Nube: nube, Lanzador: &orden.Doble{}, Dir: t.TempDir(), Contexto: ejecucion.Contexto{Region: "us-east-1"}}
	plan, err := m.Plan(receta, f)
	if err != nil {
		t.Fatal(err)
	}
	return nube, f, plan
}

// laOrden busca, entre los pasos que se hacen, la orden que contiene todos
// los trozos; da también el número de su paso.
func laOrden(t *testing.T, plan []ejecucion.PasoPlan, trozos ...string) (string, int) {
	t.Helper()
	for _, p := range plan {
		if !p.Hace {
			continue
		}
	siguiente:
		for _, o := range p.Ordenes {
			for _, trozo := range trozos {
				if !strings.Contains(o, trozo) {
					continue siguiente
				}
			}
			return o, p.Numero
		}
	}
	t.Fatalf("ningún paso lanza una orden con %q", trozos)
	return "", 0
}

func hayOrden(plan []ejecucion.PasoPlan, trozos ...string) bool {
	for _, p := range plan {
		if !p.Hace {
			continue
		}
	siguiente:
		for _, o := range p.Ordenes {
			for _, trozo := range trozos {
				if !strings.Contains(o, trozo) {
					continue siguiente
				}
			}
			return true
		}
	}
	return false
}

// GUARD -> El enunciado de A1 (MP5161 UD2): «En ec2-web ampliar disco_aux de
// 8 a 12 GiB y cambiar a un tipo con más vCPU y RAM». La variante lo hacía en
// ec2-base y antes de la AMI.
func TestA1AmpliaYCambiaElTipoEnLaCopia(t *testing.T) {
	_, _, plan := planDe(t, "servidor-web", "a1", nil)
	_, copia := laOrden(t, plan, "run-instances", "--image-id '<imagen_id>'")
	_, ampliar := laOrden(t, plan, "modify-volume", "--volume-id '<copia_disco2_id>'", "--size 12")
	_, tipo := laOrden(t, plan, "modify-instance-attribute", "--instance-id '<copia_id>'", "--instance-type Value=t2.medium")
	if ampliar < copia || tipo < copia {
		t.Errorf("la copia se lanza en el paso %d, y se amplía en el %d y cambia de tipo en el %d", copia, ampliar, tipo)
	}
	for _, sobreLaBase := range [][]string{
		{"modify-volume", "'<disco2_id>'"},
		{"--instance-type Value=", "'<base_id>'"},
		{"stop-instances", "'<base_id>'"},
	} {
		if hayOrden(plan, sobreLaBase...) {
			t.Errorf("no se toca la base: hay una orden con %q", sobreLaBase)
		}
	}
	// Tras parar y arrancar la copia, su ip pública es otra.
	laOrden(t, plan, "describe-instances", "--instance-ids '<copia_id>'")
	// Ampliar el volumen no agranda lo de dentro: con el perfil de instancia
	// se hace por ssm, y al final la copia se enseña por dentro.
	_, crecer := laOrden(t, plan, "ssm send-command", "--instance-ids '<copia_id>'", "disco-crecer.json")
	_, dentro := laOrden(t, plan, "ssm send-command", "--instance-ids '<copia_id>'", "maquina-por-dentro.json")
	if crecer < tipo || dentro < crecer {
		t.Errorf("cambia de tipo en el %d, agranda por dentro en el %d y se mira por dentro en el %d", tipo, crecer, dentro)
	}
	_, _, sinPerfil := planDe(t, "servidor-web", "a1", map[string]string{"perfil_lab": "no"})
	if hayOrden(sinPerfil, "ssm send-command") {
		t.Error("sin perfil de instancia no hay ssm: lo de dentro queda a mano")
	}
}

// Sin pedirlo, ampliar y cambiar el tipo siguen cayendo en la máquina, antes
// de la AMI (así va la práctica 02).
func TestServidorWebAmpliaYCambiaLaMaquinaSiNoSeDiceOtraCosa(t *testing.T) {
	_, _, plan := planDe(t, "servidor-web", "a1", map[string]string{"cambios_en_copia": "no"})
	_, ami := laOrden(t, plan, "create-image")
	_, ampliar := laOrden(t, plan, "modify-volume", "--volume-id '<disco2_id>'", "--size 12")
	_, tipo := laOrden(t, plan, "--instance-id '<base_id>'", "--instance-type Value=t2.medium")
	if ampliar > ami || tipo > ami {
		t.Errorf("la ami se crea en el paso %d, y se amplía en el %d y cambia de tipo en el %d", ami, ampliar, tipo)
	}
	if hayOrden(plan, "modify-volume", "copia_disco2_id") {
		t.Error("no se toca la copia")
	}

	_, _, plan = planDe(t, "servidor-web", "practica-02", nil)
	laOrden(t, plan, "modify-volume", "--volume-id '<raiz_id>'", "--size 10")
	if hayOrden(plan, "copia_raiz_id") {
		t.Error("la práctica 02 amplía la raíz de la máquina, no la de la copia")
	}
}

// GUARD -> La memoria de A1: disco_aux con ext4 en /mnt/disco_aux.
func TestA1MontaElDiscoDondeLoHizoLaPractica(t *testing.T) {
	nube, f, _ := planDe(t, "servidor-web", "a1", nil)
	g, err := guion.Escribir(nube, nube.Recetas["servidor-web"], f, guion.Opciones{Perfil: "academy", Region: "us-east-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, trozo := range []string{"DISCO2_PUNTO='/mnt/disco_aux'", "DISCO2_FS='ext4'", `DISCO_PUNTO="${DISCO2_PUNTO}"`, "mkfs.${DISCO_FS}", "${DISCO_PUNTO} ${DISCO_FS} defaults,nofail"} {
		if !strings.Contains(g, trozo) {
			t.Errorf("falta %q en el guion", trozo)
		}
	}
	// Sin decir nada, como hasta ahora: xfs en /datos.
	nube, f, _ = planDe(t, "servidor-web", "", map[string]string{"segundo_disco": "sí"})
	g, _ = guion.Escribir(nube, nube.Recetas["servidor-web"], f, guion.Opciones{Perfil: "academy", Region: "us-east-1"})
	for _, trozo := range []string{"DISCO2_PUNTO='/datos'", "DISCO2_FS='xfs'"} {
		if !strings.Contains(g, trozo) {
			t.Errorf("falta %q en el guion", trozo)
		}
	}
}
