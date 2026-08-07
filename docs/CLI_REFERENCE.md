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

- [clean](#clean)
- [convert](#convert)
- [diff](#diff)
- [extract](#extract)
- [format](#format)
- [inspect](#inspect)
- [merge](#merge)
- [minify](#minify)
- [search](#search)
- [split](#split)
- [stats](#stats)
- [tree](#tree)
- [tui](#tui)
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

## clean

Clean and normalize XML documents

Clean normalizes an XML document: removes empty elements, trims text
whitespace, and emits attributes in sorted order.

Examples:
  xmlx clean --remove-empty input.xml
  xmlx clean --trim-text --sort-attrs input.xml
  cat input.xml | xmlx clean --remove-empty --trim-text

### Usage

```
xmlx clean [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--minify` | Minified output |
| `--remove-empty` | Remove elements with no content |
| `--sort-attrs` | Sort attributes alphabetically |
| `--trim-text` | Trim whitespace around element text |
| `-o, --output` | Output file (default: stdout) |


## convert

Convert XML to other formats

Convert translates XML documents to JSON, YAML, or CSV, and JSON back
to XML.

XML to JSON mapping (the standard convention):
  - Attributes become keys prefixed with "@" (e.g. <book id="1"> -> "@id")
  - Text content becomes the "#text" key when mixed with attributes or
    child elements; a text-only leaf becomes a plain string
  - Repeated child element names become JSON arrays
  - The document is wrapped in its root element name: {"root": ...}

  xmlx convert json input.xml
  xmlx convert yaml input.xml
  xmlx convert csv input.xml      # root's children become CSV records
  xmlx convert xml input.json     # JSON back to XML (inverse mapping)

### Usage

```
xmlx convert <json|yaml|csv|xml> [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `-o, --output` | Output file (default: stdout) |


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


## extract

Extract elements matching an XPath expression

Extract selects elements matching an XPath expression and writes a new
document containing them under a fresh root element.

Examples:
  xmlx extract "//book" catalog.xml
  xmlx extract "//item[@id='1']" input.xml
  xmlx extract --root results "//employee" input.xml
  cat input.xml | xmlx extract "//chapter"

### Usage

```
xmlx extract <xpath> [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--minify` | Minified output |
| `--root` | Name of the output root element (default root) |
| `-o, --output` | Output file (default: stdout) |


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

Show a detailed report of an XML document

Show a detailed report of an XML document: the declaration, DOCTYPE,
comments, processing instructions, namespaces, and the shape of the
element tree. Reads stdin when no file is given.

### Usage

```
xmlx inspect [file]
```


## merge

Merge multiple XML documents into one

Merge combines the children of each document's root element into a single
document under the first document's root (attributes and namespace
declarations are preserved from the first root). All documents must share
the same root element name.

Examples:
  xmlx merge part1.xml part2.xml part3.xml > combined.xml
  xmlx merge -o combined.xml *.xml

### Usage

```
xmlx merge <file1> <file2> ... [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--minify` | Minified output |
| `-o, --output` | Output file (default: stdout) |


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


## split

Split a large XML document into chunks

Split divides the children of a document's root element across multiple
XML files. The root element (with its attributes and namespace
declarations) is repeated in every chunk.

Examples:
  xmlx split --chunks 4 big.xml
  xmlx split --max 1000 big.xml --output-dir chunks --prefix batch-
  cat big.xml | xmlx split --chunks 2

### Usage

```
xmlx split [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--chunks` | Number of output documents |
| `--max` | Maximum children per output document |
| `--minify` | Minified output |
| `--output-dir` | Directory for chunk files (default .) |
| `--prefix` | Prefix for chunk file names (default chunk-) |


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


## tui

Interactively explore an XML document

Launch an interactive terminal explorer for an XML document.

The tree view supports vim-style navigation:
  j/k          move up/down
  h/l          collapse/expand the selected element
  g/G          jump to top/bottom
  /            open the live XPath query bar (Enter or Esc to close)
  n            search within the document
  o            open another XML file from the current directory
  q/Ctrl+C     quit

The right-hand pane shows the selected element's attributes and text.
XPath results update as you type.

With --diff, two files are compared side by side instead:
  j/k          move up/down
  n/N          jump to next/previous change
  g/G          jump to top/bottom
  q/Ctrl+C     quit

This command requires a terminal; it reads from stdin when no file is given.

### Usage

```
xmlx tui [file] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--diff` | Compare two files side by side (requires exactly two files) |


## validate

Validate well-formed XML

Validate checks whether XML files are well-formed.

With --strict, documents carrying a DOCTYPE with an internal DTD subset are
also validated against that grammar (element structure, required attributes,
enumerations, ID uniqueness). Use --dtd FILE to validate against an external
DTD instead.

Note: XSD and RelaxNG validation are planned, not yet implemented.

Examples:
  xmlx validate input.xml
  xmlx validate --strict input.xml
  xmlx validate --dtd schema.dtd input.xml
  xmlx validate *.xml
  cat input.xml | xmlx validate

### Usage

```
xmlx validate [file...] [flags]
```

### Flags

| Flag | Description |
|------|-------------|
| `--dtd` | Validate against an external DTD file |
| `--strict` | Also validate against the document's DTD (when present) |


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
