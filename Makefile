# Makefile for goviewmodels

BINARY=goviewmodels
VERSION?=0.1.0
GOOS?=$(shell go env GOOS)
GOARCH?=$(shell go env GOARCH)

# Setup
.PHONY: setup
setup:
	go mod tidy

# Build
.PHONY: build
build:
	go build -o ${BINARY} .

# Install
.PHONY: install
install:
	go install .

# Run
.PHONY: run
run:
	go run main.go

# Test
.PHONY: test
test:
	go test ./...

# Test with coverage
.PHONY: test-coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

# Clean
.PHONY: clean
clean:
	rm -f ${BINARY}
	rm -f coverage.out

# Format
.PHONY: fmt
fmt:
	go fmt ./...

# Vet
.PHONY: vet
vet:
	go vet ./...

# Lint
.PHONY: lint
lint:
	golint ./...

# Release build for different platforms
.PHONY: release
release: release-linux release-macos release-windows

.PHONY: release-linux
release-linux:
	GOOS=linux GOARCH=amd64 go build -o dist/${BINARY}-linux-amd64-${VERSION} .
	GOOS=linux GOARCH=arm64 go build -o dist/${BINARY}-linux-arm64-${VERSION} .

.PHONY: release-macos
release-macos:
	GOOS=darwin GOARCH=amd64 go build -o dist/${BINARY}-darwin-amd64-${VERSION} .
	GOOS=darwin GOARCH=arm64 go build -o dist/${BINARY}-darwin-arm64-${VERSION} .

.PHONY: release-windows
release-windows:
	GOOS=windows GOARCH=amd64 go build -o dist/${BINARY}-windows-amd64-${VERSION}.exe .

# All
.PHONY: all
all: clean setup fmt vet test build

# Help
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  setup         - Download and tidy Go modules"
	@echo "  build         - Build the binary"
	@echo "  install       - Install the binary to GOPATH/bin"
	@echo "  run           - Run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format Go code"
	@echo "  vet           - Vet Go code"
	@echo "  lint          - Lint Go code"
	@echo "  release       - Build releases for all platforms"
	@echo "  all           - Run all checks and build"