// =============================================================================
// [CORE] CONTEXTOS
// Dónde caen las operaciones: un perfil del programa de la nube, con su región,
// su clase (learner lab, sso, perfil) y si es real. Los perfiles los guarda el
// programa (~/.aws); contextos.yaml solo guarda lo que nubeiro sabe de más.
// nubeiro no guarda credenciales.
// =============================================================================

package contexto

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Clases que nubeiro reconoce sin que nadie se lo diga.
const (
	ClasePerfil = "perfil"
	ClaseSSO    = "sso"
)

// Guardado es lo que contextos.yaml guarda de un contexto.
type Guardado struct {
	Proveedor string       `yaml:"proveedor"`
	Perfil    string       `yaml:"perfil"`
	Region    string       `yaml:"region,omitempty"`
	Clase     string       `yaml:"clase,omitempty"`
	Real      archivo.SiNo `yaml:"real"`
	Endpoint  string       `yaml:"endpoint,omitempty"`
	Conectado time.Time    `yaml:"conectado,omitempty"` // cuándo se pegaron las credenciales
	Cuenta    string       `yaml:"cuenta,omitempty"`    // la última que contestó quién soy
	// Temporal es lo dicho a mano (--temporal); sin decir, manda su clase.
	Temporal *archivo.SiNo `yaml:"temporal,omitempty"`
}

// Contexto es un contexto ya resuelto: lo guardado más lo que dice el programa.
type Contexto struct {
	Nombre string
	Guardado
	Origen       string // de dónde sale: dónde guarda el programa sus perfiles, o «contextos»
	RegionOrigen string // de dónde sale la región: «contextos», el programa o «perfil»
	SinPerfil    bool   // está en contextos.yaml pero el programa ya no tiene ese perfil
	// EsTemporal: de usar y tirar (un lab), y por eso se puede quitar. Lo
	// dice su clase, salvo que se haya dicho otra cosa a mano.
	EsTemporal bool
}

// =============================================================================
// [DATA] CONTEXTOS.YAML
// =============================================================================

// Archivo es el contenido de contextos.yaml.
type Archivo struct {
	Actual    string              `yaml:"actual,omitempty"`
	Contextos map[string]Guardado `yaml:"contextos,omitempty"`
}

// LeerArchivo lee contextos.yaml; si no existe, no hay nada guardado.
func LeerArchivo(ruta string) (Archivo, error) {
	var a Archivo
	datos, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return a, nil
	}
	if err != nil {
		return a, err
	}
	if err := archivo.Decodificar(datos, &a); err != nil {
		return a, fmt.Errorf("%s: %w", ruta, err)
	}
	return a, nil
}

const cabecera = `# contextos de nubeiro: lo que nubeiro sabe de cada perfil además de lo que
# guarda el programa de la nube. Aquí no hay credenciales.
`

// Escribir guarda el archivo entero de una vez.
// GUARD -> Se escribe a un temporal y se renombra: un corte no deja medio archivo.
func (a Archivo) Escribir(ruta string) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(a); err != nil {
		return err
	}
	datos := buf.Bytes()
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".contextos-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(cabecera + string(datos)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), ruta)
}

// Elegir deja ese contexto como el actual.
func (a *Archivo) Elegir(cs []Contexto, nombre string) error {
	if _, ok := buscar(cs, nombre); !ok {
		return fmt.Errorf("no hay ningún contexto «%s»", nombre)
	}
	a.Actual = nombre
	return nil
}

// Cambiar aplica cambiar a lo guardado de ese contexto, partiendo de lo que
// se ve de él ahora.
func (a *Archivo) Cambiar(cs []Contexto, nombre string, cambiar func(*Guardado)) error {
	c, ok := buscar(cs, nombre)
	if !ok {
		return fmt.Errorf("no hay ningún contexto «%s»", nombre)
	}
	g := c.Guardado
	cambiar(&g)
	if a.Contextos == nil {
		a.Contextos = map[string]Guardado{}
	}
	a.Contextos[nombre] = g
	return nil
}

// Quitar olvida lo guardado de ese contexto; si era el actual, deja de
// haberlo.
func (a *Archivo) Quitar(nombre string) {
	delete(a.Contextos, nombre)
	if a.Actual == nombre {
		a.Actual = ""
	}
}

// ElActual es el contexto en el que se trabaja: el forzado (--contexto), o el
// elegido, o el primero.
func (a Archivo) ElActual(cs []Contexto, forzado string) (Contexto, bool) {
	if forzado != "" {
		return buscar(cs, forzado)
	}
	if c, ok := buscar(cs, a.Actual); ok {
		return c, true
	}
	if len(cs) > 0 {
		return cs[0], true
	}
	return Contexto{}, false
}

func buscar(cs []Contexto, nombre string) (Contexto, bool) {
	for _, c := range cs {
		if c.Nombre == nombre {
			return c, true
		}
	}
	return Contexto{}, false
}

// =============================================================================
// [FLOW] LISTAR
// Junta los perfiles que tiene cada programa con lo guardado en contextos.yaml.
// =============================================================================

// datosPerfil es lo que el programa dice de un perfil.
type datosPerfil struct {
	region string
	sso    bool
}

// Listar devuelve los contextos ordenados por nombre. Un perfil que ya usa un
// contexto guardado no sale suelto. regionPerfil es la de perfil.yaml, para
// los perfiles que no tienen ninguna.
func Listar(ctx context.Context, l orden.Lanzador, provs []archivo.Proveedor, a Archivo, regionPerfil string) ([]Contexto, error) {
	var cs []Contexto
	for _, p := range provs {
		if p.Contextos.Perfiles == "" {
			continue
		}
		perfiles, err := lineas(ctx, l, p.Contextos.Perfiles, "")
		if err != nil {
			return nil, fmt.Errorf("%s: no se pueden listar los perfiles: %w", p.Proveedor, err)
		}
		datos := mirarPerfiles(ctx, l, p, perfiles)

		usados := map[string]bool{}
		for nombre, g := range a.Contextos {
			if g.Proveedor != p.Proveedor {
				continue
			}
			usados[g.Perfil] = true
			c := Contexto{Nombre: nombre, Guardado: g, Origen: p.Contextos.Donde}
			d, existe := datos[g.Perfil]
			if !existe {
				c.Origen, c.SinPerfil = "contextos", true
			}
			cs = append(cs, resolver(c, d, p, regionPerfil))
		}
		for _, perfil := range perfiles {
			if usados[perfil] {
				continue
			}
			c := Contexto{Nombre: perfil, Guardado: Guardado{Proveedor: p.Proveedor, Perfil: perfil}, Origen: p.Contextos.Donde}
			cs = append(cs, resolver(c, datos[perfil], p, regionPerfil))
		}
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].Nombre < cs[j].Nombre })
	return cs, nil
}

func resolver(c Contexto, d datosPerfil, p archivo.Proveedor, regionPerfil string) Contexto {
	donde := p.Contextos.Donde
	switch {
	case c.Region != "":
		c.RegionOrigen = "contextos"
	case d.region != "":
		c.Region, c.RegionOrigen = d.region, donde
	default:
		c.Region, c.RegionOrigen = regionPerfil, "perfil"
	}
	if c.Clase == "" {
		c.Clase = ClasePerfil
		if d.sso {
			c.Clase = ClaseSSO
		}
	}
	c.EsTemporal = bool(p.Contextos.Clases[c.Clase].Temporal)
	if c.Temporal != nil {
		c.EsTemporal = bool(*c.Temporal)
	}
	return c
}

// mirarPerfiles pregunta a la vez la región y si es de sso de cada perfil.
func mirarPerfiles(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, perfiles []string) map[string]datosPerfil {
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		datos = map[string]datosPerfil{}
	)
	for _, perfil := range perfiles {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var d datosPerfil
			if p.Contextos.Region != "" {
				if r, err := lineas(ctx, l, p.Contextos.Region, perfil); err == nil && len(r) > 0 {
					d.region = r[0]
				}
			}
			for _, o := range p.Contextos.SSO {
				if r, err := lineas(ctx, l, o, perfil); err == nil && len(r) > 0 {
					d.sso = true
					break
				}
			}
			mu.Lock()
			datos[perfil] = d
			mu.Unlock()
		}()
	}
	wg.Wait()
	return datos
}

// lineas lanza la orden tal cual, con «{perfil}» cambiado, y devuelve las
// líneas no vacías de su salida. Un código distinto de cero es «sin respuesta».
func lineas(ctx context.Context, l orden.Lanzador, plantilla, perfil string) ([]string, error) {
	args, err := orden.Partir(strings.ReplaceAll(plantilla, "{perfil}", perfil))
	if err != nil {
		return nil, err
	}
	r, err := l.Lanzar(ctx, orden.Peticion{Args: args})
	if err != nil {
		return nil, err
	}
	if r.Codigo != 0 {
		return nil, nil
	}
	var out []string
	for _, linea := range strings.Split(string(r.Salida), "\n") {
		if linea = strings.TrimSpace(linea); linea != "" {
			out = append(out, linea)
		}
	}
	return out, nil
}

// =============================================================================
// [FLOW] SESIÓN
// Quién soy en un contexto y cuánto le queda.
// =============================================================================

// EstadoSesion de un contexto.
type EstadoSesion int

const (
	Desconocida EstadoSesion = iota
	Conectado
	Caducada
	SinConectar
	// Parado y SinEndpoint solo los da un contexto de emulador: no contesta
	// nadie, o su perfil no apunta a este equipo.
	Parado
	SinEndpoint
)

// Sesion es lo que contestó «quién soy».
type Sesion struct {
	Estado    EstadoSesion
	Cuenta    string
	Identidad string
	Queda     time.Duration // solo si la clase dice cuánto dura y se sabe cuándo se conectó
	Motivo    string        // por qué no está conectado, en claro
	Orden     string        // la orden que se lanzó, para «ver órdenes»
	Emulador  bool          // el contexto es un emulador: se arranca, no se conecta
}

// MirarSesion pregunta quién soy en el contexto.
func MirarSesion(ctx context.Context, l orden.Lanzador, p archivo.Proveedor, c Contexto, ahora time.Time) Sesion {
	e := &orden.Ejecutor{Lanzador: l, Proveedor: p, Perfil: c.Perfil, Region: c.Region}
	o := orden.Orden{Titulo: "quién soy", Linea: p.QuienSoy.Orden}
	clase := p.Contextos.Clases[c.Clase]
	s := Sesion{Emulador: bool(clase.Emulador)}
	if args, err := e.Preparar(o); err == nil {
		s.Orden = orden.Mostrar(args, nil)
	}
	r, err := e.Lanzar(ctx, o)
	var f *orden.Fallo
	var sin *ErrSinEndpoint
	switch {
	case errors.As(err, &sin):
		s.Estado, s.Motivo = SinEndpoint, sin.Error()
		return s
	case errors.As(err, &f) && s.Emulador && contieneAlguno(f.Mensaje, clase.Parado):
		s.Estado, s.Motivo = Parado, f.Claro
		return s
	case errors.As(err, &f) && s.Emulador && contieneAlguno(f.Mensaje, clase.DeOtro):
		s.Estado, s.Motivo = SinConectar, f.Claro
		return s
	case errors.As(err, &f) && f.Caducada:
		s.Estado, s.Motivo = Caducada, f.Claro
		return s
	case errors.As(err, &f) && slices.Contains(p.Errores.SinConectar, f.Codigo):
		s.Estado, s.Motivo = SinConectar, f.Claro
		return s
	case errors.As(err, &f):
		s.Motivo = f.Claro
		return s
	case errors.Is(err, orden.ErrNoEncontrado):
		s.Motivo = p.Programa + " no está instalado"
		return s
	case err != nil:
		s.Motivo = err.Error()
		return s
	}
	s.Estado = Conectado
	if v, err := orden.Extraer(r.JSON, p.QuienSoy.Cuenta); err == nil {
		s.Cuenta = orden.Texto(v)
	}
	if v, err := orden.Extraer(r.JSON, p.QuienSoy.Identidad); err == nil {
		s.Identidad = orden.Texto(v)
	}
	if clase.Dura > 0 && !c.Conectado.IsZero() {
		if queda := c.Conectado.Add(clase.Dura).Sub(ahora); queda > 0 {
			s.Queda = queda.Truncate(time.Minute)
		}
	}
	return s
}

func contieneAlguno(texto string, trozos []string) bool {
	for _, t := range trozos {
		if t != "" && strings.Contains(texto, t) {
			return true
		}
	}
	return false
}

// Texto es el estado de la sesión para la columna de estado. Un emulador no
// se conecta: está en marcha o parado.
func (s Sesion) Texto() string {
	if s.Emulador {
		switch s.Estado {
		case Conectado:
			return "en marcha"
		case Parado:
			return "parado"
		case SinConectar:
			return "perfil de otro arranque"
		case SinEndpoint:
			return "sin endpoint"
		}
	}
	switch s.Estado {
	case Conectado:
		if s.Queda > 0 {
			return "conectado · " + Duracion(s.Queda)
		}
		return "conectado"
	case Caducada:
		return "sesión caducada"
	case SinConectar:
		return "sin conectar"
	}
	if s.Estado == Desconocida && s.Motivo != "" {
		return "desconocido · " + s.Motivo
	}
	return "desconocido"
}

// Linea es la línea de contexto de la cabecera:
// «academy · us-east-1 · 4712…8830 · 3 h 12 min».
func Linea(c Contexto, s Sesion) string {
	partes := []string{c.Nombre, c.Region}
	if s.Estado != Conectado {
		return strings.Join(append(partes, s.Texto()), " · ")
	}
	if s.Cuenta != "" {
		partes = append(partes, CuentaCorta(s.Cuenta))
	}
	if s.Queda > 0 {
		partes = append(partes, Duracion(s.Queda))
	}
	return strings.Join(partes, " · ")
}

// CuentaCorta deja las cuatro primeras y las cuatro últimas cifras.
func CuentaCorta(cuenta string) string {
	if len(cuenta) < 9 {
		return cuenta
	}
	return cuenta[:4] + "…" + cuenta[len(cuenta)-4:]
}

// Duracion escribe «3 h 12 min», «2 h» o «45 min».
func Duracion(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	switch {
	case h > 0 && m > 0:
		return fmt.Sprintf("%d h %d min", h, m)
	case h > 0:
		return fmt.Sprintf("%d h", h)
	}
	return fmt.Sprintf("%d min", m)
}
