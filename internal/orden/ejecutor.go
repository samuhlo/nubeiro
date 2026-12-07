package orden

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jmespath/go-jmespath"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// =============================================================================
// [CORE] EJECUTOR
// Lanza una orden escrita como en la terminal: la parte en argumentos, le
// añade lo que su proveedor pide (perfil, región, salida JSON), la apunta en
// ordenes.sh, lee el JSON y, si falla, traduce el error. Lo propio de cada
// nube está en su proveedor.yaml; aquí no hay nada de ninguna.
// =============================================================================

// Orden es una orden ya sustituida, lista para lanzar.
type Orden struct {
	Titulo   string   // para el registro: el paso o la acción
	Linea    string   // como se escribiría en la terminal
	Region   string   // si no está vacía, gana a la del contexto
	Secretos []string // textos que no pueden salir en pantalla ni en el registro
	Entrada  []byte
}

// Resultado es lo que contestó una orden que fue bien.
type Resultado struct {
	Args   []string
	Salida []byte
	JSON   any // la salida leída como JSON; nil si no era JSON
}

// Fallo es una orden que terminó con código distinto de cero.
type Fallo struct {
	Codigo    string // el código de la nube o el que le pone nubeiro; vacío si no se sabe
	Operacion string
	Mensaje   string // el texto de error de la nube, sin secretos
	Claro     string // qué pasó, en castellano si hay traducción
	Caducada  bool   // la sesión se acabó: se puede reconectar y repetir
	Orden     string // la orden tal como se enseña, sin secretos
	Salida    int    // código de salida del programa
}

func (f *Fallo) Error() string {
	if f.Codigo != "" {
		return f.Claro + " · " + f.Codigo
	}
	return f.Claro
}

// Ejecutor lanza órdenes en un contexto: un perfil y una región.
type Ejecutor struct {
	Lanzador  Lanzador
	Proveedor archivo.Proveedor
	Perfil    string
	Region    string
	Registro  *Registro // si es nil, no se apunta nada
	// Reconectar se llama cuando una orden falla porque la sesión caducó. Si
	// devuelve true, la misma orden se lanza otra vez; así una ejecución no se
	// pierde por una sesión que se acaba a mitad.
	Reconectar func(ctx context.Context, f *Fallo) bool
}

// Preparar devuelve los argumentos que se lanzarían, sin lanzar nada.
func (e *Ejecutor) Preparar(o Orden) ([]string, error) {
	args, err := Partir(o.Linea)
	if err != nil {
		return nil, err
	}
	if args[0] != e.Proveedor.Programa {
		return args, nil
	}
	region := e.Region
	if o.Region != "" {
		region = o.Region
	}
	a := e.Proveedor.Anade
	if e.Perfil != "" {
		args = append(args, cambiar(a.Perfil, "{perfil}", e.Perfil)...)
	}
	if region != "" {
		args = append(args, cambiar(a.Region, "{region}", region)...)
	}
	return append(args, a.Siempre...), nil
}

func cambiar(plantilla []string, marca, valor string) []string {
	out := make([]string, len(plantilla))
	for i, p := range plantilla {
		out[i] = strings.ReplaceAll(p, marca, valor)
	}
	return out
}

// Lanzar lanza la orden y la apunta. Si el programa contesta con error,
// devuelve un *Fallo; si no está instalado, un error que cumple ErrNoEncontrado.
// Si la sesión caducó y Reconectar lo arregla, la repite.
func (e *Ejecutor) Lanzar(ctx context.Context, o Orden) (Resultado, error) {
	for {
		r, err := e.lanzarUnaVez(ctx, o)
		var f *Fallo
		if e.Reconectar == nil || !errors.As(err, &f) || !f.Caducada || !e.Reconectar(ctx, f) {
			return r, err
		}
	}
}

func (e *Ejecutor) lanzarUnaVez(ctx context.Context, o Orden) (Resultado, error) {
	args, err := e.Preparar(o)
	if err != nil {
		return Resultado{}, err
	}
	linea := Mostrar(args, o.Secretos)
	r, err := e.Lanzador.Lanzar(ctx, Peticion{Args: args, Entrada: o.Entrada})
	if err != nil {
		e.apuntar(o.Titulo, linea, "✗ "+ocultar(err.Error(), o.Secretos))
		return Resultado{Args: args}, err
	}
	if r.Codigo != 0 {
		f := e.leerFallo(r, o.Secretos)
		f.Orden = linea
		nota := fmt.Sprintf("✗ salida %d", r.Codigo)
		if f.Codigo != "" {
			nota += " · " + f.Codigo
		}
		e.apuntar(o.Titulo, linea, nota)
		return Resultado{Args: args, Salida: r.Salida}, f
	}
	e.apuntar(o.Titulo, linea, "")
	res := Resultado{Args: args, Salida: r.Salida}
	if t := bytes.TrimSpace(r.Salida); len(t) > 0 && (t[0] == '{' || t[0] == '[') {
		_ = json.Unmarshal(t, &res.JSON)
	}
	return res, nil
}

func (e *Ejecutor) apuntar(titulo, linea, nota string) {
	if e.Registro != nil {
		// GUARD -> Un registro que no se puede escribir no para la ejecución;
		// ejecucion.json sigue llevando la cuenta.
		_ = e.Registro.Apuntar(titulo, linea, nota)
	}
}

// leerFallo saca código, operación y mensaje del texto de error y los
// traduce con lo que dice el proveedor.
func (e *Ejecutor) leerFallo(r Respuesta, secretos []string) *Fallo {
	cfg := e.Proveedor.Errores
	texto := ocultar(string(r.Error), secretos)
	f := &Fallo{Salida: r.Codigo}
	if cfg.Forma != "" {
		if re, err := regexp.Compile(cfg.Forma); err == nil {
			if m := re.FindStringSubmatch(texto); m != nil {
				f.Codigo = grupo(m, 1)
				f.Operacion = grupo(m, 2)
				f.Mensaje = strings.TrimSpace(grupo(m, 3))
				// MOTIVO -> Un mensaje que acaba en dos puntos sigue en las
				// líneas de abajo: sin ellas no dice qué falla.
				if resto := texto[strings.Index(texto, m[0])+len(m[0]):]; strings.HasSuffix(f.Mensaje, ":") {
					f.Mensaje = strings.Join(strings.Fields(f.Mensaje+" "+resto), " ")
				}
			}
		}
	}
	if f.Codigo == "" {
		for _, t := range cfg.Textos {
			if t.Contiene != "" && strings.Contains(texto, t.Contiene) {
				f.Codigo = t.Codigo
				break
			}
		}
	}
	if f.Mensaje == "" {
		f.Mensaje = primeraLinea(texto)
	}
	if f.Mensaje == "" {
		f.Mensaje = fmt.Sprintf("salida %d sin mensaje", r.Codigo)
	}
	f.Claro = f.Mensaje
	if claro, ok := cfg.Claros[f.Codigo]; ok && f.Codigo != "" {
		f.Claro = claro
	}
	for _, c := range cfg.Caducada {
		if c == f.Codigo {
			f.Caducada = true
		}
	}
	return f
}

func grupo(m []string, i int) string {
	if i < len(m) {
		return m[i]
	}
	return ""
}

func primeraLinea(texto string) string {
	for _, l := range strings.Split(texto, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// ocultar cambia cada secreto por «<oculto>».
func ocultar(texto string, secretos []string) string {
	for _, s := range secretos {
		if s != "" {
			texto = strings.ReplaceAll(texto, s, "<oculto>")
		}
	}
	return texto
}

// -----------------------------------------------------------------------------
// MOSTRAR
// -----------------------------------------------------------------------------

var seguro = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)

// Mostrar escribe los argumentos como una línea de bash que, copiada a la
// terminal, lanza lo mismo. Los secretos salen como «<oculto>».
func Mostrar(args []string, secretos []string) string {
	partes := make([]string, len(args))
	for i, a := range args {
		a = ocultar(a, secretos)
		if seguro.MatchString(a) {
			partes[i] = a
		} else {
			partes[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
		}
	}
	return strings.Join(partes, " ")
}

// -----------------------------------------------------------------------------
// EXTRAER
// -----------------------------------------------------------------------------

// Extraer evalúa una expresión JMESPath, la misma que se pondría en --query.
func Extraer(datos any, expresion string) (any, error) {
	v, err := jmespath.Search(expresion, datos)
	if err != nil {
		return nil, fmt.Errorf("la expresión «%s» no vale: %w", expresion, err)
	}
	return v, nil
}

// Texto escribe un valor extraído como se pondría en una orden.
func Texto(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
