# nubeiro

Terminal tool that builds and inspects cloud infrastructure by running AWS CLI. TypeScript compiled ahead of time with Bun into one executable per platform, catalogue embedded (ADR 0010; it was Go up to 0.1.0-alpha.9). Code, comments, docs and commits are in Spanish; use the terms of `GLOSSARY.md` exactly.

## Checks

- `scripts/check.sh`: types, tests, licence notices, catalogue against the installed AWS CLI, shell scripts. Run it before closing any code change.
- `scripts/build-release.sh "$(cat VERSION)" && scripts/installer-e2e.sh dist/releases "$(cat VERSION)"`: required when touching `install.sh`, `src/entrega.ts`, `src/instalar.ts` or `scripts/`.
- `scripts/paridad.sh [test files]`: compares this program, compiled with the 0.1.1-alpha.1 catalogue and its hand-drawn schemas, with the last Go alpha, built from its commit, key by key and command by command. The whole run takes about half an hour and needs Go and tmux; run the files that cover what you changed, and all of it before a release. `tests/paridad/README.md` lists what each file covers and every deliberate difference: a new one goes there with its reason.
- A recipe counts as done only after it ran and was cleaned in a real account; say which ones were not.
- `tests/aws-falso/aws`: a fake `aws` to rehearse a whole recipe, or an agent driving nubeiro, with no account. Put its folder first in `PATH`, set `AWS_FALSO_DIR`, point `HOME` at an empty folder and unset `XDG_CONFIG_HOME`, `XDG_STATE_HOME` and `XDG_DATA_HOME`: with those set, nubeiro ignores `HOME` and the rehearsal lands among the real runs. It proves the engine runs the steps, not that AWS accepts them.
- `scripts/ensayo-emulador.sh`: runs every recipe and variant through AWS Emulator on the homelab host, in its own `HOME`, and rewrites the table in `docs/emulador.md`. Needs ssh to `macmini` and no emulator already running; not part of `check.sh` or CI. Run it when touching `catalogo/aws/emulador.yaml`, `src/emulador.ts` or the steps of a recipe. It sits between the fake `aws` and a real account: it proves the emulator accepts the steps, which is still not AWS accepting them.

## Where things are

- `docs/design/nubeiro.md`: goal, decisions, scope. Read before proposing features.
- `docs/design/recetas.md`: the file format of recipes, pieces, resource types and price lists. Read before editing anything under `catalogo/aws/`. It is embedded and sent whole to the AI that writes a recipe: keep it about recipes.
- `docs/design/motores.md`: the format of `catalogo/ia.yaml`, the AI engines. Read before editing it.
- `docs/design/emulador.md`: the format of `catalogo/aws/emulador.yaml`. Read before editing it.
- `docs/design/terminal.md`: every screen. Read before changing `src/terminal.ts`, `src/vista-*.ts` or `src/plano.ts`.
- `docs/design/marca/`: the logo proposals and their source (`fuente/`). `src/logo.ts` draws the chosen one for the start view and the installer; its fixture (`tests/logo.txt`) comes from that source, so change both together.
- `docs/emulador.md`: which recipes pass in the emulator and why the rest do not. `docs/research/2026-12-06-aws-emulator.md`: what AWS Emulator is and how it was tried; it came out in November 2026, so read it before assuming anything about it.
- `docs/distribucion.md`: versions, channels, installer, release procedure. Read before touching `VERSION`, tags or `.github/workflows`.
- `docs/adr/`: decisions in force. `docs/work/`: open and closed jobs.
- `skills/nubeiro/SKILL.md`: what an agent outside this repo knows about nubeiro; `nubeiro skill` ships it. When a command, option or output it names changes, change it in the same commit (a test checks the names).

## Rules that no file enforces

- Every cloud operation is an `aws …` process (ADR 0002). No SDK dependency.
- The engine knows nothing about AWS: provider facts live in `catalogo/aws/`.
- nubeiro signs in to no AI and keeps no keys: an AI engine is a program that already did (ADR 0007), declared as data in `catalogo/ia.yaml`. The stock ones go through n_ein (`nein -runtime`), never by reading its folders. A question command must strip tools.
- `perfil.yaml` and `preferencias.yaml` belong to the user. nubeiro writes them only when an option changes, touching that key's lines (`poner` in `src/editar-yaml.ts`), never by re-encoding the file.
- Nothing leaves an emulator context for anywhere but this machine (ADR 0008): its profile must point at loopback, and `curl`, `ssh`, `scp` and `docker` are not launched there. The emulator itself runs only on the homelab host named in `emulador.yaml` (`macmini`) and reaches loopback through an ssh tunnel. Samu has said twice it must never run anywhere else: offer no option, flag or fallback that starts it on the machine running nubeiro. Emulator facts live in `catalogo/aws/emulador.yaml` and the `emulador` class of `proveedor.yaml`.
- Flat output is a contract for scripts and agents: `[ok]   clave   valor   [origen]` rows and `[ERR] :: CODIGO :: clave: valor · reason: …` on stderr; exit 0, 1 or 2.
- `VERSION` and the `bootstrap_tag` line of `install.sh` change together.
- Tags, releases and merges to `main` happen only when Samu asks. Published tags and assets are immutable: a fix is the next version.
- Dependencies and Bun are pinned to exact versions. What goes inside the executable needs its licence in `LICENCIAS.txt`.
- `src/yaml.ts` and `src/jmespath.ts` are ports of the Go libraries: fix them to match those, do not swap them for an npm package.
