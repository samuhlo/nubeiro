// =============================================================================
// [CORE] EMULADOR
// Arranca, para y mira el emulador de una nube. El emulador no corre en el
// equipo donde se usa nubeiro sino en el del homelab, al que se entra por ssh
// (ADR 0008). Todo lo que hace este motor es lanzar las órdenes de
// emulador.yaml: aquí no hay nada de docker, de ssh ni de ninguna nube.
//
// Las órdenes de la imagen y del contenedor van a ese equipo; la salud, el
// perfil, la siembra y el quién soy salen de este, por el túnel, con las
// claves y el certificado de cada arranque traídos aquí.
// =============================================================================

package emulador

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Equipo es cómo es el equipo donde corre el emulador.
type Equipo struct {
	Home string
	SO   string // linux, darwin
	Arq  string // amd64, arm64
	UID  int
	GID  int
}

// Motor maneja el emulador de un proveedor.
type Motor struct {
	Def       archivo.Emulador
	Proveedor archivo.Proveedor
	// Lanzador es el de siempre, con su guardia: por él salen la siembra y el
	// «quién soy». Libre no la lleva: por él van las órdenes del propio
	// emulador y las que escriben el perfil, que es lo que la guardia mira.
	Lanzador orden.Lanzador
	Libre    orden.Lanzador
	Home     string // el de este equipo: aquí quedan las claves traídas
	Hay      func(programa string) bool
	Dormir   func(ctx context.Context, d time.Duration) error
	Ahora    func() time.Time
	Leer     func(ruta string) ([]byte, error)
	Escribir func(ruta string, datos []byte) error // deja aquí un fichero traído
	Quitar   func(ruta string) error
	// Zocalo es el fichero por el que se maneja el túnel.
	Zocalo string
	// Conocido: ya hay guardado un contexto de emulador con ese perfil, así
	// que el perfil es suyo y se puede rehacer.
	Conocido bool
	// Progreso recibe lo que tarda, mientras pasa; Hecho, cada paso según
	// termina. Sin ellos, todo llega al final.
	Progreso func(clave, texto string)
	Hecho    func(contexto.Paso)

	alla *Equipo // el equipo del emulador, una vez preguntado
}

// En es el equipo donde corre el emulador, con el nombre con el que se entra.
func (m *Motor) En() string { return m.Def.Equipo }

// Origen es de dónde salen las filas del emulador: el programa que lo maneja.
func (m *Motor) Origen() string { return programaDe(m.Def.Contenedor.Corre) }

// Claves son las claves de los pasos de arrancar, en su orden: quien los
// pinta según llegan sabe así su ancho de antemano.
func (m *Motor) Claves() []string {
	claves := []string{"imagen", "emulador", "túnel", "salud", "perfil"}
	for _, s := range m.Def.Siembra {
		claves = append(claves, s.Titulo)
	}
	return append(claves, "contexto")
}

// Fallo es algo que no dejó terminar, con el código fijo de su línea [ERR].
type Fallo struct {
	Codigo string
	Clave  string // «paso» o «programa»
	Valor  string
	Razon  string
}

func (f *Fallo) Error() string { return f.Codigo + ": " + f.Razon }

// cada es lo que se espera entre dos miradas a la salud.
const cada = 500 * time.Millisecond

// -----------------------------------------------------------------------------
// ÓRDENES
// -----------------------------------------------------------------------------

// valores son las sustituciones de las órdenes que se lanzan en este equipo.
func (m *Motor) valores() map[string]string { return m.valoresDe(Equipo{Home: m.Home}) }

// valoresDe son las sustituciones vistas desde un equipo: su home, su
// arquitectura y su usuario.
func (m *Motor) valoresDe(eq Equipo) map[string]string {
	d := m.Def
	v := map[string]string{
		"home":       eq.Home,
		"puerto":     strconv.Itoa(d.Puerto),
		"imagen":     d.Imagen.Nombre,
		"contenedor": d.Contenedor.Nombre,
		"memoria":    d.Contenedor.Memoria,
		"reposo":     strconv.Itoa(d.Contenedor.Reposo),
		"paquete":    d.Imagen.Paquete[eq.Arq],
		"perfil":     d.Contexto,
		"region":     d.Region,
		"uid":        strconv.Itoa(eq.UID),
		"gid":        strconv.Itoa(eq.GID),
		"equipo":     m.En(),
		"zocalo":     m.Zocalo,
	}
	if d.Remoto.Memoria != "" {
		v["memoria"] = d.Remoto.Memoria
	}
	v["carpeta"] = cambiar(d.Carpeta, v)
	v["ficheros"] = cambiar(d.Ficheros, v)
	return v
}

func cambiar(texto string, v map[string]string) string {
	for k, x := range v {
		texto = strings.ReplaceAll(texto, "{"+k+"}", x)
	}
	return texto
}

// args parte una orden del archivo y la sustituye argumento a argumento, para
// que una ruta con espacios siga siendo un solo argumento. «{usuario}» son
// varios, o ninguno, según el sistema del equipo.
func (m *Motor) args(plantilla string) ([]string, error) {
	return m.argsDe(plantilla, Equipo{Home: m.Home}, nil)
}

func (m *Motor) argsDe(plantilla string, eq Equipo, mas map[string]string) ([]string, error) {
	partes, err := orden.Partir(plantilla)
	if err != nil {
		return nil, err
	}
	v := m.valoresDe(eq)
	for k, x := range mas {
		v[k] = x
	}
	var out []string
	for _, p := range partes {
		if p == "{usuario}" {
			out = append(out, strings.Fields(cambiar(m.Def.Contenedor.Usuario[eq.SO], v))...)
			continue
		}
		out = append(out, cambiar(p, v))
	}
	return out, nil
}

// lanzar lanza una orden del archivo y devuelve también cómo se enseña.
func (m *Motor) lanzar(ctx context.Context, plantilla string, entrada []byte) (orden.Respuesta, string, error) {
	args, err := m.args(plantilla)
	if err != nil {
		return orden.Respuesta{}, plantilla, err
	}
	mostrada := orden.Mostrar(args, nil)
	r, err := m.Libre.Lanzar(ctx, orden.Peticion{Args: args, Entrada: entrada})
	return r, mostrada, err
}

// -----------------------------------------------------------------------------
// EN OTRO EQUIPO
// -----------------------------------------------------------------------------

// marcaEntrada cierra, en el guion que va a otro equipo, lo que una orden
// lleva por su entrada.
const marcaEntrada = "NUBEIRO"

// equipoDeAlla pregunta, una vez, cómo es el equipo donde corre.
func (m *Motor) equipoDeAlla(ctx context.Context) (Equipo, error) {
	if m.alla != nil {
		return *m.alla, nil
	}
	r, _, err := m.guion(ctx, m.Def.Remoto.ComoEs, "")
	lineas := strings.Split(strings.TrimSpace(string(r.Salida)), "\n")
	if err != nil || r.Codigo != 0 || len(lineas) < 5 {
		motivo := razon(r, err)
		if err == nil && r.Codigo == 0 {
			motivo = "no dice cómo es: contestó «" + strings.TrimSpace(string(r.Salida)) + "»"
		}
		return Equipo{}, &Fallo{Codigo: "EQUIPO_NO_CONTESTA", Clave: "equipo", Valor: m.En(), Razon: ultimaLinea(motivo)}
	}
	eq := Equipo{Home: lineas[0], SO: strings.ToLower(lineas[1]), Arq: lineas[2]}
	switch eq.Arq {
	case "x86_64":
		eq.Arq = "amd64"
	case "aarch64":
		eq.Arq = "arm64"
	}
	eq.UID, _ = strconv.Atoi(lineas[3])
	eq.GID, _ = strconv.Atoi(lineas[4])
	m.alla = &eq
	return eq, nil
}

// guion manda un guion de sh al otro equipo por la entrada de la orden de
// «remoto.lanza», con su camino delante. Devuelve también cómo se enseña:
// una línea que, copiada, hace lo mismo.
func (m *Motor) guion(ctx context.Context, linea, entrada string) (orden.Respuesta, string, error) {
	args, err := m.args(m.Def.Remoto.Lanza)
	if err != nil {
		return orden.Respuesta{}, linea, err
	}
	camino := ""
	if c := m.Def.Remoto.Camino; c != "" {
		camino = "export PATH=" + c + ":$PATH"
	}
	texto := linea
	if entrada != "" {
		texto += " <<'" + marcaEntrada + "'\n" + strings.TrimRight(entrada, "\n") + "\n" + marcaEntrada
	}
	mostrada := orden.Mostrar(args, nil) + " <<<" + orden.Mostrar([]string{strings.TrimPrefix(camino+"; "+linea, "; ")}, nil)
	if camino != "" {
		texto = camino + "\n" + texto
	}
	r, err := m.Libre.Lanzar(ctx, orden.Peticion{Args: args, Entrada: []byte(texto + "\n")})
	return r, mostrada, err
}

// lanzarAlla lanza una orden del archivo donde corre el emulador: aquí, tal
// cual; en otro equipo, como guion y con los valores de allí.
func (m *Motor) lanzarAlla(ctx context.Context, plantilla string, entrada []byte) (orden.Respuesta, string, error) {
	return m.lanzarAllaCon(ctx, plantilla, entrada, nil)
}

func (m *Motor) lanzarAllaCon(ctx context.Context, plantilla string, entrada []byte, mas map[string]string) (orden.Respuesta, string, error) {
	eq, err := m.equipoDeAlla(ctx)
	if err != nil {
		return orden.Respuesta{}, plantilla, err
	}
	args, err := m.argsDe(plantilla, eq, mas)
	if err != nil {
		return orden.Respuesta{}, plantilla, err
	}
	return m.guion(ctx, orden.Mostrar(args, nil), string(entrada))
}

// programasDeAlla son los programas de las órdenes que corren en el otro equipo.
func (m *Motor) programasDeAlla() []string {
	d := m.Def
	var out []string
	for _, o := range append([]string{d.Imagen.Hay, d.Imagen.Construye, d.Contenedor.Corre, d.Contenedor.Arranca, d.Contenedor.Para}, append(d.Contenedor.Prepara, d.Remoto.Lee)...) {
		if p := programaDe(o); p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// tunelAbierto dice si el túnel está abierto.
func (m *Motor) tunelAbierto(ctx context.Context) (bool, string) {
	r, mostrada, err := m.lanzar(ctx, m.Def.Remoto.Tunel.Esta, nil)
	return err == nil && r.Codigo == 0, mostrada
}

func (m *Motor) dondeTunel() string {
	return "127.0.0.1:" + strconv.Itoa(m.Def.Puerto) + " → " + m.En()
}

// tunel deja abierto el túnel por el que llega el puerto del emulador.
func (m *Motor) tunel(ctx context.Context) (contexto.Paso, error) {
	p := contexto.Paso{Clave: "túnel", Origen: programaDe(m.Def.Remoto.Tunel.Abre)}
	abierto, mostrada := m.tunelAbierto(ctx)
	p.Orden = mostrada
	if abierto {
		p.Valor = "ya estaba abierto · " + m.dondeTunel()
		return p, nil
	}
	r, mostrada, err := m.lanzar(ctx, m.Def.Remoto.Tunel.Abre, nil)
	p.Orden += "\n" + mostrada
	if err != nil || r.Codigo != 0 {
		return p, &Fallo{Codigo: "TUNEL_NO_ABRE", Clave: "paso", Valor: "túnel", Razon: primeraLinea(razon(r, err))}
	}
	p.Valor = "abierto · " + m.dondeTunel()
	return p, nil
}

// cerrarTunel cierra el túnel si está abierto y quita de aquí lo traído: son
// las claves de un arranque que ya no existe.
func (m *Motor) cerrarTunel(ctx context.Context) contexto.Paso {
	p := contexto.Paso{Clave: "túnel", Origen: programaDe(m.Def.Remoto.Tunel.Cierra)}
	for _, f := range m.Def.Remoto.Trae {
		if m.Quitar != nil {
			m.Quitar(m.valores()["ficheros"] + "/" + f)
		}
	}
	abierto, mostrada := m.tunelAbierto(ctx)
	p.Orden = mostrada
	if !abierto {
		p.Estado, p.Valor = contexto.PasoNota, "ya estaba cerrado"
		return p
	}
	_, mostrada, _ = m.lanzar(ctx, m.Def.Remoto.Tunel.Cierra, nil)
	p.Orden += "\n" + mostrada
	p.Valor = "cerrado"
	return p
}

// traer se trae del otro equipo los ficheros de este arranque. Dice si están
// todos: recién arrancado, el emulador aún puede no haberlos escrito.
func (m *Motor) traer(ctx context.Context) bool {
	eq, err := m.equipoDeAlla(ctx)
	if err != nil {
		return false
	}
	alla, aqui := m.valoresDe(eq)["ficheros"], m.valores()["ficheros"]
	for _, f := range m.Def.Remoto.Trae {
		r, _, err := m.lanzarAllaCon(ctx, m.Def.Remoto.Lee, nil, map[string]string{"fichero": alla + "/" + f})
		if err != nil || r.Codigo != 0 || len(r.Salida) == 0 {
			return false
		}
		if err := m.Escribir(aqui+"/"+f, r.Salida); err != nil {
			return false
		}
	}
	return true
}

func primeraLinea(texto string) string {
	linea, _, _ := strings.Cut(strings.TrimSpace(texto), "\n")
	return strings.TrimSpace(linea)
}

func razon(r orden.Respuesta, err error) string {
	if err != nil {
		return err.Error()
	}
	if t := strings.TrimSpace(string(r.Error)); t != "" {
		return t
	}
	return fmt.Sprintf("salida %d sin mensaje", r.Codigo)
}

// faltan mira que estén los programas que el emulador usa: aquí los de
// llegar hasta su equipo y mirar su salud, y allí los suyos.
func (m *Motor) faltan(ctx context.Context) error {
	falta := func(p, donde string) error {
		return &Fallo{Codigo: "FALTA_PROGRAMA", Clave: "programa", Valor: p, Razon: "«" + p + "» no está instalado" + donde + " y el emulador lo necesita"}
	}
	for _, p := range []string{programaDe(m.Def.Remoto.Lanza), programaDe(m.Def.Remoto.Tunel.Abre), programaDe(m.Def.Salud.Orden)} {
		if m.Hay != nil && !m.Hay(p) {
			return falta(p, "")
		}
	}
	eq, err := m.equipoDeAlla(ctx)
	if err != nil {
		return err
	}
	r, _, err := m.guion(ctx, "for p in "+strings.Join(m.programasDeAlla(), " ")+`; do command -v "$p" >/dev/null || echo "$p"; done`, "")
	if err != nil || r.Codigo != 0 {
		return &Fallo{Codigo: "EQUIPO_NO_CONTESTA", Clave: "equipo", Valor: m.En(), Razon: ultimaLinea(razon(r, err))}
	}
	if p := primeraLinea(string(r.Salida)); p != "" {
		return falta(p, " en "+m.En())
	}
	if m.Def.Imagen.Paquete[eq.Arq] == "" {
		return &Fallo{Codigo: "EMULADOR_NO_ARRANCA", Clave: "paso", Valor: "imagen", Razon: "no hay paquete del emulador para un equipo " + eq.Arq}
	}
	return nil
}

// -----------------------------------------------------------------------------
// MIRAR
// -----------------------------------------------------------------------------

// Contexto es el contexto del emulador, como queda guardado.
func (m *Motor) Contexto() contexto.Contexto {
	return contexto.Contexto{Nombre: m.Def.Contexto, Guardado: contexto.Guardado{
		Proveedor: m.Proveedor.Proveedor, Perfil: m.Def.Contexto, Region: m.Def.Region, Clase: m.Def.Clase,
	}}
}

// progreso avisa de algo que tarda, mientras pasa.
func (m *Motor) progreso(clave, texto string) {
	if m.Progreso != nil {
		m.Progreso(clave, texto)
	}
}

// apunta suma un paso hecho y lo avisa: quien mira lo ve según termina.
func (m *Motor) apunta(pasos *[]contexto.Paso, p ...contexto.Paso) {
	*pasos = append(*pasos, p...)
	if m.Hecho != nil {
		for _, x := range p {
			m.Hecho(x)
		}
	}
}

// corre dice si el contenedor está en marcha.
func (m *Motor) corre(ctx context.Context) (bool, string, error) {
	r, mostrada, err := m.lanzarAlla(ctx, m.Def.Contenedor.Corre, nil)
	if err != nil || r.Codigo != 0 {
		return false, mostrada, &Fallo{Codigo: "EMULADOR_NO_SE_MIRA", Clave: "paso", Valor: "emulador", Razon: razon(r, err)}
	}
	return strings.TrimSpace(string(r.Salida)) != "", mostrada, nil
}

// version es la del emulador de la imagen; vacía si no se sabe.
func (m *Motor) version(ctx context.Context) string {
	v := m.Def.Imagen.Version
	if v.Orden == "" || v.Patron == "" {
		return ""
	}
	re, err := regexp.Compile(v.Patron)
	if err != nil {
		return ""
	}
	r, _, err := m.lanzarAlla(ctx, v.Orden, nil)
	if err != nil || r.Codigo != 0 {
		return ""
	}
	if g := re.FindStringSubmatch(string(r.Salida) + string(r.Error)); len(g) > 1 {
		return g[1]
	}
	return ""
}

func (m *Motor) titulo(ctx context.Context) string {
	t := m.Def.Titulo
	if v := m.version(ctx); v != "" {
		t += " " + v
	}
	return t + " · en " + m.En()
}

// sano mira la salud una vez.
func (m *Motor) sano(ctx context.Context) (bool, string) {
	r, mostrada, err := m.lanzar(ctx, m.Def.Salud.Orden, nil)
	return err == nil && r.Codigo == 0 && strings.TrimSpace(string(r.Salida)) == m.Def.Salud.Dice, mostrada
}

func (m *Motor) direccion() string { return "https://127.0.0.1:" + strconv.Itoa(m.Def.Puerto) }

const comoArrancar = "«nubeiro emulador arrancar»"

// Estado dice si corre, si contesta y si el contexto está al día. No cambia nada.
func (m *Motor) Estado(ctx context.Context) ([]contexto.Paso, error) {
	if err := m.faltan(ctx); err != nil {
		return nil, err
	}
	origen := m.Origen()
	corre, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, err
	}
	if !corre {
		return []contexto.Paso{{Estado: contexto.PasoNota, Clave: "emulador", Valor: "parado en " + m.En() + " · arráncalo con " + comoArrancar, Origen: origen, Orden: mostrada}}, nil
	}
	pasos := []contexto.Paso{{Clave: "emulador", Valor: "en marcha · " + m.titulo(ctx), Origen: origen, Orden: mostrada}}
	tunel := contexto.Paso{Clave: "túnel", Origen: programaDe(m.Def.Remoto.Tunel.Esta)}
	abierto, mostrada := m.tunelAbierto(ctx)
	tunel.Orden, tunel.Valor = mostrada, "abierto · "+m.dondeTunel()
	if !abierto {
		tunel.Estado, tunel.Valor = contexto.PasoNota, "cerrado · se repone con "+comoArrancar
	}
	pasos = append(pasos, tunel)
	salud := contexto.Paso{Clave: "salud", Origen: programaDe(m.Def.Salud.Orden)}
	sano, mostrada := m.sano(ctx)
	salud.Orden = mostrada
	if sano {
		salud.Valor = m.Def.Salud.Dice + " · " + m.direccion()
	} else {
		salud.Estado, salud.Valor = contexto.PasoNota, "no contesta en "+m.direccion()
	}
	pasos = append(pasos, salud)
	c := m.Contexto()
	s := contexto.MirarSesion(ctx, m.Lanzador, m.Proveedor, c, m.Ahora())
	p := contexto.Paso{Clave: "contexto", Valor: contexto.Linea(c, s), Origen: m.Proveedor.QuienSoy.Origen, Orden: s.Orden}
	if s.Estado != contexto.Conectado {
		p.Estado, p.Valor = contexto.PasoNota, p.Valor+" · ponlo al día con "+comoArrancar
	}
	return append(pasos, p), nil
}

// Doctor mira, sin arrancar nada, si el equipo puede con el emulador: sus
// programas y la imagen. Devuelve lo que se ve y, si falta algo, el fallo.
func (m *Motor) Doctor(ctx context.Context) (string, error) {
	if err := m.faltan(ctx); err != nil {
		return "", err
	}
	if r, _, err := m.lanzarAlla(ctx, m.Def.Imagen.Hay, nil); err != nil || r.Codigo != 0 {
		return m.Def.Titulo + " · imagen sin construir: se hace al arrancar", nil
	}
	return m.titulo(ctx) + " · imagen " + m.Def.Imagen.Nombre, nil
}

func programaDe(linea string) string {
	if campos := strings.Fields(linea); len(campos) > 0 {
		return campos[0]
	}
	return ""
}

// -----------------------------------------------------------------------------
// ARRANCAR
// -----------------------------------------------------------------------------

// Arrancar deja el emulador en marcha y su contexto al día. Si ya corría,
// solo repone el perfil; si no, construye la imagen que falte, lo arranca,
// espera a que conteste, escribe el perfil y siembra. Devuelve lo que hay
// que guardar del contexto.
func (m *Motor) Arrancar(ctx context.Context, reconstruir bool) ([]contexto.Paso, contexto.Guardado, error) {
	c := m.Contexto()
	if err := m.faltan(ctx); err != nil {
		return nil, c.Guardado, err
	}
	// BLINDAJE -> Un perfil con ese nombre que nubeiro no puso y que no apunta
	// aquí es de otra cosa, quizá con claves de verdad: no se pisa.
	if clase := m.Proveedor.Contextos.Clases[m.Def.Clase]; !m.Conocido && contexto.PerfilAjeno(ctx, m.Libre, m.Proveedor, clase, c.Perfil) {
		return nil, c.Guardado, &Fallo{Codigo: "EMULADOR_SIN_PERFIL", Clave: "paso", Valor: "perfil",
			Razon: "ya hay un perfil «" + c.Perfil + "» que no es de un emulador y nubeiro no lo pisa; bórralo o renómbralo en " + m.Def.Perfil.Donde}
	}
	origen := m.Origen()
	var pasos []contexto.Paso
	corria, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, c.Guardado, err
	}
	if corria {
		m.apunta(&pasos, contexto.Paso{Clave: "emulador", Valor: "ya estaba en marcha · " + m.titulo(ctx), Origen: origen, Orden: mostrada})
	} else {
		p, err := m.imagen(ctx, reconstruir)
		if err != nil {
			return pasos, c.Guardado, err
		}
		m.apunta(&pasos, p)
		var mostradas []string
		for _, plantilla := range append(append([]string{}, m.Def.Contenedor.Prepara...), m.Def.Contenedor.Arranca) {
			r, mostrada, err := m.lanzarAlla(ctx, plantilla, nil)
			mostradas = append(mostradas, mostrada)
			if err != nil || r.Codigo != 0 {
				return pasos, c.Guardado, &Fallo{Codigo: "EMULADOR_NO_ARRANCA", Clave: "paso", Valor: "emulador", Razon: razon(r, err)}
			}
		}
		m.apunta(&pasos, contexto.Paso{Clave: "emulador", Valor: "en marcha · " + m.titulo(ctx), Origen: origen, Orden: strings.Join(mostradas, "\n")})
	}

	tunel, err := m.tunel(ctx)
	if err != nil {
		// GUARD -> Sin túnel no se llega a él: lo que arrancó este motor no
		// se queda encendido en el otro equipo.
		var f *Fallo
		if !corria && errors.As(err, &f) {
			m.lanzarAlla(ctx, m.Def.Contenedor.Para, nil)
			f.Razon += "; el emulador se ha parado"
		}
		return pasos, c.Guardado, err
	}
	m.apunta(&pasos, tunel)

	p, err := m.esperar(ctx, !corria)
	if err != nil {
		return pasos, c.Guardado, err
	}
	m.apunta(&pasos, p)

	if p, err = m.perfil(ctx, c); err != nil {
		return pasos, c.Guardado, err
	}
	m.apunta(&pasos, p)

	// MOTIVO -> Solo se siembra lo recién arrancado: en uno que ya corría,
	// lo sembrado sigue ahí y crearlo otra vez fallaría.
	if !corria {
		sembrado, err := m.sembrar(ctx, c)
		m.apunta(&pasos, sembrado...)
		if err != nil {
			return pasos, c.Guardado, err
		}
	}

	s := contexto.MirarSesion(ctx, m.Lanzador, m.Proveedor, c, m.Ahora())
	if s.Estado != contexto.Conectado {
		motivo := s.Texto()
		if s.Motivo != "" {
			motivo = s.Motivo
		}
		return pasos, c.Guardado, &Fallo{Codigo: "EMULADOR_SIN_PERFIL", Clave: "paso", Valor: "contexto", Razon: "arrancado, pero su perfil no vale: " + motivo}
	}
	c.Cuenta = s.Cuenta
	m.apunta(&pasos, contexto.Paso{Clave: "contexto", Origen: m.Proveedor.QuienSoy.Origen, Orden: s.Orden, Valor: contexto.Linea(c, s)})
	return pasos, c.Guardado, nil
}

// imagen construye la imagen si falta o si se pide.
func (m *Motor) imagen(ctx context.Context, reconstruir bool) (contexto.Paso, error) {
	d := m.Def.Imagen
	p := contexto.Paso{Clave: "imagen", Origen: programaDe(d.Construye)}
	r, mostrada, err := m.lanzarAlla(ctx, d.Hay, nil)
	p.Orden = mostrada
	if err == nil && r.Codigo == 0 && !reconstruir {
		p.Valor = d.Nombre + " · ya construida"
		return p, nil
	}
	m.progreso("imagen", "construyendo "+d.Nombre+" en "+m.En()+": baja el paquete y tarda un minuto")
	eq, err := m.equipoDeAlla(ctx)
	if err != nil {
		return p, err
	}
	dockerfile := cambiar(d.Dockerfile, m.valoresDe(eq))
	r, mostrada, err = m.lanzarAlla(ctx, d.Construye, []byte(dockerfile))
	p.Orden += "\n" + mostrada
	if err != nil || r.Codigo != 0 {
		return p, &Fallo{Codigo: "EMULADOR_NO_SE_CONSTRUYE", Clave: "paso", Valor: "imagen", Razon: ultimaLinea(razon(r, err))}
	}
	p.Valor = d.Nombre + " · construida"
	return p, nil
}

func ultimaLinea(texto string) string {
	lineas := strings.Split(strings.TrimSpace(texto), "\n")
	return strings.TrimSpace(lineas[len(lineas)-1])
}

// esperar mira la salud hasta que conteste. Si lo arrancó este motor y no
// contesta, lo para: no deja un contenedor a medias.
func (m *Motor) esperar(ctx context.Context, propio bool) (contexto.Paso, error) {
	p := contexto.Paso{Clave: "salud", Origen: programaDe(m.Def.Salud.Orden)}
	espera := m.Def.Salud.Espera
	if espera <= 0 {
		espera = 30 * time.Second
	}
	// La salud se mira con el certificado de este arranque: primero hay que
	// traerlo, y recién arrancado puede no estar escrito todavía.
	traido := false
	for llevado := time.Duration(0); ; llevado += cada {
		if llevado == cada {
			m.progreso("salud", "esperando a que conteste")
		}
		traido = traido || m.traer(ctx)
		sano, mostrada := false, ""
		if traido {
			sano, mostrada = m.sano(ctx)
		}
		p.Orden = mostrada
		if sano {
			p.Valor = m.Def.Salud.Dice + " · " + m.direccion()
			return p, nil
		}
		if llevado >= espera {
			break
		}
		if err := m.Dormir(ctx, cada); err != nil {
			return p, err
		}
	}
	motivo := fmt.Sprintf("no contestó en %d s", int(espera.Seconds()))
	if propio {
		if m.Def.Contenedor.Registro != "" {
			if r, _, err := m.lanzarAlla(ctx, m.Def.Contenedor.Registro, nil); err == nil {
				if dijo := ultimaLinea(string(r.Salida) + string(r.Error)); dijo != "" {
					motivo += ": " + dijo
				}
			}
		}
		m.lanzarAlla(ctx, m.Def.Contenedor.Para, nil)
		m.cerrarTunel(ctx)
		motivo += "; se ha parado"
	}
	return p, &Fallo{Codigo: "EMULADOR_NO_CONTESTA", Clave: "paso", Valor: "salud", Razon: motivo}
}

// perfil escribe en el perfil del programa las claves y el certificado de
// este arranque.
func (m *Motor) perfil(ctx context.Context, c contexto.Contexto) (contexto.Paso, error) {
	d := m.Def.Perfil
	v := m.valores()
	ruta := cambiar(d.Credenciales, v)
	mal := func(motivo string) (contexto.Paso, error) {
		return contexto.Paso{}, &Fallo{Codigo: "EMULADOR_SIN_PERFIL", Clave: "paso", Valor: "perfil", Razon: motivo}
	}
	datos, err := m.Leer(ruta)
	if err != nil {
		return mal("no se leen las claves de este arranque: " + err.Error() + " · si lo arrancó otro, «nubeiro emulador vaciar» lo deja tuyo")
	}
	pegado, err := contexto.LeerPegado(string(datos), d.Claves)
	if err != nil {
		return mal(strings.Replace(err.Error(), "en lo pegado", "en "+ruta, 1))
	}
	p, ok := contexto.EscribirPerfil(ctx, m.Libre, archivo.Conectar{Donde: d.Donde, Claves: d.Claves, Escribe: d.Escribe}, c, pegado, v)
	if !ok {
		return mal(p.Razon)
	}
	p.Clave, p.Valor = "perfil", "claves y certificado de este arranque en «"+c.Perfil+"»"
	return p, nil
}

// sembrar crea lo que el archivo dice que tiene que haber.
func (m *Motor) sembrar(ctx context.Context, c contexto.Contexto) ([]contexto.Paso, error) {
	e := &orden.Ejecutor{Lanzador: m.Lanzador, Proveedor: m.Proveedor, Perfil: c.Perfil, Region: c.Region}
	var pasos []contexto.Paso
	for _, s := range m.Def.Siembra {
		o := orden.Orden{Titulo: s.Titulo, Linea: s.Orden}
		p := contexto.Paso{Clave: s.Titulo, Valor: "creado", Origen: s.Origen}
		if args, err := e.Preparar(o); err == nil {
			p.Orden = orden.Mostrar(args, nil)
		}
		if _, err := e.Lanzar(ctx, o); err != nil {
			return pasos, &Fallo{Codigo: "EMULADOR_SIN_SEMBRAR", Clave: "paso", Valor: s.Titulo, Razon: err.Error()}
		}
		pasos = append(pasos, p)
	}
	return pasos, nil
}

// -----------------------------------------------------------------------------
// PARAR
// -----------------------------------------------------------------------------

// Parar para el emulador. Lo que había creado se pierde: vive en memoria.
func (m *Motor) Parar(ctx context.Context) ([]contexto.Paso, error) {
	if err := m.faltan(ctx); err != nil {
		return nil, err
	}
	origen := m.Origen()
	corre, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, err
	}
	if !corre {
		return []contexto.Paso{{Estado: contexto.PasoNota, Clave: "emulador", Valor: "ya estaba parado", Origen: origen, Orden: mostrada}, m.cerrarTunel(ctx)}, nil
	}
	r, mostrada, err := m.lanzarAlla(ctx, m.Def.Contenedor.Para, nil)
	if err != nil || r.Codigo != 0 {
		return nil, &Fallo{Codigo: "EMULADOR_NO_PARA", Clave: "paso", Valor: "emulador", Razon: razon(r, err)}
	}
	// GUARD -> Parado no es quitado: se espera un poco a que su nombre quede
	// libre, para que arrancar justo después no choque con él.
	for i := 0; m.Def.Contenedor.Queda != "" && i < 20; i++ {
		q, _, err := m.lanzarAlla(ctx, m.Def.Contenedor.Queda, nil)
		if err != nil || q.Codigo != 0 || strings.TrimSpace(string(q.Salida)) == "" {
			break
		}
		if err := m.Dormir(ctx, cada); err != nil {
			break
		}
	}
	return []contexto.Paso{{Clave: "emulador", Valor: "parado · lo que había creado ya no está", Origen: origen, Orden: mostrada}, m.cerrarTunel(ctx)}, nil
}

// -----------------------------------------------------------------------------
// EN SECO
// -----------------------------------------------------------------------------

// Plan son las órdenes de arrancar desde cero, sin lanzar ninguna. Las claves
// de un arranque no existen hasta que arranca: salen como lo que son. Las que
// van a otro equipo salen con «# en <equipo>» detrás y «~» por su home: sin
// preguntarle no se sabe cuál es, ni su sistema ni su arquitectura.
func (m *Motor) Plan() []string {
	d := m.Def
	var out []string
	una := func(plantilla string) {
		if args, err := m.args(plantilla); err == nil {
			out = append(out, orden.Mostrar(args, nil))
		}
	}
	alla := m.planAlla(&out)
	alla(d.Imagen.Hay, nil)
	alla(d.Imagen.Construye, nil)
	for _, plantilla := range d.Contenedor.Prepara {
		alla(plantilla, nil)
	}
	alla(d.Contenedor.Arranca, nil)
	una(d.Remoto.Tunel.Abre)
	for _, f := range d.Remoto.Trae {
		alla(d.Remoto.Lee, map[string]string{"fichero": m.valoresDe(Equipo{Home: "~"})["ficheros"] + "/" + f})
	}
	una(d.Salud.Orden)
	for _, plantilla := range d.Perfil.Escribe {
		for _, k := range d.Perfil.Claves {
			plantilla = strings.ReplaceAll(plantilla, "{"+k.Nombre+"}", "'<la de este arranque>'")
		}
		una(plantilla)
	}
	c := m.Contexto()
	e := &orden.Ejecutor{Proveedor: m.Proveedor, Perfil: c.Perfil, Region: c.Region}
	for _, linea := range append(lineasDe(d.Siembra), m.Proveedor.QuienSoy.Orden) {
		if args, err := e.Preparar(orden.Orden{Linea: linea}); err == nil {
			out = append(out, orden.Mostrar(args, nil))
		}
	}
	return out
}

// planAlla apunta en out una orden de las que corren donde el emulador.
func (m *Motor) planAlla(out *[]string) func(plantilla string, mas map[string]string) {
	return func(plantilla string, mas map[string]string) {
		if args, err := m.argsDe(plantilla, Equipo{Home: "~"}, mas); err == nil {
			*out = append(*out, orden.Mostrar(args, nil)+"   # en "+m.En())
		}
	}
}

// PlanParar son las órdenes de parar.
func (m *Motor) PlanParar() []string {
	var out []string
	m.planAlla(&out)(m.Def.Contenedor.Para, nil)
	if args, err := m.args(m.Def.Remoto.Tunel.Cierra); err == nil {
		out = append(out, orden.Mostrar(args, nil))
	}
	return out
}

func lineasDe(cs []archivo.ComprobacionClase) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Orden
	}
	return out
}
