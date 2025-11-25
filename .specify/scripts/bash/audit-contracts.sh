#!/bin/bash
# audit-contracts.sh
# Generates a detailed audit report for all contracts.

REPORT_FILE="contract-audit-report.md"
SCRIPT_DIR=".specify/scripts/bash"

# Ensure validate-contracts is executable
chmod +x "$SCRIPT_DIR/validate-contracts.sh"

echo "# Contract Audit Report" > "$REPORT_FILE"
echo "Generated on: $(date)" >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

echo "## Executive Summary" >> "$REPORT_FILE"
echo "This report contains the results of the comprehensive contract validation suite, including structure, section consistency, cross-references, and Go syntax validation." >> "$REPORT_FILE"
echo "" >> "$REPORT_FILE"

echo "## Validation Details" >> "$REPORT_FILE"
echo '```text' >> "$REPORT_FILE"
"$SCRIPT_DIR/validate-contracts.sh" >> "$REPORT_FILE" 2>&1
EXIT_CODE=$?
echo '```' >> "$REPORT_FILE"

echo "" >> "$REPORT_FILE"
if [ $EXIT_CODE -eq 0 ]; then
    echo "## Final Status: ✅ PASSED" >> "$REPORT_FILE"
    echo "All contracts meet the required specifications." >> "$REPORT_FILE"
else
    echo "## Final Status: ❌ FAILED" >> "$REPORT_FILE"
    echo "Some contracts require attention. See details above." >> "$REPORT_FILE"
fi

echo "Audit report generated: $REPORT_FILE"
cat "$REPORT_FILE"
