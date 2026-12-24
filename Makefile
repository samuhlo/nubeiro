# nubeiro · construir y probar
.PHONY: build test limpiar

# MOTIVO -> Lo construido en casa no se confunde con una release: lleva el commit.
VERSION := $(shell cat VERSION)+local.$(shell git rev-parse --short HEAD 2>/dev/null || echo sin-git)

build:
	bun install --frozen-lockfile
	bun compile src/nubeiro.ts --define 'VERSION_CONSTRUIDA="$(VERSION)"' --outfile dist/nubeiro

test:
	bun test ./tests/*.test.ts

limpiar:
	rm -rf dist
