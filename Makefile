# nubeiro · construir y probar
.PHONY: build test vet limpiar

build:
	go build -trimpath -o dist/nubeiro ./cmd/nubeiro

test:
	go test ./...

vet:
	go vet ./...

limpiar:
	rm -rf dist
