#!/bin/bash

# format-report.sh
# Generates a compliance report for all feature specifications.

SPECS_DIR="specs"
REPORT_FILE="compliance-report.md"
SCRIPT_DIR=".specify/scripts/bash"

# Ensure scripts are executable
chmod +x "$SCRIPT_DIR/validate-structure.sh"
chmod +x "$SCRIPT_DIR/check-sections.sh"

echo "# Specification Compliance Report" > "$REPORT_FILE"
echo "Generated on: $(date)" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"
echo "| Feature | Structure Check | Section Check | Status |" >> "$REPORT_FILE"
echo "|---------|-----------------|---------------|--------|" >> "$REPORT_FILE"

echo "Generating compliance report..."

for feature_dir in "$SPECS_DIR"/*; do
    if [ -d "$feature_dir" ]; then
        feature_name=$(basename "$feature_dir")
        
        # Skip if not a feature directory (e.g., tasks.md if it were a dir, or hidden dirs)
        if [[ "$feature_name" == .* ]]; then
            continue
        fi

        echo "Checking $feature_name..."

        # Run Structure Validation
        structure_output=$($SCRIPT_DIR/validate-structure.sh "$feature_dir" 2>&1)
        structure_status=$?
        
        if [ $structure_status -eq 0 ]; then
            structure_result="✅ Pass"
        else
            structure_result="❌ Fail"
        fi

        # Run Section Validation
        section_output=$($SCRIPT_DIR/check-sections.sh "$feature_dir" 2>&1)
        section_status=$?

        if [ $section_status -eq 0 ]; then
            section_result="✅ Pass"
        else
            section_result="❌ Fail"
        fi

        # Determine Overall Status
        if [ $structure_status -eq 0 ] && [ $section_status -eq 0 ]; then
            overall_status="🟢 Compliant"
        else
            overall_status="🔴 Non-Compliant"
        fi

        # Add to table
        echo "| $feature_name | $structure_result | $section_result | $overall_status |" >> "$REPORT_FILE"

        # Add detailed output if failed
        if [ $structure_status -ne 0 ] || [ $section_status -ne 0 ]; then
            echo "" >> "$REPORT_FILE"
            echo "### Details for $feature_name" >> "$REPORT_FILE"
            if [ $structure_status -ne 0 ]; then
                echo "#### Structure Validation Errors" >> "$REPORT_FILE"
                echo '```' >> "$REPORT_FILE"
                echo "$structure_output" >> "$REPORT_FILE"
                echo '```' >> "$REPORT_FILE"
            fi
            if [ $section_status -ne 0 ]; then
                echo "#### Section Validation Errors" >> "$REPORT_FILE"
                echo '```' >> "$REPORT_FILE"
                echo "$section_output" >> "$REPORT_FILE"
                echo '```' >> "$REPORT_FILE"
            fi
            echo "" >> "$REPORT_FILE"
        fi
    fi
done

echo ""
echo "Report generated: $REPORT_FILE"
cat "$REPORT_FILE"
