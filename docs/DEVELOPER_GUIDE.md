# Developer Guide

This guide provides information for developers who want to contribute to or extend xmlx.

## Table of Contents

1. [Getting Started](#getting-started)
2. [Development Environment](#development-environment)
3. [Project Structure](#project-structure)
4. [Adding a New Command](#adding-a-new-command)
5. [Working with Tests](#working-with-tests)
6. [Debugging](#debugging)
7. [Performance Tips](#performance-tips)
8. [Common Tasks](#common-tasks)

## Getting Started

### Prerequisites

- Go 1.22 or later
- Git
- Make
- (Optional) golangci-lint for linting

### Clone and Setup

```bash
git clone https://github.com/sobhit-singh/xmlx.git
cd xmlx

# Verify setup
make test
```

### Run the Application

```bash
# Build the binary
make build

# Run a command
./bin/xmlx format testdata/sample.xml

# Or install and use directly
make install
xmlx format testdata/sample.xml
```

## Development Environment

### Recommended Tools

#### Editor/IDE
- **VS Code** with Go extension
  - ms-vscode.go (Go language extension)
  - Useful for debugging

- **GoLand** (JetBrains IDE)
  - Excellent built-in support
  - Integrated debugger

- **Vim/Neovim** with gopls

#### Command-line Tools

```bash
# Format code
gofmt -s -w .

# Lint
golangci-lint run ./...

# Test with coverage
go test -cover ./...

# Benchmark
go test -bench=. -benchmem ./...

# Profile
go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. ./...
go tool pprof cpu.prof
```

### IDE Setup (VS Code)

`.vscode/settings.json`:
```json
{
  "go.lintOnSave": "package",
  "go.lintTool": "golangci-lint",
  "go.testOnSave": "package",
  "[go]": {
    "editor.formatOnSave": true,
    "editor.defaultFormatter": "golang.go"
  }
}
```

## Project Structure

### Directory Organization

```
xmlx/
├── cmd/xmlx/                 # CLI application
│   ├── main.go              # Entry point
│   └── commands/            # Command implementations
│       ├── root.go          # Root command setup
│       ├── format.go        # Format command
│       ├── minify.go        # Minify command
│       └── ...
│
├── internal/                # Internal packages (not exposed)
│   ├── parser/             # XML parsing
│   ├── formatter/          # XML formatting
│   ├── validator/          # XML validation
│   ├── executor/           # XML analysis
│   ├── xpath/              # XPath (Phase 2)
│   ├── diff/               # Diff (Phase 2)
│   ├── output/             # Output rendering
│   └── errors/             # Error handling
│
├── pkg/                    # Public packages
│   ├── models/             # Data structures
│   ├── logger/             # Logging
│   └── extensions/         # Plugin system
│
├── testdata/               # Test fixtures
├── examples/               # Example scripts
├── docs/                   # Documentation
└── scripts/                # Build/utility scripts
```

### Naming Conventions

- **Files**: `lowercase_with_underscores.go`
- **Functions**: `CamelCase`
- **Variables**: `camelCase`
- **Constants**: `SCREAMING_SNAKE_CASE`
- **Unexported**: `lowercase`
- **Exported**: `CamelCase`

### File Organization

Each package should follow this structure:

```go
package mypackage

import (
    // Standard library
    "fmt"
    "io"
    
    // Third-party
    "github.com/spf13/cobra"
    
    // Project packages
    "github.com/sobhit-singh/xmlx/internal/errors"
    "github.com/sobhit-singh/xmlx/pkg/models"
)

// Types
type MyType struct {
    field1 string
    field2 int
}

// Constructors
func NewMyType(field1 string) *MyType {
    return &MyType{field1: field1}
}

// Public methods
func (m *MyType) PublicMethod() error {
    return nil
}

// Private helpers
func (m *MyType) privateHelper() {
}

// Test-related helpers (in separate file)
func TestMyType(t *testing.T) {
}
```

## Adding a New Command

### Step 1: Create Command File

Create `cmd/xmlx/commands/mycommand.go`:

```go
package commands

import (
    "fmt"
    "os"
    
    "github.com/spf13/cobra"
)

func NewMyCommand() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "mycommand [file]",
        Short: "Short description",
        Long: `Longer description with examples.
        
Examples:
  xmlx mycommand input.xml
  cat input.xml | xmlx mycommand`,
        
        RunE: func(cmd *cobra.Command, args []string) error {
            // Command implementation
            return nil
        },
    }
    
    // Add flags
    cmd.Flags().StringP("output", "o", "", "Output file")
    
    return cmd
}
```

### Step 2: Register Command

Update `cmd/xmlx/commands/root.go`:

```go
func NewRootCommand() *cobra.Command {
    root := &cobra.Command{
        // ...
    }
    
    // Add your command
    root.AddCommand(NewMyCommand())
    
    return root
}
```

### Step 3: Create Business Logic

Create `internal/mypackage/mypackage.go`:

```go
package mypackage

type MyService struct {
    // fields
}

func NewMyService() *MyService {
    return &MyService{}
}

func (s *MyService) DoSomething(input io.Reader) error {
    // Implementation
    return nil
}
```

### Step 4: Write Tests

Create `internal/mypackage/mypackage_test.go`:

```go
package mypackage

import (
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestMyService_DoSomething(t *testing.T) {
    service := NewMyService()
    
    // Test implementation
    err := service.DoSomething(input)
    
    require.NoError(t, err)
    assert.Equal(t, expected, actual)
}
```

### Step 5: Add Integration Test

Create `internal/mypackage/mycommand_test.go` (if needed):

```go
package commands

import (
    "testing"
    
    "github.com/stretchr/testify/require"
)

func TestMyCommand(t *testing.T) {
    cmd := NewMyCommand()
    require.NotNil(t, cmd)
    require.Equal(t, "mycommand", cmd.Name())
}
```

## Working with Tests

### Running Tests

```bash
# All tests
make test

# Specific test
go test -run TestMyFunction -v ./internal/mypackage

# With race detector
make test-race

# Coverage
make cover

# Benchmarks
make bench

# Specific benchmark
go test -bench=BenchmarkFormat -benchmem ./internal/formatter
```

### Writing Tests

#### Unit Tests

```go
func TestFormatter_Format(t *testing.T) {
    // Arrange
    input := `<?xml version="1.0"?><root></root>`
    f := NewFormatter(models.FormatOptions{})
    
    // Act
    var output bytes.Buffer
    err := f.Format(strings.NewReader(input), &output)
    
    // Assert
    require.NoError(t, err)
    assert.Contains(t, output.String(), "<?xml")
}
```

#### Benchmark Tests

```go
func BenchmarkFormat(b *testing.B) {
    input := `<?xml version="1.0"?><root></root>`
    f := NewFormatter(models.FormatOptions{})
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        f.Format(strings.NewReader(input), &output)
    }
}
```

#### Table-Driven Tests

```go
func TestValidator(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        wantErr bool
    }{
        {"valid", `<?xml version="1.0"?><root/>`, false},
        {"invalid", `<root>`, true},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            v := NewValidator(models.ValidateOptions{})
            err := v.Validate(strings.NewReader(tt.input))
            
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

### Test Coverage

```bash
# Generate coverage
make cover

# View HTML report
open coverage.html

# Check specific package coverage
go test -cover ./internal/formatter
```

Target: 80%+ coverage for all packages

## Debugging

### Using Print Statements

```go
log := logger.New(slog.LevelDebug)
log.Debug("parsing XML", "size", len(input))
log.Info("format complete", "lines", count)
```

### Using debugger (VS Code)

Create `.vscode/launch.json`:

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Debug Test",
      "type": "go",
      "request": "launch",
      "mode": "test",
      "program": "${fileDirname}",
      "args": ["-test.run", "TestFormatter_Format"]
    }
  ]
}
```

### Profiling

```bash
# CPU profiling
go test -cpuprofile=cpu.prof -bench=BenchmarkFormat ./internal/formatter
go tool pprof cpu.prof

# Memory profiling
go test -memprofile=mem.prof -bench=BenchmarkFormat ./internal/formatter
go tool pprof mem.prof

# View in web UI
go tool pprof -http=:8080 cpu.prof
```

## Performance Tips

### Memory Management

1. **Use io.Reader/io.Writer**: Don't load entire files
2. **Streaming**: Process token-by-token when possible
3. **Object pooling**: Use sync.Pool for frequently-allocated objects
4. **Preallocate**: Know slice sizes in advance

### Optimization Process

1. Write code that works
2. Add tests and benchmarks
3. Profile with pprof
4. Identify bottlenecks
5. Optimize hot paths
6. Measure improvement
7. Don't premature optimize

## Common Tasks

### Add a New Error Type

Update `internal/errors/errors.go`:

```go
const (
    ErrMyError ErrorCode = "MY_ERROR"
)
```

Use it:

```go
return errors.New(errors.ErrMyError, "something went wrong").
    WithSuggestion("Try doing X instead")
```

### Add a New Flag

In your command file:

```go
cmd.Flags().StringVar(&myVar, "myflag", "default", "Help text")
cmd.Flags().IntVarP(&count, "count", "c", 0, "Count items")
cmd.Flags().BoolVar(&verbose, "verbose", false, "Verbose output")
```

### Update Dependencies

```bash
# Check for updates
go get -u

# Add new dependency
go get github.com/user/package

# Clean up
go mod tidy
```

### Create a Release

1. Update version in `main.go`
2. Update CHANGELOG.md
3. Create git tag: `git tag v0.2.0`
4. GitHub Actions handles the rest

### Format Code

```bash
# Format all
make fmt

# Format specific file
gofmt -s -w cmd/xmlx/main.go

# Using IDE: Shift+Alt+F (VS Code)
```

### Run Linter

```bash
# Full lint
make lint

# Run specific linter
golangci-lint run --disable-all --enable=ineffassign ./...

# Fix issues automatically (some)
golangci-lint run --fix ./...
```

## Useful Resources

- [Go Best Practices](https://golang.org/doc/effective_go)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Cobra Documentation](https://cobra.dev)
- [XML in Go](https://golang.org/pkg/encoding/xml/)
- [Testify Documentation](https://github.com/stretchr/testify)

## Getting Help

- 💬 [GitHub Discussions](https://github.com/sobhit-singh/xmlx/discussions)
- 🐛 [GitHub Issues](https://github.com/sobhit-singh/xmlx/issues)
- 📖 [Documentation](../docs/)

---

Happy coding! 🚀
