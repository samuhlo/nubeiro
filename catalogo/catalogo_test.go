package catalogo

import (
	"testing"

	"nubeiro/internal/archivo"
	"nubeiro/internal/hogar"
)

func TestElCatalogoTraeProveedoresValidos(t *testing.T) {
	provs, err := archivo.LeerProveedores(FS)
	if err != nil {
		t.Fatalf("el catálogo no se lee: %v", err)
	}
	if len(provs) == 0 {
		t.Fatal("el catálogo no trae ningún proveedor")
	}
	for _, p := range provs {
		if p.Programa == "" || p.Version.Orden == "" || p.Version.Patron == "" {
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
