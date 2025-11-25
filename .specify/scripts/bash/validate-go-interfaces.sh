#!/bin/bash

# validate-go-interfaces.sh
# Validates Go code blocks in markdown contracts.

FEATURE_DIR="$1"
SCRIPT_DIR=".specify/scripts/bash"
GO_SCRIPT_DIR=".specify/scripts/go"
BIN_DIR=".specify/bin"
VALIDATOR_BIN="$BIN_DIR/validate_interfaces"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory>"
    exit 1
fi

CONTRACTS_DIR="$FEATURE_DIR/contracts"

if [ ! -d "$CONTRACTS_DIR" ]; then
    echo "Error: contracts directory not found in $FEATURE_DIR"
    exit 1
fi

# Compile the validator if it doesn't exist or is older than the source
if [ ! -f "$VALIDATOR_BIN" ] || [ "$GO_SCRIPT_DIR/validate_interfaces.go" -nt "$VALIDATOR_BIN" ]; then
    echo "Compiling Go interface validator..."
    mkdir -p "$BIN_DIR"
    go build -o "$VALIDATOR_BIN" "$GO_SCRIPT_DIR/validate_interfaces.go"
    if [ $? -ne 0 ]; then
        echo "Error compiling validator"
        exit 1
    fi
fi

EXIT_CODE=0
echo "Validating Go interfaces in $CONTRACTS_DIR..."

find "$CONTRACTS_DIR" -name "*.md" | while read -r file; do
    "$VALIDATOR_BIN" "$file"
    if [ $? -ne 0 ]; then
        EXIT_CODE=1
    fi
done

if [ $EXIT_CODE -eq 0 ]; then
    echo "  ✅ All Go blocks are syntactically valid."
else
    exit 1
fi
