import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

interface Resultado {
  codigo: number
  salida: string
  error: string
}

export function ejecutar(binario: string, args: string[]): Resultado {
  const hogar = mkdtempSync(join(tmpdir(), 'nubeiro paridad '))
  try {
    const proceso = Bun.spawnSync([binario, ...args], {
      cwd: hogar,
      env: { HOME: hogar, PATH: hogar, LANG: 'C.UTF-8', TMPDIR: hogar },
      stdin: 'ignore',
      stdout: 'pipe',
      stderr: 'pipe',
      timeout: 5000,
    })
    if (proceso.exitCode === null || proceso.signalCode) {
      throw new Error(`${binario}: ${proceso.signalCode ?? 'sin código de salida'}`)
    }
    return {
      codigo: proceso.exitCode,
      salida: proceso.stdout.toString(),
      error: proceso.stderr.toString(),
    }
  } finally {
    rmSync(hogar, { recursive: true, force: true })
  }
}

export function comparar(base: Resultado, nueva: Resultado) {
  return (['codigo', 'salida', 'error'] as const).filter(clave => base[clave] !== nueva[clave])
}
