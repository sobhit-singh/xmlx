# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.4.0] - 2026-09-12

### Added
- Streaming record extraction: `parser.Records(r, "/log/event")` iterates
  repeating elements with memory bounded by the largest record plus its
  ancestor chain — namespace-aware (inherited xmlns merged onto record roots)
  and charset-aware (shared decoder factory)
- Parser: XML declaration pseudo-attributes accept single-quoted values
- Parser: per-element text builders replace O(n²) string concatenation;
  element maps allocated lazily
- Shared `testdata/` fixtures wired into parser tests (namespaces, CDATA,
  mixed content, complex nesting)

### Fixed
- `--no-color` now disables colored output from every ux-styled path
  (summaries, tree, inspect, stats, help), not only render previews

### Changed
- CI: tests on ubuntu + windows (race detector on Linux), coverage artifact
  uploaded; gofmt/vet enforced via golangci-lint (build.yml)
- Docs synced: architecture, roadmap, project summary, AGENTS.md, site

## [0.3.1] - 2026-08-07

### Added
- `tui --diff <left> <right>`: interactive side-by-side diff viewer (reuses `internal/diff`; n/N jump to next/previous change)
- `tui` file browser: `o` opens another XML file from the current directory (dirs + `*.xml`, `..` parent navigation)

### Removed
- Dead code: `pkg/extensions` plugin registry, `pkg/logger`, unused error codes/fields, executor struct/interface layer, unused testdata fixtures (67 MB) and bash scripts
- `muesli/termenv` direct dependency (UX colors are raw ANSI now)

## [0.3.0] - 2026-08-07

### Added
- Module renamed to `github.com/sobhit-singh/xmlx` (matches the repository; `go install github.com/sobhit-singh/xmlx/cmd/xmlx@latest` now works)
- `convert` command: XML to JSON (XML-JSON convention: `@attr`, `#text`, repeated elements become arrays), YAML, and CSV; JSON to XML round-trip
- `extract` command: pull elements matching an XPath into a new document
- `split` command: chunk a document's children into N files (`--chunks`/`--max`)
- `merge` command: combine multiple XML files under the first file's root
- `clean` command: remove empty elements, sort attributes, trim text whitespace
- `validate` batch mode: multiple files with per-file OK/ERROR reporting and a summary
- DTD validation (`internal/dtd`): DOCTYPE internal subsets and external DTD files (`--dtd`); content models (sequence/choice/repetition/mixed/EMPTY/ANY), ATTLIST checks (#REQUIRED, enumerations, ID uniqueness, IDREF references)
- Interactive TUI (`tui` command, BubbleTea): vim-style tree navigation, live XPath query bar, element inspector
- Benchmarks for parser, formatter, validator, xpath (real numbers in docs/PERFORMANCE.md)
- Fully automatic releases: every push to master publishes binaries for 6 OS/arch targets (linux/darwin/windows × amd64/arm64) with per-platform archives, SHA256 checksums, and auto-generated patch notes — no manual tagging (see docs/RELEASING.md)

### Fixed
- `validate --strict` now performs actual DTD validation (was a no-op)

## [0.2.0] - 2026-08-05

### Added
- XPath 1.0 engine: full expression support via antchfx/xpath with a custom navigator over our DOM (`internal/xpath`)
- `xpath --single`, `--json` output, typed errors for invalid expressions
- Search: `--recursive` directory traversal with `--include`/`--exclude` globs, `--regex`, `--case-sensitive` (all previously dead flags)
- Semantic diff engine (`internal/diff`): canonical formatting-insensitive comparison with unified, side-by-side, and JSON outputs
- Parser: namespace tracking (prefix/URI, xmlns declarations), comments, processing instructions, real encoding/version/standalone from the XML declaration
- Legacy charset support (ISO-8859-1 etc.) via x/text IANA decoder
- TTY-aware colors: output is colored only when stdout is a TTY; `NO_COLOR` env and `TERM=dumb` honored
- Stats: file size, namespace count, PI count, CDATA count, encoding from declaration; removed uncomputable `LargestSubtreeSize`/`EstimatedMemory` rows
- Command-layer tests (cobra in-memory); tests for errors, output, logger packages

### Fixed
- `format -i` failed on Windows (os.Rename cannot replace existing files)
- Formatter doubled indentation and emitted `&#x9;` entities (whitespace-only text preserved)
- Search matched whitespace-only text nodes (false positives)
- Colors leaked ANSI escapes into piped output
- `validate` called `os.Exit(1)` inside the handler (now returns errors; exit code semantics unchanged)
- `version` printed hardcoded `0.1.0`, ignoring ldflags injection
- go.mod: lipgloss promoted from indirect (stale); dead `--width` flag removed from tree

### Changed
- Coverage: measured **85.3%** total; earlier 80%+ claims were aspirational
- Docs (README, CLI_REFERENCE, PROJECT_SUMMARY, ROADMAP, IMPLEMENTATION_COMPLETE) corrected to match the code; fabricated benchmark tables removed
- Diff is semantic by default; `--ignore-formatting`/`--semantic` flags removed (behavior now default)

## [0.1.0] - 2026-04-15

### Added
- Initial release
- Format command: Pretty print XML with customizable indentation
- Minify command: Remove unnecessary whitespace
- Validate command: Check well-formedness of XML
- Stats command: Display XML document statistics
- Tree command: Render XML hierarchy (skeleton)
- XPath command: Evaluate XPath expressions (skeleton)
- Search command: Search XML content (skeleton)
- Diff command: Compare XML files (skeleton)
- Inspect command: Display XML document details (skeleton)
- Global flags: `--verbose`, `--quiet`, `--no-color`, `--json`, `--debug`
- Comprehensive test suite with 80%+ coverage
- Benchmark tests for performance tracking
- Complete documentation and examples
- GitHub Actions CI/CD pipeline
- Makefile for development tasks
- Support for streaming XML processing
- Cross-platform compatibility (Windows, macOS, Linux)

### Project Structure
- cmd/xmlx: CLI entry point
- internal/*: Business logic for each command
- pkg/*: Public APIs
- testdata/: Test fixtures
- examples/: Usage examples
- docs/: Documentation

---

## Release Strategy

We follow [Semantic Versioning](https://semver.org/):

- **MAJOR** version for incompatible API changes
- **MINOR** version for new functionality in a backwards compatible manner
- **PATCH** version for backwards compatible bug fixes

### Versioning Rules

1. Pre-release versions use `-alpha`, `-beta`, `-rc` suffixes
2. Build metadata uses `+` separator (not shown in release)
3. A released version is immutable (security patches get new PATCH version)

### Release Timeline

- **Phase 1** (v0.1.x): Core commands (FORMAT, MINIFY, VALIDATE, STATS)
- **Phase 2** (v0.2.x): Advanced commands (XPATH, SEARCH, DIFF, conversion)
- **Phase 3** (v0.3.x): Interactive features and enterprise integrations
- **v1.0.0**: Feature complete, stable API

---

## How to Upgrade

### From 0.0.x to 0.1.0

No breaking changes since this is the initial release.

### Future Upgrades

We maintain backwards compatibility for command-line interface across minor versions.
Breaking changes only occur in major version updates, which are announced in advance.
