// =============================================================================
// [CORE] EMULADOR
// Arranca, para y mira el emulador de una nube en este equipo. Todo lo que
// hace es lanzar las órdenes de emulador.yaml: aquí no hay nada de docker ni
// de ninguna nube (ADR 0002 y 0008).
// =============================================================================

package emulador

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Equipo es dónde corre el emulador.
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
	Equipo   Equipo
	Hay      func(programa string) bool
	Dormir   func(ctx context.Context, d time.Duration) error
	Ahora    func() time.Time
	Leer     func(ruta string) ([]byte, error)
	// Conocido: ya hay guardado un contexto de emulador con ese perfil, así
	// que el perfil es suyo y se puede rehacer.
	Conocido bool
	// Avisar recibe lo que tarda mientras pasa (construir la imagen).
	Avisar func(contexto.Paso)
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

// valores son las sustituciones de las órdenes del archivo.
func (m *Motor) valores() map[string]string {
	d := m.Def
	v := map[string]string{
		"home":       m.Equipo.Home,
		"puerto":     strconv.Itoa(d.Puerto),
		"imagen":     d.Imagen.Nombre,
		"contenedor": d.Contenedor.Nombre,
		"memoria":    d.Contenedor.Memoria,
		"reposo":     strconv.Itoa(d.Contenedor.Reposo),
		"paquete":    d.Imagen.Paquete[m.Equipo.Arq],
		"perfil":     d.Contexto,
		"region":     d.Region,
		"uid":        strconv.Itoa(m.Equipo.UID),
		"gid":        strconv.Itoa(m.Equipo.GID),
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
	partes, err := orden.Partir(plantilla)
	if err != nil {
		return nil, err
	}
	v := m.valores()
	var out []string
	for _, p := range partes {
		if p == "{usuario}" {
			out = append(out, strings.Fields(cambiar(m.Def.Contenedor.Usuario[m.Equipo.SO], v))...)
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

func razon(r orden.Respuesta, err error) string {
	if err != nil {
		return err.Error()
	}
	if t := strings.TrimSpace(string(r.Error)); t != "" {
		return t
	}
	return fmt.Sprintf("salida %d sin mensaje", r.Codigo)
}

// faltan mira que estén los programas que el emulador usa.
func (m *Motor) faltan() error {
	for _, p := range m.Def.Programas {
		if m.Hay != nil && !m.Hay(p) {
			return &Fallo{Codigo: "FALTA_PROGRAMA", Clave: "programa", Valor: p, Razon: "«" + p + "» no está instalado y el emulador lo necesita"}
		}
	}
	if m.Def.Imagen.Paquete[m.Equipo.Arq] == "" {
		return &Fallo{Codigo: "EMULADOR_NO_ARRANCA", Clave: "paso", Valor: "imagen", Razon: "no hay paquete del emulador para un equipo " + m.Equipo.Arq}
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

// corre dice si el contenedor está en marcha.
func (m *Motor) corre(ctx context.Context) (bool, string, error) {
	r, mostrada, err := m.lanzar(ctx, m.Def.Contenedor.Corre, nil)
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
	r, _, err := m.lanzar(ctx, v.Orden, nil)
	if err != nil || r.Codigo != 0 {
		return ""
	}
	if g := re.FindStringSubmatch(string(r.Salida) + string(r.Error)); len(g) > 1 {
		return g[1]
	}
	return ""
}

func (m *Motor) titulo(ctx context.Context) string {
	if v := m.version(ctx); v != "" {
		return m.Def.Titulo + " " + v
	}
	return m.Def.Titulo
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
	if err := m.faltan(); err != nil {
		return nil, err
	}
	origen := m.Def.Programas[0]
	corre, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, err
	}
	if !corre {
		return []contexto.Paso{{Estado: contexto.PasoNota, Clave: "emulador", Valor: "parado · arráncalo con " + comoArrancar, Origen: origen, Orden: mostrada}}, nil
	}
	pasos := []contexto.Paso{{Clave: "emulador", Valor: "en marcha · " + m.titulo(ctx), Origen: origen, Orden: mostrada}}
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
	if err := m.faltan(); err != nil {
		return "", err
	}
	if r, _, err := m.lanzar(ctx, m.Def.Imagen.Hay, nil); err != nil || r.Codigo != 0 {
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
	if err := m.faltan(); err != nil {
		return nil, c.Guardado, err
	}
	// BLINDAJE -> Un perfil con ese nombre que nubeiro no puso y que no apunta
	// aquí es de otra cosa, quizá con claves de verdad: no se pisa.
	if clase := m.Proveedor.Contextos.Clases[m.Def.Clase]; !m.Conocido && contexto.PerfilAjeno(ctx, m.Libre, m.Proveedor, clase, c.Perfil) {
		return nil, c.Guardado, &Fallo{Codigo: "EMULADOR_SIN_PERFIL", Clave: "paso", Valor: "perfil",
			Razon: "ya hay un perfil «" + c.Perfil + "» que no es de un emulador y nubeiro no lo pisa; bórralo o renómbralo en " + m.Def.Perfil.Donde}
	}
	origen := m.Def.Programas[0]
	var pasos []contexto.Paso
	corria, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, c.Guardado, err
	}
	if corria {
		pasos = append(pasos, contexto.Paso{Clave: "emulador", Valor: "ya estaba en marcha · " + m.titulo(ctx), Origen: origen, Orden: mostrada})
	} else {
		p, err := m.imagen(ctx, reconstruir)
		if err != nil {
			return pasos, c.Guardado, err
		}
		pasos = append(pasos, p)
		var mostradas []string
		for _, plantilla := range append(append([]string{}, m.Def.Contenedor.Prepara...), m.Def.Contenedor.Arranca) {
			r, mostrada, err := m.lanzar(ctx, plantilla, nil)
			mostradas = append(mostradas, mostrada)
			if err != nil || r.Codigo != 0 {
				return pasos, c.Guardado, &Fallo{Codigo: "EMULADOR_NO_ARRANCA", Clave: "paso", Valor: "emulador", Razon: razon(r, err)}
			}
		}
		pasos = append(pasos, contexto.Paso{Clave: "emulador", Valor: "en marcha · " + m.titulo(ctx), Origen: origen, Orden: strings.Join(mostradas, "\n")})
	}

	p, err := m.esperar(ctx, !corria)
	if err != nil {
		return pasos, c.Guardado, err
	}
	pasos = append(pasos, p)

	if p, err = m.perfil(ctx, c); err != nil {
		return pasos, c.Guardado, err
	}
	pasos = append(pasos, p)

	// MOTIVO -> Solo se siembra lo recién arrancado: en uno que ya corría,
	// lo sembrado sigue ahí y crearlo otra vez fallaría.
	if !corria {
		sembrado, err := m.sembrar(ctx, c)
		pasos = append(pasos, sembrado...)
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
	pasos = append(pasos, contexto.Paso{Clave: "contexto", Origen: m.Proveedor.QuienSoy.Origen, Orden: s.Orden, Valor: contexto.Linea(c, s)})
	return pasos, c.Guardado, nil
}

// imagen construye la imagen si falta o si se pide.
func (m *Motor) imagen(ctx context.Context, reconstruir bool) (contexto.Paso, error) {
	d := m.Def.Imagen
	p := contexto.Paso{Clave: "imagen", Origen: programaDe(d.Construye)}
	r, mostrada, err := m.lanzar(ctx, d.Hay, nil)
	p.Orden = mostrada
	if err == nil && r.Codigo == 0 && !reconstruir {
		p.Valor = d.Nombre + " · ya construida"
		return p, nil
	}
	if m.Avisar != nil {
		m.Avisar(contexto.Paso{Clave: "imagen", Valor: "construyendo " + d.Nombre + ": baja el paquete y tarda un minuto"})
	}
	dockerfile := cambiar(d.Dockerfile, m.valores())
	r, mostrada, err = m.lanzar(ctx, d.Construye, []byte(dockerfile))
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
	for llevado := time.Duration(0); ; llevado += cada {
		sano, mostrada := m.sano(ctx)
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
			if r, _, err := m.lanzar(ctx, m.Def.Contenedor.Registro, nil); err == nil {
				if dijo := ultimaLinea(string(r.Salida) + string(r.Error)); dijo != "" {
					motivo += ": " + dijo
				}
			}
		}
		m.lanzar(ctx, m.Def.Contenedor.Para, nil)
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
	if err := m.faltan(); err != nil {
		return nil, err
	}
	origen := m.Def.Programas[0]
	corre, mostrada, err := m.corre(ctx)
	if err != nil {
		return nil, err
	}
	if !corre {
		return []contexto.Paso{{Estado: contexto.PasoNota, Clave: "emulador", Valor: "ya estaba parado", Origen: origen, Orden: mostrada}}, nil
	}
	r, mostrada, err := m.lanzar(ctx, m.Def.Contenedor.Para, nil)
	if err != nil || r.Codigo != 0 {
		return nil, &Fallo{Codigo: "EMULADOR_NO_PARA", Clave: "paso", Valor: "emulador", Razon: razon(r, err)}
	}
	// GUARD -> Parado no es quitado: se espera un poco a que su nombre quede
	// libre, para que arrancar justo después no choque con él.
	for i := 0; m.Def.Contenedor.Queda != "" && i < 20; i++ {
		q, _, err := m.lanzar(ctx, m.Def.Contenedor.Queda, nil)
		if err != nil || q.Codigo != 0 || strings.TrimSpace(string(q.Salida)) == "" {
			break
		}
		if err := m.Dormir(ctx, cada); err != nil {
			break
		}
	}
	return []contexto.Paso{{Clave: "emulador", Valor: "parado · lo que había creado ya no está", Origen: origen, Orden: mostrada}}, nil
}

// -----------------------------------------------------------------------------
// EN SECO
// -----------------------------------------------------------------------------

// Plan son las órdenes de arrancar desde cero, sin lanzar ninguna. Las claves
// de un arranque no existen hasta que arranca: salen como lo que son.
func (m *Motor) Plan() []string {
	d := m.Def
	var out []string
	una := func(plantilla string) {
		if args, err := m.args(plantilla); err == nil {
			out = append(out, orden.Mostrar(args, nil))
		}
	}
	una(d.Imagen.Hay)
	una(d.Imagen.Construye)
	for _, plantilla := range d.Contenedor.Prepara {
		una(plantilla)
	}
	una(d.Contenedor.Arranca)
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

// PlanParar es la orden de parar.
func (m *Motor) PlanParar() []string {
	args, err := m.args(m.Def.Contenedor.Para)
	if err != nil {
		return nil
	}
	return []string{orden.Mostrar(args, nil)}
}

func lineasDe(cs []archivo.ComprobacionClase) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Orden
	}
	return out
}
