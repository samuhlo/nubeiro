package explorar

import (
	"context"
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

// Acceso busca por id o por nombre un recurso al que se pueda entrar.
func (x *Explorador) Acceso(ctx context.Context, que string) (Acceso, error) {
	sin := &ErrSinAcceso{Que: que, Titulo: "máquina", Tipo: "maquina"}
	for _, tipo := range x.ordenados() {
		r := x.Nube.Recursos[tipo].Valor
		if r.Entrar == nil {
			continue
		}
		sin.Titulo, sin.Tipo = r.Titulo, tipo
		l, err := x.Lista(ctx, tipo, "")
		if err != nil {
			return Acceso{}, err
		}
		var hallados []Elemento
		for _, e := range l.Elementos {
			if e.ID == que {
				hallados = []Elemento{e}
				break
			}
			if e.Nombre == que {
				hallados = append(hallados, e)
			}
		}
		switch len(hallados) {
		case 0:
			continue
		case 1:
		default:
			v := &ErrVarios{Que: que}
			for _, e := range hallados {
				v.IDs = append(v.IDs, e.ID)
			}
			return Acceso{}, v
		}
		e, en := hallados[0], r.Entrar
		clave := texto(e.datos, en.Clave)
		a := Acceso{Tipo: tipo, Titulo: r.Titulo, Servicio: r.Servicio, ID: e.ID, Nombre: e.Nombre,
			Usuario: en.Usuario, Direccion: texto(e.datos, en.Direccion), Privada: texto(e.datos, en.Privada),
			Clave: clave, Estado: texto(e.datos, en.Estado),
			SiParada: strings.ReplaceAll(en.SiParada, "{id}", e.ID), SiNoConecta: en.SiNoConecta}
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
	return Acceso{}, sin
}
