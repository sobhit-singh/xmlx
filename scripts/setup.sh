#!/bin/bash
# Setup script for development environment
# Run this after cloning the repository

set -e

echo "Setting up xmlx development environment..."

# Check Go version
GO_VERSION=$(go version | grep -oP 'go\K[\d.]+')
echo "Go version: $GO_VERSION"

if ! command -v golangci-lint &> /dev/null; then
    echo "Installing golangci-lint..."
    curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin
fi

echo "Installing dependencies..."
go mod download
go mod tidy

echo "Running tests..."
go test ./...

echo "Running linter..."
golangci-lint run ./...

echo ""
echo "✓ Development environment setup complete!"
echo ""
echo "Quick start:"
echo "  make build          # Build the binary"
echo "  make test           # Run tests"
echo "  make fmt            # Format code"
echo "  make lint           # Run linter"
echo "  make bench          # Run benchmarks"
echo ""
echo "Happy coding! 🚀"
