BINARY := lazyvbox
MODULE := github.com/Eduardo-Aguilar-21/lazyvbox
PREFIX ?= /usr/local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo development)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X '$(MODULE)/internal/version.Version=$(VERSION)' -X '$(MODULE)/internal/version.Commit=$(COMMIT)' -X '$(MODULE)/internal/version.Date=$(BUILD_DATE)'

.PHONY: build run test test-race fmt fmt-check vet check clean install uninstall dist checksums

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/lazyvbox

run:
	go run ./cmd/lazyvbox

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	go fmt ./...

fmt-check:
	@test -z "$$(gofmt -l .)"

vet:
	go vet ./...

check: fmt-check vet test test-race build

clean:
	rm -rf bin dist

install: build
	mkdir -p $(PREFIX)/bin
	install -m 0755 bin/$(BINARY) $(PREFIX)/bin/$(BINARY)

uninstall:
	rm -f $(PREFIX)/bin/$(BINARY)

dist:
	rm -rf dist
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/lazyvbox-linux-amd64 ./cmd/lazyvbox
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/lazyvbox-linux-arm64 ./cmd/lazyvbox

checksums: dist
	cd dist && sha256sum lazyvbox-linux-amd64 lazyvbox-linux-arm64 > checksums.txt
