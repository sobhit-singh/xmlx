# xmlx — The XML Toolkit

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/github/go-mod/go-version/sobhit-singh/xmlx)](https://go.dev)
[![CI](https://github.com/sobhit-singh/xmlx/actions/workflows/ci.yml/badge.svg)](https://github.com/sobhit-singh/xmlx/actions/workflows/ci.yml)
[![Coverage](https://img.shields.io/badge/coverage-85%25-brightgreen)](https://github.com/sobhit-singh/xmlx)
[![Go Report Card](https://goreportcard.com/badge/github.com/sobhit-singh/xmlx)](https://goreportcard.com/report/github.com/sobhit-singh/xmlx)

`xmlx` is a command-line toolkit for working with XML — the equivalent of `jq` for XML. It handles the everyday tasks: formatting, minifying, validating, searching, querying with XPath, and comparing documents — from a single self-contained binary.

```bash
# One-liner workflow
cat data.xml | xmlx format | xmlx validate

# Query with full XPath 1.0
xmlx xpath "//employee[@id='1']/name/text()" data.xml

# Semantic diff that ignores formatting
xmlx diff release.xml rc.xml
```

## Features

- **XPath 1.0** — full expressions: paths, axes, predicates, functions (via [antchfx/xpath](https://github.com/antchfx/xpath))
- **Streaming core** — `format`, `minify`, `validate`, `stats` process large files without loading them into memory
- **Semantic diff** — canonical, formatting-insensitive comparison in unified / side-by-side / JSON formats
- **Search** — text, attributes, element names; regex; case-insensitive by default; recursive with glob filtering
- **Cross-platform** — Windows, macOS, Linux; legacy encodings (ISO-8859-1 and friends) decoded automatically
- **CI-friendly** — clean exit codes, JSON output, TTY-aware colors, quiet mode
- **Tested** — 85% statement coverage; race-detector clean in CI

## Installation

### From source

```bash
git clone https://github.com/sobhit-singh/xmlx.git
cd xmlx
make build
./bin/xmlx version
```

### Using Go

```bash
go install ./cmd/xmlx
```

### Without Go

Download the prebuilt binary for your platform from the [Releases](https://github.com/sobhit-singh/xmlx/releases) page once the first release is cut.

## Quick Start

### Format XML

```bash
xmlx format input.xml > output.xml     # pretty-print
xmlx format --indent 4 input.xml       # 4-space indentation
xmlx format --tabs input.xml           # tabs instead of spaces
xmlx format -i input.xml               # in-place
cat input.xml | xmlx format            # stdin -> stdout
```

### Minify

```bash
xmlx minify input.xml > output.xml     # strip whitespace-only text
cat input.xml | xmlx minify            # comments are preserved
```

### Validate

```bash
xmlx validate input.xml                # well-formedness check
xmlx validate --strict input.xml       # extra checks
find . -name "*.xml" -exec xmlx validate {} \;
```

### Statistics

```bash
xmlx stats input.xml                   # human-readable table
xmlx stats --json input.xml | jq .     # machine-readable
```

### Tree view

```bash
xmlx tree input.xml                    # ASCII tree of the structure
xmlx tree --depth 3 input.xml          # limit depth
```

### Query with XPath 1.0

```bash
xmlx xpath "//employee" input.xml
xmlx xpath "//employee[@id='1']" input.xml
xmlx xpath "//item[price > 100]" input.xml
xmlx xpath "//employee[1]/name/text()" input.xml
xmlx xpath "count(//employee)" input.xml
xmlx xpath --single "//employee" input.xml
xmlx xpath --json "//employee" input.xml
```

### Search

```bash
xmlx search "needle" input.xml                 # text content, case-insensitive
xmlx search --attributes "value" input.xml     # attribute values
xmlx search --node-names "element" input.xml   # element names
xmlx search --regex "^[0-9]+" input.xml        # regex
xmlx search --recursive "needle" .             # walk directories
xmlx search --recursive --include "*.xml" --exclude "*test*" "needle" .
```

### Diff

```bash
xmlx diff file1.xml file2.xml                  # unified (default)
xmlx diff --format side-by-side file1.xml file2.xml
xmlx diff --format json file1.xml file2.xml
xmlx diff --ignore-whitespace --ignore-comments file1.xml file2.xml
```

Diffs are semantic: attribute order, indentation, and whitespace-only text are
normalized before comparison, so formatting changes never produce output.

## Command Reference

| Command | Description |
|---------|-------------|
| `format` | Pretty-print XML |
| `minify` | Strip whitespace-only text |
| `validate` | Check well-formedness |
| `stats` | Document statistics (JSON available) |
| `tree` | Render the structure as an ASCII tree |
| `inspect` | Quick document overview |
| `xpath` | Evaluate XPath 1.0 expressions |
| `search` | Search text, attributes, and names |
| `diff` | Semantic comparison (3 output formats) |
| `version` | Print version information |

Every command's flags and options are documented in the
[CLI Reference](docs/CLI_REFERENCE.md) — which is generated from the
command definitions themselves (`make docs`), so it never goes stale.

## Documentation

- [CLI Reference](docs/CLI_REFERENCE.md) — every command, flag, and example
- [Architecture](docs/ARCHITECTURE.md) — how the pieces fit together
- [Project Summary](PROJECT_SUMMARY.md) — status and design decisions
- [Roadmap](ROADMAP.md) — where the project is heading
- [Changelog](CHANGELOG.md) — release history

## Development

```bash
make build        # build bin/xmlx
make test         # run tests
make test-race    # run tests with the race detector (needs gcc; CI runs it)
make cover        # generate coverage report
make lint         # golangci-lint (optional install)
make fmt          # gofmt -s + go mod tidy
make docs         # regenerate docs/CLI_REFERENCE.md from command definitions
make bench        # run benchmarks
make ci           # fmt + lint + test-race + cover
```

The local CI-equivalent gate: `gofmt -s -l .` must be empty, `go vet ./...`
and `go test ./...` must pass.

## Architecture

```
cmd/
├── xmlx/                 # entry point + cobra commands (one file per command)
├── gendocs/              # CLI_REFERENCE.md generator
internal/
├── parser/               # DOM builder (namespaces, comments, PIs, charsets)
├── formatter/            # streaming pretty-printer + minifier
├── validator/            # well-formedness checks
├── executor/             # streaming statistics
├── xpath/                # XPath 1.0 evaluator over the shared DOM
├── search/               # pattern matcher + recursive file walking
├── diff/                 # canonical serializer + Myers diff (unified/side-by-side/json)
├── output/               # table and JSON renderers
└── errors/               # typed error taxonomy
pkg/
├── models/               # public data model (Element, XMLDocument, XMLStats)
├── logger/               # slog wrapper
└── extensions/           # plugin registry
```

Design notes:

1. **One DOM, many tools** — `xpath`, `search`, `tree`, `diff` all operate on the same in-memory model
2. **Streaming where it matters** — `format`, `minify`, `validate`, `stats` never materialize the document
3. **Honest output** — no silent flag no-ops; features are either implemented or documented as not-yet

## FAQ

**Why xmlx instead of xmllint?**

`xmllint` is the classic choice; `xmlx` is a single cross-platform binary with
a consistent command surface (no libxml2 runtime, no `--htmlout`-style
surprises), JSON output, and a `jq`-like philosophy.

**Does xmlx handle large files?**

The core pipeline commands (`format`, `minify`, `validate`, `stats`) are
streaming and memory-efficient. `xpath`, `search`, `tree`, and `diff` build
an in-memory DOM, which is the right trade for query-style workloads.

**Can I use xmlx with legacy encodings?**

Yes — ISO-8859-1 and other single-byte charsets declared in the XML
declaration are decoded automatically.

**Can I extend xmlx?**

The `pkg/extensions` registry provides a plugin API for custom commands.

## Contributing

Contributions welcome — see [CONTRIBUTING.md](CONTRIBUTING.md) for
guidelines, and the [Roadmap](ROADMAP.md) for what's planned.

## License

MIT — see [LICENSE](LICENSE).

---

Inspired by `jq`: a focused, powerful tool that does one thing well.
