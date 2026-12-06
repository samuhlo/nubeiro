package contexto

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// =============================================================================
// [CORE] EMULADOR
// Un contexto de emulador no es una cuenta: es un emulador de la nube que
// corre en este equipo (ADR 0008). Lo que lo hace emulador está en su perfil
// del programa, que apunta a este equipo. Aquí vive la regla que más importa:
// si no apunta, no se lanza nada.
// =============================================================================

// ErrSinEndpoint: el perfil de un contexto de emulador no apunta a este
// equipo, así que la orden no se ha lanzado.
type ErrSinEndpoint struct {
	Perfil   string
	Endpoint string // a dónde apunta; vacío si a ningún sitio
}

func (e *ErrSinEndpoint) Error() string {
	if e.Endpoint == "" {
		return "el perfil «" + e.Perfil + "» no apunta a ningún emulador; no se lanza nada"
	}
	return "el perfil «" + e.Perfil + "» apunta a " + e.Endpoint + ", que no es este equipo; no se lanza nada"
}

// -----------------------------------------------------------------------------
// GUARDIA
// -----------------------------------------------------------------------------

// cuantoVale es el rato que vale un endpoint ya mirado. Preguntarlo es otro
// proceso por orden: en una receta de cien pasos se notaría.
const cuantoVale = 10 * time.Second

// Guardia es el lanzador por el que sale todo. Deja pasar cada orden tal
// cual, salvo las del programa de una nube que nombran el perfil de un
// contexto de emulador: esas solo salen si el perfil apunta a este equipo.
type Guardia struct {
	Lanzador    orden.Lanzador
	Proveedores []archivo.Proveedor
	Contextos   func() (Archivo, error) // contextos.yaml de ahora
	Ahora       func() time.Time

	mu     sync.Mutex
	mirado map[string]time.Time // perfil → cuándo se vio que apunta aquí
}

// Lanzar cumple orden.Lanzador.
func (g *Guardia) Lanzar(ctx context.Context, p orden.Peticion) (orden.Respuesta, error) {
	if err := g.vigilar(ctx, p); err != nil {
		return orden.Respuesta{}, err
	}
	return g.Lanzador.Lanzar(ctx, p)
}

func (g *Guardia) vigilar(ctx context.Context, p orden.Peticion) error {
	if len(p.Args) == 0 {
		return nil
	}
	for _, prov := range g.Proveedores {
		if prov.Programa != p.Args[0] {
			continue
		}
		perfil := perfilDe(p.Args, prov.Anade.Perfil)
		if perfil == "" {
			return nil
		}
		clase, es, err := g.claseEmulador(prov, perfil)
		if err != nil {
			// BLINDAJE -> Sin saber qué contextos hay no se sabe cuál es de
			// emulador: lo que nombra un perfil no sale.
			return fmt.Errorf("no se pueden leer los contextos (%w); no se lanza nada", err)
		}
		if !es {
			return nil
		}
		return g.apuntaAqui(ctx, clase, perfil)
	}
	return nil
}

// claseEmulador dice si ese perfil es el de un contexto de emulador.
func (g *Guardia) claseEmulador(prov archivo.Proveedor, perfil string) (archivo.Clase, bool, error) {
	arch, err := g.Contextos()
	if err != nil {
		return archivo.Clase{}, false, err
	}
	for _, c := range arch.Contextos {
		if c.Proveedor != prov.Proveedor || c.Perfil != perfil {
			continue
		}
		if clase := prov.Contextos.Clases[c.Clase]; clase.Emulador {
			return clase, true, nil
		}
	}
	return archivo.Clase{}, false, nil
}

func (g *Guardia) apuntaAqui(ctx context.Context, clase archivo.Clase, perfil string) error {
	g.mu.Lock()
	visto, ok := g.mirado[perfil]
	g.mu.Unlock()
	if ok && g.Ahora().Sub(visto) < cuantoVale {
		return nil
	}
	// BLINDAJE -> Sin respuesta, o con una que no se entiende, tampoco sale:
	// lo que no se sabe que es este equipo se trata como si no lo fuera.
	endpoint := ""
	if r, err := lineas(ctx, g.Lanzador, clase.Endpoint, perfil); err == nil && len(r) > 0 {
		endpoint = r[0]
	}
	if !EsEsteEquipo(endpoint) {
		g.mu.Lock()
		delete(g.mirado, perfil)
		g.mu.Unlock()
		return &ErrSinEndpoint{Perfil: perfil, Endpoint: endpoint}
	}
	g.mu.Lock()
	if g.mirado == nil {
		g.mirado = map[string]time.Time{}
	}
	g.mirado[perfil] = g.Ahora()
	g.mu.Unlock()
	return nil
}

// PerfilAjeno dice si el programa ya tiene un perfil con ese nombre que no
// apunta a este equipo: uno que no es de un emulador.
func PerfilAjeno(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, clase archivo.Clase, perfil string) bool {
	perfiles, err := lineas(ctx, l, p.Contextos.Perfiles, perfil)
	if err != nil || !slices.Contains(perfiles, perfil) {
		return false
	}
	endpoint := ""
	if r, err := lineas(ctx, l, clase.Endpoint, perfil); err == nil && len(r) > 0 {
		endpoint = r[0]
	}
	return !EsEsteEquipo(endpoint)
}

// EsEsteEquipo dice si una dirección («https://127.0.0.1:9297») es de este
// equipo y de ningún otro.
func EsEsteEquipo(direccion string) bool {
	u, err := url.Parse(direccion)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return false
	}
	if u.Hostname() == "localhost" {
		return true
	}
	ip := net.ParseIP(u.Hostname())
	return ip != nil && ip.IsLoopback()
}

// perfilDe busca en una orden el perfil que nombra, escrito como dice el
// proveedor («--profile {perfil}») o con un igual («--profile={perfil}»).
func perfilDe(args, forma []string) string {
	if len(forma) == 0 {
		return ""
	}
	for i := range args {
		if i+len(forma) <= len(args) {
			if v, ok := encaja(args[i:i+len(forma)], forma); ok {
				return v
			}
		}
		if len(forma) == 2 {
			if v, ok := encaja([]string{args[i]}, []string{forma[0] + "=" + forma[1]}); ok {
				return v
			}
		}
	}
	return ""
}

// encaja compara unos argumentos con la forma y saca lo que cae en «{perfil}».
func encaja(args, forma []string) (string, bool) {
	perfil := ""
	for i, f := range forma {
		antes, despues, marca := strings.Cut(f, "{perfil}")
		switch {
		case !marca && args[i] != f:
			return "", false
		case !marca:
		case !strings.HasPrefix(args[i], antes) || !strings.HasSuffix(args[i], despues) || len(args[i]) <= len(antes)+len(despues):
			return "", false
		default:
			perfil = args[i][len(antes) : len(args[i])-len(despues)]
		}
	}
	return perfil, perfil != ""
}
