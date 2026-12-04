# nubeiro

// el que lleva las nubes //

Herramienta de terminal para trabajar en la nube. Monta infraestructura pidiendo solo lo que cambia, deja ver y cambiar lo que hay, comprueba que está bien, y enseña las órdenes de AWS CLI que usa cuando se le pide. Go, sobre AWS CLI, con el estilo de n_ein.

En construcción: la v1 se hace tarea a tarea según el documento de trabajo.

```
make          # construye dist/nubeiro (necesita Go: mise use --global go@latest)
make test     # go test ./...
go test -tags aws ./catalogo   # el catálogo contra el AWS CLI instalado, sin red
dist/nubeiro doctor
```

| Documento | Para qué |
|---|---|
| [docs/design/nubeiro.md](docs/design/nubeiro.md) | Objetivo, decisiones, forma, horizonte y criterios de éxito |
| [docs/design/terminal.md](docs/design/terminal.md) | Cómo se ve cada pantalla |
| [docs/design/recetas.md](docs/design/recetas.md) | El formato de los archivos de recetas, piezas y recursos |
| [docs/design/catalogo.md](docs/design/catalogo.md) | Todo el curso convertido en recetas, variantes y piezas |
| [docs/adr/](docs/adr/) | Go · AWS CLI · archivos · primero mi sistema · proveedores |
| [docs/work/2026-12-04-nubeiro-v1.md](docs/work/2026-12-04-nubeiro-v1.md) | Las tareas, por bloques |
| [GLOSSARY.md](GLOSSARY.md) · [AGENTS.md](AGENTS.md) | Vocabulario y reglas para n_ein |

Para seguir con n_ein: abrirlo en esta carpeta y decirle «continúa donde lo dejamos».
