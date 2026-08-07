# Releasing xmlx

Releases are **fully automatic** — you never build or upload anything by hand.

## The one-step flow

1. Bump the version: edit `VERSION` (e.g. `0.4.0`) — also add a
   `CHANGELOG.md` entry and keep the README changelog log in sync.
2. Commit and push to `master`.

That's it. The `release` workflow does the rest:

1. **ensure-tag** (runs on every push to `master`): reads `VERSION`,
   checks whether tag `v<VERSION>` exists, and creates it if missing.
   If the tag already exists the job does nothing.
2. **build** (triggered by the tag push): compiles
   `linux|darwin|windows × amd64|arm64` binaries with the version
   embedded, packages each platform (`.tar.gz` / `.zip`) together with
   README, LICENSE, and CHANGELOG, generates `SHA256SUMS.txt`, and
   publishes a GitHub Release. The release body is the
   [install template](../.github/RELEASE_TEMPLATE.md) plus
   auto-generated patch notes (all commits since the previous tag,
   grouped by the `feat:`/`fix:`/`docs:` prefixes).

The same run is idempotent: pushing more commits without bumping
`VERSION` re-runs `ensure-tag` and skips.

## Manual fallback

Tag-pushes trigger the same pipeline, so you can release from anywhere:

```bash
git tag v0.4.0
git push origin v0.4.0
```

## Release assets

| File | Platform |
|------|----------|
| `xmlx-linux-amd64.tar.gz` / `xmlx-linux-arm64.tar.gz` | Linux |
| `xmlx-darwin-amd64.tar.gz` / `xmlx-darwin-arm64.tar.gz` | macOS |
| `xmlx-windows-amd64.zip` / `xmlx-windows-arm64.zip` | Windows |
| `SHA256SUMS.txt` | checksums for every archive |

## Where the version comes from

`VERSION` (repo root) is the single source of truth. The Makefile reads
it for local builds:

```bash
make build        # builds bin/xmlx with the VERSION file's version
make release      # manual: tags v$(VERSION) and pushes (fallback path)
```

CI injects it via `-X main.Version=...` ldflags; `xmlx version` reports
it.

## Conventions that keep the patch notes useful

- Use conventional commit prefixes: `feat:`, `fix:`, `docs:`, `refactor:`,
  `perf:`, `test:`, `ci:` — GitHub groups the release notes by them.
- Keep `CHANGELOG.md` entries under the matching `## vX.Y.Z` heading.
