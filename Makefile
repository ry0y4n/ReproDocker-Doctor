BINARY_NAME=reprodoctor
GO=go
GOFLAGS=-trimpath
LDFLAGS=-s -w

.PHONY: all build test lint clean

all: build

build:
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o bin/$(BINARY_NAME) ./cmd/reprodoctor

test:
	$(GO) test -race -cover ./...

test-verbose:
	$(GO) test -race -cover -v ./...

test-coverage:
	$(GO) test -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

lint:
	$(GO) vet ./...

clean:
	rm -rf bin/ coverage.out coverage.html

run: build
	./bin/$(BINARY_NAME)
