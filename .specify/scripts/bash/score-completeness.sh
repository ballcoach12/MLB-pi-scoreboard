#!/bin/bash

# score-completeness.sh
# Calculates a completeness score for a feature's contracts.

FEATURE_DIR="$1"
SCRIPT_DIR=".specify/scripts/bash"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory>"
    exit 1
fi

CONTRACTS_DIR="$FEATURE_DIR/contracts"
SCORE=0
MAX_SCORE=100

# 1. File Existence (40 pts)
if [ -f "$CONTRACTS_DIR/api-contracts.md" ]; then
    SCORE=$((SCORE + 20))
fi
if [ -f "$CONTRACTS_DIR/service-interfaces.md" ]; then
    SCORE=$((SCORE + 20))
fi

# 2. Structure Check (20 pts)
if [ -f "$SCRIPT_DIR/validate-structure.sh" ]; then
    "$SCRIPT_DIR/validate-structure.sh" "$FEATURE_DIR" > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        SCORE=$((SCORE + 20))
    fi
fi

# 3. Section Check (20 pts)
if [ -f "$SCRIPT_DIR/check-sections.sh" ]; then
    "$SCRIPT_DIR/check-sections.sh" "$FEATURE_DIR" > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        SCORE=$((SCORE + 20))
    fi
fi

# 4. Reference Check (10 pts)
if [ -f "$SCRIPT_DIR/validate-references.sh" ]; then
    "$SCRIPT_DIR/validate-references.sh" "$FEATURE_DIR" > /dev/null 2>&1
    if [ $? -eq 0 ]; then
        SCORE=$((SCORE + 10))
    fi
fi

# 5. TODO Check (10 pts)
TODO_COUNT=$(grep -r "TODO" "$CONTRACTS_DIR" 2>/dev/null | wc -l)
if [ $TODO_COUNT -eq 0 ]; then
    SCORE=$((SCORE + 10))
fi

echo "Completeness Score: $SCORE/$MAX_SCORE"
