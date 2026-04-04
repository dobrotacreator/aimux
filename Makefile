# Makefile
BINARY = aimux
VERSION ?= 0.1.0

.PHONY: build build-all build-linux build-darwin clean test

# Build for current platform
build:
	go build -ldflags="-s -w" -o $(BINARY) main.go

# Build for all target platforms
build-all: build-darwin build-linux

# macOS (host)
build-darwin:
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY)-darwin-arm64 main.go

# Linux (containers)
build-linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY)-linux-amd64 main.go

test:
	go test ./... -v

clean:
	rm -f $(BINARY) $(BINARY)-darwin-arm64 $(BINARY)-linux-amd64
