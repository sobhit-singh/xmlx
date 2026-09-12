# Roadmap

This document tracks what xmlx has shipped and what is planned. It is kept
honest: items are only marked done when the code and tests exist.

## Phase 1: Core Commands — v0.1.0 (Complete)

- [x] `format` — pretty print and indent XML (streaming)
- [x] `minify` — remove whitespace-only text (streaming)
- [x] `validate` — well-formedness checks (streaming)
- [x] `stats` — document statistics, JSON output (streaming)
- [x] `tree` — render XML hierarchy
- [x] `inspect` — quick document overview
- [x] `version` — version info (ldflags-injected)
- [x] Modular architecture (`internal/` + `pkg/`), CI/CD, documentation
- [x] Real performance benchmarks ([docs/PERFORMANCE.md](docs/PERFORMANCE.md))

## Phase 2: Advanced Commands — v0.2.0/v0.3.0 (Complete)

- [x] `xpath` — full XPath 1.0 via antchfx/xpath over the shared DOM
- [x] `search` — text/attribute/name matching, regex, case control, recursive with globs
- [x] `diff` — semantic (canonical) comparison: unified / side-by-side / JSON
- [x] `convert` — XML to JSON/YAML/CSV, JSON to XML
- [x] `extract` — pull elements matching an XPath into a new document
- [x] `split` — chunk a document into multiple files (`--chunks` / `--max`)
- [x] `merge` — combine multiple XML files under the first root
- [x] `clean` — remove empty elements, sort attributes, trim text
- [x] Batch processing — `validate` accepts multiple files with per-file results
- [x] DTD validation — DOCTYPE internal subsets and external DTD files
- [x] Namespace handling in parser, stats, serialization

### Deferred (honestly)

- Object pooling / caching layers — no measured need; benchmarks would drive this
- "2x faster" target — benchmarks are now real; optimize only against evidence

## Phase 3: Interactive Features — v0.3.0 (Complete)

- [x] BubbleTea-based interactive mode (`tui`)
- [x] Interactive tree explorer with vim-style navigation (j/k, h/l, g/G)
- [x] Live XPath query bar with results as you type
- [x] Property inspector (attributes, text, children, depth)
- [x] Syntax highlighting (element/attribute/text colors via lipgloss)
- [x] Tree folding/unfolding
- [x] Interactive diff viewer (`tui --diff a.xml b.xml`, reuses `internal/diff`)
- [x] File browser (open files from within the TUI, `o` key)

## v0.4.0 — Streaming Foundation (Shipped 2026-09-12)

- [x] Streaming record extraction: `parser.Records(r, "/log/event")` — bounded
  memory, namespace-aware, legacy-charset-aware (internal API; no CLI command yet)
- [x] Parser: single-quoted XML declaration attributes; per-element text
  builders (O(n²) concat removed); lazy map allocation
- [x] `--no-color` honored by every ux-styled output path
- [x] CI matrix (ubuntu + windows), race on Linux, coverage artifact;
  gofmt/vet via golangci-lint
- [x] Docs + site synced (architecture, roadmap, summary, version badge)

## Phase 4: Enterprise Features (Planned — v0.4.0+)

### Validation

- [ ] XSD validation — **not scheduled**: no mature pure-Go XSD validator
  exists; binding libxml2 would break the single-binary promise
- [ ] RelaxNG validation — same constraint as XSD
- [ ] Custom validation rules (declarative, YAML-based)

### Integration

- [ ] SOAP/WSDL awareness (parse + summarize SOAP envelopes)
- [ ] Docker image
- [ ] HTTP API server (read-only, query-style)

## Milestone: v1.0.0 (Stable)

### Criteria

- [x] Phase 1–3 features complete
- [ ] 90%+ test coverage (currently ~85%)
- [ ] Stable CLI API (no breaking changes for one minor cycle)
- [ ] XSD/RelaxNG decision documented (support or explicit non-goal)

## Development Priorities

### Current (Q3 2026)

1. Wire `RecordStream` into a CLI command (bounded-memory extraction)
2. Coverage to 90%
3. Phase 4 planning (validation rules, SOAP/WSDL, HTTP API)

### Next (Q4 2026)

1. Phase 4 validation (custom rules)
2. SOAP/WSDL tooling
3. Docker image

## Questions?

- 💬 [GitHub Discussions](https://github.com/sobhit-singh/xmlx/discussions)
- 🐛 [GitHub Issues](https://github.com/sobhit-singh/xmlx/issues)

---

*Last updated: 2026-09-12*
