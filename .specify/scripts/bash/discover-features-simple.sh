#!/bin/bash

# Simple Feature Discovery Script
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
SPECS_DIR="$PROJECT_ROOT/specs"
OUTPUT_FILE="${1:-$PROJECT_ROOT/.specify/discovered-features.json}"

echo "Starting simple feature discovery..."

# Simple JSON builder
output='{
  "discovery_timestamp": "'$(date -Iseconds)'",
  "total_features": 0,
  "features": []
}'

feature_count=0
features_json="[]"

for feature_dir in "$SPECS_DIR"/???-*; do
    if [[ -d "$feature_dir" && "$(basename "$feature_dir")" != "007-phase-1-contracts" ]]; then
        feature_id=$(basename "$feature_dir")
        echo "Processing: $feature_id"
        
        # Simple feature name
        feature_name=$(echo "$feature_id" | sed 's/^[0-9]*-//')
        
        # Check contracts
        contracts_dir="$feature_dir/contracts"
        found_contracts=0
        missing_contracts=6
        
        if [[ -d "$contracts_dir" ]]; then
            found_contracts=$(find "$contracts_dir" -name "*.md" | wc -l)
            missing_contracts=$((6 - found_contracts))
        fi
        
        completeness=$((found_contracts * 100 / 6))
        
        # Simple feature JSON
        feature_json=$(jq -n \
            --arg id "$feature_id" \
            --arg name "$feature_name" \
            --arg dir "$feature_dir" \
            --argjson found "$found_contracts" \
            --argjson completeness "$completeness" \
            '{
                feature_id: $id,
                name: $name,
                directory_path: $dir,
                contracts: {
                    total_contract_types: 6,
                    contracts_found: [],
                    contracts_missing: [],
                    completeness_percent: $completeness
                },
                implementation: {
                    has_implementation: false,
                    demo_available: false
                }
            }')
        
        features_json=$(echo "$features_json" | jq --argjson feature "$feature_json" '. + [$feature]')
        ((feature_count++))
    fi
done

# Create final output
final_json=$(jq -n \
    --arg timestamp "$(date -Iseconds)" \
    --argjson total "$feature_count" \
    --argjson features "$features_json" \
    '{
        discovery_timestamp: $timestamp,
        total_features: $total,
        features: $features
    }')

echo "$final_json" > "$OUTPUT_FILE"
echo "✓ Discovered $feature_count features"
echo "Results saved to: $OUTPUT_FILE"