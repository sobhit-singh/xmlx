# Documentation

Everything you need to use and extend `xmlx`.

## User Guide

| Document | What it covers |
|----------|----------------|
| [CLI Reference](CLI_REFERENCE.md) | Every command, flag, and example — **generated** from the command definitions (`make docs`) |
| [Installation](INSTALLATION.md) | Per-platform install from automatic binary releases, checksums |
| [Releasing](RELEASING.md) | How releases work: bump `VERSION`, push, done |
| [Performance](PERFORMANCE.md) | Real benchmark numbers (generated docs) |
| [README](../README.md) | Quick start, feature overview, installation |

## Project Docs

| Document | What it covers |
|----------|----------------|
| [Architecture](ARCHITECTURE.md) | Package layout, data flow, design decisions |
| [Project Summary](../PROJECT_SUMMARY.md) | Status, conventions, known limitations |
| [Roadmap](../ROADMAP.md) | Planned phases and features |
| [Changelog](../CHANGELOG.md) | Release history |
| [Contributing](../CONTRIBUTING.md) | How to contribute |
| [Code of Conduct](../CODE_OF_CONDUCT.md) | Community standards |

## Keeping Docs in Sync

`docs/CLI_REFERENCE.md` is generated from the live cobra command definitions:

```bash
make docs    # go run ./cmd/gendocs
```

Regenerate it whenever a command's help text or flags change. The generator
lives in [`cmd/gendocs`](../cmd/gendocs) and renders from
[`cli-skeleton.md`](cli-skeleton.md) plus the `Long`/`Short` help text and
flag definitions in `cmd/xmlx/commands/`.
