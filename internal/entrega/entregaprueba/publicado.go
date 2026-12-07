// Package entregaprueba hace de GitHub para las pruebas: sirve la lista de
// releases y sus adjuntos desde este mismo equipo.
package entregaprueba

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuhlo/nubeiro/internal/entrega"
)

// Plataforma es la de los binarios que se publican en las pruebas.
const Plataforma = "linux-amd64"

// Publicado es el servidor. El binario de una versión es el texto
// «nubeiro <versión>», que es también lo que contesta al arrancarlo.
type Publicado struct {
	URL      string
	Binarios map[string][]byte // por nombre de adjunto
	Sumas    map[string]string // suma torcida para un adjunto
	Estado   int               // si no es 0, la API contesta con este código
	Notas    map[string]string // el cuerpo de la release de una versión

	srv       *httptest.Server
	versiones []string
}

// Nuevo arranca el servidor con esas versiones publicadas.
func Nuevo(t *testing.T, versiones ...string) *Publicado {
	t.Helper()
	p := &Publicado{Binarios: map[string][]byte{}, Sumas: map[string]string{}, Notas: map[string]string{}}
	p.srv = httptest.NewServer(http.HandlerFunc(p.servir))
	t.Cleanup(p.srv.Close)
	p.URL = p.srv.URL
	for _, v := range versiones {
		p.Publicar(v)
	}
	return p
}

// Adjunto es el nombre del binario de una versión.
func Adjunto(version string) string { return "nubeiro-" + version + "-" + Plataforma }

// Publicar añade una versión con su binario y su suma.
func (p *Publicado) Publicar(version string) {
	p.versiones = append(p.versiones, version)
	p.Binarios[Adjunto(version)] = []byte("nubeiro " + version)
}

// Instalador da uno que consulta este servidor e instala bajo base.
func (p *Publicado) Instalador(base string) *entrega.Instalador {
	return &entrega.Instalador{
		Cliente:    p.srv.Client(),
		API:        p.URL,
		Repo:       "samuhlo/nubeiro",
		Plataforma: Plataforma,
		Raiz:       filepath.Join(base, ".local", "share", "nubeiro"),
		Enlaces:    filepath.Join(base, ".local", "bin"),
		Agente:     "nubeiro-pruebas",
		Arranca: func(_ context.Context, binario string) (string, error) {
			b, err := os.ReadFile(binario)
			if err != nil {
				return "", err
			}
			if !strings.HasPrefix(string(b), "nubeiro ") {
				return "", errors.New("exec format error")
			}
			return string(b) + "\n", nil
		},
	}
}

func (p *Publicado) release(version string) entrega.Release {
	nombre := Adjunto(version)
	return entrega.Release{Tag: "v" + version, Notas: p.Notas[version], Adjuntos: []entrega.Adjunto{
		{Nombre: nombre, URL: p.URL + "/d/" + nombre},
		{Nombre: nombre + ".sha256", URL: p.URL + "/d/" + nombre + ".sha256"},
	}}
}

func (p *Publicado) servir(w http.ResponseWriter, r *http.Request) {
	const api = "/repos/samuhlo/nubeiro/releases"
	switch {
	case strings.HasPrefix(r.URL.Path, api) && p.Estado != 0:
		http.Error(w, "fuera de servicio", p.Estado)
	case r.URL.Path == api:
		rs := []entrega.Release{}
		for _, v := range p.versiones {
			rs = append(rs, p.release(v))
		}
		json.NewEncoder(w).Encode(rs)
	case strings.HasPrefix(r.URL.Path, api+"/tags/v"):
		version := strings.TrimPrefix(r.URL.Path, api+"/tags/v")
		for _, v := range p.versiones {
			if v == version {
				json.NewEncoder(w).Encode(p.release(v))
				return
			}
		}
		http.NotFound(w, r)
	case strings.HasPrefix(r.URL.Path, "/d/"):
		nombre := strings.TrimPrefix(r.URL.Path, "/d/")
		if binario := strings.TrimSuffix(nombre, ".sha256"); binario != nombre {
			suma, torcida := p.Sumas[binario]
			if !torcida {
				h := sha256.Sum256(p.Binarios[binario])
				suma = hex.EncodeToString(h[:])
			}
			w.Write([]byte(suma + "  " + binario + "\n"))
			return
		}
		b, hay := p.Binarios[nombre]
		if !hay {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	default:
		http.NotFound(w, r)
	}
}
