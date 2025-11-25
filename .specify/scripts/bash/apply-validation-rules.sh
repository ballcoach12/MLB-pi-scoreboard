#!/bin/bash

# apply-validation-rules.sh
# Applies specific validation rules to contract documents.

FEATURE_DIR="$1"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory>"
    exit 1
fi

CONTRACTS_DIR="$FEATURE_DIR/contracts"
EXIT_CODE=0

if [ ! -d "$CONTRACTS_DIR" ]; then
    echo "Error: contracts directory not found in $FEATURE_DIR"
    exit 1
fi

echo "Applying validation rules in $CONTRACTS_DIR..."

find "$CONTRACTS_DIR" -name "*.md" | while read -r file; do
    filename=$(basename "$file")
    
    # Rule 1: Check for TODOs
    if grep -q "TODO" "$file"; then
        echo "  ⚠️ Rule Violation: 'TODO' found in $filename"
        # This might be a warning, not an error
    fi

    # Rule 2: Check Date format (Simple check for existence of Date: line)
    if ! grep -q "^\*\*Date\*\*:" "$file"; then
        echo "  ❌ Rule Violation: Missing '**Date**:' field in $filename"
        EXIT_CODE=1
    fi

    # Rule 3: Check Phase format
    if ! grep -q "^\*\*Phase\*\*:" "$file"; then
        echo "  ❌ Rule Violation: Missing '**Phase**:' field in $filename"
        EXIT_CODE=1
    fi

    # Rule 4: Check Status format
    if ! grep -q "^\*\*Status\*\*:" "$file"; then
        echo "  ❌ Rule Violation: Missing '**Status**:' field in $filename"
        EXIT_CODE=1
    fi
done

if [ $EXIT_CODE -eq 0 ]; then
    echo "  ✅ All validation rules passed."
else
    exit 1
fi
