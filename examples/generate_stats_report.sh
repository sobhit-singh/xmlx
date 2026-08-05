#!/bin/bash
# Example: Generate XML statistics and create report
# Analyzes XML files and creates a JSON report

set -e

XMLX_BIN="${XMLX_BIN:-xmlx}"
TARGET_DIR="${1:-.}"
REPORT_FILE="${2:-xml_report.json}"

echo "Generating XML statistics report..."

# Create report array
echo "{\"files\": [" > "$REPORT_FILE"

first=true

while IFS= read -r file; do
    if [ "$first" = false ]; then
        echo "," >> "$REPORT_FILE"
    fi
    first=false
    
    echo -n "  {\"filename\": \"$file\", \"stats\": " >> "$REPORT_FILE"
    $XMLX_BIN stats --json "$file" 2>/dev/null | tr -d '\n' >> "$REPORT_FILE"
    echo -n "}" >> "$REPORT_FILE"
    
    echo "  Analyzed: $file"
done < <(find "$TARGET_DIR" -type f -name "*.xml")

echo "" >> "$REPORT_FILE"
echo "]}" >> "$REPORT_FILE"

echo ""
echo "Report saved to: $REPORT_FILE"
