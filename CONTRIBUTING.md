# Contributing to xmlx

Thank you for your interest in contributing to xmlx! This document provides guidelines and instructions for contributing.

## Code of Conduct

All contributors are expected to follow the [Code of Conduct](CODE_OF_CONDUCT.md). We're committed to providing a welcoming and inclusive community.

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check if the issue has already been reported. If you're sure it's a new bug:

1. **Title**: Use a clear, descriptive title
2. **Description**: Describe the exact steps to reproduce the problem
3. **Expected**: What you expected to happen
4. **Actual**: What actually happened
5. **Environment**: OS, Go version, xmlx version
6. **Attachments**: Example XML files if relevant

Example:

```markdown
## Bug: Format command crashes on large files

### Steps to Reproduce
1. Run: `xmlx format large-file.xml > output.xml`
2. With file size > 1GB

### Expected
Should format without errors

### Actual
Panic: out of memory

### Environment
- OS: Linux x86_64
- Go: 1.22
- xmlx: 0.1.0
```

### Suggesting Enhancements

1. **Title**: Clear, descriptive title
2. **Motivation**: Why would this be useful?
3. **Solution**: Your proposed solution
4. **Alternatives**: Other solutions you considered

### Pull Requests

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature`
3. Make your changes
4. Add tests for new functionality
5. Update documentation as needed
6. Commit with clear messages: `git commit -m "feat: add new feature"`
7. Push to your fork: `git push origin feature/your-feature`
8. Open a Pull Request

## Development Setup

### Prerequisites

- Go 1.22 or later
- Make
- golangci-lint (for linting)

### Initial Setup

```bash
git clone https://github.com/sobhit-singh/xmlx.git
cd xmlx
make test        # Verify setup
```

### Development Workflow

```bash
# Before making changes
git fetch origin
git checkout main
git pull origin main

# Create feature branch
git checkout -b feature/my-feature

# Make changes, test frequently
make test

# Format and lint before committing
make fmt
make lint

# Commit with descriptive message
git commit -m "feat: add cool feature

- Implement feature X
- Add tests for feature X
- Update documentation"

# Push and open PR
git push origin feature/my-feature
```

## Coding Standards

### Go Style Guide

We follow Go's official style guide with these specific practices:

1. **Naming**: Concise, idiomatic Go names
   ```go
   // Good
   func NewFormatter(opts FormatOptions) *Formatter { }
   
   // Avoid
   func CreateNewFormatterInstance(options FormatOptions) *Formatter { }
   ```

2. **Comments**: Public functions must have comment starting with function name
   ```go
   // Formatter provides XML formatting services
   type Formatter struct { }
   
   // Format prettifies XML
   func (f *Formatter) Format(input io.Reader, output io.Writer) error { }
   ```

3. **Error Handling**: Never ignore errors
   ```go
   // Good
   if err := encoder.Flush(); err != nil {
       return fmt.Errorf("flush failed: %w", err)
   }
   
   // Never this
   _ = encoder.Flush()
   ```

4. **Interfaces**: Keep interfaces small
   ```go
   // Good - focused interface
   type Parser interface {
       Parse(r io.Reader) (*XMLDocument, error)
   }
   
   // Avoid - too broad
   type XMLService interface {
       Parse(...) error
       Format(...) error
       Validate(...) error
       // ... 20 more methods
   }
   ```

### Project Structure

- Each package handles one concern
- No "util" or "helper" packages
- Business logic separated from CLI
- Tests live in same package

### File Organization

```go
package formatter

import (
    "io"
    "github.com/sobhit-singh/xmlx/pkg/models"
)

// Types
type Formatter struct { }

// Constructors
func NewFormatter(opts models.FormatOptions) *Formatter { }

// Public methods
func (f *Formatter) Format(input io.Reader, output io.Writer) error { }

// Private helpers
func (f *Formatter) getIndent() string { }
```

## Testing Requirements

### Test Coverage

- Minimum 80% code coverage for new code
- Critical paths at 100%
- Run: `make cover`

### Test Organization

```go
// Unit test
func TestFormatter_Format(t *testing.T) {
    // Setup
    opts := models.FormatOptions{IndentSize: 2}
    f := NewFormatter(opts)
    
    // Execute
    var output bytes.Buffer
    err := f.Format(input, &output)
    
    // Assert
    require.NoError(t, err)
    assert.Contains(t, output.String(), "<?xml")
}

// Benchmark
func BenchmarkFormat(b *testing.B) {
    opts := models.FormatOptions{IndentSize: 2}
    f := NewFormatter(opts)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        f.Format(input, &output)
    }
}

// Table-driven test
func TestFormatter(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        opts    models.FormatOptions
        want    string
        wantErr bool
    }{
        {
            name:  "basic formatting",
            input: `<root><item>text</item></root>`,
            opts:  models.FormatOptions{IndentSize: 2},
            want:  "<?xml...",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

### Running Tests

```bash
# Run all tests
make test

# Run specific test
go test -run TestFormatter -v ./internal/formatter

# Run with race detector
make test-race

# Generate coverage
make cover

# Run benchmarks
make bench

# Specific benchmark
go test -bench=BenchmarkFormat -benchmem ./internal/formatter
```

## Commit Message Guidelines

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
type(scope): subject

body

footer
```

### Types

- `feat`: A new feature
- `fix`: A bug fix
- `docs`: Documentation only
- `style`: Code style changes
- `refactor`: Code refactoring
- `perf`: Performance improvements
- `test`: Test additions or changes
- `chore`: Build, deps, or tool changes

### Examples

```
feat(parser): add streaming XML parser

- Implement token-based parsing
- Support for large files
- Minimal memory footprint

Closes #42
```

```
fix(validator): handle malformed attributes

Previously crashed on attributes without values.
Now skips silently as per XML spec.

Fixes #123
```

## Documentation

### In-Code Documentation

- All public types must have comments
- All public functions must have comments
- Complex logic should have inline comments

### File Documentation

- Add `doc.go` for package overviews
- Update README.md for user-facing changes
- Update ARCHITECTURE.md for structural changes

### Example

```go
// formatter.go
// Package formatter provides XML formatting services.
package formatter

// Formatter pretty-prints and minifies XML documents.
type Formatter struct {
    indentSize int
    useSpaces  bool
}

// Format prettifies an XML document with specified indentation.
//
// Format reads tokens from input, applies indentation, and writes to output.
// It preserves all XML content while normalizing whitespace.
func (f *Formatter) Format(input io.Reader, output io.Writer) error {
    // Implementation
}
```

## Performance Considerations

### Benchmarking

Always benchmark before and after performance changes:

```bash
# Create baseline
go test -bench=. -benchmem ./internal/formatter > old.txt

# Make changes

# Compare
go test -bench=. -benchmem ./internal/formatter > new.txt
benchstat old.txt new.txt
```

### Profiling

For significant changes:

```bash
go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. ./...
go tool pprof cpu.prof
```

## Release Process

Releases are **fully automatic** — see [docs/RELEASING.md](docs/RELEASING.md):

1. Bump the version in the `VERSION` file at the repo root
2. Update CHANGELOG.md
3. Push to `master` — the release workflow tags `v<VERSION>`, builds binaries for all 6
   platforms, publishes the release with auto-generated patch notes and checksums

Nothing else is required; no manual tagging, no local builds.

## Code Review Process

### Before Submitting

1. Run `make ci` (all checks)
2. Verify tests pass: `make test-race`
3. Check coverage: `make cover`
4. Self-review your changes

### During Review

- Be respectful and collaborative
- Respond to feedback promptly
- Ask questions if unclear
- Suggest improvements to reviewers' comments

### Reviewer Expectations

- Constructive feedback
- Approval after addressing concerns
- Help unblock contributor if needed

## Getting Help

- 💬 [GitHub Discussions](https://github.com/sobhit-singh/xmlx/discussions)
- 📖 [Documentation](../docs/)
- 🐛 [Issues](https://github.com/sobhit-singh/xmlx/issues)
- 📧 Email: maintainers@xmlx.dev

## Recognition

Contributors are recognized in:
- README.md (for significant contributions)
- CHANGELOG.md (all contributors)
- GitHub (automatically tracked)

Thank you for contributing to xmlx! 🎉
