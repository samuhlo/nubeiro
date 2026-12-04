package catalogo

import (
	"context"
	"errors"
	"testing"

	"nubeiro/internal/archivo"
	"nubeiro/internal/hogar"
	"nubeiro/internal/orden"
)

func TestElCatalogoTraeProveedoresValidos(t *testing.T) {
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS})
	if len(cat.Nubes) == 0 {
		t.Fatal("el catálogo no trae ningún proveedor")
	}
	for _, nombre := range cat.Nombres() {
		p := cat.Nubes[nombre].Proveedor
		if p.Programa == "" || p.Version.Orden == "" || p.Version.Patron == "" || p.Etiquetas.Opcion == "" || p.MiIP == "" {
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

// Textos de error copiados de AWS CLI 2.37.9.
func TestLosErroresDeAwsSeLeen(t *testing.T) {
	aws := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS}).Nubes["aws"].Proveedor
	casos := []struct {
		stderr, codigo, operacion string
		caducada                  bool
	}{
		{"\naws: [ERROR]: An error occurred (InvalidClientTokenId) when calling the GetCallerIdentity operation: The security token included in the request is invalid.\n", "InvalidClientTokenId", "GetCallerIdentity", false},
		{"\naws: [ERROR]: An error occurred (NoCredentials): Unable to locate credentials. You can configure credentials by running \"aws login\".\n", "NoCredentials", "", false},
		{"\naws: [ERROR]: Waiter VpcAvailable failed: An error occurred (RequestExpired): Request has expired.\n", "RequestExpired", "", true},
		{"\naws: [ERROR]: The config profile (no-existe) could not be found\n", "PerfilNoExiste", "", false},
		{"\nError when retrieving token from sso: Token has expired and refresh failed\n", "SesionSSOCaducada", "", true},
	}
	for _, c := range casos {
		d := &orden.Doble{Respuestas: map[string]orden.Respuesta{
			"aws sts get-caller-identity --profile p --region us-east-1 --output json --no-cli-pager": {Codigo: 254, Error: []byte(c.stderr)},
		}}
		e := &orden.Ejecutor{Lanzador: d, Proveedor: aws, Perfil: "p", Region: "us-east-1"}
		_, err := e.Lanzar(context.Background(), orden.Orden{Linea: "aws sts get-caller-identity"})
		var f *orden.Fallo
		if !errors.As(err, &f) {
			t.Fatalf("%q: esperaba *Fallo, es %v (pedidas %q)", c.stderr, err, d.Pedidas)
		}
		if f.Codigo != c.codigo || f.Operacion != c.operacion || f.Caducada != c.caducada {
			t.Errorf("%q: fallo = %+v", c.stderr, f)
		}
		if f.Claro == f.Mensaje {
			t.Errorf("%q: %s no tiene texto claro", c.stderr, f.Codigo)
		}
	}
}

// GUARD -> Cada archivo del catálogo pasa «receta comprobar» sin errores ni
// avisos, con los patrones de la plantilla de perfil.
func TestTodoElCatalogoPasaComprobar(t *testing.T) {
	h, err := hogar.Abrir(hogar.RutasDe(func(k string) string {
		if k == "HOME" {
			return t.TempDir()
		}
		return ""
	}), hogar.Plantillas{Perfil: PlantillaPerfil, Preferencias: PlantillaPreferencias}, "samuh")
	if err != nil {
		t.Fatal(err)
	}
	var op archivo.OpcionesValidar
	for p := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, p)
	}
	cat := archivo.Cargar(archivo.Fuente{Nombre: "serie", FS: FS, Raiz: "catalogo"})
	for _, nombre := range cat.Nombres() {
		for _, a := range cat.Nubes[nombre].ValidarTodo(op) {
			t.Errorf("%s", a)
		}
	}
}
