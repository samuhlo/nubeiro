package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/samuhlo/nubeiro/internal/archivo"
	"github.com/samuhlo/nubeiro/internal/valores"
)

// =============================================================================
// [FLOW] HOJA DE VALORES
// nubeiro receta hoja <nombre> saca los valores de una receta a un fichero;
// --hoja <fichero> la lanza con ellos. Sirve para pasar de una vez los nombres
// de un enunciado, a mano o desde un agente.
// =============================================================================

// recetaHoja escribe la hoja de valores de una receta o pieza.
//
//	nubeiro receta hoja <nombre> [--variante v] [--valor k=v] [-o fichero]
func (a *app) recetaHoja(args []string) int {
	fs := flag.NewFlagSet("hoja", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var o opcionesEjecutar
	o.flags(fs)
	salida := fs.String("o", "", "fichero donde escribirla")
	sueltos, err := leerOpciones(fs, args)
	if err != nil || len(sueltos) != 1 {
		return a.fallo(2, "OPCION_NO_VALE", "reason", "di qué receta: nubeiro receta hoja <nombre> [--variante v] [-o fichero]")
	}
	h, err := a.hogar()
	if err != nil {
		return a.fallo(1, "HOGAR_ROTO", "reason", err.Error())
	}
	nube, e, ok := buscarReceta(a.catalogo(), sueltos[0])
	if !ok {
		return a.fallo(1, "NO_EXISTE", "receta", sueltos[0], "reason", "no hay ninguna receta «"+sueltos[0]+"»; mira «nubeiro recetas»")
	}
	f, err := valores.Nuevo(&e.Valor.Cabecera, h.Perfil, nube.Proveedor)
	if err != nil {
		return a.fallo(1, "RECETA_ROTA", "receta", e.Nombre, "reason", err.Error())
	}
	// La cuenta y la región entran en algunos nombres (un bucket); sin
	// contexto, salen como estén en la receta.
	if t, err := a.buscarTrabajo(h, nube.Proveedor, o.contexto, o.region, false); err == nil {
		f.PonerContexto(t.s.Cuenta, t.c.Region)
	} else {
		f.PonerContexto("", h.Perfil.Region)
	}
	if codigo := a.elegirVariante(f, o.variante); codigo != 0 {
		return codigo
	}
	a.proponerDelEncargo(f, h, o.contexto, o.region)
	if codigo := a.ponerValores(f, o); codigo != 0 {
		return codigo
	}

	texto, err := a.textoHoja(nube, e, f)
	if err != nil {
		return a.fallo(1, "HOJA_NO_SALE", "receta", e.Nombre, "reason", err.Error())
	}
	if *salida == "" {
		fmt.Fprint(a.sal, string(texto))
		return 0
	}
	if err := os.WriteFile(*salida, texto, 0o600); err != nil {
		return a.fallo(1, "HOJA_NO_SE_ESCRIBE", "reason", err.Error())
	}
	fmt.Fprintln(a.sal, "hoja: "+a.conTilde(*salida))
	return 0
}

// textoHoja escribe la hoja de un formulario: todos sus valores, con qué es
// cada uno, de dónde sale y cuándo cuenta.
func (a *app) textoHoja(nube *archivo.Nube, e archivo.Entrada[archivo.Receta], f *valores.Formulario) ([]byte, error) {
	titulo := "hoja de valores · " + e.Valor.Titulo
	if f.Variante != "" {
		titulo += " · variante " + f.Variante
	}
	orden := "receta"
	if _, esReceta := nube.Recetas[e.Nombre]; !esReceta {
		orden = "pieza"
	}
	cabecera := []string{
		titulo,
		"cambia lo que pida el enunciado y lánzala: nubeiro " + orden + " " + e.Nombre + " --hoja <este fichero>",
		"lo que dejes como está se sigue calculando; una línea borrada también",
	}
	var lineas []archivo.LineaHoja
	for _, v := range f.Valores() {
		c := v.Titulo() + " [" + string(v.Origen) + "]"
		if v.Def.Cuando != "" {
			c += " · solo si " + v.Def.Cuando
		}
		if bool(v.Def.Avanzado) {
			c += " · avanzado"
		}
		lineas = append(lineas, archivo.LineaHoja{Clave: v.Nombre, Dato: v.Dato, Comentario: c})
	}
	return archivo.EscribirHoja(cabecera, lineas)
}

// ponerHoja aplica los valores de una hoja al formulario.
func (a *app) ponerHoja(f *valores.Formulario, ruta string) int {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return a.fallo(2, "HOJA_NO_SE_LEE", "hoja", ruta, "reason", err.Error())
	}
	lineas, err := archivo.LeerHoja(datos)
	if err != nil {
		return a.fallo(2, "HOJA_NO_VALE", "hoja", ruta, "reason", err.Error())
	}
	// MOTIVO -> Una hoja sale con todos los valores escritos, también los que
	// se calculan de otros («{nombre}-grupo»). Si cada línea se fijara, cambiar
	// el nombre dejaría el grupo con el de antes. Solo se fija lo que la hoja
	// cambia respecto a lo que había antes de leerla.
	antes := map[string]string{}
	for _, v := range f.Valores() {
		antes[v.Nombre] = v.Texto()
	}
	for _, l := range lineas {
		v := f.Valor(l.Clave)
		if v == nil {
			return a.fallo(2, "HOJA_NO_VALE", "hoja", ruta, "línea", strconv.Itoa(l.Linea), "reason", "la receta no tiene ningún valor «"+l.Clave+"»")
		}
		texto := (&valores.Valor{Dato: l.Dato}).Texto()
		if texto == antes[l.Clave] {
			continue
		}
		if err := f.Cambiar(l.Clave, texto); err != nil {
			return a.fallo(2, "HOJA_NO_VALE", "hoja", ruta, "línea", strconv.Itoa(l.Linea), "reason", err.Error())
		}
	}
	return 0
}
