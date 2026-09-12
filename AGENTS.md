# AGENTS.md

Go 1.22 CLI toolkit for XML (module `github.com/sobhit-singh/xmlx`). Deps: `spf13/cobra`, `jedib0t/go-pretty/v6`, `stretchr/testify`, `antchfx/xpath`, `pmezard/go-difflib`, `mattn/go-isatty`, `charmbracelet/bubbletea`, `charmbracelet/lipgloss`, `gopkg.in/yaml.v3`, `golang.org/x/text` (charsets).

## Commands

```bash
make build      # builds bin/xmlx via `go build -ldflags "-X main.Version=$(VERSION)" -o bin/xmlx cmd/xmlx/main.go`
make test       # go test -v -timeout 30s ./...
make test-race  # same with -race
make lint       # golangci-lint run ./... (must be installed separately)
make fmt        # gofmt -s -w . && go mod tidy
make ci         # fmt + lint + test-race + cover
```

CI gate (`ci.yml`): `gofmt -s -l .` must be empty, `go vet ./...`, `go test ./...`. Run those three before pushing; golangci-lint runs in `build.yml` with the linters from `.golangci.yml` (gocritic is skipped for `_test.go` files).

Single test: `go test -run TestName -v ./internal/<pkg>`

## Layout & architecture

- `cmd/xmlx/main.go` — entry point; `main.Version` is ldflags-injected by the Makefile and forwarded to `commands.Version`. Building with plain `go build`/`go run` silently keeps version `0.1.0`.
- `cmd/xmlx/commands/` — one cobra command per file, all registered in `root.go` (format, minify, validate, stats, tree, xpath, search, diff, inspect, convert, extract, split, merge, clean, tui, version). Commands write output via `cmd.OutOrStdout()`/`cmd.ErrOrStderr()` so cobra tests can capture it; they must NOT call `os.Exit` inside `RunE` (return errors instead). The `tui` command is the exception: it needs a real TTY, so it runs `tea.NewProgram` on `os.Stdin`/`os.Stdout` (test the `internal/tui` Model instead of the command).
- `internal/` — business logic: `parser`, `formatter`, `validator`, `executor`, `output`, `errors`, plus `xpath` (antchfx/xpath navigator over `models.Element`), `search` (matcher + recursive file walking), `diff` (canonical + unified/side-by-side/json), `conversion` (XML↔JSON/YAML/CSV), `dtd` (grammar parser + content-model validator), `serializer` (DOM → XML, used by convert/extract/split/merge/clean), `extract`/`split`/`merge`/`cleaner` (transforms), `tui` (BubbleTea explorer; test the Model, not the command).
- `parser` also exposes streaming record extraction: `Records(r, "/log/event")` yields repeating elements with memory bounded by the largest record + ancestor chain (namespace- and charset-aware). Internal API — no CLI command wires it yet.
- `pkg/` — public API for extensions: `models`.
- Tests are co-located `*_test.go` per package, table-driven with testify `assert`/`require`. Fixtures live in `testdata/` (sample.xml, minified.xml, invalid.xml, plus namespace/CDATA/mixed-content/complex-nesting fixtures exercised by `internal/parser`).

## Gotchas

- **Environment is Windows PowerShell**: no `&&`; scripts are Go-only (`make` targets or `go run`).
- Local git repo (master); `.github/workflows/` describe the intended CI (ci.yml: tests + race on Linux + coverage artifact; build.yml: golangci-lint + cross-compile matrix; release.yml: automatic tagging/publishing).
- New commands: add `NewXxxCommand()` in `cmd/xmlx/commands/`, register in `root.go`, implement logic in a new `internal/xxx/` package with tests.
- **Do not use `os.Exit` in command handlers**; return an `error` so cobra handles exit codes and tests can capture output.
- Race detector needs gcc; on Windows dev boxes run `go test ./...` plain (CI runs `-race`).
- Coverage is measured at **~85%** total (`go test -coverprofile`); commands tests use `NewRootCommand()` with `SetArgs`/`SetOut`.
- `validate` supports batch mode (multiple files) and DTD validation (`--strict` uses DOCTYPE internal subset, `--dtd <file>` an external grammar).
- `site/` — static landing page (pure HTML/CSS/JS, no build step): `index.html` + `styles.css` + `app.js` + `404.html` + `favicon.svg`. Design language: "Terminal Gothic" — dark OLED palette, JetBrains Mono (Google Fonts, system-mono fallback), bento feature grid where every cell is a mini-terminal, section headers as `//` code comments. Keep new sections consistent with those tokens (`--accent` green, `.cell`/`.mini-term` classes). Currently undeployed — GitHub Pages requires a public repo, and xmlx is private. To publish: flip the repo public, recreate `.github/workflows/pages.yml` (configure-pages + upload-pages-artifact with `path: site` + deploy-pages), and set the homepage to `https://sobhit-singh.github.io/xmlx/`. Update the version badge in `site/index.html` on each release.
- `docs/CLI_REFERENCE.md` is generated (`make docs` / `go run ./cmd/gendocs`) — never edit it by hand; edit command help texts instead.
- Release: **fully automatic** — bump `VERSION` (repo root), push to master; the `release` workflow tags `v<VERSION>` if missing, builds 6 OS/arch binaries, archives with README/LICENSE/CHANGELOG, checksums, and auto-generated patch notes. Manual fallback: `git tag vX.Y.Z && git push origin vX.Y.Z`. Process documented in `docs/RELEASING.md`; `make release` is the manual fallback target.
- `README.md`/`docs/` were rewritten to match reality in v0.2.0 — keep docs in sync with code; benchmark numbers are NOT published (old tables were fabricated).
