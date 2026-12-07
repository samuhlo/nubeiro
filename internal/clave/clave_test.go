package clave

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func nueva(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestCoincideConLaHuellaDeUnaClaveCreadaPorLaNube(t *testing.T) {
	k, otra := nueva(t), nueva(t)
	pkcs8, _ := x509.MarshalPKCS8PrivateKey(k)
	huella := ConDosPuntos(sha1.Sum(pkcs8))
	// El mismo par escrito de las dos maneras que hay: pkcs1 (la que baja el lab) y pkcs8.
	pkcs1 := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
	enPkcs8 := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})
	for nombre, fichero := range map[string][]byte{"pkcs1": pkcs1, "pkcs8": enPkcs8} {
		if si, sabe := Coincide(fichero, huella); !si || !sabe {
			t.Errorf("%s: coincide = %v, sabe = %v", nombre, si, sabe)
		}
	}
	deOtra := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(otra)})
	if si, sabe := Coincide(deOtra, huella); si || !sabe {
		t.Errorf("otra clave: coincide = %v, sabe = %v", si, sabe)
	}
}

func TestCoincideConLaHuellaDeUnaClaveSubida(t *testing.T) {
	k := nueva(t)
	publica, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	huella := ConDosPuntos(md5.Sum(publica))
	fichero := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
	if si, sabe := Coincide(fichero, huella); !si || !sabe {
		t.Errorf("coincide = %v, sabe = %v", si, sabe)
	}
}

func TestLoQueNoSeSabeLeerNoSeDaPorMalo(t *testing.T) {
	k := nueva(t)
	buena := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
	casos := map[string]struct {
		fichero []byte
		huella  string
	}{
		"no es un pem":             {[]byte("clave"), "69:ce:7b:b6:d7:44:86:48:d8:0c:3f:4b:3c:3e:d0:6a:e1:9f:d3:7b"},
		"sin huella":               {buena, ""},
		"huella de otra forma":     {buena, "dGVzdGluZyBlZDI1NTE5IGZpbmdlcnByaW50cw="},
		"clave en formato openssh": {pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: []byte("x")}), "69:ce:7b:b6:d7:44:86:48:d8:0c:3f:4b:3c:3e:d0:6a:e1:9f:d3:7b"},
	}
	for nombre, c := range casos {
		if si, sabe := Coincide(c.fichero, c.huella); si || sabe {
			t.Errorf("%s: coincide = %v, sabe = %v", nombre, si, sabe)
		}
	}
}
