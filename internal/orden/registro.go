package orden

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Registro apunta en ordenes.sh cada orden lanzada, en orden, tal como se
// enseña: sin secretos y lista para copiar a la terminal.
type Registro struct {
	Ruta     string
	Cabecera string // primera línea de comentario: ejecución, receta y contexto
	Ahora    func() time.Time
}

// Apuntar añade una orden con su hora y título. Si nota no está vacía, va
// debajo como comentario (por ejemplo, cómo falló).
func (r *Registro) Apuntar(titulo, linea, nota string) error {
	ahora := time.Now
	if r.Ahora != nil {
		ahora = r.Ahora
	}
	f, err := os.OpenFile(r.Ruta, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	var b strings.Builder
	if info, err := f.Stat(); err == nil && info.Size() == 0 {
		b.WriteString("#!/usr/bin/env bash\n")
		if r.Cabecera != "" {
			b.WriteString("# " + r.Cabecera + "\n")
		}
		b.WriteString("# las órdenes lanzadas, en orden; se pueden copiar a la terminal.\n")
	}
	b.WriteString("\n# " + ahora().Format("15:04:05"))
	if titulo != "" {
		b.WriteString(" · " + titulo)
	}
	b.WriteString("\n" + linea + "\n")
	if nota != "" {
		b.WriteString("# " + nota + "\n")
	}
	_, err = fmt.Fprint(f, b.String())
	return err
}
