# Architecture Guide

## Overview

xmlx is built with a modular, layered architecture designed for extensibility and maintainability. The design follows SOLID principles and Go best practices.

## Architecture Layers

```
┌─────────────────────────────────────┐
│  CLI Layer (Cobra Commands)         │
│  cmd/xmlx/commands/*.go             │
└────────────┬────────────────────────┘
             │
┌────────────┴────────────────────────┐
│  Business Logic Layer (Internal)    │
│  ├─ Parser                          │
│  ├─ Formatter                       │
│  ├─ Validator                       │
│  ├─ Executor                        │
│  ├─ XPath                           │
│  ├─ Diff                            │
│  └─ Output                          │
└────────────┬────────────────────────┘
             │
┌────────────┴────────────────────────┐
│  Core Services Layer                │
│  ├─ Logging                         │
│  ├─ Error Handling                  │
│  ├─ Models                          │
│  └─ Extensions                      │
└─────────────────────────────────────┘
```

## Module Organization

### cmd/xmlx
Entry point for the CLI application.

- `main.go` - Application entry point, version information
- `commands/` - All CLI commands

### internal/
Private packages not exposed to external consumers.

#### parser
Handles XML parsing operations.

- `Parser` interface - Extensible parsing abstraction
- `DefaultParser` - Standard XML parsing using encoding/xml
- `ParseFile`, `ParseString`, `Parse` methods

#### formatter
Handles XML formatting and minification.

- `Formatter` struct - Stateless formatter
- `Format` - Pretty print XML
- `Minify` - Remove unnecessary whitespace
- Configuration via `FormatOptions`

#### validator
Validates XML documents.

- `Validator` struct - Well-formedness checking
- `Validate` - Basic validation
- `ValidateStrict` - Strict validation with error details
- Extensible for DTD, XSD, RelaxNG

#### executor
Analyzes and executes operations on XML.

- `Executor` struct - Analysis engine
- `GetStats` - Calculate document statistics
- `CountNodes` - Count XML nodes

#### xpath
XPath 1.0 expression evaluation (implemented, v0.2.0).

- `internal/xpath` - Navigator over `models.Element` implementing
  `xpath.NodeNavigator` (antchfx/xpath engine)
- `Query(doc, expr)` - Node-set results in document order
- Scalar results: `count()`, `string()`, comparisons

#### diff
XML semantic comparison.

- `Differ` struct - Comparison engine
- `Diff` - Compare two documents
- Multiple output formats

#### output
Renders results in various formats.

- `Renderer` struct - Output management
- `RenderTable` - ASCII table output
- `RenderJSON` - JSON output
- `RenderText` - Plain text output

#### errors
Error handling and reporting.

- `XMLError` - Typed errors with context
- `ErrorCode` enum - Standardized error codes
- Location information (line, column)
- Suggestions and context

### pkg/
Public packages available to extensions and consumers.

#### models
Shared data structures.

- `XMLDocument` - Parsed XML document
- `Element` - XML element representation
- `XMLStats` - Statistics data
- Options structs for commands

#### logger
Logging infrastructure.

- `Logger` struct - Wraps slog
- Level-based filtering
- Consistent error/info/debug output

#### extensions
Plugin system (Phase 3).

- `CommandRegistry` interface
- Plugin registration
- Command factory pattern

## Design Patterns

### Dependency Injection

```go
// Commands receive dependencies
func NewFormatCommand() *cobra.Command {
    return &cobra.Command{
        RunE: func(cmd *cobra.Command, args []string) error {
            formatter := formatter.NewFormatter(opts)
            // Use formatter
        },
    }
}
```

### Interface-based Design

```go
// Parser is an interface, not concrete
type Parser interface {
    Parse(r io.Reader) (*XMLDocument, error)
    ParseString(s string) (*XMLDocument, error)
    ParseFile(path string) (*XMLDocument, error)
}

// Implementations can be swapped
var p Parser = NewDefaultParser()
// Or in future: NewStreamingParser(), NewCachingParser()
```

### Streaming Architecture

```go
// Process without loading entire file
func (f *Formatter) Format(input io.Reader, output io.Writer) error {
    decoder := xml.NewDecoder(input)
    encoder := xml.NewEncoder(output)
    
    for {
        token, err := decoder.Token()
        // Process token by token
    }
}
```

### Error Wrapping with Context

```go
// Rich, helpful errors
return errors.New(errors.ErrParseError, "failed to parse XML").
    WithContext(err.Error()).
    WithSuggestion("Check for unclosed tags")
```

## Flow Examples

### Format Command Flow

```
1. Parse command-line args → FormatOptions
2. Open input file/stdin
3. Create Formatter(opts)
4. Call formatter.Format(input, output)
5. Formatter creates Decoder/Encoder
6. Token-by-token processing
7. Write to output file/stdout
```

### Stats Command Flow

```
1. Parse command-line args
2. Open input file/stdin
3. Create Executor
4. Call executor.GetStats(input)
5. Executor creates Decoder
6. Traverse all tokens, collect stats
7. Create Output configuration
8. Create Renderer(output)
9. Call renderer.RenderStats(stats)
10. Output formatted stats
```

## Extension Points

### Adding a New Command (Phase 2+)

1. Create command file in `cmd/xmlx/commands/`
2. Implement `NewXxxCommand()` returning `*cobra.Command`
3. Register in root command
4. Implement business logic in `internal/xxx/`
5. Write tests in `internal/xxx/xxx_test.go`

### Adding a New Parser (Future)

1. Implement `Parser` interface
2. Register in parser factory
3. Configuration option to select parser

### Adding a Plugin (Phase 3)

1. Implement `Plugin` interface from `pkg/extensions`
2. Call `registry.Register()` in `Init()`
3. Load plugin at runtime

## Testing Strategy

### Unit Tests

Located in each package: `*_test.go`

```go
// Test happy path
func TestFormatter_Format(t *testing.T) { }

// Test error conditions
func TestFormatter_InvalidXML(t *testing.T) { }

// Benchmark tests
func BenchmarkFormat(b *testing.B) { }
```

### Integration Tests

Tests that exercise multiple components.

```go
// Test entire format command
func TestFormatCommand_Integration(t *testing.T) { }
```

### Golden Tests (Future)

Compare output against golden files.

```
testdata/
├── input/
│   └── sample.xml
└── golden/
    └── sample.formatted.xml
```

## Performance Considerations

### Memory Management

- **Streaming**: Never load entire file into memory
- **Object pooling**: Use sync.Pool for frequently-allocated objects (future)
- **Minimal allocations**: Preallocate slices when size is known

### CPU Optimization

- **Efficient parsing**: Leverage encoding/xml decoder
- **Lazy evaluation**: Don't process unnecessary data
- **Parallelization**: Support batch processing in future

### Benchmarking

All critical paths have benchmarks:

```bash
make bench
```

## Error Handling Strategy

### Error Types

1. **Parse Errors**: XML parsing failures
2. **File Errors**: I/O and permission issues
3. **Validation Errors**: Schema validation failures
4. **XPath Errors**: Invalid expressions or matches
5. **User Errors**: Invalid arguments

### Error Codes

```go
const (
    ErrInvalidXML      ErrorCode = "INVALID_XML"
    ErrFileNotFound    ErrorCode = "FILE_NOT_FOUND"
    ErrInvalidXPath    ErrorCode = "INVALID_XPATH"
    // ... more
)
```

### Error Context

```
[ERROR_CODE] Message (line N, col M): details
Suggestion: helpful advice
Context: relevant information
```

## Configuration Management

### Viper Integration (Future)

- Config file support (~/.xmlxrc)
- Environment variables
- Command-line override
- Default values

```go
viper.SetDefault("indent", 2)
viper.BindPFlag("indent", cmd.Flags().Lookup("indent"))
```

## Logging Strategy

### Log Levels

- **Debug**: Development information
- **Info**: General operational messages
- **Warn**: Warning conditions
- **Error**: Error conditions

### Log Output

All logs go to `stderr` by default, preserving `stdout` for data.

## Deployment

### Build Artifacts

- Linux: `xmlx-linux-amd64.tar.gz`, `xmlx-linux-arm64.tar.gz`
- macOS: `xmlx-darwin-amd64.tar.gz`, `xmlx-darwin-arm64.tar.gz`
- Windows: `xmlx-windows-amd64.zip`, `xmlx-windows-arm64.zip`
- Plus `SHA256SUMS.txt` for verification

### Release Process

Releases are fully automatic (see `docs/RELEASING.md`): pushing to `master` triggers the
`release` workflow, which tags `v<VERSION>`, builds and archives the 6 platform binaries
with README/LICENSE/CHANGELOG, generates checksums, and publishes the GitHub Release with
auto-generated patch notes. The `build` workflow cross-compiles every platform on every
push so platform-specific build failures surface before a release is cut.

## Future Enhancements

### Phase 3

- [ ] JSON/YAML/CSV conversion
- [ ] XML split/merge
- [ ] XSD/DTD validation
- [ ] Performance profiling and benchmarks
- [ ] Interactive TUI with BubbleTea

## References

- Go Best Practices: https://golang.org/doc/effective_go
- XML in Go: https://golang.org/pkg/encoding/xml/
- Cobra CLI: https://cobra.dev
- SOLID Principles: https://en.wikipedia.org/wiki/SOLID
