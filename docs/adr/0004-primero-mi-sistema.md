# 0004 · Primero completo en el sistema de Samu

Fecha: 2026-12-04 · Estado: en vigor · Decide: Samu · Sustituye a la propuesta anterior de hacerlo portable desde el principio

## Decisión

nubeiro se hace primero entero para Omarchy (Linux, x86-64), usando lo que ya hay instalado: AWS CLI, Docker, el editor, el navegador. Llevarlo a otros sitios (Windows, un pendrive, una web en el VPS que hable con el Mac mini) se decide después, con la herramienta ya funcionando.

## Consecuencias

- **Carpetas estándar de Linux.** Configuración, perfil y recetas propias en `~/.config/nubeiro/`. Ejecuciones y registro en `~/.local/state/nubeiro/`.
- **Las credenciales son las de AWS CLI.** nubeiro no guarda credenciales por su cuenta: escribe y usa perfiles de `~/.aws/`, igual que se hace en clase con `aws configure --profile academy`.
- **No se diseña nada pensando en Windows** ni en equipos sin AWS CLI. Tampoco se hace nada que lo impida a propósito.

## Lo que queda abierto

Cómo usar nubeiro fuera de casa. Opciones nombradas por Samu, sin decidir: pendrive con todo, o una aplicación web en el VPS que use las herramientas del Mac mini. Se piensa cuando lo demás esté hecho.

## Después

- 2026-12-06 · nubeiro se publica con instalador (ADR 0006). La decisión sigue en vigor: se añade macOS arm64 como plataforma comprobada en cada cambio, sin uso diario, y el programa instalado va a `~/.local/share/nubeiro` con un enlace en `~/.local/bin`.
