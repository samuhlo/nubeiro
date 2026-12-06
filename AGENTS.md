# nubeiro

Terminal tool that builds and inspects cloud infrastructure by running AWS CLI. Go, one static binary with the catalogue embedded. Code, comments, docs and commits are in Spanish; use the terms of `GLOSSARY.md` exactly.

## Checks

- `scripts/check.sh`: format, vet, race tests, catalogue against the installed AWS CLI, shell scripts. Run it before closing any code change.
- `scripts/build-release.sh "$(cat VERSION)" && scripts/installer-e2e.sh dist/releases "$(cat VERSION)"`: required when touching `install.sh`, `internal/entrega`, `cmd/nubeiro/entrega.go` or `scripts/`.
- A recipe counts as done only after it ran and was cleaned in a real account; say which ones were not.
- `tests/aws-falso/aws`: a fake `aws` to rehearse a whole recipe, or an agent driving nubeiro, with no account. Put its folder first in `PATH`, set `AWS_FALSO_DIR` and point `HOME` at an empty folder. It proves the engine runs the steps, not that AWS accepts them.

## Where things are

- `docs/design/nubeiro.md`: goal, decisions, scope. Read before proposing features.
- `docs/design/recetas.md`: the file format of recipes, pieces, resource types and price lists. Read before editing anything under `catalogo/aws/`. It is embedded and sent whole to the AI that writes a recipe: keep it about recipes.
- `docs/design/motores.md`: the format of `catalogo/ia.yaml`, the AI engines. Read before editing it.
- `docs/design/terminal.md`: every screen. Read before changing `internal/pantalla` or `internal/plano`.
- `docs/distribucion.md`: versions, channels, installer, release procedure. Read before touching `VERSION`, tags or `.github/workflows`.
- `docs/adr/`: decisions in force. `docs/work/`: open and closed jobs.
- `skills/nubeiro/SKILL.md`: what an agent outside this repo knows about nubeiro; `nubeiro skill` ships it. When a command, option or output it names changes, change it in the same commit (a test checks the names).

## Rules that no file enforces

- Every cloud operation is an `aws …` process (ADR 0002). No SDK dependency.
- The engine knows nothing about AWS: provider facts live in `catalogo/aws/`.
- nubeiro signs in to no AI and keeps no keys: an AI engine is a program that already did (ADR 0007), declared as data in `catalogo/ia.yaml`. The stock ones go through n_ein (`nein -runtime`), never by reading its folders. A question command must strip tools.
- `perfil.yaml` and `preferencias.yaml` belong to the user. nubeiro writes them only when an option changes, touching that key's lines (`archivo.Poner`), never by re-encoding the file.
- Flat output is a contract for scripts and agents: `[ok]   clave   valor   [origen]` rows and `[ERR] :: CODIGO :: clave: valor · reason: …` on stderr; exit 0, 1 or 2.
- `VERSION` and the `bootstrap_tag` line of `install.sh` change together.
- Tags, releases and merges to `main` happen only when Samu asks. Published tags and assets are immutable: a fix is the next version.
- Bubble Tea and Lip Gloss stay pinned to the versions of the n_ein launcher.
