#!/bin/bash
# Comprehensive benchmark suite for xmlx
# Measures performance of all critical paths

set -e

echo "=== xmlx Benchmark Suite ==="
echo ""

# Build first
echo "Building xmlx..."
make build > /dev/null 2>&1

XMLX="./bin/xmlx"

# Create test files of various sizes
echo "Preparing test files..."

# Small XML (1KB)
cat > /tmp/small.xml << 'EOF'
<?xml version="1.0"?>
<root>
  <item id="1"><name>Item 1</name><value>100</value></item>
  <item id="2"><name>Item 2</name><value>200</value></item>
  <item id="3"><name>Item 3</name><value>300</value></item>
</root>
EOF

# Medium XML (create from small, replicate)
python3 << 'PYTHON'
import xml.etree.ElementTree as ET

# Create medium file
root = ET.Element('root')
for i in range(100):
    item = ET.SubElement(root, 'item', id=str(i))
    name = ET.SubElement(item, 'name')
    name.text = f'Item {i}'
    value = ET.SubElement(item, 'value')
    value.text = str(i * 100)

tree = ET.ElementTree(root)
tree.write('/tmp/medium.xml', encoding='utf-8', xml_declaration=True)

# Create large file
root = ET.Element('root')
for i in range(1000):
    item = ET.SubElement(root, 'item', id=str(i))
    name = ET.SubElement(item, 'name')
    name.text = f'Item {i}'
    value = ET.SubElement(item, 'value')
    value.text = str(i * 100)
    description = ET.SubElement(item, 'description')
    description.text = f'This is a test item with description for item {i}'

tree = ET.ElementTree(root)
tree.write('/tmp/large.xml', encoding='utf-8', xml_declaration=True)
PYTHON

echo "Test files created:"
ls -lh /tmp/small.xml /tmp/medium.xml /tmp/large.xml | awk '{print "  " $9 " (" $5 ")"}'

# Function to run benchmark
run_benchmark() {
    local name=$1
    local command=$2
    local file=$3
    local iterations=${4:-5}
    
    echo ""
    echo "Benchmark: $name"
    echo "  File: $(basename $file) ($(ls -lh $file | awk '{print $5}'))"
    echo "  Iterations: $iterations"
    
    local total_time=0
    local min_time=999999
    local max_time=0
    
    for i in $(seq 1 $iterations); do
        local start=$(date +%s%N)
        eval "$command" > /dev/null 2>&1
        local end=$(date +%s%N)
        local elapsed=$(( (end - start) / 1000000 ))  # Convert to ms
        
        total_time=$((total_time + elapsed))
        
        if [ $elapsed -lt $min_time ]; then
            min_time=$elapsed
        fi
        if [ $elapsed -gt $max_time ]; then
            max_time=$elapsed
        fi
        
        printf "    Run %d: %dms\n" $i $elapsed
    done
    
    local avg_time=$((total_time / iterations))
    echo "  Average: ${avg_time}ms"
    echo "  Min: ${min_time}ms, Max: ${max_time}ms"
}

# Run benchmarks

echo ""
echo "=== Validation Benchmarks ==="
run_benchmark "Validate small" "$XMLX validate /tmp/small.xml" "/tmp/small.xml" 10
run_benchmark "Validate medium" "$XMLX validate /tmp/medium.xml" "/tmp/medium.xml" 5
run_benchmark "Validate large" "$XMLX validate /tmp/large.xml" "/tmp/large.xml" 3

echo ""
echo "=== Formatting Benchmarks ==="
run_benchmark "Format small" "$XMLX format /tmp/small.xml" "/tmp/small.xml" 10
run_benchmark "Format medium" "$XMLX format /tmp/medium.xml" "/tmp/medium.xml" 5
run_benchmark "Format large" "$XMLX format /tmp/large.xml" "/tmp/large.xml" 3

echo ""
echo "=== Minification Benchmarks ==="
run_benchmark "Minify small" "$XMLX minify /tmp/small.xml" "/tmp/small.xml" 10
run_benchmark "Minify medium" "$XMLX minify /tmp/medium.xml" "/tmp/medium.xml" 5
run_benchmark "Minify large" "$XMLX minify /tmp/large.xml" "/tmp/large.xml" 3

echo ""
echo "=== Statistics Benchmarks ==="
run_benchmark "Stats small" "$XMLX stats /tmp/small.xml" "/tmp/small.xml" 10
run_benchmark "Stats medium" "$XMLX stats /tmp/medium.xml" "/tmp/medium.xml" 5
run_benchmark "Stats large" "$XMLX stats /tmp/large.xml" "/tmp/large.xml" 3

# Run Go benchmarks
echo ""
echo "=== Go Benchmark Suite ==="
echo ""
go test -bench=. -benchmem ./internal/parser 2>/dev/null | grep -E "Benchmark|ops"
go test -bench=. -benchmem ./internal/formatter 2>/dev/null | grep -E "Benchmark|ops"
go test -bench=. -benchmem ./internal/validator 2>/dev/null | grep -E "Benchmark|ops"
go test -bench=. -benchmem ./internal/executor 2>/dev/null | grep -E "Benchmark|ops"

echo ""
echo "=== Memory Profiling ==="
echo ""
echo "Profile small file:"
go test -memprofile=/tmp/mem.prof -bench=BenchmarkFormat ./internal/formatter > /dev/null 2>&1
go tool pprof -alloc_space -top /tmp/mem.prof 2>/dev/null | head -15

# Cleanup
echo ""
echo "Cleaning up test files..."
rm -f /tmp/small.xml /tmp/medium.xml /tmp/large.xml /tmp/mem.prof

echo ""
echo "✓ Benchmark suite complete"
