.PHONY: build install test tidy build-all

BINARY=wg
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS=-ldflags "-s -w -X github.com/wardengate/cli/internal/cmd.Version=$(VERSION)"

build:
	go build -trimpath $(LDFLAGS) -o bin/$(BINARY) ./cmd/wg

install:
	go install -trimpath $(LDFLAGS) ./cmd/wg

test:
	go test ./...

tidy:
	go mod tidy

build-all:
	@mkdir -p dist
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath $(LDFLAGS) -o dist/wg-windows-amd64.exe ./cmd/wg
	CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath $(LDFLAGS) -o dist/wg-linux-amd64 ./cmd/wg
	CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath $(LDFLAGS) -o dist/wg-linux-arm64 ./cmd/wg
	CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -trimpath $(LDFLAGS) -o dist/wg-darwin-amd64 ./cmd/wg
	CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -trimpath $(LDFLAGS) -o dist/wg-darwin-arm64 ./cmd/wg
