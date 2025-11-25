#!/bin/bash

# validate-contracts.sh
# Comprehensive validation engine for contract documentation.
# Orchestrates various validation checks and aggregates results.

SPECS_DIR="specs"
SCRIPT_DIR=".specify/scripts/bash"
EXIT_CODE=0

# Ensure scripts are executable
chmod +x "$SCRIPT_DIR/validate-structure.sh"
chmod +x "$SCRIPT_DIR/check-sections.sh"
# chmod +x "$SCRIPT_DIR/validate-references.sh" # T031
# chmod +x "$SCRIPT_DIR/validate-go-interfaces.sh" # T032

echo "Starting Comprehensive Contract Validation..."
echo "============================================"

for feature_dir in "$SPECS_DIR"/*; do
    if [ -d "$feature_dir" ]; then
        feature_name=$(basename "$feature_dir")
        
        # Skip hidden dirs
        if [[ "$feature_name" == .* ]]; then
            continue
        fi

        echo "Validating $feature_name..."
        feature_errors=0

        # 1. Structure Validation
        echo "  [Structure Check]"
        if [ -f "$SCRIPT_DIR/validate-structure.sh" ]; then
            output=$($SCRIPT_DIR/validate-structure.sh "$feature_dir" 2>&1)
            if [ $? -ne 0 ]; then
                echo "  ❌ Failed"
                echo "$output" | sed 's/^/    /'
                feature_errors=$((feature_errors + 1))
            else
                echo "  ✅ Passed"
            fi
        else
            echo "  ⚠️ Skipped (Script missing)"
        fi

        # 2. Section Consistency
        echo "  [Section Check]"
        if [ -f "$SCRIPT_DIR/check-sections.sh" ]; then
            output=$($SCRIPT_DIR/check-sections.sh "$feature_dir" 2>&1)
            if [ $? -ne 0 ]; then
                echo "  ❌ Failed"
                echo "$output" | sed 's/^/    /'
                feature_errors=$((feature_errors + 1))
            else
                echo "  ✅ Passed"
            fi
        else
            echo "  ⚠️ Skipped (Script missing)"
        fi

        # 3. Cross-Reference Validation (T031)
        echo "  [Reference Check]"
        if [ -f "$SCRIPT_DIR/validate-references.sh" ]; then
            output=$($SCRIPT_DIR/validate-references.sh "$feature_dir" 2>&1)
            if [ $? -ne 0 ]; then
                echo "  ❌ Failed"
                echo "$output" | sed 's/^/    /'
                feature_errors=$((feature_errors + 1))
            else
                echo "  ✅ Passed"
            fi
        else
            echo "  ⚠️ Skipped (T031 not implemented)"
        fi

        # 4. Go Interface Syntax Validation (T032)
        echo "  [Go Syntax Check]"
        if [ -f "$SCRIPT_DIR/validate-go-interfaces.sh" ]; then
            output=$($SCRIPT_DIR/validate-go-interfaces.sh "$feature_dir" 2>&1)
            if [ $? -ne 0 ]; then
                echo "  ❌ Failed"
                echo "$output" | sed 's/^/    /'
                feature_errors=$((feature_errors + 1))
            else
                echo "  ✅ Passed"
            fi
        else
            echo "  ⚠️ Skipped (T032 not implemented)"
        fi

        if [ $feature_errors -gt 0 ]; then
            EXIT_CODE=1
            echo "  🔴 Feature has $feature_errors validation errors."
        else
            echo "  �� Feature passed all checks."
        fi
        echo "--------------------------------------------"
    fi
done

if [ $EXIT_CODE -eq 0 ]; then
    echo "All features passed validation!"
else
    echo "Some features failed validation."
fi

exit $EXIT_CODE
