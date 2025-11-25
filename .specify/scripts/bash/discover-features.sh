#!/bin/bash

# Feature Discovery Service
# Discovers all features and their contract status in the MLB Scoreboard project

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
SPECS_DIR="$PROJECT_ROOT/specs"
OUTPUT_FILE="${1:-$PROJECT_ROOT/.specify/discovered-features.json}"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

print_status() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}" >&2
}

# Check prerequisites
check_prerequisites() {
    if ! command -v jq >/dev/null 2>&1; then
        print_status "$RED" "Error: jq is required but not installed"
        exit 1
    fi
    
    if [[ ! -d "$SPECS_DIR" ]]; then
        print_status "$RED" "Error: Specs directory not found: $SPECS_DIR"
        exit 1
    fi
}

# Extract feature metadata from directory and spec.md
extract_feature_info() {
    local feature_dir=$1
    local feature_id=$(basename "$feature_dir")
    local spec_file="$feature_dir/spec.md"
    
    # Extract feature name from directory ID
    local feature_name=$(echo "$feature_id" | sed 's/^[0-9]*-//' | sed 's/-/ /g' | sed 's/\b\w/\u&/g')
    
    # Extract description from spec.md if it exists
    local feature_description=""
    if [[ -f "$spec_file" ]]; then
        # Get first paragraph after the main title
        feature_description=$(awk '/^# /{flag=1; next} flag && /^$/{next} flag && /^#/{exit} flag{print}' "$spec_file" | head -3 | tr '\n' ' ' | sed 's/  */ /g' | xargs)
    fi
    
    # Default description if none found
    if [[ -z "$feature_description" ]]; then
        feature_description="Feature specification for $feature_name"
    fi
    
    # Determine status based on existing files
    local feature_status="planned"
    if [[ -f "$spec_file" ]]; then
        if grep -q "✅\|COMPLETE\|DONE" "$spec_file" 2>/dev/null; then
            feature_status="complete"
        elif grep -q "🚧\|WIP\|IN PROGRESS" "$spec_file" 2>/dev/null; then
            feature_status="in_progress"
        else
            feature_status="specified"
        fi
    fi
    
    echo "$feature_id|$feature_name|$feature_description|$feature_status"
}

# Analyze contracts in a feature directory
analyze_feature_contracts() {
    local feature_dir=$1
    local contracts_dir="$feature_dir/contracts"
    
    # Define standard contract types we look for
    local -a contract_types=("api-contracts" "service-interfaces" "protocol-spec" "websocket-protocol" "frame-encoding" "renderer-api")
    local -a found_contracts=()
    local -a missing_contracts=()
    
    # Check if contracts directory exists
    if [[ ! -d "$contracts_dir" ]]; then
        # All contracts are missing
        missing_contracts=("${contract_types[@]}")
    else
        # Check each contract type
        for contract_type in "${contract_types[@]}"; do
            if [[ -f "$contracts_dir/${contract_type}.md" ]]; then
                found_contracts+=("$contract_type")
            else
                missing_contracts+=("$contract_type")
            fi
        done
    fi
    
    # Calculate completeness
    local total_types=${#contract_types[@]}
    local found_count=${#found_contracts[@]}
    local completeness=0
    if [[ $total_types -gt 0 ]]; then
        completeness=$(( (found_count * 100) / total_types ))
    fi
    
    # Output: found_count|total_types|completeness|found_list|missing_list
    local found_list=$(IFS=','; echo "${found_contracts[*]}")
    local missing_list=$(IFS=','; echo "${missing_contracts[*]}")
    
    echo "$found_count|$total_types|$completeness|$found_list|$missing_list"
}

# Check for implementation files
check_implementation() {
    local feature_id=$1
    local feature_name=$(echo "$feature_id" | sed 's/^[0-9]*-//')
    
    local has_implementation=false
    local demo_available=false
    
    # Check for command directory
    if [[ -d "$PROJECT_ROOT/cmd/$feature_name" ]] || [[ -d "$PROJECT_ROOT/cmd/$(echo "$feature_name" | tr '-' '_')" ]]; then
        has_implementation=true
    fi
    
    # Check for demo directory
    if [[ -d "$PROJECT_ROOT/cmd/${feature_name}-demo" ]] || [[ -d "$PROJECT_ROOT/cmd/$(echo "$feature_name" | tr '-' '_')_demo" ]]; then
        demo_available=true
    fi
    
    # Check internal directory for related files
    if [[ -d "$PROJECT_ROOT/internal" ]]; then
        if find "$PROJECT_ROOT/internal" -name "*.go" -exec grep -l "$feature_name\|$(echo "$feature_name" | tr '-' '_')" {} \; 2>/dev/null | head -1 | read -r; then
            has_implementation=true
        fi
    fi
    
    echo "$has_implementation|$demo_available"
}

# Create JSON structure for a feature
create_feature_json() {
    local feature_info=$1
    local contract_info=$2 
    local impl_info=$3
    local feature_dir=$4
    
    # Parse the pipe-separated values
    IFS='|' read -r feature_id feature_name feature_description feature_status <<< "$feature_info"
    IFS='|' read -r found_count total_types completeness found_list missing_list <<< "$contract_info"
    IFS='|' read -r has_implementation demo_available <<< "$impl_info"
    
    # Convert comma-separated lists to JSON arrays
    local found_json="[]"
    local missing_json="[]"
    
    if [[ -n "$found_list" && "$found_list" != "" ]]; then
        found_json=$(echo "$found_list" | tr ',' '\n' | jq -R . | jq -s .)
    fi
    
    if [[ -n "$missing_list" && "$missing_list" != "" ]]; then
        missing_json=$(echo "$missing_list" | tr ',' '\n' | jq -R . | jq -s .)
    fi
    
    # Create the JSON object
    jq -n \
        --arg feature_id "$feature_id" \
        --arg name "$feature_name" \
        --arg description "$feature_description" \
        --arg status "$feature_status" \
        --arg directory_path "$feature_dir" \
        --argjson found_count "$found_count" \
        --argjson total_types "$total_types" \
        --argjson completeness "$completeness" \
        --argjson found_contracts "$found_json" \
        --argjson missing_contracts "$missing_json" \
        --argjson has_impl "$has_implementation" \
        --argjson demo "$demo_available" \
        '{
            feature_id: $feature_id,
            name: $name,
            description: $description,
            status: $status,
            directory_path: $directory_path,
            contracts: {
                total_contract_types: $total_types,
                contracts_found: $found_contracts,
                contracts_missing: $missing_contracts,
                completeness_percent: $completeness
            },
            implementation: {
                has_implementation: $has_impl,
                demo_available: $demo
            }
        }'
}

# Main discovery function
discover_features() {
    print_status "$BLUE" "Discovering MLB Scoreboard features..."
    
    check_prerequisites
    
    local feature_count=0
    local features_array="[]"
    
    # Process each feature directory
    for feature_dir in "$SPECS_DIR"/???-*; do
        if [[ -d "$feature_dir" ]]; then
            local feature_id=$(basename "$feature_dir")
            
            # Skip the current feature (007-phase-1-contracts) as it's meta
            if [[ "$feature_id" == "007-phase-1-contracts" ]]; then
                continue
            fi
            
            print_status "$BLUE" "Analyzing feature: $feature_id"
            
            # Extract feature information
            local feature_info=$(extract_feature_info "$feature_dir")
            local contract_info=$(analyze_feature_contracts "$feature_dir")
            local impl_info=$(check_implementation "$feature_id")
            
            # Create JSON for this feature
            local feature_json=$(create_feature_json "$feature_info" "$contract_info" "$impl_info" "$feature_dir")
            
            # Add to features array
            features_array=$(echo "$features_array" | jq --argjson feature "$feature_json" '. + [$feature]')
            ((feature_count++))
        fi
    done
    
    # Create final output
    local output_json=$(jq -n \
        --arg timestamp "$(date -Iseconds)" \
        --argjson total "$feature_count" \
        --argjson features "$features_array" \
        '{
            discovery_timestamp: $timestamp,
            total_features: $total,
            features: $features
        }')
    
    # Write output file
    echo "$output_json" > "$OUTPUT_FILE"
    
    print_status "$GREEN" "✓ Discovered $feature_count features"
    print_status "$BLUE" "Results saved to: $OUTPUT_FILE"
    
    # Print summary
    echo ""
    echo "=== Feature Discovery Summary ==="
    echo "$output_json" | jq -r '.features[] | "- \(.feature_id): \(.contracts.completeness_percent)% complete (\(.contracts.contracts_found | length)/\(.contracts.total_contract_types) contracts)"'
    
    return 0
}

# Handle command line arguments
case "${1:-discover}" in
    "discover"|"")
        discover_features
        ;;
    *)
        OUTPUT_FILE="$1"
        discover_features
        ;;
esac