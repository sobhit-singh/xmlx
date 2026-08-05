# CLI Reference

Complete reference for all xmlx commands and options.

> This document is **generated**. The command sections below (Table of
> Contents, Global Options, and every `## <command>` section) are produced
> from the live cobra command definitions by `go run ./cmd/gendocs`
> (see the `docs` Makefile target). Static prose — common patterns, exit
> codes, tips — lives in [cli-skeleton.md](cli-skeleton.md).
>
> After changing a command's help text or flags, regenerate with:
> `make docs`

## Table of Contents

<!-- CLI:TOC -->

## Global Options

These options work with every command:

<!-- CLI:GLOBAL-FLAGS -->

### Examples

```bash
# Verbose output
xmlx format --verbose input.xml

# Quiet mode (only errors)
xmlx format --quiet input.xml

# JSON output
xmlx stats --json input.xml | jq .

# Disable colors for CI logs
xmlx validate --no-color input.xml
```

<!-- CLI:COMMANDS -->

## Common Patterns

### Batch Processing

```bash
# Format all XML files in place
for f in *.xml; do
  xmlx format -i "$f"
done

# Validate all with error checking
for f in *.xml; do
  if ! xmlx validate "$f"; then
    echo "Invalid: $f"
  fi
done

# Generate statistics
for f in *.xml; do
  xmlx stats --json "$f" > "stats-$f.json"
done
```

### Piping

```bash
# Chain commands
cat input.xml | xmlx minify | xmlx validate

# Recursive search across a directory tree
xmlx search --recursive "pattern" .

# Search, then extract with XPath
xmlx search --attributes "ACME" contracts.xml | head -5
```

### CI/CD Integration

```bash
#!/bin/bash
set -e

# Validate all XML files
find . -name "*.xml" -exec xmlx validate {} \;

# Format all XML files
find . -name "*.xml" -exec xmlx format -i {} \;

# Generate a report artifact
xmlx stats --json config.xml > artifact-stats.json
```

## Exit Codes

- `0` - Success
- `1` - Any error (parse failure, invalid XPath, missing file, validation failure)

Exit codes richer than 0/1 are not implemented; do not rely on them.

## Tips & Tricks

### Color Output

Colors are enabled only when stdout is a TTY. Disable with:

```bash
xmlx --no-color format input.xml
```

Or set the standard `NO_COLOR` environment variable:

```bash
export NO_COLOR=1
```

The `TERM=dumb` value also disables colors.

### Quiet Mode

Suppress all non-error output:

```bash
xmlx --quiet format input.xml
```

### Legacy Encodings

ISO-8859-1 and other legacy charsets are decoded automatically when
declared in the XML declaration:

```bash
xmlx format legacy-encoded.xml
```

## Getting Help

```bash
# Global help
xmlx --help

# Command-specific help
xmlx format --help

# Version information
xmlx version
```

---

For more information, see the [README](../README.md) and [Architecture Guide](ARCHITECTURE.md).
