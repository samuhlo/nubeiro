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
	"os/exec"
	"strings"
	"sync"
)

// ErrNoEncontrado indica que el programa no está instalado o no está en PATH.
var ErrNoEncontrado = errors.New("programa no encontrado")

// Peticion es un programa con sus argumentos; Args[0] es el programa.
type Peticion struct {
	Args    []string
	Entrada []byte // lo que recibe por la entrada estándar, si algo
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
	var salida, errores bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, &errores
	if p.Entrada != nil {
		cmd.Stdin = bytes.NewReader(p.Entrada)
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
// y apunta cada línea pedida. Lo que no tiene grabado se trata como un
// programa que no existe.
// Se puede usar desde varias gorutinas a la vez.
type Doble struct {
	Respuestas map[string]Respuesta
	Pedidas    []string
	mu         sync.Mutex
}

func (d *Doble) Lanzar(_ context.Context, p Peticion) (Respuesta, error) {
	linea := p.Linea()
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Pedidas = append(d.Pedidas, linea)
	r, ok := d.Respuestas[linea]
	if !ok {
		return Respuesta{}, fmt.Errorf("%s: %w", linea, ErrNoEncontrado)
	}
	return r, nil
}
