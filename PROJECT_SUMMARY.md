# Project Summary

This document provides a high-level overview of the xmlx project structure and completion status.

## Project Status: v0.4.0 ✅

All commands through v0.3.1 are implemented and tested; v0.4.0 adds streaming
record extraction (`parser.Records`). XPath 1.0 evaluation is backed by
`antchfx/xpath`, diffing is canonical/formatting-insensitive, and search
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
│       ├── convert.go                 # Convert command
│       ├── extract.go                 # Extract command
│       ├── split.go                   # Split command
│       ├── merge.go                   # Merge command
│       ├── clean.go                   # Clean command
│       ├── tui.go                     # Interactive TUI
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
│
├── testdata/                          # Test fixtures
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
| `convert` | ✅ Complete | XML→JSON/YAML/CSV, JSON→XML round-trip |
| `extract` | ✅ Complete | XPath matches into a new document |
| `split` | ✅ Complete | Chunk children into N files (`--chunks`/`--max`) |
| `merge` | ✅ Complete | Combine files under the first root |
| `clean` | ✅ Complete | Remove empties, sort attrs, trim text |
| `tui` | ✅ Complete | BubbleTea explorer: tree, XPath bar, inspector, diff viewer |
| `version` | ✅ Complete | Uses ldflags-injected version |

## Infrastructure

| Component | Status |
|-----------|--------|
| CLI Framework (Cobra) | ✅ Complete |
| Error Handling | ✅ Complete (100% covered) |
| Diagnostics | ✅ stderr summaries via `internal/ux` (no log framework) |
| Output Rendering | ✅ Complete (98% covered) |
| Extension Surface | ✅ Closed — `internal/` + `pkg/models` only |
| Test Framework | ✅ Complete |
| CI/CD Pipeline | ✅ Complete |
| Documentation | ✅ Accurate as of v0.4.0 |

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
