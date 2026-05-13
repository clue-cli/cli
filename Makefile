.PHONY: all build test fmt vet tidy run install clean release-snapshot docs

BINARY := clue
PKG    := github.com/getclue/clue-cli

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X $(PKG)/internal/buildinfo.Version=$(VERSION) \
           -X $(PKG)/internal/buildinfo.Commit=$(COMMIT) \
           -X $(PKG)/internal/buildinfo.Date=$(DATE)

all: build

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/clue

test:
	go test ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

run: build
	./bin/$(BINARY)

install: build
	install bin/$(BINARY) $(GOBIN)/$(BINARY)

clean:
	rm -rf bin dist

release-snapshot:
	goreleaser release --snapshot --clean

docs:
	@mkdir -p docs
	go run ./tools/docgen docs/cli-reference.md
