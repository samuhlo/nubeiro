interface Peticion {
  args: string[]
  entrada?: string
  entorno?: Record<string, string>
}

export class ProgramaAusente extends Error {}

export function abrir<T>(programa: string, iniciar: () => T) {
  try { return iniciar() }
  catch (e) {
    if ((e as NodeJS.ErrnoException).code !== 'ENOENT') throw e
    throw new ProgramaAusente(`${programa}: programa no encontrado`)
  }
}

// Si un programa está en el PATH.
// MOTIVO -> Bun.which y Bun.spawn buscan en el PATH con el que arrancó el proceso si no se
// les da otro, y nubeiro le añade su carpeta de enlaces.
export const hayPrograma = (programa: string) => !!Bun.which(programa, { PATH: process.env.PATH ?? '' })

// Suelta la terminal a un programa y espera a que acabe.
export function enLaTerminal(args: string[], entorno?: Record<string, string>) {
  return abrir(args[0], () => Bun.spawn(args, { stdin: 'inherit', stdout: 'inherit', stderr: 'inherit', env: { ...process.env, ...entorno } })).exited
}

export async function lanzar({ args, entorno, entrada }: Peticion, señal?: AbortSignal) {
  if (!args.length) throw new Error('petición sin programa')
  señal?.throwIfAborted()
  const proceso = abrir(args[0], () => Bun.spawn(args, {
    env: { ...process.env, ...entorno },
    stdin: entrada === undefined ? 'ignore' : Buffer.from(entrada),
    stdout: 'pipe',
    stderr: 'pipe',
  }))
  const cancelar = () => proceso.kill('SIGKILL')
  señal?.addEventListener('abort', cancelar, { once: true })
  try {
    const [codigo, salida, error] = await Promise.all([
      proceso.exited,
      new Response(proceso.stdout).text(),
      new Response(proceso.stderr).text(),
    ])
    return { codigo: proceso.signalCode ? -1 : codigo, salida, error }
  } finally {
    señal?.removeEventListener('abort', cancelar)
  }
}
