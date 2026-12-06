// =============================================================================
// [FLOW] INSTALAR Y CAMBIAR DE VERSIÓN
// Planear consulta las releases y decide qué versión toca; Aplicar la baja,
// comprueba su SHA-256 y que arranca, y solo entonces cambia el enlace.
//
//   <raíz>/versiones/<versión>/nubeiro   una carpeta por versión guardada
//   <raíz>/instalacion.json              versión en uso, canal y la anterior
//   <enlaces>/nubeiro                    enlace a la versión en uso
//
// Se guardan la versión en uso y la anterior, para poder volver.
// =============================================================================

package entrega

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Fallo es un error con el código fijo que sale en la línea [ERR].
type Fallo struct {
	Codigo string
	Motivo string
}

func (f Fallo) Error() string { return f.Codigo + ": " + f.Motivo }

func fallo(codigo, formato string, args ...any) Fallo {
	return Fallo{Codigo: codigo, Motivo: fmt.Sprintf(formato, args...)}
}

// Instalador sabe dónde se publica nubeiro y dónde se instala.
type Instalador struct {
	Cliente    *http.Client
	API        string // base de la API de releases: https://api.github.com
	Repo       string // samuhlo/nubeiro
	Plataforma string // linux-amd64, darwin-arm64
	Raiz       string // ~/.local/share/nubeiro
	Enlaces    string // ~/.local/bin
	Agente     string // cómo se presenta al pedir
	// Arranca lanza «<binario> version» y devuelve lo que contesta.
	Arranca func(ctx context.Context, binario string) (string, error)
}

// Peticion es lo que se pide instalar.
type Peticion struct {
	Canal   Canal  // vacío: el de la instalación; sin instalación, estable
	Version string // vacío: la más nueva del canal
}

// Plan es lo que Aplicar va a hacer.
type Plan struct {
	Entrega    Entrega
	Canal      Canal
	SinEstable bool   // se pidió sin canal y aún no hay ninguna estable: va preview
	Instalada  string // la versión en uso; vacío si no hay
	AlDia      bool   // la versión del canal ya es la que está en uso
	Destino    string // el binario de esa versión
	Enlace     string
}

// Estado es el contenido de instalacion.json.
type Estado struct {
	Version  string `json:"version"`
	Canal    Canal  `json:"canal"`
	Anterior string `json:"anterior,omitempty"`
}

func (i *Instalador) enlace() string        { return filepath.Join(i.Enlaces, "nubeiro") }
func (i *Instalador) archivoEstado() string { return filepath.Join(i.Raiz, "instalacion.json") }
func (i *Instalador) binario(ver string) string {
	return filepath.Join(i.Raiz, "versiones", ver, "nubeiro")
}

// Estado lee la instalación; hay es falso si nubeiro no se instaló así.
func (i *Instalador) Estado() (e Estado, hay bool, err error) {
	datos, err := os.ReadFile(i.archivoEstado())
	if errors.Is(err, fs.ErrNotExist) {
		return Estado{}, false, nil
	}
	if err != nil {
		return Estado{}, false, err
	}
	if err := json.Unmarshal(datos, &e); err != nil {
		return Estado{}, false, fmt.Errorf("%s: %w", i.archivoEstado(), err)
	}
	return e, true, nil
}

func (i *Instalador) escribirEstado(e Estado) error {
	datos, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return err
	}
	return escribirDeUnaVez(i.archivoEstado(), append(datos, '\n'))
}

// =============================================================================
// [FLOW] PLANEAR
// =============================================================================

// Planear decide qué versión toca, sin escribir nada.
func (i *Instalador) Planear(ctx context.Context, p Peticion) (Plan, error) {
	if err := i.enlaceLibre(); err != nil {
		return Plan{}, err
	}
	estado, instalado, err := i.Estado()
	if err != nil {
		return Plan{}, err
	}
	plan := Plan{Instalada: estado.Version, Enlace: i.enlace()}

	if p.Version != "" {
		v, err := LeerVersion(p.Version)
		if err != nil || v.Construccion != "" {
			return Plan{}, fallo("VERSION_INVALIDA", "«%s» no es una versión publicada como 0.1.0 o 0.1.0-alpha.1", p.Version)
		}
		var r Release
		hallada, err := i.pedirJSON(ctx, "/releases/tags/v"+v.String(), &r)
		if err != nil {
			return Plan{}, err
		}
		e, completa := entregaDe(r, i.Plataforma)
		if !hallada || !completa {
			return Plan{}, fallo("SIN_VERSION", "no hay una versión %s publicada para %s", v, i.Plataforma)
		}
		plan.Entrega, plan.Canal = e, v.Canal()
		// MOTIVO -> Bajar a una versión concreta no saca del canal preview:
		// el siguiente «actualizar» vuelve a la más nueva.
		if instalado && estado.Canal == Preview {
			plan.Canal = Preview
		}
		plan.Destino = i.binario(v.String())
		return plan, nil
	}

	var rs []Release
	if _, err := i.pedirJSON(ctx, "/releases?per_page=100", &rs); err != nil {
		return Plan{}, err
	}
	canal := p.Canal
	if canal == "" && instalado {
		canal = estado.Canal
	}
	pedido := canal != ""
	if !pedido {
		canal = Estable
	}
	e, hay := Elegir(rs, canal, i.Plataforma)
	if !hay && !pedido {
		// MOTIVO -> Antes de la primera estable, la orden corta instala la
		// preview y lo dice. Solo cuando la consulta contestó bien.
		canal, plan.SinEstable = Preview, true
		e, hay = Elegir(rs, canal, i.Plataforma)
	}
	if !hay {
		return Plan{}, fallo("SIN_VERSION", "no hay ninguna versión del canal %s publicada para %s", canal, i.Plataforma)
	}
	plan.Entrega, plan.Canal = e, canal
	plan.Destino = i.binario(e.Version.String())
	if actual, err := LeerVersion(estado.Version); instalado && err == nil {
		switch c := e.Version.Comparar(actual); {
		case c == 0:
			plan.AlDia = true
		case c < 0:
			return Plan{}, fallo("NO_BAJA", "la %s del canal %s es anterior a la instalada, %s; para bajar a ella, --version %s", e.Version, canal, actual, e.Version)
		}
	}
	return plan, nil
}

// enlaceLibre comprueba que en el sitio del enlace no hay un nubeiro puesto
// por otro camino.
func (i *Instalador) enlaceLibre() error {
	propio, existe := i.enlacePropio()
	if existe && !propio {
		return fallo("ENLACE_AJENO", "%s no lo puso el instalador; quítalo o muévelo y repite", i.enlace())
	}
	return nil
}

// enlacePropio dice si hay algo en el sitio del enlace y si es un enlace a
// una versión guardada en la raíz.
func (i *Instalador) enlacePropio() (propio, existe bool) {
	return i.enlaceDentro(i.enlace(), filepath.Join(i.Raiz, "versiones"))
}

// =============================================================================
// [FLOW] APLICAR
// =============================================================================

// Aplicar baja la versión del plan, la comprueba y la pone en uso. Si algo
// falla, la instalación de antes queda como estaba.
func (i *Instalador) Aplicar(ctx context.Context, plan Plan) error {
	if err := i.enlaceLibre(); err != nil {
		return err
	}
	version := plan.Entrega.Version.String()
	if err := os.MkdirAll(i.Raiz, 0o755); err != nil {
		return err
	}
	// Lo que dejó a medias una instalación que se cortó.
	if restos, err := filepath.Glob(filepath.Join(i.Raiz, "descarga-*")); err == nil {
		for _, resto := range restos {
			os.RemoveAll(resto)
		}
	}
	// MOTIVO -> Se baja dentro de la raíz para que ponerlo en su sitio sea un
	// cambio de nombre en el mismo disco.
	area, err := os.MkdirTemp(i.Raiz, "descarga-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(area)

	nuevo := filepath.Join(area, "nubeiro")
	suma, err := i.bajar(ctx, plan.Entrega.Binario.URL, nuevo)
	if err != nil {
		return err
	}
	esperada, err := i.sumaPublicada(ctx, plan.Entrega)
	if err != nil {
		return err
	}
	if suma != esperada {
		return fallo("SUMA_INCORRECTA", "el SHA-256 de %s no es el publicado; no se instala", plan.Entrega.Binario.Nombre)
	}
	if err := os.Chmod(nuevo, 0o755); err != nil {
		return err
	}
	if dice, err := i.Arranca(ctx, nuevo); err != nil {
		return fallo("NO_ARRANCA", "la versión %s no arranca en este equipo: %v", version, err)
	} else if strings.TrimSpace(dice) != "nubeiro "+version {
		return fallo("NO_ARRANCA", "lo descargado dice «%s» y se esperaba «nubeiro %s»", strings.TrimSpace(dice), version)
	}

	destino := i.binario(version)
	if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return err
	}
	if err := os.Rename(nuevo, destino); err != nil {
		return err
	}
	if err := i.enlazar(destino); err != nil {
		return err
	}

	estado, _, _ := i.Estado()
	siguiente := Estado{Version: version, Canal: plan.Canal, Anterior: estado.Anterior}
	if estado.Version != "" && estado.Version != version {
		siguiente.Anterior = estado.Version
	}
	if siguiente.Anterior == version {
		siguiente.Anterior = ""
	}
	if err := i.escribirEstado(siguiente); err != nil {
		return err
	}
	i.podar(siguiente)
	return nil
}

// enlazar apunta el enlace al binario cambiándolo de una vez.
func (i *Instalador) enlazar(binario string) error {
	if err := os.MkdirAll(i.Enlaces, 0o755); err != nil {
		return err
	}
	provisional := i.enlace() + ".nuevo"
	os.Remove(provisional)
	if err := os.Symlink(binario, provisional); err != nil {
		return err
	}
	if err := os.Rename(provisional, i.enlace()); err != nil {
		os.Remove(provisional)
		return err
	}
	return nil
}

// podar borra las versiones guardadas que no son la que está en uso ni la
// anterior.
func (i *Instalador) podar(e Estado) {
	dirs, err := os.ReadDir(filepath.Join(i.Raiz, "versiones"))
	if err != nil {
		return
	}
	for _, d := range dirs {
		if d.Name() != e.Version && d.Name() != e.Anterior {
			os.RemoveAll(filepath.Join(i.Raiz, "versiones", d.Name()))
		}
	}
}

// =============================================================================
// [FLOW] VOLVER Y DESINSTALAR
// =============================================================================

// Volver pone en uso la versión anterior, que pasa a ser la actual.
func (i *Instalador) Volver() (Estado, error) {
	estado, hay, err := i.Estado()
	if err != nil {
		return Estado{}, err
	}
	if !hay {
		return Estado{}, fallo("SIN_INSTALACION", "este nubeiro no viene del instalador: no hay %s", i.archivoEstado())
	}
	if estado.Anterior == "" {
		return Estado{}, fallo("SIN_ANTERIOR", "no hay una versión anterior guardada")
	}
	if _, err := os.Stat(i.binario(estado.Anterior)); err != nil {
		return Estado{}, fallo("SIN_ANTERIOR", "la versión anterior, %s, ya no está en %s", estado.Anterior, i.Raiz)
	}
	if err := i.enlaceLibre(); err != nil {
		return Estado{}, err
	}
	if err := i.enlazar(i.binario(estado.Anterior)); err != nil {
		return Estado{}, err
	}
	siguiente := Estado{Version: estado.Anterior, Canal: estado.Canal, Anterior: estado.Version}
	return siguiente, i.escribirEstado(siguiente)
}

// Desinstalar quita el enlace, las versiones guardadas y los programas que
// instaló nubeiro, y dice qué quitó.
// No toca la configuración ni las ejecuciones.
func (i *Instalador) Desinstalar() ([]string, error) {
	var quitado []string
	if propio, existe := i.enlacePropio(); existe && propio {
		if err := os.Remove(i.enlace()); err != nil {
			return quitado, err
		}
		quitado = append(quitado, i.enlace())
	}
	// Los enlaces de los programas que instaló nubeiro se van con ellos.
	for _, enlace := range i.enlacesHacia(filepath.Join(i.Raiz, "programas")) {
		if err := os.Remove(enlace); err != nil {
			return quitado, err
		}
		quitado = append(quitado, enlace)
	}
	if _, err := os.Stat(i.Raiz); err == nil {
		if err := os.RemoveAll(i.Raiz); err != nil {
			return quitado, err
		}
		quitado = append(quitado, i.Raiz)
	}
	return quitado, nil
}

// =============================================================================
// [DATA] RED
// =============================================================================

// maxBinario corta una descarga que no puede ser nubeiro.
const maxBinario = 200 << 20

// URLSegura deja pasar HTTPS y, para las pruebas, este mismo equipo. Vale
// también para las redirecciones de una descarga.
func URLSegura(direccion string) error {
	u, err := url.Parse(direccion)
	if err == nil {
		equipo := u.Hostname()
		if u.Scheme == "https" || (u.Scheme == "http" && (equipo == "127.0.0.1" || equipo == "localhost")) {
			return nil
		}
	}
	return fallo("URL_INSEGURA", "solo se descarga por HTTPS: %s", direccion)
}

func (i *Instalador) pedir(ctx context.Context, direccion string) (*http.Response, error) {
	if err := URLSegura(direccion); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", i.Agente)
	req.Header.Set("Accept", "application/vnd.github+json, application/octet-stream")
	resp, err := i.Cliente.Do(req)
	if err != nil {
		return nil, fallo("SIN_RED", "no se pudo pedir %s: %v", direccion, err)
	}
	return resp, nil
}

// pedirJSON pide algo a la API de releases. hallado es falso con un 404.
func (i *Instalador) pedirJSON(ctx context.Context, camino string, destino any) (hallado bool, err error) {
	direccion := strings.TrimRight(i.API, "/") + "/repos/" + i.Repo + camino
	resp, err := i.pedir(ctx, direccion)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return false, nil
	case resp.StatusCode != http.StatusOK:
		return false, fallo("SIN_RED", "%s contestó %s", direccion, resp.Status)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<20)).Decode(destino); err != nil {
		return false, fallo("SIN_RED", "%s no contestó lo esperado: %v", direccion, err)
	}
	return true, nil
}

// bajar guarda una descarga en ruta y devuelve su SHA-256.
func (i *Instalador) bajar(ctx context.Context, direccion, ruta string) (string, error) {
	resp, err := i.pedir(ctx, direccion)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fallo("SIN_RED", "%s contestó %s", direccion, resp.Status)
	}
	f, err := os.OpenFile(ruta, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxBinario+1))
	if cierre := f.Close(); err == nil {
		err = cierre
	}
	if err != nil {
		return "", fallo("SIN_RED", "la descarga de %s se cortó: %v", direccion, err)
	}
	if n > maxBinario {
		return "", fallo("SIN_RED", "%s pesa más de lo que puede pesar nubeiro", direccion)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// sumaPublicada lee el .sha256: «<64 hex>  <nombre del binario>».
func (i *Instalador) sumaPublicada(ctx context.Context, e Entrega) (string, error) {
	resp, err := i.pedir(ctx, e.Suma.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fallo("SIN_RED", "%s contestó %s", e.Suma.URL, resp.Status)
	}
	datos, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if err != nil {
		return "", fallo("SIN_RED", "la descarga de %s se cortó: %v", e.Suma.URL, err)
	}
	campos := strings.Fields(string(datos))
	if len(campos) != 2 || len(campos[0]) != 64 || strings.TrimPrefix(campos[1], "*") != e.Binario.Nombre {
		return "", fallo("SUMA_INCORRECTA", "%s no es la suma de %s; no se instala", e.Suma.Nombre, e.Binario.Nombre)
	}
	if _, err := hex.DecodeString(campos[0]); err != nil {
		return "", fallo("SUMA_INCORRECTA", "%s no es la suma de %s; no se instala", e.Suma.Nombre, e.Binario.Nombre)
	}
	return strings.ToLower(campos[0]), nil
}

// ArrancaDeVerdad lanza «<binario> version» con un tiempo máximo.
func ArrancaDeVerdad(ctx context.Context, binario string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, 15*time.Second)
	defer cancelar()
	salida, err := exec.CommandContext(ctx, binario, "version").Output()
	return string(salida), err
}

// escribirDeUnaVez escribe a un archivo provisional y lo cambia de nombre.
func escribirDeUnaVez(ruta string, datos []byte) error {
	provisional := ruta + ".nuevo"
	if err := os.WriteFile(provisional, datos, 0o644); err != nil {
		return err
	}
	return os.Rename(provisional, ruta)
}
