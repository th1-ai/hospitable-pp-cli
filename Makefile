.PHONY: build test lint install clean

build:
	go build -o bin/hospitable-pp-cli ./cmd/hospitable-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/hospitable-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/hospitable-pp-mcp ./cmd/hospitable-pp-mcp

install-mcp:
	go install ./cmd/hospitable-pp-mcp

build-all: build build-mcp
