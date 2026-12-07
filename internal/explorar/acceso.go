package explorar

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// =============================================================================
// [CORE] ACCESO
// Lo que hace falta para entrar por ssh a un recurso: se busca por id o por
// nombre entre los tipos que dicen cómo se entra («entrar» en su archivo) y
// se sacan su dirección, su clave y su estado.
// =============================================================================

// Acceso es un recurso al que se puede entrar.
type Acceso struct {
	Tipo        string
	Titulo      string // «máquina»
	Servicio    string
	ID          string
	Nombre      string
	Usuario     string
	Direccion   string // pública; vacía si no tiene
	Privada     string
	Clave       string // el nombre de su par de claves
	Ficheros    []string
	Estado      string
	Encendida   bool
	SiParada    string
	SiNoConecta string
	SiOtraClave string
}

// Como es el nombre para enseñar: el suyo, o su id si no tiene.
func (a Acceso) Como() string {
	if a.Nombre != "" {
		return a.Nombre
	}
	return a.ID
}

// ErrSinAcceso: no hay ningún recurso así al que se pueda entrar.
type ErrSinAcceso struct{ Que, Titulo, Tipo string }

func (e *ErrSinAcceso) Error() string {
	return "no hay ninguna " + e.Titulo + " «" + e.Que + "»"
}

// ErrVarios: el nombre es de más de un recurso.
type ErrVarios struct {
	Que string
	IDs []string
}

func (e *ErrVarios) Error() string {
	return fmt.Sprintf("hay %d que se llaman así: %s", len(e.IDs), strings.Join(e.IDs, ", "))
}

// Hallar busca por id o por nombre un recurso entre los tipos que vale diga.
// titulo es el del último tipo mirado, para decir qué no se encontró.
func (x *Explorador) Hallar(ctx context.Context, que string, vale func(tipo string) bool) (tipo string, e Elemento, err error) {
	sin := &ErrSinAcceso{Que: que, Titulo: "recurso"}
	for _, t := range x.ordenados() {
		if !vale(t) {
			continue
		}
		sin.Titulo, sin.Tipo = x.Nube.Recursos[t].Valor.Titulo, t
		// MOTIVO -> Un tipo que no se puede listar (sin permiso para ese
		// servicio) no impide encontrar el recurso en otro.
		l, err := x.Lista(ctx, t, "")
		if err != nil {
			continue
		}
		var hallados []Elemento
		for _, el := range l.Elementos {
			if el.ID == que {
				hallados = []Elemento{el}
				break
			}
			if el.Nombre == que {
				hallados = append(hallados, el)
			}
		}
		switch len(hallados) {
		case 0:
		case 1:
			return t, hallados[0], nil
		default:
			v := &ErrVarios{Que: que}
			for _, el := range hallados {
				v.IDs = append(v.IDs, el.ID)
			}
			return "", e, v
		}
	}
	return "", e, sin
}

// Acceso busca por id o por nombre un recurso al que se pueda entrar.
func (x *Explorador) Acceso(ctx context.Context, que string) (Acceso, error) {
	tipo, e, err := x.Hallar(ctx, que, func(t string) bool { return x.Nube.Recursos[t].Valor.Entrar != nil })
	if err != nil {
		var sin *ErrSinAcceso
		if errors.As(err, &sin) && sin.Tipo == "" {
			sin.Titulo, sin.Tipo = "máquina", "maquina"
		}
		return Acceso{}, err
	}
	{
		r := x.Nube.Recursos[tipo].Valor
		en := r.Entrar

		clave := texto(e.datos, en.Clave)
		a := Acceso{Tipo: tipo, Titulo: r.Titulo, Servicio: r.Servicio, ID: e.ID, Nombre: e.Nombre,
			Usuario: en.Usuario, Direccion: texto(e.datos, en.Direccion), Privada: texto(e.datos, en.Privada),
			Clave: clave, Estado: texto(e.datos, en.Estado),
			SiParada: strings.ReplaceAll(en.SiParada, "{id}", e.ID), SiNoConecta: en.SiNoConecta, SiOtraClave: en.SiOtraClave}
		a.Encendida = en.Encendida == "" || a.Estado == en.Encendida
		fichero := clave
		if alias := en.Alias[clave]; alias != "" {
			fichero = alias
		}
		for _, f := range en.Ficheros {
			a.Ficheros = append(a.Ficheros, strings.ReplaceAll(f, "{clave}", fichero))
		}
		return a, nil
	}
}

// HuellaDeClave pregunta la huella del par de claves de un recurso al que se
// entra. Vacía si su tipo no dice cómo, o si no se puede preguntar (el par ya
// no existe, no hay permiso): entonces no hay con qué comparar.
func (x *Explorador) HuellaDeClave(ctx context.Context, a Acceso) string {
	e, ok := x.Nube.BuscarRecurso(a.Tipo)
	if !ok || e.Valor.Entrar == nil || e.Valor.Entrar.Huella.Orden == "" || a.Clave == "" {
		return ""
	}
	h := e.Valor.Entrar.Huella
	datos, _, err := x.lanzar(ctx, x.poner(h.Orden, map[string]string{"clave": a.Clave}))
	if err != nil {
		return ""
	}
	return texto(datos, h.Extrae)
}
