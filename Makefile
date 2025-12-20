.PHONY: all build test lint fmt vet tidy
go_files := $(shell find . -type f -name '*.go' -not -path './vendor/*')

all: test

build:
	go build -o bin/evault ./src

test:
	go test ./...

lint:
	go vet ./...

fmt:
	gofmt -w $(go_files)

vet: lint

tidy:
	go mod tidy
