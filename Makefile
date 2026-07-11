BINARY  := kubectl-gonogo
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build test cover vet lint install clean

all: build

build:
	go build -ldflags '$(LDFLAGS)' -o bin/$(BINARY) ./cmd/kubectl-gonogo

test:
	go test -race ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1

vet:
	go vet ./...

lint:
	golangci-lint run

install:
	go install -ldflags '$(LDFLAGS)' ./cmd/kubectl-gonogo

clean:
	rm -rf bin dist coverage.out
