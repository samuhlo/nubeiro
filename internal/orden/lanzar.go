// =============================================================================
// [CORE] LANZAR ÓRDENES
// Todo lo que nubeiro hace fuera de sí mismo es lanzar un programa y leer lo
// que contesta (ADR 0002). Lanzador es la costura: el sistema lanza procesos
// de verdad y las pruebas usan Doble.
// =============================================================================

package orden

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
)

// ErrNoEncontrado indica que el programa no está instalado o no está en PATH.
var ErrNoEncontrado = errors.New("programa no encontrado")

// Peticion es un programa con sus argumentos; Args[0] es el programa.
type Peticion struct {
	Args    []string
	Entrada []byte // lo que recibe por la entrada estándar, si algo
	// Interactiva conecta el programa a la terminal (por ejemplo, un inicio de
	// sesión que abre el navegador y enseña un código). No se recoge su salida.
	Interactiva bool
	// Entorno son variables «CLAVE=valor» que se añaden a las del proceso.
	Entorno []string
}

// Linea es la petición escrita como una orden de terminal.
func (p Peticion) Linea() string { return strings.Join(p.Args, " ") }

// Respuesta es lo que devolvió el programa. Un código distinto de cero no es
// un error de Lanzar: es una respuesta que hay que leer.
type Respuesta struct {
	Salida []byte
	Error  []byte
	Codigo int
}

// Lanzador lanza un programa y espera a que termine. Solo devuelve error si
// el programa no llegó a correr.
type Lanzador interface {
	Lanzar(ctx context.Context, p Peticion) (Respuesta, error)
}

// Sistema lanza procesos reales.
type Sistema struct{}

func (Sistema) Lanzar(ctx context.Context, p Peticion) (Respuesta, error) {
	if len(p.Args) == 0 {
		return Respuesta{}, errors.New("petición sin programa")
	}
	cmd := exec.CommandContext(ctx, p.Args[0], p.Args[1:]...)
	if len(p.Entorno) > 0 {
		cmd.Env = append(os.Environ(), p.Entorno...)
	}
	var salida, errores bytes.Buffer
	switch {
	case p.Interactiva:
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	default:
		cmd.Stdout, cmd.Stderr = &salida, &errores
		if p.Entrada != nil {
			cmd.Stdin = bytes.NewReader(p.Entrada)
		}
	}
	err := cmd.Run()
	r := Respuesta{Salida: salida.Bytes(), Error: errores.Bytes()}
	var salidaErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &salidaErr):
		r.Codigo = salidaErr.ExitCode()
	case errors.Is(err, exec.ErrNotFound):
		return r, fmt.Errorf("%s: %w", p.Args[0], ErrNoEncontrado)
	default:
		return r, err
	}
	return r, nil
}

// Doble responde con respuestas grabadas, buscadas por la línea de la orden,
// y apunta cada línea pedida. Una línea con Secuencias contesta por turno y,
// agotada, pasa a Respuestas. Lo que no tiene grabado se trata como un
// programa que no existe. Se puede usar desde varias gorutinas a la vez.
type Doble struct {
	Respuestas map[string]Respuesta
	Secuencias map[string][]Respuesta
	Pedidas    []string
	Entradas   map[string]string // lo que recibió cada orden por la entrada estándar
	mu         sync.Mutex
}

func (d *Doble) Lanzar(_ context.Context, p Peticion) (Respuesta, error) {
	linea := p.Linea()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Pedidas = append(d.Pedidas, linea)
	if len(p.Entrada) > 0 {
		if d.Entradas == nil {
			d.Entradas = map[string]string{}
		}
		d.Entradas[linea] = string(p.Entrada)
	}
	if turno := d.Secuencias[linea]; len(turno) > 0 {
		d.Secuencias[linea] = turno[1:]
		return turno[0], nil
	}
	r, ok := d.Respuestas[linea]
	if !ok {
		return Respuesta{}, fmt.Errorf("%s: %w", linea, ErrNoEncontrado)
	}
	return r, nil
}

// ConEntorno añade variables de entorno a cada orden de un programa, las que
// pide su proveedor (por ejemplo, que aws no busque credenciales de máquina).
type ConEntorno struct {
	Lanzador Lanzador
	Programa string
	Entorno  map[string]string
}

func (c ConEntorno) Lanzar(ctx context.Context, p Peticion) (Respuesta, error) {
	if len(p.Args) > 0 && p.Args[0] == c.Programa {
		claves := make([]string, 0, len(c.Entorno))
		for k := range c.Entorno {
			claves = append(claves, k)
		}
		sort.Strings(claves)
		for _, k := range claves {
			p.Entorno = append(p.Entorno, k+"="+c.Entorno[k])
		}
	}
	return c.Lanzador.Lanzar(ctx, p)
}
