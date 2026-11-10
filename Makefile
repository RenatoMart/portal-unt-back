GO ?= go

.PHONY: run build test tidy docker
run:      ## Ejecuta la API en local (lee .env)
	$(GO) run ./cmd/server
build:    ## Compila el binario en bin/server
	$(GO) build -o bin/server ./cmd/server
test:
	$(GO) test ./...
tidy:
	$(GO) mod tidy
docker:   ## Levanta la API con Docker
	docker compose up --build

panel:    ## Compila el panel React en panel/dist (se embebe en el binario)
	cd panel && npm install && npm run build
