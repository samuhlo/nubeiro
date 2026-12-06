// =============================================================================
// [FLOW] EL PROGRAMA DE UN PROVEEDOR
// nubeiro instala el programa oficial de una nube cuando falta: como usuario,
// sin sudo, en su propia raíz y con los enlaces junto al de nubeiro. Cómo se
// instala lo dice el proveedor (proveedor.yaml · instalacion); aquí solo se
// descarga, se descomprime y se lanzan sus órdenes.
//
//   <raíz>/programas/<programa>/   lo instalado
//   <enlaces>/<programa>           enlace que deja su instalador
//
// La descarga se fía de HTTPS y del servidor oficial que declara el
// proveedor: esos programas no publican una suma que comparar.
// =============================================================================

package entrega

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/orden"
)

// Programa dice cómo se instala el programa de un proveedor en esta
// plataforma. En Ordenes y en Escribe se cambian «{descarga}» (lo descargado;
// la carpeta, si era un zip), «{carpeta}» (donde queda instalado),
// «{enlaces}» (donde van los enlaces) y «{fichero}» (el fichero de Escribe).
type Programa struct {
	Nombre   string
	Descarga string
	Escribe  string
	Ordenes  []string
}

// maxDescomprimido corta un zip que no puede ser el programa de una nube.
const maxDescomprimido = 2 << 30

// CarpetaPrograma es donde nubeiro guarda el programa de un proveedor.
func (i *Instalador) CarpetaPrograma(nombre string) string {
	return filepath.Join(i.Raiz, "programas", nombre)
}

// ProgramaPropio dice si hay algo con ese nombre junto al enlace de nubeiro
// y si es un enlace a lo que nubeiro instaló.
func (i *Instalador) ProgramaPropio(nombre string) (propio, existe bool) {
	return i.enlaceDentro(filepath.Join(i.Enlaces, nombre), filepath.Join(i.Raiz, "programas"))
}

// enlaceDentro dice si en ruta hay algo y si es un enlace a algo de carpeta.
func (i *Instalador) enlaceDentro(ruta, carpeta string) (propio, existe bool) {
	info, err := os.Lstat(ruta)
	if err != nil {
		return false, false
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false, true
	}
	destino, err := os.Readlink(ruta)
	if err != nil {
		return false, true
	}
	dentro, err := filepath.Rel(carpeta, destino)
	return err == nil && filepath.IsLocal(dentro), true
}

// enlacesHacia son los enlaces de la carpeta de enlaces que apuntan a algo
// de carpeta.
func (i *Instalador) enlacesHacia(carpeta string) []string {
	entradas, err := os.ReadDir(i.Enlaces)
	if err != nil {
		return nil
	}
	var enlaces []string
	for _, e := range entradas {
		ruta := filepath.Join(i.Enlaces, e.Name())
		if propio, _ := i.enlaceDentro(ruta, carpeta); propio {
			enlaces = append(enlaces, ruta)
		}
	}
	return enlaces
}

// InstalarPrograma descarga el programa, lanza las órdenes de su instalador
// y devuelve el enlace que queda. Si algo falla, no deja nada a medias.
func (i *Instalador) InstalarPrograma(ctx context.Context, p Programa) (string, error) {
	enlace := filepath.Join(i.Enlaces, p.Nombre)
	if p.Descarga == "" || len(p.Ordenes) == 0 {
		return "", fallo("PROGRAMA_NO_SE_INSTALA", "nubeiro no sabe instalar %s en %s; instálalo a mano", p.Nombre, i.Plataforma)
	}
	// GUARD -> Un programa puesto por otro camino no se pisa.
	if propio, existe := i.ProgramaPropio(p.Nombre); existe && !propio {
		return "", fallo("ENLACE_AJENO", "%s no lo puso nubeiro; quítalo o muévelo y repite", enlace)
	}
	carpeta := i.CarpetaPrograma(p.Nombre)
	// Lo que dejó una instalación anterior, entera o a medias, es de nubeiro.
	limpiar := func() {
		for _, e := range i.enlacesHacia(carpeta) {
			os.Remove(e)
		}
		os.RemoveAll(carpeta)
	}
	limpiar()
	if err := os.MkdirAll(filepath.Dir(carpeta), 0o755); err != nil {
		return "", err
	}
	area, err := os.MkdirTemp(i.Raiz, "descarga-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(area)

	descarga := filepath.Join(area, path.Base(p.Descarga))
	if _, err := i.bajar(ctx, p.Descarga, descarga); err != nil {
		return "", err
	}
	if strings.HasSuffix(descarga, ".zip") {
		dentro := filepath.Join(area, "descomprimido")
		if err := descomprimir(descarga, dentro); err != nil {
			return "", fallo("PROGRAMA_NO_SE_INSTALA", "lo descargado de %s no se puede descomprimir: %v", p.Descarga, err)
		}
		descarga = dentro
	}
	cambios := strings.NewReplacer("{descarga}", descarga, "{carpeta}", carpeta, "{enlaces}", i.Enlaces,
		"{fichero}", filepath.Join(area, "fichero"))
	if p.Escribe != "" {
		if err := os.WriteFile(filepath.Join(area, "fichero"), []byte(cambios.Replace(p.Escribe)), 0o600); err != nil {
			return "", err
		}
	}
	if err := os.MkdirAll(i.Enlaces, 0o755); err != nil {
		return "", err
	}
	falla := func(formato string, args ...any) (string, error) {
		limpiar()
		return "", fallo("PROGRAMA_NO_SE_INSTALA", formato, args...)
	}
	for _, linea := range p.Ordenes {
		// MOTIVO -> Se parte antes de cambiar: una ruta con espacios sigue
		// siendo un solo argumento.
		args, err := orden.Partir(linea)
		if err != nil || len(args) == 0 {
			return falla("la orden «%s» del proveedor no se entiende", linea)
		}
		for n := range args {
			args[n] = cambios.Replace(args[n])
		}
		if dice, err := lanzar(ctx, args); err != nil {
			return falla("%s: %s", filepath.Base(args[0]), razon(dice, err))
		}
	}
	if propio, _ := i.ProgramaPropio(p.Nombre); !propio {
		return falla("el instalador de %s terminó sin dejar %s", p.Nombre, enlace)
	}
	return enlace, nil
}

// lanzar corre una orden del instalador y devuelve lo que escribió.
func lanzar(ctx context.Context, args []string) ([]byte, error) {
	ctx, cancelar := context.WithTimeout(ctx, 10*time.Minute)
	defer cancelar()
	var dice bytes.Buffer
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Stdout, cmd.Stderr = &dice, &dice
	err := cmd.Run()
	return dice.Bytes(), err
}

// razon es la última línea que escribió una orden; si no dijo nada, su error.
func razon(dice []byte, err error) string {
	lineas := strings.Split(strings.TrimSpace(string(dice)), "\n")
	if ultima := strings.TrimSpace(lineas[len(lineas)-1]); ultima != "" {
		return ultima
	}
	return err.Error()
}

// descomprimir saca un zip en destino, con sus permisos y sus enlaces. No
// deja escribir fuera de destino.
func descomprimir(origen, destino string) error {
	z, err := zip.OpenReader(origen)
	if err != nil {
		return err
	}
	defer z.Close()
	var total int64
	for _, f := range z.File {
		if !filepath.IsLocal(f.Name) {
			return fallo("PROGRAMA_NO_SE_INSTALA", "«%s» quiere salir de su carpeta", f.Name)
		}
		ruta := filepath.Join(destino, f.Name)
		modo := f.Mode()
		if modo.IsDir() {
			if err := os.MkdirAll(ruta, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
			return err
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		if modo&os.ModeSymlink != 0 {
			a, err := io.ReadAll(io.LimitReader(r, 4096))
			r.Close()
			if err != nil {
				return err
			}
			// GUARD -> Un enlace solo puede apuntar dentro de lo descomprimido:
			// lo que viniera detrás en el zip se escribiría a través de él.
			// Una ruta absoluta nunca vale, aunque al juntarla parezca de dentro.
			if filepath.IsAbs(string(a)) || !filepath.IsLocal(filepath.Join(filepath.Dir(f.Name), string(a))) {
				return fallo("PROGRAMA_NO_SE_INSTALA", "el enlace «%s» apunta fuera de su carpeta", f.Name)
			}
			if err := os.Symlink(string(a), ruta); err != nil {
				return err
			}
			continue
		}
		w, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, modo.Perm()|0o600)
		if err != nil {
			r.Close()
			return err
		}
		n, err := io.Copy(w, io.LimitReader(r, maxDescomprimido-total+1))
		r.Close()
		if cierre := w.Close(); err == nil {
			err = cierre
		}
		if err != nil {
			return err
		}
		if total += n; total > maxDescomprimido {
			return fallo("PROGRAMA_NO_SE_INSTALA", "descomprimido pesa más de lo que puede pesar")
		}
	}
	return nil
}
