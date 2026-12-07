// =============================================================================
// [CORE] HUELLA DE UNA CLAVE
// Saber si un fichero de clave privada es el de un par de claves, por la
// huella que la nube da del par. Es lo que haría ssh-keygen: aquí no hay nada
// de ninguna nube, solo las dos cuentas con las que se hacen esas huellas.
// =============================================================================

package clave

import (
	"crypto/md5"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"strings"
)

// Coincide dice si el fichero (un pem) es la clave privada del par que tiene
// esa huella. sabe es falso cuando no se puede decir: el fichero no es una
// clave rsa en pem, o la huella no es de ninguna de las dos formas conocidas.
// MOTIVO -> Lo que no se sabe leer no se da por malo: se sigue como si no se
// hubiera mirado.
func Coincide(fichero []byte, huella string) (coincide, sabe bool) {
	k := leer(fichero)
	if k == nil {
		return false, false
	}
	switch len(strings.Split(huella, ":")) {
	case sha1.Size:
		// Un par creado por la nube: sha1 de la clave privada en pkcs8.
		pkcs8, err := x509.MarshalPKCS8PrivateKey(k)
		if err != nil {
			return false, false
		}
		return ConDosPuntos(sha1.Sum(pkcs8)) == huella, true
	case md5.Size:
		// Un par subido: md5 de la clave pública.
		publica, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
		if err != nil {
			return false, false
		}
		return ConDosPuntos(md5.Sum(publica)) == huella, true
	}
	return false, false
}

// leer saca la clave rsa de un pem en pkcs1 o en pkcs8; nil si no lo es.
func leer(fichero []byte) *rsa.PrivateKey {
	b, _ := pem.Decode(fichero)
	if b == nil {
		return nil
	}
	switch b.Type {
	case "RSA PRIVATE KEY":
		if k, err := x509.ParsePKCS1PrivateKey(b.Bytes); err == nil {
			return k
		}
	case "PRIVATE KEY":
		if k, err := x509.ParsePKCS8PrivateKey(b.Bytes); err == nil {
			if r, ok := k.(*rsa.PrivateKey); ok {
				return r
			}
		}
	}
	return nil
}

// ConDosPuntos escribe una suma como la escriben las huellas: «69:ce:7b…».
func ConDosPuntos[T [sha1.Size]byte | [md5.Size]byte](suma T) string {
	var bytes []byte
	switch s := any(suma).(type) {
	case [sha1.Size]byte:
		bytes = s[:]
	case [md5.Size]byte:
		bytes = s[:]
	}
	partes := make([]string, len(bytes))
	for i, b := range bytes {
		partes[i] = hex.EncodeToString([]byte{b})
	}
	return strings.Join(partes, ":")
}
