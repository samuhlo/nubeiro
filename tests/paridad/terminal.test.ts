import { expect, test } from 'bun:test'
import { mkdtempSync, readFileSync, rmSync, symlinkSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { ejecutar } from './comparar'

const dir = process.env.PARIDAD
if (!dir) throw new Error('Prepara la referencia según tests/paridad/README.md')

for (const args of [['-vista', 'recetas'], ['--vista', 'recetas', '--once'], ['-once', '-vista', 'recetas']]) {
  test(`sin terminal: ${args.join(' ')}`, () => {
    const base = ejecutar(`${dir}/go9`, args)
    expect(base.salida).toContain('RED PÚBLICA Y PRIVADA')
    expect(ejecutar(`${dir}/nubeiro-ts`, args)).toEqual(base)
  })
}

for (const programa of ['go9', 'nubeiro-ts']) {
  for (const salida of ['q', 'C-c']) {
    test(`${programa}: navegar, redimensionar y recuperar la terminal con ${salida}`, async () => {
      const hogar = mkdtempSync(join(tmpdir(), 'terminal-'))
      symlinkSync(join(dir, programa), join(hogar, 'nubeiro'))
      if (salida === 'q') {
        symlinkSync(join(process.cwd(), 'tests/aws-falso/aws'), join(hogar, 'aws'))
        symlinkSync(Bun.which('python3')!, join(hogar, 'python3'))
      }
      function tmux(...args: string[]) {
        const proceso = Bun.spawnSync(['tmux', '-S', join(hogar, 'socket'), '-f', '/dev/null', ...args], {
          cwd: hogar,
          env: { HOME: hogar, PATH: process.env.PATH, LANG: 'en_US.UTF-8', SHELL: '/bin/sh' },
          stderr: 'pipe',
        })
        if (proceso.exitCode !== 0) throw new Error(proceso.stderr.toString())
        return proceso.stdout.toString()
      }
      async function ver(texto: string) {
        const fin = Date.now() + 10_000
        let pantalla: string
        do {
          pantalla = tmux('capture-pane', '-p')
          if (pantalla.includes(texto)) return pantalla
          await Bun.sleep(25)
        } while (Date.now() < fin)
        throw new Error(`No apareció ${texto}:\n${pantalla}`)
      }
      const ajustes = programa === 'go9' && process.platform === 'darwin'
        ? "stty -a | sed 's/ -pendin / pendin /g'"
        : 'stty -g'
      try {
        tmux('new-session', '-d', '-x', '110', '-y', '32',
          `antes=$(${ajustes}); AWS_FALSO_DIR="$PWD" PATH="$PWD" ./nubeiro -vista recetas; test -n "$antes" && test "$antes" = "$(${ajustes})" && echo restaurada; exec /bin/sh`)
        expect(await ver('RED PÚBLICA Y PRIVADA')).toContain('▸ red pública y privada')
        tmux('send-keys', 'g')
        await ver('▸ + receta nueva')
        tmux('send-keys', 'G')
        expect(await ver('ETIQUETAR Y VERIFICAR')).toContain('▸ etiquetar y verificar')
        tmux('send-keys', 'Home', 'j')
        await ver('RED PÚBLICA Y PRIVADA')
        tmux('send-keys', 'Down')
        expect(await ver('PEERING ENTRE DOS VPC')).toContain('▸ peering entre dos vpc')
        tmux('resize-window', '-x', '56', '-y', '25')
        expect(await ver('\n  PEERING ENTRE DOS VPC')).toContain('▸ peering entre dos vpc')
        tmux('send-keys', 'k')
        await ver('RED PÚBLICA Y PRIVADA')
        tmux('resize-window', '-x', '110', '-y', '32')
        await ver('│  RED PÚBLICA Y PRIVADA')
        tmux('send-keys', 'Left')
        await ver('▸ r  Recetas')
        tmux('send-keys', '?')
        await ver('013  AYUDA')
        tmux('send-keys', 'Escape')
        await ver('▸ r  Recetas')
        if (salida === 'q') {
          tmux('send-keys', 'c')
          expect(await ver('▸ academy')).toContain('4712…8830')
          tmux('send-keys', 'v')
          await ver('get-caller-identity')
          tmux('send-keys', 'd')
          await ver('es fijo y no se quita')
          tmux('send-keys', 'j', 'p')
          await ver('no se conecta: a lo arranca y x lo para')
          tmux('send-keys', 'k', 'Enter')
          await ver('ahora en «academy»')
          tmux('send-keys', 's')
          await ver('pulsa p para pegar credenciales')
          tmux('send-keys', 'n')
          await ver('nombre del contexto')
          tmux('send-keys', 'curso', 'Enter')
          await ver('curso · pegar credenciales')
          tmux('send-keys', 'aws_secret_access_key=NO-IMPRIMIR', 'Enter', 'Enter')
          expect(await ver('falta «aws_access_key_id»')).not.toContain('NO-IMPRIMIR')
          tmux('send-keys', 'r')
          await ver('pega y pulsa enter dos veces')
          tmux('send-keys', 'aws_access_key_id=PRUEBA-NO-IMPRIMIR', 'Enter', 'aws_secret_access_key=NO-IMPRIMIR', 'Enter', 'aws_session_token=TOKEN-NO-IMPRIMIR', 'Enter', 'Enter')
          expect(await ver('guardadas en el perfil')).not.toContain('NO-IMPRIMIR')
          tmux('send-keys', 'Enter')
          await ver('▸ curso')
          tmux('send-keys', 'd')
          await ver('d otra vez para quitar «curso»')
          tmux('send-keys', 'd')
          await ver('«curso» quitado')
          tmux('send-keys', 'Left')
          await ver('▸ r  Recetas')
        }
        tmux('send-keys', 'o')
        await ver('015  OPCIONES')
        tmux('send-keys', 'j')
        expect(await ver('│  ALUMNO')).toContain('▸ alumno')
        tmux('send-keys', 'Enter', 'Space', 'Enter')
        await ver('solo letras')
        tmux('send-keys', 'Escape')
        await ver('enter cambiar')
        tmux('send-keys', 'j', 'Enter', 'q', '?')
        await ver('q?▏')
        tmux('send-keys', 'Escape')
        await ver('enter cambiar')
        tmux('send-keys', 'Enter', 'Ana', 'Enter')
        await ver('ahora   Ana')
        tmux('send-keys', 'j', 'n', 'Curso=web', 'Enter')
        await ver('▸ Curso')
        tmux('send-keys', 'r', 'Equipo', 'Enter')
        await ver('▸ Equipo')
        tmux('send-keys', 'd')
        await ver('d otra vez para quitar etiquetas.Equipo')
        tmux('send-keys', 'k', 'j', 'd')
        await ver('d otra vez para quitar etiquetas.Equipo')
        tmux('send-keys', 'd')
        await ver('quitada: etiquetas.Equipo')
        const perfil = readFileSync(join(hogar, '.config/nubeiro/perfil.yaml'), 'utf8')
        expect(perfil).toContain('Ana')
        expect(perfil).not.toContain('Equipo:')
        tmux('send-keys', 'g', ...Array(14).fill('j'))
        await ver('▸ ver_ordenes')
        tmux('send-keys', 'Enter')
        await ver('enter elegir')
        tmux('send-keys', 'j', 'Enter')
        await ver('ahora   siempre')
        tmux('send-keys', 'Left')
        await ver('▸ r  Recetas')
        tmux('send-keys', 'r')
        await ver('RED PÚBLICA Y PRIVADA')
        if (salida === 'q') {
          tmux('send-keys', 'l')
          expect(await ver('008  RECETA')).toContain('una vpc con una subred')
          tmux('send-keys', 'Space')
          await ver('$ aws ec2')
          tmux('send-keys', 'G')
          await ver('comprobaciones')
          tmux('send-keys', 'g')
          await ver('una vpc con una subred')
          tmux('send-keys', 'Left')
          await ver('▸ red pública y privada')
        } else {
          tmux('send-keys', 'l')
          await ver('\n  aws: no se pueden listar los perfiles')
        }
        tmux('send-keys', 'm')
        await ver('por módulo')
        tmux('send-keys', 'f', 'p', 'e', 'e', 'r', 'i', 'n', 'g')
        await ver('▸ peering entre dos vpc')
        tmux('send-keys', 'Enter')
        tmux('send-keys', salida)
        expect(await ver('restaurada')).not.toContain('RED PÚBLICA Y PRIVADA')
        if (salida === 'q') {
          tmux('send-keys', `antes=$(${ajustes}); AWS_FALSO_DIR="$PWD" PATH="$PWD" ./nubeiro conectar prueba; test "$antes" = "$(${ajustes})" && echo conexion-restaurada`, 'Enter')
          await ver('pega el bloque')
          tmux('send-keys', 'aws_access_key_id=PRUEBA-NO-IMPRIMIR', 'Enter')
          expect(await ver('│ aws_access_key_id=PRUE····')).not.toContain('NO-IMPRIMIR')
          tmux('send-keys', 'aws_secret_access_key=SECRETO-NO-IMPRIMIR', 'Enter', 'aws_session_token=TOKEN-NO-IMPRIMIR', 'Enter', 'Enter')
          expect(await ver('guardadas en el perfil')).not.toContain('NO-IMPRIMIR')
          await ver('\nconexion-restaurada')
          writeFileSync(join(hogar, '.config/nubeiro/contextos.yaml'), 'actual: instituto\ncontextos:\n  instituto: { proveedor: aws, perfil: academy, clase: sso }\n')
          tmux('send-keys', `antes=$(${ajustes}); AWS_FALSO_DIR="$PWD" PATH="$PWD" ./nubeiro -vista contexto; test "$antes" = "$(${ajustes})" && echo sso-restaurada`, 'Enter')
          await ver('▸ instituto')
          tmux('send-keys', 's')
          await ver('iniciar sesión')
          await ver('4712 0000 8830')
          tmux('send-keys', 'Enter')
          await ver('▸ instituto')
          tmux('send-keys', 'q')
          await ver('\nsso-restaurada')
        }
      } finally {
        try { tmux('kill-server') } finally { rmSync(hogar, { recursive: true, force: true }) }
      }
    }, 12000)
  }
}
