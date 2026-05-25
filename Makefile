.PHONY: build install test tidy

BINARY=wg

build:
	go build -o bin/$(BINARY) ./cmd/wg

install:
	go install ./cmd/wg

test:
	go test ./...

tidy:
	go mod tidy
