#!/bin/bash

# suggest-fixes.sh
# Analyzes validation results and suggests remediation actions.

FEATURE_DIR="$1"
SCRIPT_DIR=".specify/scripts/bash"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory>"
    exit 1
fi

CONTRACTS_DIR="$FEATURE_DIR/contracts"

echo "Analyzing $FEATURE_DIR for remediation suggestions..."

# 1. Missing Files
if [ ! -f "$CONTRACTS_DIR/api-contracts.md" ]; then
    echo "  💡 Suggestion: Missing api-contracts.md. Run 'generate-contracts.sh' to create it."
fi
if [ ! -f "$CONTRACTS_DIR/service-interfaces.md" ]; then
    echo "  💡 Suggestion: Missing service-interfaces.md. Run 'generate-contracts.sh' to create it."
fi

# 2. Structure Issues
if [ -f "$SCRIPT_DIR/validate-structure.sh" ]; then
    "$SCRIPT_DIR/validate-structure.sh" "$FEATURE_DIR" > /dev/null 2>&1
    if [ $? -ne 0 ]; then
        echo "  💡 Suggestion: Structure validation failed. Check 'validate-structure.sh' output and ensure all required sections (Overview, API Endpoints, etc.) are present."
    fi
fi

# 3. Metadata Issues
if [ -d "$CONTRACTS_DIR" ]; then
    grep -L "^\*\*Date\*\*:" "$CONTRACTS_DIR"/*.md 2>/dev/null | while read -r file; do
        echo "  💡 Suggestion: Missing Date header in $(basename "$file"). Add '**Date**: YYYY-MM-DD' at the top."
    done
    grep -L "^\*\*Phase\*\*:" "$CONTRACTS_DIR"/*.md 2>/dev/null | while read -r file; do
        echo "  💡 Suggestion: Missing Phase header in $(basename "$file"). Add '**Phase**: 1 - ...' at the top."
    done
    grep -L "^\*\*Status\*\*:" "$CONTRACTS_DIR"/*.md 2>/dev/null | while read -r file; do
        echo "  💡 Suggestion: Missing Status header in $(basename "$file"). Add '**Status**: Draft' at the top."
    done
fi

# 4. TODOs
if [ -d "$CONTRACTS_DIR" ]; then
    if grep -q "TODO" "$CONTRACTS_DIR"/*.md 2>/dev/null; then
        echo "  💡 Suggestion: Found 'TODO' items. Review and complete pending tasks."
    fi
fi

echo "Analysis complete."
