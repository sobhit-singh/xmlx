#!/bin/bash
# Example: CI/CD pipeline validation
# Suitable for GitHub Actions, GitLab CI, Jenkins, etc.

set -e

XMLX_BIN="${XMLX_BIN:-xmlx}"

echo "=== XML Validation Pipeline ==="
echo ""

# Configuration
CONFIG_DIR="${CONFIG_DIR:-.}"
EXIT_CODE=0

# Step 1: Validate all XML files
echo "Step 1: Validating XML files..."
validation_errors=0

while IFS= read -r file; do
    if ! $XMLX_BIN validate "$file" 2>/dev/null; then
        echo "  ✗ INVALID: $file"
        validation_errors=$((validation_errors + 1))
    fi
done < <(find "$CONFIG_DIR" -name "*.xml" -type f)

if [ $validation_errors -eq 0 ]; then
    echo "  ✓ All XML files valid"
else
    echo "  ✗ $validation_errors files invalid"
    EXIT_CODE=1
fi

# Step 2: Check formatting
echo ""
echo "Step 2: Checking XML formatting..."
format_issues=0

while IFS= read -r file; do
    # Format to temp file
    tmpfile=$(mktemp)
    $XMLX_BIN format "$file" > "$tmpfile" 2>/dev/null
    
    # Compare
    if ! diff -q "$file" "$tmpfile" > /dev/null 2>&1; then
        echo "  ⚠ Formatting issue: $file"
        format_issues=$((format_issues + 1))
    fi
    
    rm -f "$tmpfile"
done < <(find "$CONFIG_DIR" -name "*.xml" -type f)

if [ $format_issues -eq 0 ]; then
    echo "  ✓ All files properly formatted"
else
    echo "  ⚠ $format_issues files need formatting"
fi

# Step 3: Collect statistics
echo ""
echo "Step 3: Collecting statistics..."

total_size=0
total_nodes=0

while IFS= read -r file; do
    stats=$($XMLX_BIN stats --json "$file" 2>/dev/null)
    size=$(echo "$stats" | grep -o '"FileSize":[0-9]*' | cut -d: -f2)
    nodes=$(echo "$stats" | grep -o '"NodeCount":[0-9]*' | cut -d: -f2)
    
    total_size=$((total_size + size))
    total_nodes=$((total_nodes + nodes))
done < <(find "$CONFIG_DIR" -name "*.xml" -type f)

echo "  Total size: $(numfmt --to=iec-i --suffix=B $total_size 2>/dev/null || echo "$total_size bytes")"
echo "  Total nodes: $total_nodes"

echo ""
if [ $EXIT_CODE -eq 0 ]; then
    echo "✓ Pipeline completed successfully"
else
    echo "✗ Pipeline failed with errors"
fi

exit $EXIT_CODE
