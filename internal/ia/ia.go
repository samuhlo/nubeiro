// =============================================================================
// [CORE] MOTORES DE IA
// Un motor de ia es un programa que ya sabe entrar con una suscripción
// (Claude Code, Pi). Aquí no hay nada de ninguno: qué orden entra, cuál mira
// la sesión, cuál lista los modelos y cuál pregunta lo dice un archivo del
// catálogo. nubeiro solo lanza esas órdenes y lee lo que contestan (ADR 0007).
// =============================================================================

package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/orden"
)

// Motor es un programa de ia con las órdenes que nubeiro le lanza.
type Motor struct {
	Nombre   string `yaml:"-"`
	Propio   bool   `yaml:"-"` // viene del archivo de quien usa nubeiro, no de serie
	Titulo   string `yaml:"titulo"`
	Programa string `yaml:"programa"`
	// Por dice a través de qué programa va el motor cuando usa la sesión de
	// otro y no una suya («n_ein»). Vacío: es un programa suelto.
	Por string `yaml:"por"`
	// Entrar y Salir abren y cierran la sesión con la cuenta; van a la
	// terminal, porque abren el navegador o piden un código.
	Entrar string `yaml:"entrar"`
	Salir  string `yaml:"salir"`
	// ComoEntrar dice cómo se entra cuando no hay orden que lanzar: la
	// sesión es de otro programa y se abre en él.
	ComoEntrar string `yaml:"como_entrar"`
	Sesion     Sesion `yaml:"sesion"`
	// Modelos dice de dónde sale la lista de modelos.
	Modelos Modelos `yaml:"modelos"`
	// Esfuerzos son los niveles que admite, de menos a más.
	Esfuerzos []string `yaml:"esfuerzos"`
	// Pregunta recibe la petición por la entrada y contesta por la salida.
	// ConModelo y ConEsfuerzo se le añaden cuando hay uno elegido.
	Pregunta    string `yaml:"pregunta"`
	ConModelo   string `yaml:"con_modelo"`
	ConEsfuerzo string `yaml:"con_esfuerzo"`
	// DeSerie son el modelo y el esfuerzo con los que se pregunta si no se ha
	// elegido otro. Vacíos, decide el programa.
	DeSerie Eleccion `yaml:"de_serie"`
}

// Sesion es cómo se mira si la sesión de un motor vale.
type Sesion struct {
	Orden string `yaml:"orden"`
	// Vale es una expresión JMESPath sobre el JSON que contesta la orden:
	// verdadera si hay sesión. Contiene es una expresión regular que tiene
	// que casar con lo que contesta. Sin ninguna, basta con que la orden
	// termine bien.
	Vale     string `yaml:"vale"`
	Contiene string `yaml:"contiene"`
	// Dice, si está, saca del mismo JSON algo que enseñar (el plan).
	Dice string `yaml:"dice"`
}

// Modelos es una lista fija o una orden que los lista, uno por línea.
type Modelos struct {
	Lista []string `yaml:"lista"`
	Orden string   `yaml:"orden"`
	// Solo es una expresión regular: se quedan las líneas que la cumplen.
	Solo string `yaml:"solo"`
	// Columna es en qué columna de la línea está el nombre, contando desde 1.
	Columna int `yaml:"columna"`
}

// Motores son los motores por nombre, en el orden en que están escritos.
type Motores struct {
	Nombres []string
	por     map[string]Motor
}

// Motor busca un motor por su nombre.
func (ms Motores) Motor(nombre string) (Motor, bool) {
	m, ok := ms.por[nombre]
	return m, ok
}

// Grupo son los motores que van por el mismo programa; con Por vacío, los
// sueltos.
type Grupo struct {
	Por     string
	Nombres []string
}

// Grupos junta los motores por quién los lleva: primero los que van por otro
// programa, cada grupo donde aparece su primer motor, y al final los sueltos.
// MOTIVO -> En una lista seguida no se distinguía cuáles usan la sesión de
// n_ein, que son los de diario, de los programas sueltos.
func (ms Motores) Grupos() []Grupo {
	var grupos []Grupo
	sueltos := Grupo{}
	for _, nombre := range ms.Nombres {
		por := ms.por[nombre].Por
		if por == "" {
			sueltos.Nombres = append(sueltos.Nombres, nombre)
			continue
		}
		i := slices.IndexFunc(grupos, func(g Grupo) bool { return g.Por == por })
		if i < 0 {
			grupos, i = append(grupos, Grupo{Por: por}), len(grupos)
		}
		grupos[i].Nombres = append(grupos[i].Nombres, nombre)
	}
	if len(sueltos.Nombres) > 0 {
		grupos = append(grupos, sueltos)
	}
	return grupos
}

// ConGrupos dice si hay algún motor que vaya por otro programa: solo entonces
// tiene sentido rotular los grupos.
func (ms Motores) ConGrupos() bool {
	return slices.ContainsFunc(ms.Nombres, func(n string) bool { return ms.por[n].Por != "" })
}

// Rotulo es cómo se presenta un grupo de motores en una lista, y RotuloCorto,
// donde no cabe más.
func Rotulo(por string) string {
	if por == "" {
		return "sueltos · cada programa con su propia sesión"
	}
	return "por " + por + " · con su sesión, sin entrar en ningún sitio más"
}

func RotuloCorto(por string) string {
	if por == "" {
		return "sueltos"
	}
	return "por " + por
}

type archivoMotores struct {
	Motores archivo.Ordenado[Motor] `yaml:"motores"`
}

// Cargar lee los motores de serie y, encima, los propios: uno con el mismo
// nombre gana entero.
func Cargar(fuentes ...[]byte) (Motores, error) {
	ms := Motores{por: map[string]Motor{}}
	for i, datos := range fuentes {
		var a archivoMotores
		if err := archivo.Decodificar(datos, &a); err != nil {
			return ms, err
		}
		for _, nombre := range a.Motores.Claves {
			m := a.Motores.Mapa[nombre]
			m.Nombre, m.Propio = nombre, i > 0
			if err := m.revisar(); err != nil {
				return ms, fmt.Errorf("motor «%s»: %w", nombre, err)
			}
			if _, ya := ms.por[nombre]; !ya {
				ms.Nombres = append(ms.Nombres, nombre)
			}
			ms.por[nombre] = m
		}
	}
	return ms, nil
}

func (m Motor) revisar() error {
	if m.Programa == "" || m.Pregunta == "" {
		return errors.New("faltan «programa» y «pregunta», que es lo mínimo")
	}
	if e := m.DeSerie.Esfuerzo; e != "" && len(m.Esfuerzos) > 0 && !slices.Contains(m.Esfuerzos, e) {
		return fmt.Errorf("de_serie.esfuerzo «%s» no está entre sus esfuerzos (%s)", e, strings.Join(m.Esfuerzos, ", "))
	}
	for _, linea := range []string{m.Entrar, m.Salir, m.Sesion.Orden, m.Modelos.Orden, m.Pregunta, m.ConModelo, m.ConEsfuerzo} {
		if linea == "" {
			continue
		}
		if _, err := orden.Partir(linea); err != nil {
			return fmt.Errorf("«%s» no se entiende como una orden: %w", linea, err)
		}
	}
	for clave, expresion := range map[string]string{"modelos.solo": m.Modelos.Solo, "sesion.contiene": m.Sesion.Contiene} {
		if _, err := regexp.Compile(expresion); err != nil {
			return fmt.Errorf("%s «%s» no es una expresión regular", clave, expresion)
		}
	}
	return nil
}

// -----------------------------------------------------------------------------
// LANZAR LAS ÓRDENES DE UN MOTOR
// -----------------------------------------------------------------------------

// Sitio es donde se lanzan las órdenes de los motores.
type Sitio struct {
	Lanzador orden.Lanzador
	// Carpeta da la carpeta de un motor dentro de la configuración de nubeiro.
	Carpeta func(motor string) string
	// Hay dice si un programa está instalado.
	Hay func(programa string) bool
}

// Eleccion es con qué modelo y con cuánto esfuerzo se pregunta; vacíos, los
// que el motor use de serie.
type Eleccion struct {
	Modelo   string `yaml:"modelo"`
	Esfuerzo string `yaml:"esfuerzo"`
}

// Con da con qué se pregunta a este motor: de cada cosa, lo primero que esté
// dicho entre las elecciones (la de esta orden, la guardada) y, si ninguna
// lo dice, lo de serie del motor.
func (m Motor) Con(elegidas ...Eleccion) Eleccion {
	e := Eleccion{}
	for _, x := range append(elegidas, m.DeSerie) {
		if e.Modelo == "" {
			e.Modelo = x.Modelo
		}
		if e.Esfuerzo == "" {
			e.Esfuerzo = x.Esfuerzo
		}
	}
	return e
}

// Args parte una orden del motor y pone en cada argumento su carpeta, el
// modelo y el esfuerzo.
// MOTIVO -> Se sustituye después de partir: una carpeta con espacios sigue
// siendo un solo argumento.
func (s Sitio) Args(m Motor, plantilla string, e Eleccion) []string {
	if plantilla == "" {
		return nil
	}
	args, _ := orden.Partir(plantilla)
	carpeta := s.Carpeta(m.Nombre)
	// MOTIVO -> La orden que nombra la carpeta cuenta con que existe: ahí
	// guarda el programa su sesión, o es su sitio neutro para trabajar. Solo
	// la lee su dueño.
	if strings.Contains(plantilla, "{carpeta}") {
		_ = os.MkdirAll(carpeta, 0o700)
	}
	cambia := strings.NewReplacer("{carpeta}", carpeta, "{modelo}", e.Modelo, "{esfuerzo}", e.Esfuerzo)
	for i, a := range args {
		args[i] = cambia.Replace(a)
	}
	return args
}

// LineaPregunta es la orden que pregunta, con el modelo y el esfuerzo elegidos.
func (s Sitio) LineaPregunta(m Motor, e Eleccion) []string {
	args := s.Args(m, m.Pregunta, e)
	if e.Modelo != "" {
		args = append(args, s.Args(m, m.ConModelo, e)...)
	}
	if e.Esfuerzo != "" {
		args = append(args, s.Args(m, m.ConEsfuerzo, e)...)
	}
	return args
}

// Estado es lo que se sabe de un motor al mirarlo.
type Estado struct {
	Instalado bool
	Sesion    bool
	Dice      string // lo que el motor cuenta de la sesión: el plan
}

// Mirar dice si el programa del motor está instalado y si su sesión vale.
func (s Sitio) Mirar(ctx context.Context, m Motor) Estado {
	e := Estado{Instalado: s.Hay(m.Programa)}
	if !e.Instalado {
		return e
	}
	if m.Sesion.Orden == "" {
		// El motor no dice cómo mirarla: se da por buena y, si no lo es, lo
		// dirá al preguntar.
		e.Sesion = true
		return e
	}
	r, err := s.Lanzador.Lanzar(ctx, orden.Peticion{Args: s.Args(m, m.Sesion.Orden, Eleccion{})})
	if err != nil {
		return e
	}
	if m.Sesion.Vale == "" {
		e.Sesion = r.Codigo == 0
		if m.Sesion.Contiene != "" {
			e.Sesion = e.Sesion && regexp.MustCompile(m.Sesion.Contiene).Match(r.Salida)
		}
		return e
	}
	var datos any
	if json.Unmarshal(r.Salida, &datos) != nil {
		return e
	}
	if v, err := orden.Extraer(datos, m.Sesion.Vale); err == nil {
		e.Sesion = v == true
	}
	if m.Sesion.Dice != "" && e.Sesion {
		if v, err := orden.Extraer(datos, m.Sesion.Dice); err == nil {
			e.Dice = orden.Texto(v)
		}
	}
	return e
}

// ErrSinLista es un motor que no dice cuáles son sus modelos.
var ErrSinLista = errors.New("el motor no dice cuáles son sus modelos")

// Modelos da los modelos del motor: su lista fija o lo que conteste su orden.
// fija dice si es la escrita en el archivo, que admite además nombres enteros.
func (s Sitio) Modelos(ctx context.Context, m Motor) (modelos []string, fija bool, err error) {
	if len(m.Modelos.Lista) > 0 {
		return m.Modelos.Lista, true, nil
	}
	if m.Modelos.Orden == "" {
		return nil, false, ErrSinLista
	}
	r, err := s.Lanzador.Lanzar(ctx, orden.Peticion{Args: s.Args(m, m.Modelos.Orden, Eleccion{})})
	if err != nil {
		return nil, false, err
	}
	if r.Codigo != 0 {
		return nil, false, fmt.Errorf("%s terminó con salida %d: %s", m.Programa, r.Codigo, strings.TrimSpace(string(r.Error)))
	}
	var solo *regexp.Regexp
	if m.Modelos.Solo != "" {
		solo = regexp.MustCompile(m.Modelos.Solo)
	}
	columna := max(m.Modelos.Columna, 1)
	for _, linea := range strings.Split(string(r.Salida), "\n") {
		campos := strings.Fields(linea)
		if (solo != nil && !solo.MatchString(linea)) || len(campos) < columna {
			continue
		}
		if nombre := campos[columna-1]; !slices.Contains(modelos, nombre) {
			modelos = append(modelos, nombre)
		}
	}
	return modelos, false, nil
}
