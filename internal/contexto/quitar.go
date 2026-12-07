// =============================================================================
// [FLOW] QUITAR UN PERFIL
// Borrar del programa de la nube el perfil de un contexto que se quita. El
// programa no tiene orden para eso: se quita su sección de cada archivo que
// diga el proveedor, y lo demás del archivo queda como estaba.
// =============================================================================

package contexto

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
)

// QuitarPerfil quita la sección del perfil de cada archivo de sitios y
// devuelve los archivos que tocó, como los nombra el proveedor. home es la
// carpeta de quien usa nubeiro, para «~/»; entorno, las variables que pueden
// cambiar un archivo de sitio.
func QuitarPerfil(sitios []archivo.QuitaPerfil, perfil, home string, entorno func(string) string) ([]string, error) {
	var tocados []string
	for _, s := range sitios {
		if s.Solo != "" && s.Solo != perfil {
			continue
		}
		ruta := s.Archivo
		if strings.HasPrefix(ruta, "~/") {
			ruta = filepath.Join(home, ruta[2:])
		}
		if s.Variable != "" {
			if v := entorno(s.Variable); v != "" {
				ruta = v
			}
		}
		datos, err := os.ReadFile(ruta)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return tocados, err
		}
		sin, habia := sinSeccion(datos, strings.ReplaceAll(s.Seccion, "{perfil}", perfil))
		if !habia {
			continue
		}
		if err := reescribir(ruta, sin); err != nil {
			return tocados, err
		}
		if len(tocados) == 0 || tocados[len(tocados)-1] != s.Archivo {
			tocados = append(tocados, s.Archivo)
		}
	}
	return tocados, nil
}

// sinSeccion devuelve el archivo sin la sección «[nombre]»: su cabecera y
// todo lo que hay hasta la cabecera siguiente.
func sinSeccion(datos []byte, nombre string) ([]byte, bool) {
	var out bytes.Buffer
	dentro, habia := false, false
	for _, linea := range bytes.SplitAfter(datos, []byte("\n")) {
		if t := strings.TrimSpace(string(linea)); strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			dentro = strings.TrimSpace(t[1:len(t)-1]) == nombre
			habia = habia || dentro
		}
		if !dentro {
			out.Write(linea)
		}
	}
	return out.Bytes(), habia
}

// reescribir cambia el contenido de un archivo y le deja los permisos que
// tenía.
// GUARD -> Va a un temporal al lado y se renombra: un corte no deja medio
// archivo de credenciales.
func reescribir(ruta string, datos []byte) error {
	// BLINDAJE -> Si el archivo es un enlace (unos dotfiles), se escribe el
	// de verdad: renombrar encima del enlace lo cambiaría por un archivo.
	if real, err := filepath.EvalSymlinks(ruta); err == nil {
		ruta = real
	}
	permisos := os.FileMode(0o600)
	if info, err := os.Stat(ruta); err == nil {
		permisos = info.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(ruta), ".nubeiro-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(datos); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), permisos); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), ruta)
}
