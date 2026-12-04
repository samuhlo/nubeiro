package catalogo

import (
	"testing"

	"nubeiro/internal/archivo"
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
