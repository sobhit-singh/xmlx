#!/bin/bash
# Example: Batch minify XML files
# Reduces XML file sizes for transmission or storage

set -e

XMLX_BIN="${XMLX_BIN:-xmlx}"
TARGET_DIR="${1:-.}"
OUTPUT_DIR="${2:-.minified}"

mkdir -p "$OUTPUT_DIR"

echo "Minifying XML files from $TARGET_DIR..."

total=0
saved=0

while IFS= read -r file; do
    filename=$(basename "$file")
    output="$OUTPUT_DIR/$filename"
    
    echo -n "  $filename... "
    
    original_size=$(stat -f%z "$file" 2>/dev/null || stat -c%s "$file")
    
    if $XMLX_BIN minify -o "$output" "$file" 2>/dev/null; then
        minified_size=$(stat -f%z "$output" 2>/dev/null || stat -c%s "$output")
        reduction=$(( (original_size - minified_size) * 100 / original_size ))
        
        echo "✓ ($reduction% reduction)"
        saved=$((saved + minified_size - original_size))
        total=$((total + 1))
    else
        echo "✗ Failed"
    fi
done < <(find "$TARGET_DIR" -type f -name "*.xml" ! -path "$OUTPUT_DIR/*")

echo ""
echo "Results:"
echo "  Files minified: $total"
echo "  Space saved: $(numfmt --to=iec-i --suffix=B $saved 2>/dev/null || echo "$saved bytes")"
