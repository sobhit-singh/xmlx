.PHONY: help build test lint fmt clean install bench cover docs

VERSION ?= 0.1.0
BUILD_FLAGS := -ldflags "-X main.Version=$(VERSION)"

help:
	@echo "xmlx - The Ultimate XML Toolkit"
	@echo ""
	@echo "Available targets:"
	@echo "  build       Build the binary"
	@echo "  install     Install the binary"
	@echo "  test        Run tests"
	@echo "  test-race   Run tests with race detector"
	@echo "  cover       Generate coverage report"
	@echo "  lint        Run linter"
	@echo "  fmt         Format code"
	@echo "  bench       Run benchmarks"
	@echo "  docs        Regenerate docs/CLI_REFERENCE.md from command definitions"
	@echo "  clean       Clean build artifacts"
	@echo "  ci          Run all CI checks"

build:
	go build $(BUILD_FLAGS) -o bin/xmlx cmd/xmlx/main.go

install:
	go install $(BUILD_FLAGS) cmd/xmlx/main.go

test:
	go test -v -timeout 30s ./...

test-race:
	go test -v -race -timeout 30s ./...

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	go mod tidy

bench:
	go test -bench=. -benchmem ./...

docs:
	go run ./cmd/gendocs

clean:
	rm -rf bin/ dist/ coverage.out coverage.html

ci: fmt lint test-race cover
	@echo "All checks passed!"
