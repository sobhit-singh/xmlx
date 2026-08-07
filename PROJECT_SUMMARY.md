# Project Summary

This document provides a high-level overview of the xmlx project structure and completion status.

## Project Status: v0.2.0 ✅

All nine commands are implemented and tested. XPath 1.0 evaluation is backed
by `antchfx/xpath`, diffing is canonical/formatting-insensitive, and search
supports regex, case control, and recursive directory traversal.

## Directory Structure

```
xmlx/
├── cmd/xmlx/                          # CLI Application
│   ├── main.go                        # Entry point, version info
│   └── commands/                      # All CLI commands
│       ├── root.go                    # Root command setup
│       ├── format.go                  # Format command
│       ├── minify.go                  # Minify command
│       ├── validate.go                # Validate command
│       ├── stats.go                   # Stats command
│       ├── tree.go                    # Tree command
│       ├── xpath.go                   # XPath command
│       ├── search.go                  # Search command
│       ├── diff.go                    # Diff command
│       ├── inspect.go                 # Inspect command
│       ├── version.go                 # Version command
│       ├── helpers.go                 # Shared helpers
│       └── *_test.go                  # Command-layer tests
│
├── internal/                          # Private business logic
│   ├── parser/                        # XML parsing (DOM + streaming token pass)
│   ├── formatter/                     # XML formatting
│   ├── validator/                     # XML validation
│   ├── executor/                      # XML statistics
│   ├── output/                        # Output rendering (tables, JSON)
│   ├── xpath/                         # XPath 1.0 (antchfx/xpath navigator over models)
│   ├── search/                        # Content search (regex, case, recursive)
│   ├── diff/                          # Semantic diff (canonical + unified/side-by-side/json)
│   └── errors/                        # Error handling
│
├── pkg/                               # Public APIs
│   ├── models/                        # Data structures
│   ├── logger/                        # Logging
│   └── extensions/                    # Plugin system
│
├── testdata/                          # Test fixtures
├── examples/                          # Usage examples (bash)
├── scripts/                           # Dev scripts (bash)
├── docs/                              # Documentation
├── .github/workflows/                 # GitHub Actions (ci.yml, build.yml)
├── go.mod                             # Go module definition
├── go.sum                             # Dependency checksums
├── Makefile                           # Build automation
├── .golangci.yml                      # Linter configuration
├── README.md                          # Project README
├── CHANGELOG.md                       # Version history
├── ROADMAP.md                         # Development roadmap
└── ...                                # Contributing docs, license
```

## Command Status

| Command | Status | Notes |
|---------|--------|-------|
| `format` | ✅ Complete | Indent size, tabs, in-place, output file; Windows-safe in-place |
| `minify` | ✅ Complete | Whitespace-only text removed |
| `validate` | ✅ Complete | Strict mode; errors via return codes (no os.Exit in handlers) |
| `stats` | ✅ Complete | File size, encoding from declaration, namespaces, PIs, CDATA, comments |
| `tree` | ✅ Complete | Depth limit, colored preview (TTY-only) |
| `xpath` | ✅ Complete | Full XPath 1.0, `--single`, `--json`, typed errors |
| `search` | ✅ Complete | Case-insensitive default, `--case-sensitive`, `--regex`, recursive + globs |
| `diff` | ✅ Complete | Canonical semantic diff; unified, side-by-side, json |
| `inspect` | ✅ Complete | Document overview (root, children, nodes, depth) |
| `version` | ✅ Complete | Uses ldflags-injected version |

## Infrastructure

| Component | Status |
|-----------|--------|
| CLI Framework (Cobra) | ✅ Complete |
| Error Handling | ✅ Complete (100% covered) |
| Logging (slog) | ✅ Complete (100% covered) |
| Output Rendering | ✅ Complete (98% covered) |
| Plugin System | ✅ Complete (88% covered) |
| Test Framework | ✅ Complete |
| CI/CD Pipeline | ✅ Complete |
| Documentation | ✅ Accurate as of v0.2.0 |

## Code Quality

| Metric | Value |
|--------|-------|
| Test Coverage (total) | **85.3%** (measured via `go test -coverprofile`) |
| Linting | golangci-lint config present; runs in CI |
| Race Detector | Enabled in CI (needs gcc, not runnable on this dev box) |
| Benchmarks | Not published — earlier benchmark tables were aspirational and removed |

## Technology Stack

| Component | Technology |
|-----------|-----------|
| Language | Go 1.22+ |
| CLI | Cobra |
| XPath engine | antchfx/xpath v1.3.8 (custom navigator over our DOM) |
| Diff | pmezard/go-difflib (Myers line diff) |
| TTY detection | mattn/go-isatty |
| Legacy charsets | golang.org/x/text (IANA charset decoding) |
| Logging | slog (built-in) |
| Output | go-pretty |
| Testing | testify |

## Phase 2 & 3 Status (Complete — v0.3.0)

Shipped in v0.3.0:

- [x] JSON/YAML/CSV conversion + JSON→XML (`convert`)
- [x] XML split / merge / extract / clean
- [x] Batch validation (multiple files, per-file results)
- [x] DTD validation (internal subset + external files)
- [x] Real performance benchmarks (parser, formatter, validator, xpath)
- [x] Interactive TUI (BubbleTea): tree explorer, live XPath bar, inspector
- [x] Release automation (tag-triggered multi-platform builds + auto notes)

## Test Coverage

- ✅ Unit tests across all internal packages and commands (~85% coverage)
- ✅ Command-layer tests (cobra in-memory execution)
- ✅ Benchmark tests (parser, formatter, validator, xpath)
- 🔄 Golden tests (planned)
- 🔄 Fuzz tests (planned)

## Known Limitations

- `xpath` text nodes reflect our model: mixed content is concatenated per
  element, so exact `text()` positions for mixed content are approximate.
- Attribute selection in XPath matches local names only (no `ns:attr` prefix
  resolution); element names with prefixes match when the prefix is declared.
- Top-level comments are not reachable via `//comment()`.
- `inspect` reports the basics; declaration/namespace/PI breakdown is
  available via `stats` and `parser` models.
- Streaming (constant memory) applies to format, minify, validate, stats;
  xpath, search, tree, diff build an in-memory DOM.

---

*For questions or support, visit [https://github.com/sobhit-singh/xmlx](https://github.com/sobhit-singh/xmlx)*
