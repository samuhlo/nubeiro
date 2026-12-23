// =============================================================================
// [CORE] HUELLA DE UNA CLAVE
// Saber si un fichero de clave privada es el de un par de claves, por la huella
// que la nube da del par. Es lo que haría ssh-keygen.
// =============================================================================

import { createHash, createPrivateKey, createPublicKey } from 'node:crypto'

// Nada cuando no se puede decir: no es una clave rsa en pem, o la huella no es de
// ninguna de las dos formas conocidas. Lo que no se sabe leer no se da por malo.
export function esLaClave(pem: string, huella: string): boolean | undefined {
  const [bloque] = /-----BEGIN ((?:RSA )?PRIVATE KEY)-----[\s\S]*?-----END \1-----/.exec(pem) ?? [], partes = huella.split(':').length
  if (!bloque || bloque.includes('ENCRYPTED') || ![16, 20].includes(partes)) return
  try {
    const clave = createPrivateKey(bloque)
    if (clave.asymmetricKeyType !== 'rsa') return
    // Un par creado por la nube: sha1 de la privada. Uno subido: md5 de la pública.
    const suma = partes === 20 ? createHash('sha1').update(clave.export({ type: 'pkcs8', format: 'der' }))
      : createHash('md5').update(createPublicKey(clave).export({ type: 'spki', format: 'der' }))
    return suma.digest('hex').match(/../g)!.join(':') === huella
  } catch { return }
}
