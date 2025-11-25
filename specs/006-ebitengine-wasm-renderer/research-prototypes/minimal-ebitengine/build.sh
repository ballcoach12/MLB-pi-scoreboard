#!/bin/sh
# Build minimal Ebitengine WASM and measure sizes

set -e

echo "=== Building minimal Ebitengine WASM with standard Go ==="

# Build with standard Go
GOOS=js GOARCH=wasm go build -o main.wasm .

# Copy wasm_exec.js from Go installation
cp "$(go env GOROOT)/misc/wasm/wasm_exec.js" .

# Measure sizes
echo ""
echo "=== Bundle Size Results ==="
UNCOMPRESSED=$(wc -c < main.wasm)
echo "Uncompressed: $(echo "scale=2; $UNCOMPRESSED / 1024 / 1024" | bc) MB"

# Gzip compression
gzip -k -9 main.wasm
GZIP=$(wc -c < main.wasm.gz)
echo "Gzip (-9):    $(echo "scale=2; $GZIP / 1024 / 1024" | bc) MB"

# Brotli compression (if available)
if command -v brotli >/dev/null 2>&1; then
    brotli -k -9 main.wasm -o main.wasm.br
    BROTLI=$(wc -c < main.wasm.br)
    echo "Brotli (-9):  $(echo "scale=2; $BROTLI / 1024 / 1024" | bc) MB"
else
    echo "Brotli: Not installed (skipping)"
fi

echo ""
echo "=== Size Target Check ==="
TARGET_MB=2
TARGET_BYTES=$((TARGET_MB * 1024 * 1024))

if [ $GZIP -lt $TARGET_BYTES ]; then
    echo "✓ PASS: Gzip size under ${TARGET_MB}MB target"
else
    echo "✗ FAIL: Gzip size exceeds ${TARGET_MB}MB target"
fi

echo ""
echo "Files generated:"
echo "  - main.wasm (run with: go run . or serve index.html)"
echo "  - wasm_exec.js (Go WASM runtime)"
echo "  - index.html (test harness)"
