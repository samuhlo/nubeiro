# nubeiro

Terminal tool that builds and inspects cloud infrastructure by running AWS CLI. Go, one static binary with the catalogue embedded. Code, comments, docs and commits are in Spanish; use the terms of `GLOSSARY.md` exactly.

## Checks

- `scripts/check.sh`: format, vet, race tests, catalogue against the installed AWS CLI, shell scripts. Run it before closing any code change.
- `scripts/build-release.sh "$(cat VERSION)" && scripts/installer-e2e.sh dist/releases "$(cat VERSION)"`: required when touching `install.sh`, `internal/entrega`, `cmd/nubeiro/entrega.go` or `scripts/`.
- A recipe counts as done only after it ran and was cleaned in a real account; say which ones were not.
- `tests/aws-falso/aws`: a fake `aws` to rehearse a whole recipe, or an agent driving nubeiro, with no account. Put its folder first in `PATH`, set `AWS_FALSO_DIR` and point `HOME` at an empty folder. It proves the engine runs the steps, not that AWS accepts them.
- `ENSAYO_EN=macmini scripts/ensayo-emulador.sh`: runs every recipe and variant through AWS Emulator, in its own `HOME`, and rewrites the table in `docs/emulador.md`. `ENSAYO_EN` is the ssh host where the emulator runs (Samu's homelab is `macmini`; `aqui` needs local docker). Needs no emulator already running; not part of `check.sh` or CI. Run it when touching `catalogo/aws/emulador.yaml`, `internal/emulador` or the steps of a recipe. It sits between the fake `aws` and a real account: it proves the emulator accepts the steps, which is still not AWS accepting them.

## Where things are

- `docs/design/nubeiro.md`: goal, decisions, scope. Read before proposing features.
- `docs/design/recetas.md`: the file format of recipes, pieces, resource types and price lists. Read before editing anything under `catalogo/`.
- `docs/design/terminal.md`: every screen. Read before changing `internal/pantalla` or `internal/plano`.
- `docs/emulador.md`: which recipes pass in the emulator and why the rest do not. `docs/research/2026-12-06-aws-emulator.md`: what AWS Emulator is and how it was tried; it came out in November 2026, so read it before assuming anything about it.
- `docs/distribucion.md`: versions, channels, installer, release procedure. Read before touching `VERSION`, tags or `.github/workflows`.
- `docs/adr/`: decisions in force. `docs/work/`: open and closed jobs.
- `skills/nubeiro/SKILL.md`: what an agent outside this repo knows about nubeiro; `nubeiro skill` ships it. When a command, option or output it names changes, change it in the same commit (a test checks the names).

## Rules that no file enforces

- Every cloud operation is an `aws …` process (ADR 0002). No SDK dependency.
- The engine knows nothing about AWS: provider facts live in `catalogo/aws/`.
- Nothing leaves an emulator context for anywhere but this machine (ADR 0008): its profile must point at loopback, and `curl`, `ssh`, `scp` and `docker` are not launched there. The emulator itself runs on the homelab host and reaches loopback through an ssh tunnel; it never starts on the machine running nubeiro unless asked with `--en aqui`. Emulator facts live in `catalogo/aws/emulador.yaml` and the `emulador` class of `proveedor.yaml`.
- Flat output is a contract for scripts and agents: `[ok]   clave   valor   [origen]` rows and `[ERR] :: CODIGO :: clave: valor · reason: …` on stderr; exit 0, 1 or 2.
- `VERSION` and the `bootstrap_tag` line of `install.sh` change together.
- Tags, releases and merges to `main` happen only when Samu asks. Published tags and assets are immutable: a fix is the next version.
- Bubble Tea and Lip Gloss stay pinned to the versions of the n_ein launcher.
