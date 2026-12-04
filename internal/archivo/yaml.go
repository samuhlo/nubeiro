package archivo

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Decodificar lee YAML en destino y falla ante claves que el destino no
// conoce, con los errores en castellano y su línea. Un archivo vacío deja
// destino como estaba.
// BLINDAJE -> Una errata en una clave no se ignora en silencio.
func Decodificar(datos []byte, destino any) error {
	dec := yaml.NewDecoder(bytes.NewReader(datos))
	dec.KnownFields(true)
	err := dec.Decode(destino)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return traducir(err)
}

var (
	reClave    = regexp.MustCompile(`^line (\d+): field (.+) not found in type .+$`)
	reTipo     = regexp.MustCompile("^line (\\d+): cannot unmarshal !!\\w+ `(.*)` into .+$")
	reLinea    = regexp.MustCompile(`^line (\d+): (.+)$`)
	reSintaxis = regexp.MustCompile(`^yaml: line (\d+): (.+)$`)
)

// traducir pasa los errores de la librería de YAML a frases cortas en castellano.
func traducir(err error) error {
	if err == nil {
		return nil
	}
	var te *yaml.TypeError
	if errors.As(err, &te) {
		frases := make([]string, len(te.Errors))
		for i, e := range te.Errors {
			frases[i] = traducirLinea(e)
		}
		return errors.New(strings.Join(frases, "; "))
	}
	if m := reSintaxis.FindStringSubmatch(err.Error()); m != nil {
		return fmt.Errorf("línea %s: el yaml no se entiende (%s)", m[1], m[2])
	}
	return err
}

func traducirLinea(e string) string {
	if m := reClave.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: clave desconocida «%s»", m[1], m[2])
	}
	if m := reTipo.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: «%s» no vale aquí", m[1], m[2])
	}
	if m := reLinea.FindStringSubmatch(e); m != nil {
		return fmt.Sprintf("línea %s: %s", m[1], m[2])
	}
	return e
}
