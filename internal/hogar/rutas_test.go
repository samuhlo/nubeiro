package hogar

import "testing"

func entorno(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestRutasPorDefectoBajoElHome(t *testing.T) {
	r := RutasDe(entorno(map[string]string{"HOME": "/home/samu"}))
	if r.Config != "/home/samu/.config/nubeiro" {
		t.Errorf("config = %q", r.Config)
	}
	if r.Estado != "/home/samu/.local/state/nubeiro" {
		t.Errorf("estado = %q", r.Estado)
	}
	if r.Ejecuciones != "/home/samu/.local/state/nubeiro/ejecuciones" {
		t.Errorf("ejecuciones = %q", r.Ejecuciones)
	}
}

func TestRutasRespetanXDG(t *testing.T) {
	r := RutasDe(entorno(map[string]string{
		"HOME":            "/home/samu",
		"XDG_CONFIG_HOME": "/x/conf",
		"XDG_STATE_HOME":  "/x/state",
	}))
	if r.Config != "/x/conf/nubeiro" || r.Estado != "/x/state/nubeiro" {
		t.Errorf("rutas = %+v", r)
	}
}

func TestRutasIgnoranXDGRelativo(t *testing.T) {
	// La especificación XDG manda ignorar rutas relativas.
	r := RutasDe(entorno(map[string]string{"HOME": "/home/samu", "XDG_CONFIG_HOME": "rel"}))
	if r.Config != "/home/samu/.config/nubeiro" {
		t.Errorf("config = %q", r.Config)
	}
}

func TestRutasDelPrograma(t *testing.T) {
	r := RutasDe(entorno(map[string]string{"HOME": "/home/samu"}))
	if r.Programa != "/home/samu/.local/share/nubeiro" || r.Enlaces != "/home/samu/.local/bin" {
		t.Errorf("rutas = %+v", r)
	}
	r = RutasDe(entorno(map[string]string{"HOME": "/home/samu", "XDG_DATA_HOME": "/x/data"}))
	if r.Programa != "/x/data/nubeiro" || r.Enlaces != "/home/samu/.local/bin" {
		t.Errorf("rutas = %+v", r)
	}
}
