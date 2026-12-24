// =============================================================================
// [DATA] ZIP
// Saca un zip en una carpeta, con sus permisos y sus enlaces. No deja escribir fuera de
// ella: ni por el nombre ni a través de un enlace.
// =============================================================================

import { mkdirSync, readFileSync, symlinkSync, writeFileSync } from 'node:fs'
import { dirname, isAbsolute, join, normalize } from 'node:path'
import { crc32, inflateRawSync } from 'node:zlib'

const maximo = 2 ** 31                  // corta un zip que no puede ser el programa de una nube
export const dentro = (ruta: string) => !!ruta && !isAbsolute(ruta) && !/^\.\.(\/|$)/.test(normalize(ruta))

export function descomprimir(origen: string, destino: string) {
  const datos = readFileSync(origen), fin = datos.lastIndexOf(Buffer.from('PK\x05\x06', 'latin1'))
  if (fin < 0 || fin + 22 > datos.length) throw new Error('zip: not a valid zip file')
  let total = 0, sitio = datos.readUInt32LE(fin + 16)
  for (let quedan = datos.readUInt16LE(fin + 10); quedan; quedan--) {
    if (datos.readUInt32LE(sitio) !== 0x02014b50) throw new Error('zip: not a valid zip file')
    const [metodo, suma, ocupa, largo] = [datos.readUInt16LE(sitio + 10), datos.readUInt32LE(sitio + 16), datos.readUInt32LE(sitio + 20), datos.readUInt32LE(sitio + 24)]
    const [n, extra, nota] = [28, 30, 32].map(i => datos.readUInt16LE(sitio + i)), local = datos.readUInt32LE(sitio + 42)
    const nombre = datos.toString('utf8', sitio + 46, sitio + 46 + n), modo = [3, 19].includes(datos[sitio + 5]) ? datos.readUInt32LE(sitio + 38) >>> 16 : 0
    sitio += 46 + n + extra + nota
    if (!dentro(nombre)) throw new Error(`PROGRAMA_NO_SE_INSTALA: «${nombre}» quiere salir de su carpeta`)
    const ruta = join(destino, nombre)
    if (nombre.endsWith('/') || (modo & 0o170000) === 0o040000) { mkdirSync(ruta, { recursive: true }); continue }
    if ((total += largo) > maximo) throw new Error('PROGRAMA_NO_SE_INSTALA: descomprimido pesa más de lo que puede pesar')
    const desde = local + 30 + datos.readUInt16LE(local + 26) + datos.readUInt16LE(local + 28), crudo = datos.subarray(desde, desde + ocupa)
    if (metodo !== 0 && metodo !== 8) throw new Error('zip: unsupported compression algorithm')
    // GUARD -> Lo que diga el zip que ocupa es el tope: no puede llenar la memoria.
    const texto = metodo ? inflateRawSync(crudo, { maxOutputLength: Math.max(1, largo) }) : crudo
    if (texto.length !== largo || crc32(texto) !== suma) throw new Error('zip: checksum error')
    mkdirSync(dirname(ruta), { recursive: true })
    if ((modo & 0o170000) === 0o120000) {
      // GUARD -> Un enlace solo puede apuntar dentro de lo descomprimido: lo que viniera
      // detrás en el zip se escribiría a través de él.
      const apunta = texto.toString()
      if (isAbsolute(apunta) || !dentro(join(dirname(nombre), apunta))) throw new Error(`PROGRAMA_NO_SE_INSTALA: el enlace «${nombre}» apunta fuera de su carpeta`)
      symlinkSync(apunta, ruta)
    } else writeFileSync(ruta, texto, { mode: (modo ? modo & 0o777 : 0o666) | 0o600 })
  }
}
