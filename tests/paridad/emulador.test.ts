import { expect, test } from 'bun:test'
import { existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, rmSync, statSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const doble = `#!/bin/sh
programa=\${0##*/}
printf '%s' "$programa" >> "$LLAMADAS"
printf ' <%s>' "$@" >> "$LLAMADAS"
printf '\\n' >> "$LLAMADAS"
case "$programa $*" in
  'ssh -o '*macmini' sh -s')
    guion=$(/bin/cat)
    printf '%s\\n' "$guion" >> "$LLAMADAS"
    case "$guion" in
      *'uname -s'*)
        if [ "$CASO" = vista ]; then /bin/sleep 0.3; fi
        if [ "$CASO" = ausente ]; then echo 'sin conexión' >&2; exit 255; fi
        printf '/Users/prueba\\nDarwin\\narm64\\n501\\n20\\n';;
      *'command -v'*) if [ "$CASO" = falta ]; then echo docker; fi;;
      *'docker ps -q'*)
        if [ "$CASO" = fallo ]; then echo 'no responde docker' >&2; exit 1; fi
        case "$CASO" in vista) if [ -f "$HOME/activo" ] && [ ! -f "$HOME/parado" ]; then echo id; fi;; parado|nuevo|construir|imagen|tunel|siembra|desviado|retraso|agotado) :;; *) if [ ! -f "$HOME/parado" ]; then echo id; fi;; esac;;
      *'docker image inspect'*) if [ "$CASO" = construir ] || [ "$CASO" = imagen ] || [ "$CASO" = vista ]; then exit 1; fi;;
      *'docker logs'*) echo 'no inicia';;
      *'docker build'*) if [ "$CASO" = vista ]; then /bin/sleep 0.3; fi; if [ "$CASO" = imagen ]; then printf 'paso 1\\nfalló la imagen\\n' >&2; exit 1; fi;;
      *'mkdir -p '*) :;;
      *'docker run -d '*) : > "$HOME/activo";;
      *'cat '*emulator_credentials)
        if [ "$CASO" = vista ]; then
          if [ ! -f "$HOME/intento" ]; then : > "$HOME/intento"; exit 1; fi
          /bin/sleep 0.3
        fi
        if [ "$CASO" = retraso ] && [ ! -f "$HOME/intento" ]; then : > "$HOME/intento"; exit 1; fi
        echo 'aws_access_key_id=EMULATORprueba'; echo 'aws_secret_access_key=secreto-falso';;
      *'cat '*ca.pem) echo certificado;;
      *'docker run --rm'*) echo 'Version: 1.2.3';;
      *'docker stop'*) if [ "$CASO" = ocupado ]; then echo ocupado >&2; exit 1; fi; : > "$HOME/parado";;
      *'docker ps -aq'*) :;;
      *) exit 92;;
    esac;;
  'ssh -S '*'-O check macmini') case "$CASO" in cerrado|nuevo|tunel|reponer) exit 1;; esac; if [ -f "$HOME/cerrado" ]; then exit 1; fi;;
  'ssh -o '*'-L 127.0.0.1:9297:127.0.0.1:9297 macmini') case "$CASO" in tunel|reponer) printf 'puerto ocupado\\notra línea\\n' >&2; exit 1;; esac;;
  'ssh -S '*'-O exit macmini') if [ "$CASO" = cierre ]; then echo 'no se cerró' >&2; exit 1; fi; : > "$HOME/cerrado";;
  'curl '*https://127.0.0.1:9297/__admin/health) if [ "$CASO" != cerrado ] && [ "$CASO" != agotado ]; then echo ok; fi;;
  'aws configure list-profiles') case "$CASO" in vista) echo aula; if [ -f "$HOME/activo" ]; then echo emulador; fi;; ajeno|cambiado) echo emulador;; ilegible) exit 1;; esac;;
  'aws configure set '*) if [ "$CASO" = secreto ]; then echo 'fallo: secreto-falso' >&2; exit 1; fi;;
  'aws configure get endpoint_url --profile emulador') if [ "$CASO" = externo ] || [ "$CASO" = desviado ] || [ "$CASO" = ajeno ] || [ "$CASO" = cambiado ]; then echo https://example.org; else echo https://127.0.0.1:9297; fi;;
  'aws iam '*|'aws ec2 '*) if [ -n "$NEGADO" ]; then echo "$NEGADO" >&2; exit 254; fi; if [ "$CASO" = siembra ] || [ -f "$HOME/denegado" ]; then echo 'sin permiso' >&2; exit 1; fi; echo '{}';;
  'aws sts get-caller-identity '*'--profile aula '*) if [ -f "$HOME/activo" ]; then echo '{"Account":"123400005678"}'; else echo '{"Account":"000000000000"}'; fi;;
  'aws sts get-caller-identity '*) if [ "$CASO" = caducado ]; then echo InvalidClientTokenId >&2; exit 1; fi; echo '{"Account":"000000000000","Arn":"arn:aws:iam::000000000000:root"}';;
  *) exit 91;;
esac
`

for (const bin of ['go9', 'nubeiro-ts']) test(`${bin}: vista 001 arranca, muestra el progreso y para el emulador`, async () => {
  const casa = mkdtempSync(join(tmpdir(), 'vista-emulador-'))
  const llamadas = join(casa, 'llamadas')
  const tmux = (...args: string[]) => {
    const r = Bun.spawnSync(['tmux', '-S', join(casa, 'socket'), '-f', '/dev/null', ...args], {
      cwd: casa, env: { HOME: casa, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' },
    })
    if (r.exitCode) throw new Error(r.stderr.toString())
    return r.stdout.toString()
  }
  async function ver(texto: string, ...teclas: string[]) {
    if (teclas.length) tmux('send-keys', ...teclas)
    const fin = Date.now() + 2500
    let vista = ''
    do {
      vista = tmux('capture-pane', '-p')
      if (vista.includes(texto)) return vista
      await Bun.sleep(25)
    } while (Date.now() < fin)
    throw new Error(`No apareció ${texto}:\n${vista.trimEnd()}`)
  }
  try {
    symlinkSync(join(process.env.PARIDAD!, bin), join(casa, 'nubeiro'))
    for (const programa of ['ssh', 'aws', 'docker', 'curl', 'scp']) writeFileSync(join(casa, programa), doble, { mode: 0o700 })
    tmux('new-session', '-d', '-x', '190', '-y', '55', 'PATH="$PWD" CASO=vista LLAMADAS="$PWD/llamadas" ./nubeiro -vista contexto; echo terminada; exec /bin/sh')
    await ver('sin arrancar')
    await ver('«aula» es una cuenta, no un emulador', 'a')
    await ver('«aula» es una cuenta, no un emulador', 'x')
    await ver('a lo arranca y x lo para', 'j', 'p')
    expect(readFileSync(llamadas, 'utf8')).not.toContain('ssh <')
    await ver('arrancando…', 'a')
    await ver('· imagen   construyendo nubeiro-aws-emulator en macmini')
    const progreso = await ver('esperando a que conteste')
    expect(progreso).toContain('✓ túnel')
    expect(progreso).not.toContain('construyendo')
    expect(progreso).not.toContain('✓ contexto')
    const lista = await ver('✓ contexto')
    expect(lista).toContain('✓ vockey')
    expect(lista).not.toContain('configure set')
    expect(await ver('1234…5678')).toContain('enter seguir')
    tmux('send-keys', 'v')
    const ordenes = await ver('<oculto>')
    expect(ordenes).not.toContain('secreto-falso')
    expect(ordenes).not.toContain('EMULATORprueba')
    await ver('fijos', 'Enter')
    expect(await ver('en marcha')).toContain('▸ emulador')
    await ver('esperando a que termine…', 'x')
    expect(await ver('lo que había creado ya no está')).toContain('cerrado')
    await ver('fijos', 'Left')
    await ver('a arrancar · x parar', 'G')
    writeFileSync(join(casa, 'denegado'), '')
    const fallo = await ver('✗ sin permiso', 'a')
    expect(fallo).toContain('✓ perfil')
    expect(fallo).not.toContain('✓ contexto')
    await ver('terminada', 'q')
    expect(readFileSync(llamadas, 'utf8')).toContain('docker stop')
  } finally {
    try { tmux('kill-server') } finally { rmSync(casa, { recursive: true, force: true }) }
  }
}, 240_000)

function simular(bin: string, accion: string, caso: string, ver = true, reconstruir = false, contenido = '', negado = '') {
  const casa = mkdtempSync(join(tmpdir(), 'remoto-'))
  const ficheros = join(casa, '.aws/emulator/9297')
  try {
    if (caso === 'enlace') {
      mkdirSync(join(casa, '.aws/emulator'), { recursive: true })
      mkdirSync(join(casa, 'ajenos'))
      symlinkSync(join(casa, 'ajenos'), ficheros)
    } else mkdirSync(ficheros, { recursive: true })
    if (caso === 'cambiado' || (caso !== 'externo' && accion !== 'arrancar' && accion !== 'vaciar')) {
      mkdirSync(join(casa, '.config/nubeiro'), { recursive: true })
      writeFileSync(join(casa, '.config/nubeiro/contextos.yaml'), 'contextos:\n  emulador: { proveedor: aws, perfil: emulador, clase: emulador, region: us-east-1 }\n')
    }
    for (const nombre of ['ca.pem', 'emulator_credentials', 'ajeno']) writeFileSync(join(ficheros, nombre), 'prueba')
    for (const programa of ['ssh', 'aws', 'docker', 'curl', 'scp']) writeFileSync(join(casa, programa), doble, { mode: 0o700 })
    writeFileSync(join(casa, 'llamadas'), '')
    if (contenido) {
      mkdirSync(join(casa, '.config/nubeiro/aws'), { recursive: true })
      writeFileSync(join(casa, '.config/nubeiro/aws/emulador.yaml'), contenido)
    }
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'emulador', accion, ...ver ? ['--ordenes'] : [], ...reconstruir ? ['--reconstruir'] : []], {
      cwd: casa, env: { HOME: casa, PATH: casa, CASO: caso, NEGADO: negado, LLAMADAS: join(casa, 'llamadas') }, stdin: 'ignore',
    })
    const normalizar = (b: Buffer) => b.toString().replaceAll(casa, '<casa>')
    const contextos = join(casa, '.config/nubeiro/contextos.yaml')
    const archivo = existsSync(contextos) ? readFileSync(contextos, 'utf8') : ''
    if (bin === 'nubeiro-ts' && !p.exitCode && ['arrancar', 'vaciar'].includes(accion)) {
      for (const nombre of ['ca.pem', 'emulator_credentials']) expect(statSync(join(ficheros, nombre)).mode & 0o777).toBe(0o600)
      expect(readFileSync(join(ficheros, 'ca.pem'), 'utf8')).toBe('certificado\n')
    }
    return { archivo, codigo: p.exitCode, salida: normalizar(p.stdout), error: normalizar(p.stderr), llamadas: normalizar(readFileSync(join(casa, 'llamadas'))), quedan: readdirSync(ficheros).sort() }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

function conGuardia(base: ReturnType<typeof simular>) {
  const destino = 'aws <configure> <get> <endpoint_url> <--profile> <emulador>\n'
  return { ...base, llamadas: base.llamadas.replace(/^aws <(sts|iam|ec2)>/m, destino + '$&') }
}

test('arrancar repone el perfil sin sembrar ni revelar las claves si ya corría', () => {
  const base = simular('go9', 'arrancar', 'activo')
  expect(base.codigo).toBe(0)
  expect(base.salida).not.toContain('secreto-falso')
  expect(base.llamadas).not.toContain('aws <iam>')
  expect(simular('nubeiro-ts', 'arrancar', 'activo')).toEqual(conGuardia(base))
})

for (const caso of ['nuevo', 'construir', 'imagen', 'tunel', 'reponer', 'ajeno', 'siembra', 'caducado', 'retraso', 'secreto']) test(`arrancar: ${caso}`, () => {
  const base = simular('go9', 'arrancar', caso)
  expect(base.codigo).toBe(['nuevo', 'construir', 'retraso'].includes(caso) ? 0 : 1)
  expect(base.llamadas).not.toMatch(/^docker </m)
  if (!base.codigo) expect(base.llamadas).toContain('aws <ec2> <create-key-pair>')
  if (caso === 'tunel') expect(base.llamadas).toContain('docker stop')
  if (caso === 'reponer') expect(base.llamadas).not.toContain('docker stop')
  expect(simular('nubeiro-ts', 'arrancar', caso)).toEqual(conGuardia(base))
})

for (const caso of ['activo', 'ocupado', 'parado']) test(`vaciar --reconstruir: ${caso}`, () => {
  const base = simular('go9', 'vaciar', caso, true, true)
  expect(base.codigo).toBe(caso === 'ocupado' ? 1 : 0)
  expect(base.llamadas.includes('docker build')).toBe(caso !== 'ocupado')
  expect(simular('nubeiro-ts', 'vaciar', caso, true, true)).toEqual(conGuardia(base))
})

test('al agotar la espera se para el contenedor nuevo y se retira el túnel', () => {
  const base = simular('go9', 'arrancar', 'agotado')
  expect(base.codigo).toBe(1)
  expect(base.error).toContain('no contestó en 30 s: no inicia; se ha parado')
  expect(base.quedan).toEqual(['ajeno'])
  expect(simular('nubeiro-ts', 'arrancar', 'agotado')).toEqual(base)
}, 240_000)

for (const caso of ['enlace', 'cambiado', 'ilegible']) test(`arrancar no pisa otro perfil ni sigue enlaces: ${caso}`, () => {
  const r = simular('nubeiro-ts', 'arrancar', caso)
  expect(r.codigo).toBe(1)
  expect(r.error).toContain('EMULADOR_SIN_PERFIL')
  expect(r.llamadas).not.toContain('aws <configure> <set>')
  expect(r.llamadas).not.toContain('docker run -d')
})

test('la siembra no sale a una cuenta aunque falle la configuración del destino', () => {
  const r = simular('nubeiro-ts', 'arrancar', 'desviado')
  expect(r.codigo).toBe(1)
  expect(r.error).toContain('sin endpoint')
  expect(r.llamadas).not.toMatch(/^aws <(sts|iam|ec2)>/m)
  expect(r.archivo).toBe('')
})

for (const accion of ['estado', 'parar']) for (const caso of ['parado', 'activo', 'cerrado', 'ausente', 'falta', 'fallo', ...accion === 'parar' ? ['ocupado'] : []]) {
  test(`emulador ${accion}: ${caso}`, () => {
    const base = simular('go9', accion, caso)
    expect(base.codigo).toBe(['parado', 'activo', 'cerrado'].includes(caso) ? 0 : 1)
    expect(base.llamadas).not.toMatch(/^docker </m)
    expect(base.quedan).toHaveLength(accion === 'parar' && !base.codigo ? 1 : 3)
    expect(base.quedan).toContain('ajeno')
    expect(simular('nubeiro-ts', accion, caso)).toEqual(base)
  })
}

for (const caso of ['ajeno', 'caducado']) test(`estado con perfil ${caso}`, () => {
  const base = simular('go9', 'estado', caso, false)
  expect(base.codigo).toBe(0)
  if (caso === 'ajeno') expect(base.llamadas).not.toContain('aws <sts>')
  expect(simular('nubeiro-ts', 'estado', caso, false)).toEqual(base)
})

test('estado no consulta la cuenta con destino externo aunque todavía no haya contextos guardados', () => {
  const r = simular('nubeiro-ts', 'estado', 'externo', false)
  expect(r.llamadas).not.toContain('aws <sts>')
  expect(r.salida).toContain('sin endpoint')
})

test('parar no borra los ficheros de otra carpeta ni da por cerrado un túnel que falló', () => {
  const enlace = simular('nubeiro-ts', 'parar', 'enlace')
  expect(enlace.codigo).toBe(1)
  expect(enlace.quedan).toEqual(['ajeno', 'ca.pem', 'emulator_credentials'])
  const cierre = simular('nubeiro-ts', 'parar', 'cierre')
  expect(cierre.codigo).toBe(1)
  expect(cierre.error).toContain('paso: túnel · reason: no se cerró')
  expect(cierre.salida).not.toContain('cerrado')
})

const serie = readFileSync(join(process.env.PARIDAD!, 'ts/catalogo/aws/emulador.yaml'), 'utf8')
const siembra = (orden: string) => serie.slice(0, serie.indexOf('\nsiembra:')) + `\nsiembra:\n  - titulo: propia\n    origen: EC2\n    orden: ${orden}\n`

test('la siembra y la espera propias se usan, y un rechazo se dice en castellano', () => {
  const propia = siembra('aws ec2 create-key-pair --key-name otra').replace('espera: 30s', 'espera: 0h0m1.5s')
  const base = simular('go9', 'arrancar', 'nuevo', true, false, propia)
  expect(base.codigo).toBe(0)
  expect(base.llamadas).toContain('<--key-name> <otra>')
  expect(base.llamadas).not.toContain('LabRole')
  expect(simular('nubeiro-ts', 'arrancar', 'nuevo', true, false, propia)).toEqual(conGuardia(base))
  const negado = 'An error occurred (AccessDenied) when calling the CreateKeyPair operation: denied'
  const fallo = simular('go9', 'arrancar', 'nuevo', true, false, propia, negado)
  expect(fallo.error).toContain('no tienes permiso para esto en esta cuenta · AccessDenied')
  expect(simular('nubeiro-ts', 'arrancar', 'nuevo', true, false, propia, negado)).toEqual(conGuardia(fallo))
  const agotado = simular('go9', 'arrancar', 'agotado', true, false, propia)
  expect(agotado.error).toContain('no contestó en 1 s')
  expect(simular('nubeiro-ts', 'arrancar', 'agotado', true, false, propia).error).toBe(agotado.error)
}, 240_000)

for (const [caso, contenido] of Object.entries({
  puerto: serie.replace('puerto: 9297', 'puerto: 9432').replace('us-east-1', 'eu-west-1'),
  recursos: serie.replace('memoria: 1g', 'memoria: 3g').replace('reposo: 3600', 'reposo: 7200'),
  siembra: siembra('aws ec2 create-key-pair --key-name otra'),
  'sin siembra': serie.slice(0, serie.indexOf('\nsiembra:')) + '\n',
  incompleto: 'equipo: macmini',
  ilegible: 'invalido: sí',
  'programa ausente': serie.replace('docker build', 'otro build'),
})) test(`plan con emulador propio: ${caso}`, () => {
  const args = 'arrancar --en-seco'
  const base = probar('go9', args, true, contenido)
  if (caso === 'puerto') expect(base.salida).toContain('127.0.0.1:9432')
  else if (caso === 'recursos') {
    expect(base.salida).toContain('--memory=3g')
    expect(base.salida).toContain('--idle-timeout 7200')
  } else if (caso === 'siembra') expect(base.salida).toContain('--key-name otra')
  else if (caso === 'sin siembra') expect(base.salida).not.toContain('LabRole')
  else expect(base.codigo).toBe(1)
  expect(probar('nubeiro-ts', args, true, contenido)).toEqual(base)
})

for (const [caso, contenido] of Object.entries({
  equipo: serie.replace('equipo: macmini', 'equipo: localhost'),
  'puerto como texto': serie.replace('puerto: 9297', 'puerto: -1'),
  'argumento de memoria': serie.replace('memoria: 1g', 'memoria: "1g --otra"'),
  lanzador: serie.replace('lanza: ssh', 'lanza: docker'),
  destino: serie.replaceAll('https://127.0.0.1', 'https://fuera.invalid'),
  ficheros: serie.replace('trae: [', 'trae: [../otro, '),
  'siembra que cambia el destino': siembra('aws configure set endpoint_url https://fuera.invalid'),
  'siembra con otro perfil': siembra('aws ec2 create-vpc --profile academy'),
  'siembra con otro destino': siembra('aws ec2 create-vpc --endpoint https://fuera.invalid'),
  'siembra con opciones delante': siembra('aws --region us-east-1 configure set endpoint_url https://fuera.invalid'),
  'siembra que inicia sesión': siembra('aws sso login'),
  'siembra con otro programa': siembra('curl https://fuera.invalid'),
  'siembra con una ruta': siembra('./aws ec2 create-vpc --profile emulador'),
  'siembra vacía': siembra('""'),
})) test(`bloquear emulador propio antes de ejecutar: ${caso}`, () => {
  const r = probar('nubeiro-ts', 'arrancar', true, contenido)
  expect(r.archivos).not.toContain('lanzados')
  expect(r.codigo).toBe(1)
  expect(r.error).toContain('CATALOGO_ROTO')
})

function probar(bin: string, opciones: string, dobles: boolean, contenido?: string) {
  const casa = mkdtempSync(join(tmpdir(), "emulador de 'prueba' "))
  try {
    if (contenido) {
      const dir = join(casa, '.config/nubeiro/aws')
      mkdirSync(dir, { recursive: true })
      writeFileSync(join(dir, 'emulador.yaml'), contenido)
    }
    if (dobles) for (const programa of ['ssh', 'aws', 'docker', 'curl', 'scp']) {
      writeFileSync(join(casa, programa), '#!/bin/sh\necho "$0" >> "$HOME/lanzados"\nexit 41\n', { mode: 0o700 })
    }
    const p = Bun.spawnSync([`${process.env.PARIDAD}/${bin}`, 'emulador', ...opciones.split(' ').filter(Boolean)], {
      cwd: casa, env: { HOME: casa, PATH: casa, XDG_RUNTIME_DIR: join(casa, 'túnel') }, stdin: 'ignore',
    })
    const normalizar = (b: Buffer) => b.toString().replaceAll(casa.replaceAll("'", "'\\''"), "<casa>'\\''").replaceAll(casa, '<casa>')
    return { codigo: p.exitCode, salida: normalizar(p.stdout), error: normalizar(p.stderr), archivos: readdirSync(casa).sort() }
  } finally { rmSync(casa, { recursive: true, force: true }) }
}

for (const opciones of ['', 'estado', 'parar', 'vaciar', 'arrancar', '--en-seco', 'arrancar --en-seco --reconstruir', '-en-seco parar', 'vaciar --ordenes --en-seco', 'mal', 'estado mal', '--otra', '--en-seco=no']) {
  test(`emulador ${opciones}: plan sin procesos o rechazo antes de conectar`, () => {
    const seco = opciones.includes('en-seco')
    const base = probar('go9', opciones, seco)
    expect(base.archivos).not.toContain('lanzados')
    if (opciones.startsWith('arrancar --')) {
      expect(base.salida).toContain('127.0.0.1:9297:127.0.0.1:9297 macmini')
      expect(base.salida).toContain('LabInstanceProfile')
    }
    expect(probar('nubeiro-ts', opciones, seco)).toEqual(base)
  })
}
