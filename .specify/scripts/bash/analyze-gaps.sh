#!/bin/bash

# Contract Gap Analysis Service
# Analyzes missing contracts and prioritizes generation tasks

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
FEATURES_FILE="${1:-$PROJECT_ROOT/.specify/discovered-features.json}"
OUTPUT_FILE="${2:-$PROJECT_ROOT/.specify/contract-gaps.json}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

print_status() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}" >&2
}

# Ensure features have been discovered
check_prerequisites() {
    if [[ ! -f "$FEATURES_FILE" ]]; then
        print_status "$RED" "Error: Features file not found: $FEATURES_FILE"
        print_status "$YELLOW" "Run discover-features.sh first"
        exit 1
    fi
    
    if ! command -v jq >/dev/null 2>&1; then
        print_status "$RED" "Error: jq is required but not installed"
        exit 1
    fi
}

# Determine contract priority based on feature characteristics
calculate_contract_priority() {
    local feature_json=$1
    local contract_type=$2
    
    local feature_status=$(echo "$feature_json" | jq -r '.status // "planned"')
    local has_implementation=$(echo "$feature_json" | jq -r '.implementation.has_implementation // false')
    local demo_available=$(echo "$feature_json" | jq -r '.implementation.demo_available // false')
    local feature_name=$(echo "$feature_json" | jq -r '.name // "unknown"')
    
    local priority_score=50  # Base priority
    
    # Priority boosts
    case "$feature_status" in
        "complete"|"in_progress")
            ((priority_score += 30))
            ;;
        "planned")
            ((priority_score += 10))
            ;;
    esac
    
    if [[ "$has_implementation" == "true" ]]; then
        ((priority_score += 25))
    fi
    
    if [[ "$demo_available" == "true" ]]; then
        ((priority_score += 15))
    fi
    
    # Contract type specific priorities
    case "$contract_type" in
        "api-contracts")
            ((priority_score += 20))  # High priority - external integration
            ;;
        "service-interfaces")
            ((priority_score += 25))  # Highest priority - core architecture
            ;;
        "protocol-spec")
            ((priority_score += 15))
            ;;
        "websocket-protocol")
            ((priority_score += 10))
            ;;
        "frame-encoding")
            ((priority_score += 5))
            ;;
        "renderer-api")
            ((priority_score += 10))
            ;;
    esac
    
    # Feature-specific priorities
    case "$feature_name" in
        "mlb-led-scoreboard")
            ((priority_score += 20))  # Core feature
            ;;
        "web-interface")
            ((priority_score += 15))  # User-facing
            ;;
        "demo-mode")
            ((priority_score += 10))  # Development aid
            ;;
    esac
    
    # Cap at 100
    if [[ $priority_score -gt 100 ]]; then
        priority_score=100
    fi
    
    echo $priority_score
}

# Estimate effort required for contract generation
estimate_effort() {
    local feature_json=$1
    local contract_type=$2
    
    local has_implementation=$(echo "$feature_json" | jq -r '.implementation.has_implementation // false')
    local impl_paths_count=$(echo "$feature_json" | jq -r '.implementation.implementation_paths | length')
    
    local effort_hours=2  # Base effort
    
    # Effort adjustments based on contract type
    case "$contract_type" in
        "api-contracts")
            effort_hours=4
            ;;
        "service-interfaces")
            effort_hours=6
            ;;
        "protocol-spec")
            effort_hours=5
            ;;
        "websocket-protocol")
            effort_hours=4
            ;;
        "frame-encoding")
            effort_hours=3
            ;;
        "renderer-api")
            effort_hours=3
            ;;
    esac
    
    # Reduce effort if implementation exists (can extract interfaces)
    if [[ "$has_implementation" == "true" ]] && [[ $impl_paths_count -gt 0 ]]; then
        effort_hours=$((effort_hours * 70 / 100))  # 30% reduction
    fi
    
    echo $effort_hours
}

# Determine contract generation complexity
assess_complexity() {
    local feature_json=$1
    local contract_type=$2
    
    local has_implementation=$(echo "$feature_json" | jq -r '.implementation.has_implementation // false')
    local demo_available=$(echo "$feature_json" | jq -r '.implementation.demo_available // false')
    local existing_contracts_count=$(echo "$feature_json" | jq -r '.contracts.contracts_found | length')
    
    local complexity="medium"
    local complexity_score=50
    
    # Lower complexity if we have reference materials
    if [[ "$has_implementation" == "true" ]]; then
        ((complexity_score -= 20))
    fi
    
    if [[ "$demo_available" == "true" ]]; then
        ((complexity_score -= 10))
    fi
    
    if [[ $existing_contracts_count -gt 0 ]]; then
        ((complexity_score -= 15))
    fi
    
    # Contract type complexity
    case "$contract_type" in
        "service-interfaces")
            ((complexity_score += 15))  # Most complex
            ;;
        "protocol-spec")
            ((complexity_score += 10))
            ;;
        "api-contracts")
            ((complexity_score += 5))
            ;;
    esac
    
    # Determine complexity level
    if [[ $complexity_score -lt 30 ]]; then
        complexity="low"
    elif [[ $complexity_score -gt 70 ]]; then
        complexity="high"
    fi
    
    echo "$complexity"
}

# Generate dependencies for contract creation
identify_dependencies() {
    local feature_json=$1
    local contract_type=$2
    local all_features=$3
    
    local dependencies=()
    local feature_name=$(echo "$feature_json" | jq -r '.name')
    
    # Contract type dependencies
    case "$contract_type" in
        "service-interfaces")
            # Service interfaces often depend on API contracts
            dependencies+=("api-contracts")
            ;;
        "protocol-spec")
            # Protocol specs may need service interfaces
            dependencies+=("service-interfaces")
            ;;
        "websocket-protocol")
            # WebSocket protocols need base protocol specs
            dependencies+=("protocol-spec")
            ;;
        "frame-encoding")
            # Frame encoding needs protocol definitions
            dependencies+=("protocol-spec")
            ;;
        "renderer-api")
            # Renderer API may need frame encoding
            dependencies+=("frame-encoding")
            ;;
    esac
    
    # Feature-specific dependencies
    case "$feature_name" in
        "demo-mode"|"off-season-mode"|"player-stats-mode")
            # These depend on core MLB scoreboard contracts
            local mlb_feature=$(echo "$all_features" | jq -r '.features[] | select(.name == "mlb-led-scoreboard") | .feature_id')
            if [[ -n "$mlb_feature" ]]; then
                dependencies+=("$mlb_feature:api-contracts")
                dependencies+=("$mlb_feature:service-interfaces")
            fi
            ;;
        "web-interface")
            # Web interface depends on all core features
            local core_features=$(echo "$all_features" | jq -r '.features[] | select(.name != "web-interface" and .name != "ebitengine-wasm-renderer") | .feature_id')
            while IFS= read -r core_feature; do
                if [[ -n "$core_feature" ]]; then
                    dependencies+=("$core_feature:service-interfaces")
                fi
            done <<< "$core_features"
            ;;
        "ebitengine-wasm-renderer")
            # Renderer depends on web interface
            dependencies+=("005-web-interface:websocket-protocol")
            ;;
    esac
    
    printf '%s\n' "${dependencies[@]}" | jq -R . | jq -s .
}

# Generate recommended generation order
calculate_generation_order() {
    local gaps_json=$1
    
    # Sort by priority (descending), then by effort (ascending)
    echo "$gaps_json" | jq -r '
        .contract_gaps 
        | sort_by(-.priority_score, .effort_hours) 
        | to_entries 
        | map(.key)
        | .[]
    '
}

# Analyze contract gaps for all features
analyze_gaps() {
    print_status "$BLUE" "Analyzing contract gaps..."
    
    check_prerequisites
    
    local features_data=$(cat "$FEATURES_FILE")
    local total_features=$(echo "$features_data" | jq '.total_features')
    local analysis_timestamp=$(date -Iseconds)
    
    local gaps_json='{
        "analysis_timestamp": "",
        "total_features_analyzed": 0,
        "total_gaps_found": 0,
        "contract_gaps": {},
        "generation_priority": [],
        "summary": {
            "high_priority": 0,
            "medium_priority": 0,
            "low_priority": 0,
            "total_effort_hours": 0,
            "features_needing_contracts": []
        }
    }'
    
    local total_gaps=0
    local high_priority_count=0
    local medium_priority_count=0
    local low_priority_count=0
    local total_effort=0
    local features_needing_contracts=()
    
    # Analyze each feature
    while IFS= read -r feature_json; do
        local feature_id=$(echo "$feature_json" | jq -r '.feature_id')
        local feature_name=$(echo "$feature_json" | jq -r '.name')
        local missing_contracts=$(echo "$feature_json" | jq -r '.contracts.contracts_missing[]')
        
        if [[ -n "$missing_contracts" ]]; then
            features_needing_contracts+=("$feature_name")
            
            print_status "$CYAN" "Analyzing gaps for: $feature_name"
            
            while IFS= read -r contract_type; do
                if [[ -n "$contract_type" ]]; then
                    local priority_score=$(calculate_contract_priority "$feature_json" "$contract_type")
                    local effort_hours=$(estimate_effort "$feature_json" "$contract_type")
                    local complexity=$(assess_complexity "$feature_json" "$contract_type")
                    local dependencies=$(identify_dependencies "$feature_json" "$contract_type" "$features_data")
                    
                    # Categorize priority
                    if [[ $priority_score -ge 80 ]]; then
                        ((high_priority_count++))
                        priority_level="high"
                    elif [[ $priority_score -ge 60 ]]; then
                        ((medium_priority_count++))
                        priority_level="medium"
                    else
                        ((low_priority_count++))
                        priority_level="low"
                    fi
                    
                    ((total_effort += effort_hours))
                    ((total_gaps++))
                    
                    # Create gap entry
                    local gap_id="${feature_id}:${contract_type}"
                    local gap_entry=$(jq -n \
                        --arg gap_id "$gap_id" \
                        --arg feature_id "$feature_id" \
                        --arg feature_name "$feature_name" \
                        --arg contract_type "$contract_type" \
                        --argjson priority_score "$priority_score" \
                        --arg priority_level "$priority_level" \
                        --argjson effort_hours "$effort_hours" \
                        --arg complexity "$complexity" \
                        --argjson dependencies "$dependencies" \
                        --arg target_file "specs/$feature_id/contracts/$contract_type.md" \
                        '{
                            gap_id: $gap_id,
                            feature_id: $feature_id,
                            feature_name: $feature_name,
                            contract_type: $contract_type,
                            priority_score: $priority_score,
                            priority_level: $priority_level,
                            effort_hours: $effort_hours,
                            complexity: $complexity,
                            dependencies: $dependencies,
                            target_file: $target_file,
                            status: "pending"
                        }')
                    
                    gaps_json=$(echo "$gaps_json" | jq --arg key "$gap_id" --argjson entry "$gap_entry" '.contract_gaps[$key] = $entry')
                fi
            done <<< "$missing_contracts"
        fi
    done < <(echo "$features_data" | jq -c '.features[]')
    
    # Generate priority order
    local generation_priority=()
    while IFS= read -r gap_id; do
        if [[ -n "$gap_id" ]]; then
            generation_priority+=("$gap_id")
        fi
    done < <(calculate_generation_order "$gaps_json")
    
    # Update final results
    gaps_json=$(echo "$gaps_json" | jq \
        --arg timestamp "$analysis_timestamp" \
        --argjson total_features "$total_features" \
        --argjson total_gaps "$total_gaps" \
        --argjson high_priority "$high_priority_count" \
        --argjson medium_priority "$medium_priority_count" \
        --argjson low_priority "$low_priority_count" \
        --argjson total_effort "$total_effort" \
        --argjson features_list "$(printf '%s\n' "${features_needing_contracts[@]}" | jq -R . | jq -s .)" \
        --argjson priority_order "$(printf '%s\n' "${generation_priority[@]}" | jq -R . | jq -s .)" \
        '.analysis_timestamp = $timestamp 
        | .total_features_analyzed = $total_features
        | .total_gaps_found = $total_gaps
        | .generation_priority = $priority_order
        | .summary.high_priority = $high_priority
        | .summary.medium_priority = $medium_priority
        | .summary.low_priority = $low_priority
        | .summary.total_effort_hours = $total_effort
        | .summary.features_needing_contracts = $features_list')
    
    # Save results
    echo "$gaps_json" > "$OUTPUT_FILE"
    
    print_status "$GREEN" "✓ Gap analysis complete"
    print_status "$BLUE" "Found $total_gaps contract gaps across $total_features features"
    print_status "$BLUE" "Estimated total effort: $total_effort hours"
    print_status "$BLUE" "Results saved to: $OUTPUT_FILE"
    
    # Print summary
    echo ""
    echo "=== Contract Gap Analysis Summary ==="
    echo "High Priority Gaps: $high_priority_count"
    echo "Medium Priority Gaps: $medium_priority_count" 
    echo "Low Priority Gaps: $low_priority_count"
    echo ""
    echo "=== Next Generation Targets ==="
    echo "$gaps_json" | jq -r '.generation_priority[:5][] as $gap_id | .contract_gaps[$gap_id] | "- \(.feature_name): \(.contract_type) (\(.priority_level) priority, \(.effort_hours)h)"'
}

# Handle command line arguments
case "${1:-analyze}" in
    "analyze"|"")
        if [[ -n "${2:-}" ]]; then
            FEATURES_FILE="$2"
        fi
        if [[ -n "${3:-}" ]]; then
            OUTPUT_FILE="$3"
        fi
        analyze_gaps
        ;;
    *)
        echo "Usage: $0 [analyze] [features-file] [output-file]"
        echo ""
        echo "Examples:"
        echo "  $0                                    # Use default files"
        echo "  $0 analyze features.json gaps.json   # Specify custom files"
        exit 1
        ;;
esac