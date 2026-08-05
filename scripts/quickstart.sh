#!/bin/bash
# Quick start guide - get xmlx running in seconds

set -e

echo "=== xmlx Quick Start ==="
echo ""

# Build
echo "1. Building xmlx..."
make build > /dev/null 2>&1
echo "   ✓ Built successfully"

# Test
echo "2. Running tests..."
make test > /dev/null 2>&1
echo "   ✓ All tests passed"

# Verify
echo "3. Verifying installation..."
BIN="./bin/xmlx"

if [ -x "$BIN" ]; then
    echo "   ✓ Binary exists and is executable"
else
    echo "   ✗ Binary not found"
    exit 1
fi

# Test basic command
echo "4. Testing basic command..."
echo '<?xml version="1.0"?><root><data>test</data></root>' | $BIN validate > /dev/null 2>&1
echo "   ✓ Basic validation works"

echo ""
echo "=== Ready to Use ==="
echo ""
echo "Try these commands:"
echo ""
echo "  # Format XML"
echo "  $BIN format testdata/sample.xml"
echo ""
echo "  # Minify XML"
echo "  cat testdata/sample.xml | $BIN minify"
echo ""
echo "  # Get statistics"
echo "  $BIN stats testdata/sample.xml"
echo ""
echo "  # Validate XML"
echo "  $BIN validate testdata/sample.xml"
echo ""
echo "  # Format with specific indentation"
echo "  $BIN format --indent 4 testdata/sample.xml"
echo ""
echo "  # Show help"
echo "  $BIN --help"
echo ""
echo "For more examples, see: examples/"
echo ""
