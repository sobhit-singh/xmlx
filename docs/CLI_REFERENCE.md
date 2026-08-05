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

- [diff](#diff)
- [format](#format)
- [inspect](#inspect)
- [minify](#minify)
- [search](#search)
- [stats](#stats)
- [tree](#tree)
- [validate](#validate)
- [version](#version)
- [xpath](#xpath)

## Global Options

These options work with every command:

| Flag | Description |
|------|-------------|
| `--debug` | Enable debug output |
| `--json` | Output as JSON |
| `--no-color` | Disable colored output |
| `--quiet` | Suppress non-error output |
| `--verbose` | Enable verbose output |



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

## diff

Compare XML files semantically

Diff compares two XML files semantically.

Comparison is done on a canonical, formatting-insensitive form of each
document: attributes are sorted, whitespace-only text is ignored, and
indentation is regenerated from structure. Differences in the original
file formatting therefore never produce output.

Options:
  --ignore-whitespace   also trim leading/trailing whitespace in text
  --ignore-comments     ignore comment differences

Formats:
  unified       standard diff -u output (default)
  side-by-side  two-column view
  json          machine-readable list of changes

Examples:
  xmlx diff file1.xml file2.xml
  xmlx diff --ignore-whitespace file1.xml file2.xml
  xmlx diff --format json file1.xml file2.xml
  xmlx diff --format side-by-side file1.xml file2.xml

### Usage

```
xmlx diff <file1> <file2> [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--format` | Output format: unified, side-by-side, json (default unified) |
| `--ignore-comments` | Ignore comment differences |
| `--ignore-whitespace` | Trim whitespace in text before comparing |


## format

Pretty print XML

Format pretty prints and indents XML files for better readability.

Use cases:
  - Pretty print minified XML
  - Standardize indentation
  - Prepare XML for code review
  - Convert between tab and space indentation

Examples:
  xmlx format input.xml
  xmlx format -o output.xml input.xml
  xmlx format -i input.xml  # format in-place
  cat input.xml | xmlx format
  xmlx format --indent 4 input.xml

### Usage

```
xmlx format [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--indent` | Number of spaces/tabs for indentation (default 2) |
| `--tabs` | Use tabs instead of spaces |
| `-i, --in-place` | Format file in-place |
| `-o, --output` | Output file (default: stdout) |


## inspect

Inspect XML document details

Inspect shows a quick overview of an XML document:
  - Root element name
  - Top-level children
  - Attributes on the root element
  - Total node count
  - Maximum depth
  - Colored preview of the root element

For deeper analysis (namespaces, comments, processing instructions,
encoding, file size) use the stats command.

Examples:
  xmlx inspect input.xml
  cat input.xml | xmlx inspect

### Usage

```
xmlx inspect [file]
```


## minify

Remove unnecessary whitespace

Minify removes whitespace-only text (indentation, line breaks)
from XML files while preserving XML correctness. Comments are kept.

Use cases:
  - Reduce XML file size
  - Prepare XML for transmission
  - Reduce storage space
  - Normalize formatting before hashing or comparison

Examples:
  xmlx minify input.xml > output.xml
  xmlx minify -o output.xml input.xml
  cat input.xml | xmlx minify

### Usage

```
xmlx minify [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `-o, --output` | Output file (default: stdout) |


## search

Search XML content

Search looks for patterns in XML documents.

Can search:
  - Element text content
  - Attribute values
  - Element names
  - Using regex patterns

Searches are case-insensitive by default (use --case-sensitive to opt out).
When no file is given, input is read from stdin. Directories can be
searched with --recursive; --include/--exclude globs then filter files.

Examples:
  xmlx search "pattern" input.xml
  xmlx search --attributes "value" input.xml
  xmlx search --node-names "element" input.xml
  xmlx search --regex "^[0-9]+" input.xml
  xmlx search --recursive "pattern" .
  xmlx search --recursive --include "*.xml" --exclude "*test*" "pattern" .

### Usage

```
xmlx search <pattern> [file...] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--attributes` | Search attribute values |
| `--case-sensitive` | Case-sensitive search |
| `--exclude` | Exclude glob patterns (recursive search) (default []) |
| `--include` | Include glob patterns (recursive search) (default [*.xml]) |
| `--node-names` | Search element names |
| `--recursive` | Search directories recursively |
| `--regex` | Use regex patterns |
| `--text` | Search element text (default) (default true) |


## stats

Display XML statistics

Stats displays comprehensive statistics about XML files including:
  - File size
  - Encoding (from the XML declaration)
  - Node count
  - Attribute count
  - Namespace declarations
  - Comment count
  - CDATA sections
  - Processing instructions
  - Maximum depth
  - Parse time

Use cases:
  - Profile XML documents
  - Understand document structure
  - Benchmark parsing performance
  - Monitor file sizes

Examples:
  xmlx stats input.xml
  xmlx stats --json input.xml
  cat input.xml | xmlx stats

### Usage

```
xmlx stats [file]
```


## tree

Render XML hierarchy as a tree

Tree renders the structure of XML documents as an ASCII tree.

Useful for:
  - Visualizing document structure
  - Understanding complex schemas
  - Exploring unfamiliar XML files
  - Documentation

Examples:
  xmlx tree input.xml
  xmlx tree --depth 3 input.xml
  cat input.xml | xmlx tree

### Usage

```
xmlx tree [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--depth` | Maximum tree depth (0 = unlimited) |


## validate

Validate well-formed XML

Validate checks whether XML files are well-formed.
Strict mode adds extra well-formedness checks on top of the
standard ones.

Note: XSD/DTD/RelaxNG schema validation is planned, not yet implemented.

Use cases:
  - Check XML well-formedness
  - Pre-flight validation before processing
  - Integration with CI/CD pipelines
  - Batch validation of XML files

Examples:
  xmlx validate input.xml
  xmlx validate --strict input.xml
  cat input.xml | xmlx validate
  find . -name "*.xml" -exec xmlx validate {} \;

### Usage

```
xmlx validate [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--strict` | Enable strict validation |


## version

Show version information

### Usage

```
xmlx version
```


## xpath

Evaluate XPath expression

XPath evaluates XPath 1.0 expressions against XML documents and returns matching nodes.

Supports:
  - Full XPath 1.0 expressions (paths, axes, predicates, functions)
  - Attribute and text selection
  - Namespace-prefixed queries (//xs:item)
  - Scalar results (count, sum, string, comparisons)
  - JSON output for programmatic use

Examples:
  xmlx xpath "//element" input.xml
  xmlx xpath "//element[@attr='value']" input.xml
  xmlx xpath "/root/item[1]/text()" input.xml
  xmlx xpath "count(//element)" input.xml
  xmlx xpath --single "//element" input.xml
  xmlx xpath --json "//element" input.xml

### Usage

```
xmlx xpath <expression> [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--single` | Return only the first result |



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
