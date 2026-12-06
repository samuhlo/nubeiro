# nubeiro · construir y probar
.PHONY: build test vet limpiar

# MOTIVO -> Lo construido en casa no se confunde con una release: lleva el commit.
VERSION := $(shell cat VERSION)+local.$(shell git rev-parse --short HEAD 2>/dev/null || echo sin-git)

build:
	go build -trimpath -ldflags "-X main.inyectada=$(VERSION)" -o dist/nubeiro ./cmd/nubeiro

test:
	go test ./...

vet:
	go vet ./...

limpiar:
	rm -rf dist
