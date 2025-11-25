#!/bin/bash

# validation-report.sh
# Generates a JSON validation report for all features.

SPECS_DIR="specs"
SCRIPT_DIR=".specify/scripts/bash"
REPORT_FILE="validation-report.json"

echo "{" > "$REPORT_FILE"
echo "  \"generated_at\": \"$(date -u +"%Y-%m-%dT%H:%M:%SZ")\"," >> "$REPORT_FILE"
echo "  \"features\": [" >> "$REPORT_FILE"

FIRST=true

for feature_dir in "$SPECS_DIR"/*; do
    if [ -d "$feature_dir" ]; then
        feature_name=$(basename "$feature_dir")
        if [[ "$feature_name" == .* ]]; then continue; fi

        if [ "$FIRST" = true ]; then
            FIRST=false
        else
            echo "    ," >> "$REPORT_FILE"
        fi

        echo "    {" >> "$REPORT_FILE"
        echo "      \"name\": \"$feature_name\"," >> "$REPORT_FILE"
        
        # Get score
        score_output=$($SCRIPT_DIR/score-completeness.sh "$feature_dir")
        score=$(echo "$score_output" | grep -o '[0-9]*' | head -1)
        echo "      \"score\": $score," >> "$REPORT_FILE"

        # Get validation status
        $SCRIPT_DIR/validate-structure.sh "$feature_dir" > /dev/null 2>&1
        if [ $? -eq 0 ]; then
            valid="true"
        else
            valid="false"
        fi
        echo "      \"is_valid\": $valid" >> "$REPORT_FILE"
        echo "    }" >> "$REPORT_FILE"
    fi
done

echo "  ]" >> "$REPORT_FILE"
echo "}" >> "$REPORT_FILE"

echo "JSON Report generated: $REPORT_FILE"
