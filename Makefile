.PHONY: help build test lint fmt clean install bench cover docs release

VERSION ?= $(shell cat VERSION)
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
	@echo "  release     Manual fallback: tag v$$(VERSION) and push (see docs/RELEASING.md)"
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

release:
	@test -n "$(VERSION)" || (echo "VERSION file is empty" && exit 1)
	git tag -a v$(VERSION) -m "Release v$(VERSION)"
	git push origin master
	git push origin v$(VERSION)
	@echo "Tag v$(VERSION) pushed - the release workflow builds binaries and publishes notes automatically."

clean:
	rm -rf bin/ dist/ coverage.out coverage.html

ci: fmt lint test-race cover
	@echo "All checks passed!"
