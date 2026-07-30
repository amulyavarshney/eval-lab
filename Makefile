.PHONY: test build web pages serve cli

test:
	go test ./...

web:
	cd web && npm ci && npm run build

pages:
	cd web && npm ci && npm run build:pages
	cp web/dist-pages/index.html web/dist-pages/404.html

cli: web
	go build -o eval ./cmd/eval

build: cli

serve: cli
	./eval serve --addr :8080
