package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/samuhlo/nubeiro/catalogo"
	"github.com/samuhlo/nubeiro/docs/design"
	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/plano"
)

// =============================================================================
// [FLOW] RECETA NUEVA DESDE UNA DESCRIPCIÓN
// nubeiro receta nueva <nombre> --desde <descripción o fichero> le pide la
// receta al agente, con el formato y las piezas delante, y la pasa por el
// validador. Si sale con errores, o sin esquema ni explicación, se la devuelve
// una vez. Queda como borrador, sin lanzar nada (ADR 0007). La pantalla
// hace lo mismo desde «receta nueva · con ia».
// =============================================================================

var reNombreReceta = regexp.MustCompile(`(?m)^receta:.*$`)

func (a *app) recetaNuevaDesde(nombre string, que []string) int {
	descripcion := strings.Join(que, " ")
	if len(que) == 1 {
		// Un solo argumento que es un fichero: la descripción está dentro.
		if texto, codigo := a.leerEnunciadoSiEs(que[0]); codigo != 0 {
			return codigo
		} else if texto != "" {
			descripcion = texto
		}
	}
	h, err := a.crearConIA(context.Background(), nombre, descripcion)
	if err != nil {
		return a.informar(err)
	}

	fmt.Fprintln(a.sal, "nubeiro · receta nueva · "+nombre)
	corregida := ""
	if h.Corregida {
		corregida = " · corregida una vez"
	}
	filas := []plano.Fila{{Marca: plano.Ok, Clave: "receta", Valor: a.conTilde(h.Ruta) + corregida}}
	nErrores := errores(h.Avisos)
	if nErrores == 0 {
		filas = append(filas, plano.Fila{Marca: plano.Ok, Clave: "revisión", Valor: "sin errores · " + cuenta(len(h.Avisos), "aviso", "avisos")})
		if len(h.Faltas) > 0 {
			filas = append(filas, plano.Fila{Marca: plano.Nada, Clave: "le falta", Valor: strings.Join(h.Faltas, ", ") + " · complétala con «nubeiro receta editar " + nombre + "»"})
		}
	}
	for _, av := range h.Avisos {
		if av.Nivel == archivo.NivelError {
			filas = append(filas, plano.Fila{Error: &plano.Error{Codigo: "ARCHIVO_MAL", Campos: [][2]string{{"línea", fmt.Sprint(av.Linea)}, {"reason", av.Texto}}}})
		}
	}
	plano.Escribir(a.sal, filas)
	if nErrores > 0 {
		fmt.Fprintln(a.sal, "queda con errores: arréglala con «nubeiro receta editar "+nombre+"» o quítala con «nubeiro receta quitar "+nombre+"»")
		return 1
	}
	fmt.Fprintln(a.sal, "mírala y, si te convence, en seco: nubeiro receta "+nombre+" --en-seco")
	fmt.Fprintln(a.sal, esUnBorrador(nombre))
	return 0
}

// recetaHecha es cómo queda una receta que ha escrito la ia.
type recetaHecha struct {
	Nombre, Dir, Ruta string
	// Corregida: se le devolvió una vez con lo que estaba mal o faltaba.
	Corregida bool
	Avisos    []archivo.Aviso
	// Faltas es lo didáctico que se dejó sin poner: «su esquema», «el
	// «explica» de 2 pasos». La receta vale sin ello, pero se dice.
	Faltas []string
}

// crearConIA le pide al agente la receta que monta lo descrito y la deja
// como receta propia, sin escribir nada en la salida: lo cuenta quien llama,
// el modo plano o la pantalla. Cancelar ctx corta la pregunta.
func (a *app) crearConIA(ctx context.Context, nombre, descripcion string) (recetaHecha, error) {
	if !reNombre.MatchString(nombre) {
		return recetaHecha{}, &errorOrden{2, "NOMBRE_NO_VALE", []string{"receta", nombre, "reason", "el nombre va en minúsculas, con cifras y guiones: red-publica"}}
	}
	cat := a.catalogo()
	if _, _, ok := buscarReceta(cat, nombre); ok {
		return recetaHecha{}, &errorOrden{1, "YA_EXISTE", []string{"receta", nombre, "reason", "ya hay una receta «" + nombre + "»; para cambiarla: nubeiro receta editar " + nombre}}
	}
	if strings.TrimSpace(descripcion) == "" {
		return recetaHecha{}, &errorOrden{2, "FALTA_TEXTO", []string{"reason", "di qué tiene que montar: un enunciado o una descripción"}}
	}
	prov := "aws"
	if ns := cat.Nombres(); len(ns) > 0 {
		prov = ns[0]
	}
	n := cat.Nubes[prov]
	plantilla, _ := fs.ReadFile(catalogo.FS, prov+"/plantilla-receta.yaml")

	var b strings.Builder
	b.WriteString("Escribe una receta de nubeiro, una herramienta que monta infraestructura en la nube lanzando AWS CLI. " +
		"Una receta es un archivo YAML con los pasos de una práctica entera. Sigue el formato de abajo al pie de la letra: las claves que no existen son un error. " +
		"Usa las piezas del catálogo («usa:» y «con:») siempre que haya una para lo que toca; una orden de aws escrita a mano, solo para lo que ninguna pieza hace, con su «existe», su «guarda» y su «deshace». " +
		// MOTIVO -> Con solo el título, «crear un entorno de cómputo de batch»
		// pasó por el de EC2 que pedía el enunciado y era de Fargate: la receta
		// decía EC2 en sus títulos y montaba otra cosa.
		"Una pieza vale si hace lo que pide el enunciado: lee qué hace y qué valores admite antes de usarla. " +
		"Una variante distinta de lo pedido (Fargate donde se pide EC2, otro motor, otro tipo de recurso) no vale: si ninguna pieza hace exactamente lo pedido, escribe la orden a mano. " +
		"El título y el «explica» de cada paso cuentan lo que el paso hace de verdad, no lo que dice el enunciado. " +
		// MOTIVO -> Una carpeta sin «crea» tiene que existir al abrir el
		// formulario: la receta pedía llenarla en su primer paso y no dejaba
		// llegar a él.
		"Si el enunciado trae ficheros en un adjunto (un .zip) o manda escribirlos en una carpeta del equipo, declara esa carpeta con «tipo: carpeta» y «crea: sí», " +
		"y pon un primer paso «manual» que diga qué ficheros copiar en ella, con «sugiere:» la orden que lo hace (por ejemplo «unzip {zip} -d {proyecto}», con el .zip como otro valor). " +
		"Lo que el enunciado pide y la receta no puede hacer (algo de la consola, una captura), dilo en un paso «manual» o en una comprobación «manual»; no lo des por hecho. " +
		// MOTIVO -> Sin esto la receta funciona pero no enseña nada: su ficha
		// sale vacía. El validador solo avisa, así que hay que pedirlo aquí.
		"La receta se explica sola: lleva «describe» (qué monta y cuándo se usa, en dos o tres frases), «resumen», «servicios» y «esquema», " +
		"el dibujo en texto de lo que monta, con sus cajas y quién habla con quién, de 44 columnas como mucho y escrito con «esquema: |2». " +
		"Cada paso lleva «explica»: qué es y por qué se hace. Todo valor lleva «defecto». Escribe en castellano. " +
		"Devuelve solo el archivo, dentro de un bloque ```yaml, sin nada más.\n\n")
	fmt.Fprintf(&b, "# La receta se llama\n%s\n\n# Qué tiene que montar\n%s\n\n", nombre, descripcion)
	b.WriteString(a.dondeSeLanza(n.Proveedor))
	b.WriteString("# Piezas del catálogo (nombre · título; qué hace; los valores que recibe en «con», cada uno con su tipo, sus opciones y su defecto; lo que guarda)\n")
	for _, k := range ordenadas(n.Piezas) {
		b.WriteString(piezaParaAgente(k, n.Piezas[k].Valor))
	}
	b.WriteString("\n# Plantilla de una receta\n" + strings.ReplaceAll(string(plantilla), "__NOMBRE__", nombre) + "\n")
	if e, ok := n.Recetas["bucket"]; ok {
		if datos, err := e.Fichero("receta.yaml"); err == nil {
			b.WriteString("\n# Una receta de ejemplo\n" + string(datos) + "\n")
		}
	}
	b.WriteString("\n# El formato\n" + design.Recetas + "\n")
	peticion := b.String()

	// Lo creado nace borrador (borrador.go).
	h := recetaHecha{Nombre: nombre, Dir: filepath.Join(a.rutas.Config, prov, archivo.CarpetaBorradores, nombre)}
	h.Ruta = filepath.Join(h.Dir, "receta.yaml")
	escribir := func(respuesta string) error {
		cuerpo := strings.TrimLeft(bloqueYAML(respuesta), "\n")
		// GUARD -> La receta se llama como se pidió, diga lo que diga el agente.
		if reNombreReceta.MatchString(cuerpo) {
			cuerpo = reNombreReceta.ReplaceAllString(cuerpo, "receta: "+nombre)
		} else {
			cuerpo = "receta: " + nombre + "\n" + cuerpo
		}
		if err := os.MkdirAll(h.Dir, 0o700); err != nil {
			return err
		}
		return os.WriteFile(h.Ruta, []byte(strings.TrimRight(cuerpo, "\n")+"\n"), 0o600)
	}
	noSeEscribe := func(err error) error {
		return &errorOrden{1, "RECETA_NO_SE_ESCRIBE", []string{"reason", err.Error()}}
	}
	respuesta, err := a.preguntarAgenteCon(ctx, peticion)
	if err != nil {
		return recetaHecha{}, err
	}
	if err := escribir(respuesta); err != nil {
		return recetaHecha{}, noSeEscribe(err)
	}
	// Lo pedido queda junto a la receta: dice de dónde salió.
	if err := os.WriteFile(filepath.Join(h.Dir, "enunciado.txt"), []byte(strings.TrimRight(descripcion, "\n")+"\n"), 0o600); err != nil {
		return recetaHecha{}, noSeEscribe(err)
	}
	var paraElAgente []string
	h.Avisos = a.avisosDeReceta(nombre)
	h.Faltas, paraElAgente = a.faltasDeReceta(nombre)
	if errores(h.Avisos) > 0 || len(h.Faltas) > 0 {
		// Una sola vuelta: se le dice qué ha encontrado el validador y qué
		// le falta para explicarse.
		var c strings.Builder
		c.WriteString(peticion + "\n# Tu respuesta anterior\n" + respuesta + "\n\n# Lo que el validador de nubeiro ha encontrado en ella\n")
		for _, av := range h.Avisos {
			if av.Nivel == archivo.NivelError {
				fmt.Fprintf(&c, "- línea %d: %s\n", av.Linea, av.Texto)
			}
		}
		for _, f := range paraElAgente {
			c.WriteString("- " + f + "\n")
		}
		c.WriteString("Devuelve el archivo entero otra vez, corregido.\n")
		if otra, err := a.preguntarAgenteCon(ctx, c.String()); err == nil {
			if err := escribir(otra); err != nil {
				return recetaHecha{}, noSeEscribe(err)
			}
			h.Avisos, h.Corregida = a.avisosDeReceta(nombre), true
			h.Faltas, _ = a.faltasDeReceta(nombre)
		}
		// GUARD -> Quien dejó de esperar a mitad no quiere lo que quedó de la
		// primera vuelta: sin esto, volver a pedirla diría que ya existe.
		if ctx.Err() != nil {
			os.RemoveAll(h.Dir)
			return recetaHecha{}, &errorOrden{1, "CANCELADO", []string{"reason", "se dejó de esperar a la ia"}}
		}
	}
	return h, nil
}

// dondeSeLanza le cuenta a la ia la cuenta para la que escribe: la clase del
// contexto actual y lo que el proveedor dice de sus límites. Vacío si no hay
// contexto o de su clase no hay nada que contar.
// MOTIVO -> Un enunciado manda crear un rol y en un Learner Lab no se puede:
// sin esto la receta lo pedía a mano y no había forma de hacerlo.
func (a *app) dondeSeLanza(p archivo.Proveedor) string {
	e, err := a.entornoConexion("")
	if err != nil || e.c.Proveedor != p.Proveedor {
		return ""
	}
	limites := strings.Join(strings.Fields(p.Contextos.Clases[e.c.Clase].Limites), " ")
	if limites == "" {
		return ""
	}
	return "# Dónde se va a lanzar\nUna cuenta de clase «" + e.c.Clase + "», en la región " + e.c.Region + ". " + limites + "\n" +
		"La receta tiene que poder lanzarse ahí. Donde el enunciado pide algo que esa cuenta no deja (crear un rol, otra región), usa lo que la cuenta trae " +
		"y dilo en el «explica» del paso: qué pedía el enunciado y qué se usa en su lugar. " +
		"La región y el perfil no se escriben en la receta: son los del contexto.\n\n"
}

// faltasDeReceta mira lo que hace que una receta se explique sola: su
// «describe», su esquema si monta algo, y el «explica» de cada paso. Lo dice
// de dos maneras: corto, para quien la ha pedido, y con detalle, para que el
// agente lo ponga.
func (a *app) faltasDeReceta(nombre string) (faltas, paraElAgente []string) {
	_, e, ok := buscarReceta(a.catalogo(), nombre)
	if !ok {
		return nil, nil
	}
	r := e.Valor
	if strings.TrimSpace(r.Describe) == "" {
		faltas = append(faltas, "su «describe»")
		paraElAgente = append(paraElAgente, "no tiene «describe»: qué monta y cuándo se usa, en dos o tres frases")
	}
	if strings.TrimSpace(r.Esquema) == "" && !ejecucion.SoloCalcula(r) {
		faltas = append(faltas, "su esquema")
		paraElAgente = append(paraElAgente, "no tiene «esquema»: el dibujo en texto de lo que monta, de 44 columnas como mucho, con «esquema: |2»")
	}
	sin := 0
	for _, p := range r.Pasos {
		if strings.TrimSpace(p.Explica) == "" {
			sin++
			paraElAgente = append(paraElAgente, "el paso «"+p.ID+"» no lleva «explica»: qué es y por qué se hace")
		}
	}
	if sin > 0 {
		faltas = append(faltas, "el «explica» de "+contar(sin, "paso", "pasos"))
	}
	return faltas, paraElAgente
}

// avisosDeReceta pasa el validador a una receta recién escrita; si ni se
// lee, eso es su error.
func (a *app) avisosDeReceta(nombre string) []archivo.Aviso {
	h, err := a.hogar()
	if err != nil {
		return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: err.Error()}}
	}
	var op archivo.OpcionesValidar
	for p := range h.Perfil.Patrones {
		op.Patrones = append(op.Patrones, p)
	}
	cat := a.catalogo()
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for _, e := range n.Errores {
			if esDeLaReceta(e.Ruta, nombre) {
				return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: "no se lee: " + e.Err.Error()}}
			}
		}
		if _, ok := n.Recetas[nombre]; ok {
			return n.ValidarReceta(nombre, op)
		}
	}
	return []archivo.Aviso{{Nivel: archivo.NivelError, Texto: "la receta no ha quedado escrita"}}
}

func errores(avisos []archivo.Aviso) int {
	n := 0
	for _, av := range avisos {
		if av.Nivel == archivo.NivelError {
			n++
		}
	}
	return n
}

func contieneTexto(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// leerEnunciadoSiEs lee un argumento si es un fichero que existe (o «-»);
// si no lo es, devuelve vacío y el argumento vale como texto.
func (a *app) leerEnunciadoSiEs(que string) (string, int) {
	if que != "-" {
		if info, err := os.Stat(que); err != nil || info.IsDir() {
			return "", 0
		}
	}
	return a.leerEnunciado(que)
}
