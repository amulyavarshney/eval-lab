.PHONY: test build web pages serve cli

test:
	go test ./...

web:
	cd web && npm ci && npm run build

pages:
	cd web && npm ci && npm run build:pages

cli: web
	go build -o eval ./cmd/eval

build: cli

serve: cli
	./eval serve --addr :8080
