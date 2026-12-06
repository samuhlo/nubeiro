package archivo

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// =============================================================================
// [DATA] VARIANTES GUARDADAS
// Las variantes que guardas desde el formulario van aparte de la receta, en
// <config>/<proveedor>/variantes/<receta>.yaml, para no tocar el archivo de la
// receta (que puede ser de serie). Cargar las junta con las de la receta; una
// guardada con el mismo nombre gana.
// =============================================================================

// GuardarVariante escribe una variante; si ya hay una con ese nombre, la sustituye.
func GuardarVariante(config, prov, receta, nombre, describe string, valores Ordenado[Dato]) error {
	ruta := filepath.Join(config, prov, "variantes", receta+".yaml")
	var vs Ordenado[Variante]
	if datos, err := os.ReadFile(ruta); err == nil {
		if err := Decodificar(datos, &vs); err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if vs.Mapa == nil {
		vs.Mapa = map[string]Variante{}
	}
	if _, ok := vs.Mapa[nombre]; !ok {
		vs.Claves = append(vs.Claves, nombre)
	}
	vs.Mapa[nombre] = Variante{Describe: describe, Valores: valores}

	raiz := &yaml.Node{Kind: yaml.MappingNode}
	for _, k := range vs.Claves {
		v := vs.Mapa[k]
		cuerpo := &yaml.Node{Kind: yaml.MappingNode}
		if v.Describe != "" {
			cuerpo.Content = append(cuerpo.Content, escalar("describe"), escalar(v.Describe))
		}
		for _, vk := range v.Valores.Claves {
			cuerpo.Content = append(cuerpo.Content, escalar(vk), nodoDato(v.Valores.Mapa[vk]))
		}
		raiz.Content = append(raiz.Content, escalar(k), cuerpo)
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# variantes de la receta «%s» guardadas desde nubeiro\n", receta)
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(raiz); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		return err
	}
	return os.WriteFile(ruta, buf.Bytes(), 0o600)
}

func escalar(s string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Value: s} }

func nodoDato(d Dato) *yaml.Node {
	if !d.EsLista {
		return escalar(d.Texto)
	}
	n := &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
	for _, e := range d.Lista {
		n.Content = append(n.Content, escalar(e))
	}
	return n
}

// leerVariantes junta las variantes guardadas de cada receta.
func leerVariantes(n *Nube, f Fuente, prov string) {
	for nombre, e := range n.Recetas {
		camino := path.Join(prov, "variantes", nombre+".yaml")
		datos, err := fs.ReadFile(f.FS, camino)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		var vs Ordenado[Variante]
		if err == nil {
			err = Decodificar(datos, &vs)
		}
		if err != nil {
			n.Errores = append(n.Errores, ErrorArchivo{Ruta: ruta(f, camino), Err: err})
			continue
		}
		r := &e.Valor
		if r.Variantes.Mapa == nil {
			r.Variantes.Mapa = map[string]Variante{}
		}
		for _, k := range vs.Claves {
			v := vs.Mapa[k]
			v.Ruta = ruta(f, camino)
			if _, ok := r.Variantes.Mapa[k]; !ok {
				r.Variantes.Claves = append(r.Variantes.Claves, k)
			}
			r.Variantes.Mapa[k] = v
		}
		n.Recetas[nombre] = e
	}
}
