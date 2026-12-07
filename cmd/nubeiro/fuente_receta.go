package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/comprobar"
	"github.com/samuhlo/nubeiro/internal/contexto"
	"github.com/samuhlo/nubeiro/internal/documento"
	"github.com/samuhlo/nubeiro/internal/ejecucion"
	"github.com/samuhlo/nubeiro/internal/explorar"
	"github.com/samuhlo/nubeiro/internal/guion"
	"github.com/samuhlo/nubeiro/internal/hogar"
	"github.com/samuhlo/nubeiro/internal/orden"
	"github.com/samuhlo/nubeiro/internal/pantalla"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [UI] RECETAS EN LA PANTALLA
// Una receta abierta en el contexto actual: el mismo formulario, motor y
// ejecuciones que el modo plano.
// =============================================================================

func (f *fuente) Recetas() ([]pantalla.FilaReceta, error) { return f.recetas(false), nil }

// Calculos son las recetas que solo calculan: la calculadora.
func (f *fuente) Calculos() ([]pantalla.FilaReceta, error) { return f.recetas(true), nil }

// recetas da las recetas que montan algo o, con calculos, las que solo
// calculan, por tema y en el orden del catálogo.
func (f *fuente) recetas(calculos bool) []pantalla.FilaReceta {
	cat := f.a.catalogo()
	var fs []pantalla.FilaReceta
	var grupos []string
	ordenes := map[string]int{}
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		grupos = append(grupos, n.Proveedor.Grupos...)
		for nombre, e := range n.Recetas {
			r := e.Valor
			if ejecucion.SoloCalcula(r) != calculos {
				continue
			}
			ordenes[nombre] = r.Orden
			fila := pantalla.FilaReceta{Nombre: nombre, Titulo: r.Titulo, Grupo: r.Grupo,
				Resumen: resumenReceta(r), Origen: moduloDe(r.Origen), Variantes: len(r.Variantes.Claves),
				Servicios: n.TitulosDeServicios(n.ServiciosDe(&r.Cabecera, "")),
				Describe:  r.Describe, Pasos: len(r.Pasos), OrigenEntero: r.Origen, NombresVariantes: r.Variantes.Claves, Esquema: r.Esquema,
				Propia: e.Fuente == "propia", Borrador: e.Borrador}
			if calculos {
				fila.Orden = "nubeiro coste " + nombreCorto(nombre)
			}
			fs = append(fs, fila)
		}
	}
	posicion := func(g string) int {
		for i, x := range grupos {
			if x == g {
				return i
			}
		}
		return len(grupos)
	}
	sort.Slice(fs, func(i, j int) bool {
		if pi, pj := posicion(fs[i].Grupo), posicion(fs[j].Grupo); pi != pj {
			return pi < pj
		}
		if fs[i].Grupo != fs[j].Grupo {
			return fs[i].Grupo < fs[j].Grupo
		}
		return archivo.AntesEnSuGrupo(ordenes[fs[i].Nombre], fs[i].Nombre, ordenes[fs[j].Nombre], fs[j].Nombre)
	})
	return fs
}

// moduloDe es el módulo de una receta: lo primero de su origen («MP5163 ·
// laboratorio VPC…» es del MP5163).
func moduloDe(origen string) string { return strings.SplitN(origen, " · ", 2)[0] }

// AgruparRecetas es cómo se agrupan las recetas al abrir, según preferencias.
func (f *fuente) AgruparRecetas() string {
	h, err := f.a.hogar()
	if err != nil {
		return hogar.RecetasPorValidos[0]
	}
	return h.Preferencias.RecetasPor
}

// resumenReceta es lo que lleva una receta, en pocas palabras: su «resumen»
// si lo tiene, si no los títulos de sus primeros pasos.
func resumenReceta(r archivo.Receta) string {
	if r.Resumen != "" {
		return r.Resumen
	}
	var ts []string
	for _, p := range r.Pasos {
		if len(ts) == 4 {
			break
		}
		if p.Titulo != "" {
			ts = append(ts, p.Titulo)
		}
	}
	return strings.Join(ts, ", ")
}

func (f *fuente) Receta(nombre string) (pantalla.Receta, error) {
	h, err := f.a.hogar()
	if err != nil {
		return nil, err
	}
	nube, entrada, ok := buscarReceta(f.a.catalogo(), nombre)
	if !ok {
		return nil, errors.New("no hay ninguna receta «" + nombre + "»")
	}
	solo := ejecucion.SoloCalcula(entrada.Valor)
	t, err := f.a.buscarTrabajo(h, nube.Proveedor, "", "", false)
	switch {
	case err != nil && solo:
		t = trabajo{c: contexto.Contexto{Nombre: "sin contexto", Guardado: contexto.Guardado{Region: h.Perfil.Region}}, p: nube.Proveedor}
	case err != nil:
		return nil, err
	}
	t.calculo = solo
	form, err := valores.Nuevo(&entrada.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return nil, err
	}
	form.PonerContexto(t.s.Cuenta, t.c.Region)
	r := &recetaAbierta{a: f.a, nube: nube, entrada: entrada, form: form, t: t}
	r.m = f.a.motor(nube, t, nil)
	r.m.Reconectar = nil
	return r, nil
}

func (f *fuente) AbrirEnlace(url string) error {
	return exec.Command(abridorDeEnlaces(runtime.GOOS), url).Start()
}

// abridorDeEnlaces es el programa que abre una dirección en el navegador:
// «open» en macOS y «xdg-open» en lo demás.
func abridorDeEnlaces(sistema string) string {
	if sistema == "darwin" {
		return "open"
	}
	return "xdg-open"
}

func (f *fuente) VerOrdenes(ej *ejecucion.Ejecucion) tea.Cmd {
	visor := os.Getenv("PAGER")
	if visor == "" {
		visor = "less"
	}
	return tea.ExecProcess(exec.Command(visor, filepath.Join(ej.Dir(), "ordenes.sh")), nil)
}

type recetaAbierta struct {
	a       *app
	nube    *archivo.Nube
	entrada archivo.Entrada[archivo.Receta]
	form    *valores.Formulario
	t       trabajo
	m       *ejecucion.Motor

	comprobado *aComprobar
}

func (r *recetaAbierta) Nombre() string            { return r.entrada.Nombre }
func (r *recetaAbierta) Titulo() string            { return r.entrada.Valor.Titulo }
func (r *recetaAbierta) Form() *valores.Formulario { return r.form }
func (r *recetaAbierta) Linea() (string, bool)     { return r.t.linea(), bool(r.t.c.Real) && !r.t.calculo }
func (r *recetaAbierta) SoloCalcula() bool         { return r.t.calculo }

func (r *recetaAbierta) Informe(ej *ejecucion.Ejecucion) (string, error) {
	ruta, err := r.a.escribirInforme(ej, &r.entrada.Valor.Cabecera)
	return r.a.conTilde(ruta), err
}

// Tarifa es el archivo de la primera tarifa que usa la receta.
func (r *recetaAbierta) Tarifa() (string, []byte, error) {
	for _, p := range r.entrada.Valor.Pasos {
		if p.Calcula == nil {
			continue
		}
		e, ok := r.nube.BuscarTarifa(p.Calcula.Tarifa)
		if !ok {
			return "", nil, errors.New("no hay ninguna tarifa «" + p.Calcula.Tarifa + "»")
		}
		datos, err := e.Datos()
		return e.Ruta, datos, err
	}
	return "", nil, errors.New("esta receta no usa tarifas")
}
func (r *recetaAbierta) Plan() ([]ejecucion.PasoPlan, error) {
	return r.m.Plan(r.entrada.Nombre, r.form)
}
func (r *recetaAbierta) Nueva() (*ejecucion.Ejecucion, error) {
	if r.t.s.Estado != contexto.Conectado && !r.t.calculo {
		return nil, errors.New(r.t.c.Nombre + ": " + r.t.s.Texto() + "; conéctate en la vista de contexto")
	}
	return r.m.Nueva(r.entrada.Nombre, r.form)
}

func (r *recetaAbierta) Variantes() archivo.Ordenado[archivo.Variante] {
	return r.entrada.Valor.Variantes
}

func (r *recetaAbierta) GuardarVariante(nombre string) error {
	if nombre == "" {
		return errors.New("la variante necesita un nombre")
	}
	vals := r.form.ParaVariante()
	if err := archivo.GuardarVariante(r.a.rutas.Config, r.nube.Proveedor.Proveedor, r.entrada.Nombre, nombre, "", vals); err != nil {
		return err
	}
	vs := &r.entrada.Valor.Variantes
	if vs.Mapa == nil {
		vs.Mapa = map[string]archivo.Variante{}
	}
	if _, ok := vs.Mapa[nombre]; !ok {
		vs.Claves = append(vs.Claves, nombre)
	}
	vs.Mapa[nombre] = archivo.Variante{Valores: vals}
	return nil
}

func (r *recetaAbierta) Destino() pantalla.Destino {
	d := pantalla.Destino{Contexto: r.t.c.Nombre, Real: bool(r.t.c.Real)}
	if r.t.s.Cuenta != "" {
		d.Cuenta = contexto.CuentaCorta(r.t.s.Cuenta)
	}
	vistas := map[string]bool{}
	if plan, err := r.Plan(); err == nil {
		for _, p := range plan {
			if p.Hace && !vistas[p.Region] {
				vistas[p.Region] = true
				d.Regiones = append(d.Regiones, p.Region)
			}
		}
	}
	return d
}

func (r *recetaAbierta) Ejecutar(ctx context.Context, ej *ejecucion.Ejecucion, avisar func(ejecucion.Evento), pausa func() bool) error {
	r.m.Avisar, r.m.Pausa = avisar, pausa
	ej.ApuntarValores(r.form)
	return r.m.Ejecutar(ctx, ej, r.form)
}

func (r *recetaAbierta) Limpiar(ctx context.Context, ej *ejecucion.Ejecucion, confirmacion string, avisar func(ejecucion.Evento)) error {
	r.m.Avisar = avisar
	return r.m.Limpiar(ctx, ej, confirmacion)
}

// Enlace forma la página de la consola de lo que creó un paso: la base del
// proveedor y la del tipo de recurso que dice «consola», con su id.
func (r *recetaAbierta) Enlace(ej *ejecucion.Ejecucion, paso string) string {
	return enlaceConsola(r.nube, r.entrada.Valor.Pasos, ej, paso)
}

func enlaceConsola(n *archivo.Nube, pasos []archivo.Paso, ej *ejecucion.Ejecucion, paso string) string {
	var tipo string
	for _, p := range pasos {
		if p.ID == paso {
			tipo = p.Consola
		}
	}
	rec, ok := n.BuscarRecurso(tipo)
	pe := ej.Paso(paso)
	if tipo == "" || !ok || rec.Valor.Consola == "" || pe == nil || len(pe.Tramos) == 0 {
		return ""
	}
	id := pe.Tramos[0].Resumen
	if id == "" {
		return ""
	}
	region := pe.Region
	if region == "" {
		region = ej.Region
	}
	url := n.Proveedor.Consola + rec.Valor.Consola
	return strings.NewReplacer("{region}", region, "{id}", id, "{cuenta}", ej.Cuenta).Replace(url)
}

func (f *fuente) VerSiempre() bool {
	h, err := f.a.hogar()
	return err == nil && h.Preferencias.VerOrdenes == hogar.Siempre
}

func (f *fuente) Ejecuciones() ([]*ejecucion.Ejecucion, error) {
	return ejecucion.Ejecuciones(f.a.rutas.Ejecuciones)
}

func (f *fuente) RecetaDe(ej *ejecucion.Ejecucion) (pantalla.Receta, error) {
	h, err := f.a.hogar()
	if err != nil {
		return nil, err
	}
	nube := f.a.catalogo().Nubes[ej.Proveedor]
	if nube == nil {
		return nil, errors.New("no hay proveedor «" + ej.Proveedor + "»")
	}
	entrada, ok := nube.Ejecutable(ej.Receta)
	if !ok {
		return nil, errors.New("la receta «" + ej.Receta + "» de la ejecución " + ej.Numero + " ya no existe")
	}
	t, err := f.a.buscarTrabajo(h, nube.Proveedor, ej.Contexto, ej.Region, false)
	if err != nil {
		return nil, err
	}
	form, err := ejecucion.Restaurar(ej, nube, f.a.perfilDe(h, ej))
	if err != nil {
		return nil, err
	}
	form.PonerContexto(t.s.Cuenta, t.c.Region)
	r := &recetaAbierta{a: f.a, nube: nube, entrada: entrada, form: form, t: t}
	r.m = f.a.motor(nube, t, nil)
	r.m.Reconectar = nil
	return r, nil
}

func (f *fuente) VerTexto(nombre string, datos []byte) tea.Cmd {
	dir := filepath.Join(f.a.rutas.Estado, "vistos")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	ruta := filepath.Join(dir, filepath.Base(nombre))
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		return nil
	}
	visor := os.Getenv("PAGER")
	if visor == "" {
		visor = "less"
	}
	return tea.ExecProcess(exec.Command(visor, ruta), nil)
}

// Comprobar pasa las comprobaciones de la receta con sus valores: contra lo
// que hay, o contra lo que hizo una ejecución si se da.
func (r *recetaAbierta) Comprobar(ctx context.Context, ej *ejecucion.Ejecucion) ([]comprobar.Linea, error) {
	q := &aComprobar{a: r.a, t: r.t, nube: r.nube, entrada: r.entrada, form: r.form}
	if ej != nil {
		q.deEjecucion(ej)
	} else if err := q.deReceta(); err != nil {
		return nil, err
	}
	r.comprobado = q
	return q.lanzar(ctx), nil
}

// InformeComprobar escribe el informe de la última comprobación.
func (r *recetaAbierta) InformeComprobar(ls []comprobar.Linea) (string, error) {
	if r.comprobado == nil {
		return "", errors.New("todavía no se ha comprobado nada")
	}
	ruta, err := r.comprobado.informe(ls)
	return r.a.conTilde(ruta), err
}

func (r *recetaAbierta) Documento() (string, []documento.Linea) {
	return r.entrada.Valor.Origen, documento.Receta(r.nube, r.entrada)
}

// Guion escribe la receta con sus valores como bash en
// ~/.local/state/nubeiro/guiones/<receta>.sh.
func (r *recetaAbierta) Guion() (string, error) {
	g, err := guion.Escribir(r.nube, r.entrada, r.form, guion.Opciones{Perfil: r.t.c.Perfil, Region: r.t.c.Region, Version: version, Fecha: r.a.ahora().Format("2006-01-02")})
	if err != nil {
		return "", err
	}
	dir := filepath.Join(r.a.rutas.Estado, "guiones")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	ruta := filepath.Join(dir, r.entrada.Nombre+".sh")
	if err := os.WriteFile(ruta, []byte(g), 0o755); err != nil {
		return "", err
	}
	return r.a.conTilde(ruta), nil
}

// EditarReceta prepara la edición (con copia propia si es de serie) y da la
// orden del editor.
func (f *fuente) EditarReceta(nombre string) (*exec.Cmd, string, error) {
	ruta, copia, err := f.a.prepararEdicion(nombre)
	if err != nil {
		return nil, "", err
	}
	aviso := ""
	if copia != "" {
		aviso = "copia propia en " + copia + "; gana a la de serie · "
	}
	cmd, err := f.ordenEditor(ruta)
	return cmd, aviso, err
}

// NuevaReceta crea una receta desde la plantilla y da la orden del editor.
func (f *fuente) NuevaReceta(nombre string) (*exec.Cmd, error) {
	ruta, err := f.a.crearReceta(nombre)
	if err != nil {
		return nil, err
	}
	return f.ordenEditor(ruta)
}

// ordenEditor es lo que la pantalla lanza, soltando la terminal, para editar
// un archivo: el editor o, dentro de herdr, este mismo nubeiro, que lo abre
// en otra pestaña y espera a que se cierre (editor.go).
func (f *fuente) ordenEditor(ruta string) (*exec.Cmd, error) {
	args, err := f.a.lineaEditor()
	if err != nil {
		return nil, err
	}
	if f.a.enHerdr() {
		yo, err := os.Executable()
		if err != nil {
			return nil, err
		}
		return exec.Command(yo, "_editar", ruta), nil
	}
	return exec.Command(args[0], append(args[1:], ruta)...), nil
}

// TrasEditar dice cómo ha quedado una receta.
func (f *fuente) TrasEditar(nombre string) string { return f.a.estadoReceta(nombre) }

// QuitarReceta borra una receta propia de este equipo y dice qué ha quitado.
func (f *fuente) QuitarReceta(nombre string) (string, error) {
	_, nota, err := f.a.quitarReceta(nombre)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix("«"+nombre+"» quitada · "+nota, " · "), nil
}

// RecetaConIA le pide a la ia la receta que monta lo que dice el texto y la
// deja de borrador, como «nubeiro receta nueva <nombre> --desde». No escribe
// nada en la salida: lo cuenta la pantalla.
func (f *fuente) RecetaConIA(ctx context.Context, nombre, texto string) (pantalla.RecetaEscrita, error) {
	a := f.a
	// Una sola línea que es un fichero: el enunciado está dentro.
	if !strings.Contains(texto, "\n") {
		ruta := texto
		if resto, hay := strings.CutPrefix(ruta, "~/"); hay {
			ruta = filepath.Join(a.home, resto)
		}
		if info, err := os.Stat(ruta); err == nil && !info.IsDir() {
			leido, err := a.leerEnunciadoDe(ruta)
			if err != nil {
				return pantalla.RecetaEscrita{}, err
			}
			texto = leido
		}
	}
	h, err := a.crearConIA(ctx, nombre, texto)
	if err != nil {
		return pantalla.RecetaEscrita{}, err
	}
	// GUARD -> Lo que no se lee como receta no entra en el catálogo: la
	// pantalla no la puede abrir ni la lista la enseña.
	if _, _, esta := buscarReceta(a.catalogo(), nombre); !esta {
		razon := "no se lee"
		for _, av := range h.Avisos {
			if av.Nivel == archivo.NivelError {
				razon = av.Texto
				break
			}
		}
		return pantalla.RecetaEscrita{Aviso: "«" + nombre + "» " + razon, Rota: true}, nil
	}
	aviso := "«" + nombre + "» escrita"
	if h.Corregida {
		aviso += " · corregida una vez"
	}
	if n := errores(h.Avisos); n > 0 {
		aviso += " · " + cuenta(n, "error", "errores")
		for _, av := range h.Avisos {
			if av.Nivel == archivo.NivelError {
				aviso += fmt.Sprintf(" · línea %d: %s", av.Linea, av.Texto)
				break
			}
		}
	} else {
		aviso += " · sin errores · " + cuenta(len(h.Avisos), "aviso", "avisos")
	}
	if len(h.Faltas) > 0 {
		aviso += " · le falta " + strings.Join(h.Faltas, ", ")
	}
	return pantalla.RecetaEscrita{Aviso: aviso}, nil
}

// FijarReceta pasa un borrador con las demás recetas.
func (f *fuente) FijarReceta(nombre string) (string, error) {
	if _, err := f.a.fijarReceta(nombre); err != nil {
		return "", err
	}
	return "«" + nombre + "» fijada: ya está con las demás", nil
}

// EncargoAbierto es el encargo abierto, o nada.
func (f *fuente) EncargoAbierto() string { return f.a.encargos().Abierto() }

// Coincide busca como «nubeiro buscar»: con las palabras del catálogo o con
// las de la consola del proveedor.
// MOTIVO -> Las listas preguntan esto por cada fila y por cada letra, y saber
// las palabras del proveedor es cargar el catálogo entero: se miran una vez
// por sesión. Desde la pantalla solo se editan recetas y piezas, no cambian.
func (f *fuente) Coincide(texto, buscado string) bool {
	f.mu.Lock()
	if f.busca == nil {
		f.busca = &archivo.Proveedor{}
		if provs, err := f.a.proveedores(); err == nil && len(provs) > 0 {
			f.busca = &provs[0]
		}
	}
	p := f.busca
	f.mu.Unlock()
	return p.Coincide(texto, buscado)
}

// Entrar arma el ssh a un recurso y deja listas sus claves.
func (f *fuente) Entrar(region, id string) (*exec.Cmd, string, error) {
	ac, err := f.a.prepararAcceso(id, "entrar", opcionesEntrar{region: region})
	if err != nil {
		return nil, "", err
	}
	if err := f.a.dejarEntrar(ac); err != nil {
		return nil, "", err
	}
	args := append(append([]string{}, ac.opcion...), ac.destino)
	return exec.Command("ssh", args...), orden.Mostrar(append([]string{"ssh"}, args...), nil), nil
}

func (f *fuente) Explorador(region string) (*explorar.Explorador, string, bool, error) {
	h, err := f.a.hogar()
	if err != nil {
		return nil, "", false, err
	}
	x, t, err := f.a.explorador(h, "", region)
	linea, real := t.linea(), bool(t.c.Real)
	if err != nil {
		l, r := f.Linea()
		return nil, l, r, err
	}
	return x, linea, real, nil
}

func (f *fuente) Regiones() []string {
	cat := f.a.catalogo()
	for _, n := range cat.Nombres() {
		return cat.Nubes[n].Proveedor.Regiones
	}
	return nil
}

// Piezas da las piezas como acciones: cada una con el tipo de recurso del
// que parte y, de grupo, el plural de ese tipo («máquinas»). Van primero las
// que no parten de ninguno y después por grupo y título.
func (f *fuente) Piezas(tipo string) ([]pantalla.FilaReceta, error) {
	cat := f.a.catalogo()
	var fs []pantalla.FilaReceta
	for _, prov := range cat.Nombres() {
		n := cat.Nubes[prov]
		for nombre, p := range n.Piezas {
			if tipo != "" && p.Valor.Sobre != tipo {
				continue
			}
			fila := pantalla.FilaReceta{Nombre: nombre, Titulo: p.Valor.Titulo, Resumen: p.Valor.Resumen, Sobre: p.Valor.Sobre,
				Servicios: n.TitulosDeServicios(n.ServiciosDe(&p.Valor.Cabecera, p.Valor.Sobre)),
				Describe:  p.Valor.Describe, Pide: pide(&p.Valor.Cabecera), Pasos: len(p.Valor.Pasos)}
			if fila.Sobre != "" {
				fila.Grupo = fila.Sobre
				if e, ok := n.BuscarRecurso(fila.Sobre); ok && e.Valor.Plural != "" {
					fila.Grupo = e.Valor.Plural
				}
			}
			fs = append(fs, fila)
		}
	}
	sort.Slice(fs, func(i, j int) bool {
		if (fs[i].Sobre == "") != (fs[j].Sobre == "") {
			return fs[i].Sobre == ""
		}
		if fs[i].Grupo != fs[j].Grupo {
			return fs[i].Grupo < fs[j].Grupo
		}
		return fs[i].Titulo < fs[j].Titulo
	})
	return fs, nil
}

// pide son los títulos de los valores que una receta o una pieza pregunta de
// entrada: los que no son avanzados ni dependen de un sí/no.
func pide(cab *archivo.Cabecera) []string {
	var ts []string
	for _, k := range cab.Valores.Claves {
		if v := cab.Valores.Mapa[k]; !bool(v.Avanzado) && v.Cuando == "" && v.Titulo != "" {
			ts = append(ts, v.Titulo)
		}
	}
	return ts
}

// Servicios son los servicios de las nubes del catálogo, en su orden.
func (f *fuente) Servicios() []pantalla.Servicio {
	cat := f.a.catalogo()
	var ss []pantalla.Servicio
	for _, prov := range cat.Nombres() {
		for _, s := range cat.Nubes[prov].Proveedor.Servicios {
			ss = append(ss, pantalla.Servicio{Nombre: s.Nombre, Titulo: s.Titulo, Grupo: s.Grupo, QueEs: s.QueEs})
		}
	}
	return ss
}

// ActualizarTarifa lanza «nubeiro tarifa actualizar» en la terminal con el
// contexto de la receta y espera a un enter para volver a la pantalla.
func (r *recetaAbierta) ActualizarTarifa() (*exec.Cmd, error) {
	nombre := ""
	for _, p := range r.entrada.Valor.Pasos {
		if p.Calcula != nil {
			if e, ok := r.nube.BuscarTarifa(p.Calcula.Tarifa); ok {
				nombre = e.Nombre
				break
			}
		}
	}
	if nombre == "" {
		return nil, errors.New("esta receta no usa tarifas")
	}
	yo, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := []string{"tarifa", "actualizar", nombre}
	if r.t.c.Nombre != "" {
		args = append(args, "--contexto", r.t.c.Nombre)
	}
	guion := `"$0" "$@"; printf '\n  enter para volver '; read -r _`
	return exec.Command("bash", append([]string{"-c", guion, yo}, args...)...), nil
}

// Recargar vuelve a leer el catálogo (una tarifa recién guardada).
func (r *recetaAbierta) Recargar() error {
	n, ok := r.a.catalogo().Nubes[r.nube.Proveedor.Proveedor]
	if !ok {
		return errors.New("el catálogo ya no tiene «" + r.nube.Proveedor.Proveedor + "»")
	}
	r.nube, r.m.Nube = n, n
	return nil
}
