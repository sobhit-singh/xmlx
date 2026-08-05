#!/bin/bash
# Example: Validate and format all XML files in a directory
# Usage: ./validate_and_format.sh <directory>

set -e

XMLX_BIN="${XMLX_BIN:-xmlx}"
TARGET_DIR="${1:-.}"
ERRORS=0

echo "Validating XML files in $TARGET_DIR..."

# Find all XML files
while IFS= read -r file; do
    echo "Processing: $file"
    
    # Validate
    if ! $XMLX_BIN validate "$file" 2>/dev/null; then
        echo "  ✗ INVALID XML"
        ERRORS=$((ERRORS + 1))
        continue
    fi
    
    # Format
    if ! $XMLX_BIN format -i "$file" 2>/dev/null; then
        echo "  ✗ FORMAT FAILED"
        ERRORS=$((ERRORS + 1))
        continue
    fi
    
    echo "  ✓ Valid and formatted"
done < <(find "$TARGET_DIR" -type f -name "*.xml")

if [ $ERRORS -eq 0 ]; then
    echo "✓ All XML files valid and formatted"
    exit 0
else
    echo "✗ Errors encountered: $ERRORS"
    exit 1
fi
