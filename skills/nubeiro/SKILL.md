---
name: nubeiro
description: "nubeiro, Samu's terminal tool that builds, inspects, checks and cleans cloud infrastructure by running AWS CLI. Use when asked to solve a cloud exercise statement (enunciado) or build AWS infrastructure, to look at or change what an account holds, to check a build, or to clean it up."
---

# nubeiro

Drive `nubeiro` from the shell to turn a statement into running infrastructure. nubeiro owns the cloud plumbing; you own the mapping from the statement to nubeiro's words, and the user owns credentials, console screenshots and the written explanations.

Its vocabulary is Spanish and fixed: a **receta** is a whole exercise as ordered steps; a **pieza** is one operation on one thing; a **variante** is a named set of values inside a receta (usually a past exercise); a **hoja de valores** is a file of `valor: dato` lines for one run; an **ejecución** is one numbered run, which can be resumed (`seguir`) and undone (`limpiar`); a **contexto** is where operations land (an AWS CLI profile and region).

## Steps

1. **Situate.** Run `nubeiro contexto`. The line marked `▸` is where everything will land. If it is not `conectado`, stop and ask the user to run `nubeiro conectar <contexto>` themselves: it takes credentials, which you never read, paste or print. Note whether the context is marked real.

2. **Split the statement** into its requirements, quoting names, sizes, ports and tags exactly as written. Sort each into: infrastructure (nubeiro), inside a machine (see step 7), or evidence and explanation (the user's). Done when every sentence of the statement that asks for something sits in one of the three.

3. **Find the trunk.** `nubeiro buscar <words> --json` searches recetas, piezas and resource types at once, with the statement's own words (AWS console terms like `target group` work) and says how to launch each hit. `nubeiro recetas --json` lists every receta with its services, what it builds and its variantes; `nubeiro piezas --json` lists every pieza and the resource type it acts on. Pick the receta that covers most infrastructure requirements in the statement's order, then read it: `nubeiro receta leer <receta>` shows its steps, and `nubeiro receta hoja <receta> [--variante <v>]` shows every value with what it is and when it counts (`solo si <otro valor>` means it only applies when that sí/no is on). If no receta fits, the trunk is a sequence of piezas.

4. **Write the hoja.** Save `nubeiro receta hoja <receta> -o <fichero>` in the working folder and edit it: set the sí/no switches that turn requirements on or off, then the names and numbers from the statement. Lines you leave as they came keep being derived from the others, so change only what the statement fixes.

5. **Dry run.** `nubeiro receta <receta> --hoja <fichero> --en-seco` prints every step and the exact `aws` commands, and launches nothing. Check each infrastructure requirement against a step. Show the user one table: requirement → step that satisfies it → or what stays for a pieza, for the machine, or for them. Done when every requirement from step 2 has a row and the user has said yes.

6. **Run.** First open an encargo for the exercise, `nubeiro encargo abrir <nombre>` (lowercase, digits and hyphens; add `--etiqueta clave=valor` for tags the statement wants on everything): every run from now on is grouped under it. Then `nubeiro receta <receta> --hoja <fichero> --si --json`. The last line is `{"tipo":"fin","ejecucion":"0007","estado":…}`; keep the number. On a failure, read the `error` and any `arreglo` line, fix the value and resume with `nubeiro seguir <n> --valor <clave>=<dato>`: finished steps are not repeated and nothing is deleted. If `fin` carries `parada`, the run stopped on purpose, at a step a person must do (`manual` holds the instruction: pass it to the user verbatim) or after the step named by `--hasta <paso>`; `nubeiro seguir <n>` continues once it is done. Use `--hasta <paso>` yourself, with a step `paso` id from the dry run, when the statement wants manual work in the middle of a receta (prepare a disk before the image is taken). In a context marked real, nubeiro asks for the context name: leave that confirmation to the user.

7. **Finish with piezas** for what the receta did not cover: `nubeiro pieza <pieza> --valor <clave>=<dato> --si`. Inside an open encargo, a value that asks for a resource and is left out takes the last resource of that type the encargo created (check it with `nubeiro receta hoja <pieza>`, where it shows as `[encargo]`); when several exist, pass the id from the run's output or from `nubeiro ver <tipo> --mias --json`. Each pieza leaves its own ejecución. Work inside a machine that a receta does not do by user-data: `nubeiro entrar <máquina> -- <orden>` runs one command over ssh and returns its output and exit code (the machine by name or id; `--por <máquina>` jumps through a public one to reach a private one), and `nubeiro copiar <máquina> <origen>… :<destino>` copies files (paths on the machine start with `:`). Both need port 22 open to the user's IP and the key file on disk; without that, the pieza `ssm-orden` runs one shell line through Systems Manager when the machine has the instance profile. What statements usually ask inside a machine already exists as piezas that run through Systems Manager and return what the machine printed: `disco-montar` (format if empty, mount, fstab by UUID), `disco-crecer` (grow the filesystem after enlarging a volume), `maquina-por-dentro` (cpu, memory, disks, services: the proof after a resize) and `maquina-carga` (load the cpu for a while). The same scripts go over ssh with `nubeiro entrar <máquina> --pieza <pieza> --valor <clave>=<dato>`, and a script of your own with `--guion <fichero>`; both run as root. Hand the user an interactive `nubeiro entrar <máquina>` only for what needs a person.

8. **Check.** `nubeiro encargo comprobar --json` runs the checks of every ejecución in the encargo (`nubeiro comprobar <n> --json` does one). Report `bien`, `mal` and `a mano` per line; an `a mano` line is an instruction for the user, quoted as is. `nubeiro ver <tipo> <id> --json` gives each resource's `consola` link, which is what the user opens for screenshots.

9. **Close** with: the requirement table with its final state, the encargo name and its ejecución numbers (`nubeiro encargo ver`), the console links, what remains manual, and the cleanup command (`nubeiro encargo limpiar`, which undoes every run newest first). Clean only when the user asks for it, then `nubeiro encargo cerrar`.

## Reference

**When something does not answer.** `nubeiro llega <máquina o balanceador> --puerto <n> --json` walks the path from the user's machine inwards (running, public IP, route to an internet gateway, security group, network ACL; for a load balancer: active, listener, security group, healthy targets) and each failing line carries a hint with the command that fixes it. Run it before guessing.

**Proof of a scaling event.** `nubeiro pieza auto-scaling-cronologia --valor asg_nombre=<grupo> --si` prints the group's capacity, its activities and the state changes of its policy alarms, oldest first, in UTC.

**Output.** Rows are `[ok] clave valor [origen]`; `[..]` is in progress, `[--]` is skipped or unknown, and failures are `[ERR] :: CODIGO :: clave: valor · reason: …` on stderr. Exit 0 is fine, 1 means something checked or done is wrong, 2 means the command was not understood. With `--json` every line is one JSON object with a `tipo` and nothing else is printed; `recetas`, `piezas`, `ver`, `ejecuciones`, `comprobar`, `--en-seco` and runs accept it.

**Values.** Order of precedence: defaults, then `--variante`, then `--hoja`, then `--valor clave=dato`. A hoja with a key the receta lacks, or a value of the wrong type, fails with `HOJA_NO_VALE` and its line before anything runs.

**Names and identity.** Default names end in the user's suffix (`alumno`) and every resource carries the profile's tags. When the statement fixes that suffix or those tags (an exam that wants the student's full name), do not rewrite each name in the hoja: `nubeiro identidad --json` lists the saved identities, and `nubeiro encargo abrir <nombre> --identidad <identidad>` makes everything launched in that encargo use one; `--identidad <identidad>` on a single command does it for that command. If none fits, ask the user before saving one with `nubeiro identidad guardar <nombre> --alumno <sufijo>`: it writes their profile.

**Reuse.** Before creating, each step looks for a resource with that name and reuses it; `limpiar` only deletes what its own ejecución created. Rerunning a receta with the same names is therefore safe, and two exercises sharing a name collide: give each its own names.

**Learner Lab traps.** No role can be created: use `LabRole` and `LabInstanceProfile`. Only `us-east-1` and `us-west-2`. The key pair `vockey` exists only in `us-east-1`. Few instance types (t2.micro, t2.medium, t3.micro seen). The public IP changes on stop and start. The session lasts a few hours and its credentials change on restart.

**What nubeiro does not hold.** For a service with no receta or pieza (`nubeiro piezas --json` is the whole list), say so and use a free order: `nubeiro orden --deshace "aws <how to delete it>" --si --json -- aws <servicio> <operación> …` runs that exact `aws` command in the current context and region (nubeiro adds the profile, region and output options itself: leave them out) and records it as an ejecución inside the open encargo, so `encargo limpiar` undoes it and `encargo guion` exports it. Show each free order to the user in the dry-run table first (`--en-seco`), like any other step. Screenshots and the memoir are the user's.

**More.** `nubeiro ayuda` lists every command and option; `nubeiro receta guion <receta> --hoja <fichero>` exports the run as a bash script that works without nubeiro.
