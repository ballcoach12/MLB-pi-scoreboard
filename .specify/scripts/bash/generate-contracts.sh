#!/bin/bash

# Contract Generation Engine
# Generates missing contract documents using templates and feature analysis

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
TEMPLATES_DIR="$PROJECT_ROOT/.specify/templates/contracts"
FEATURES_FILE="$PROJECT_ROOT/.specify/discovered-features.json"
GAPS_FILE="$PROJECT_ROOT/.specify/contract-gaps.json"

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

# Check prerequisites
check_prerequisites() {
    local missing_files=()
    
    if [[ ! -f "$FEATURES_FILE" ]]; then
        missing_files+=("$FEATURES_FILE (run discover-features.sh)")
    fi
    
    if [[ ! -f "$GAPS_FILE" ]]; then
        missing_files+=("$GAPS_FILE (run analyze-gaps.sh)")
    fi
    
    if [[ ! -f "$TEMPLATES_DIR/api-contracts-template.md" ]]; then
        missing_files+=("api-contracts-template.md")
    fi
    
    if [[ ! -f "$TEMPLATES_DIR/service-interfaces-template.md" ]]; then
        missing_files+=("service-interfaces-template.md")
    fi
    
    if [[ ${#missing_files[@]} -gt 0 ]]; then
        print_status "$RED" "Error: Missing required files:"
        for file in "${missing_files[@]}"; do
            echo "  - $file"
        done
        exit 1
    fi
    
    if ! command -v jq >/dev/null 2>&1; then
        print_status "$RED" "Error: jq is required but not installed"
        exit 1
    fi
}

# Extract feature-specific information for template substitution
extract_feature_context() {
    local feature_id=$1
    local features_data=$2
    
    local feature_json=$(echo "$features_data" | jq --arg id "$feature_id" '.features[] | select(.feature_id == $id)')
    
    local feature_name=$(echo "$feature_json" | jq -r '.name')
    local feature_description=$(echo "$feature_json" | jq -r '.description')
    local feature_status=$(echo "$feature_json" | jq -r '.status')
    local has_implementation=$(echo "$feature_json" | jq -r '.implementation.has_implementation')
    local impl_paths=$(echo "$feature_json" | jq -r '.implementation.implementation_paths[]?' | head -3)
    
    # Generate service name from feature name
    local service_name=$(echo "$feature_name" | sed 's/-//g' | sed 's/\b\w/\U&/g')
    
    # Generate package name
    local package_name=$(echo "$feature_name" | sed 's/-/_/g')
    
    # Create context JSON
    jq -n \
        --arg feature_id "$feature_id" \
        --arg feature_name "$feature_name" \
        --arg feature_description "$feature_description" \
        --arg feature_status "$feature_status" \
        --arg service_name "$service_name" \
        --arg package_name "$package_name" \
        --argjson has_impl "$has_implementation" \
        --arg impl_paths "$impl_paths" \
        --arg date "$(date +%Y-%m-%d)" \
        --arg version "1.0.0" \
        '{
            FEATURE_ID: $feature_id,
            FEATURE_NAME: $feature_name,
            FEATURE_DESCRIPTION: $feature_description,
            FEATURE_STATUS: $feature_status,
            SERVICE_NAME: $service_name,
            PACKAGE_NAME: $package_name,
            HAS_IMPLEMENTATION: $has_impl,
            IMPLEMENTATION_PATHS: $impl_paths,
            DATE: $date,
            VERSION: $version
        }'
}

# Generate contract-specific content based on feature analysis
generate_contract_content() {
    local contract_type=$1
    local feature_context=$2
    local template_file=$3
    
    local feature_name=$(echo "$feature_context" | jq -r '.FEATURE_NAME')
    local service_name=$(echo "$feature_context" | jq -r '.SERVICE_NAME')
    local has_impl=$(echo "$feature_context" | jq -r '.HAS_IMPLEMENTATION')
    
    # Contract type specific enhancements
    case "$contract_type" in
        "api-contracts")
            # Add API-specific interfaces and examples
            local api_interfaces=""
            case "$feature_name" in
                "mlb-led-scoreboard")
                    api_interfaces="MLBStatsClient, GameDataClient, TeamInfoClient"
                    ;;
                "off-season-mode")
                    api_interfaces="ScheduleClient, TeamStandingsClient"
                    ;;
                "player-stats-mode") 
                    api_interfaces="PlayerStatsClient, GameStatsClient"
                    ;;
                "web-interface")
                    api_interfaces="WebSocketClient, RESTAPIClient"
                    ;;
                *)
                    api_interfaces="${service_name}Client"
                    ;;
            esac
            
            feature_context=$(echo "$feature_context" | jq --arg interfaces "$api_interfaces" '. + {API_INTERFACES: $interfaces}')
            ;;
            
        "service-interfaces")
            # Add service-specific interfaces
            local service_interfaces=""
            case "$feature_name" in
                "mlb-led-scoreboard")
                    service_interfaces="ScoreboardService, DisplayService, DataFetchService"
                    ;;
                "off-season-mode")
                    service_interfaces="OffSeasonService, StandingsService"
                    ;;
                "player-stats-mode")
                    service_interfaces="PlayerStatsService, StatisticsService"
                    ;;
                "web-interface")
                    service_interfaces="WebService, WebSocketService, APIService"
                    ;;
                *)
                    service_interfaces="${service_name}Service"
                    ;;
            esac
            
            feature_context=$(echo "$feature_context" | jq --arg interfaces "$service_interfaces" '. + {SERVICE_INTERFACES: $interfaces}')
            ;;
    esac
    
    # Apply template substitutions
    local content=$(cat "$template_file")
    
    # Replace all template variables
    while IFS= read -r key; do
        local value=$(echo "$feature_context" | jq -r --arg k "$key" '.[$k] // ""')
        content=$(echo "$content" | sed "s/{{$key}}/$value/g")
    done < <(echo "$feature_context" | jq -r 'keys[]')
    
    echo "$content"
}

# Validate generated contract
validate_generated_contract() {
    local contract_file=$1
    local contract_type=$2
    
    local validation_errors=()
    
    # Basic structure validation
    if [[ ! -s "$contract_file" ]]; then
        validation_errors+=("Contract file is empty")
        echo "false"
        return
    fi
    
    # Check for required sections based on contract type
    case "$contract_type" in
        "api-contracts")
            if ! grep -q "## External API Integration" "$contract_file"; then
                validation_errors+=("Missing External API Integration section")
            fi
            if ! grep -q "type.*Client.*interface" "$contract_file"; then
                validation_errors+=("Missing client interface definitions")
            fi
            ;;
        "service-interfaces")
            if ! grep -q "## Internal Service Interfaces" "$contract_file"; then
                validation_errors+=("Missing Internal Service Interfaces section")
            fi
            if ! grep -q "type.*Service.*interface" "$contract_file"; then
                validation_errors+=("Missing service interface definitions")
            fi
            if ! grep -q "context.Context" "$contract_file"; then
                validation_errors+=("Missing context.Context in interface methods")
            fi
            ;;
    esac
    
    # Check for Go interface syntax
    if ! grep -q "type.*interface" "$contract_file"; then
        validation_errors+=("No Go interface definitions found")
    fi
    
    # Check for error handling
    if ! grep -q "error" "$contract_file"; then
        validation_errors+=("No error handling patterns found")
    fi
    
    if [[ ${#validation_errors[@]} -gt 0 ]]; then
        print_status "$YELLOW" "Validation warnings for $contract_file:"
        for error in "${validation_errors[@]}"; do
            echo "  - $error"
        done
        echo "true"  # Still valid, but with warnings
    else
        echo "true"
    fi
}

# Generate a single contract document
generate_single_contract() {
    local gap_id=$1
    local gaps_data=$2
    local features_data=$3
    local force=${4:-false}
    
    local gap_info=$(echo "$gaps_data" | jq --arg id "$gap_id" '.contract_gaps[$id]')
    
    if [[ "$gap_info" == "null" ]]; then
        print_status "$RED" "Error: Gap ID not found: $gap_id"
        return 1
    fi
    
    local feature_id=$(echo "$gap_info" | jq -r '.feature_id')
    local feature_name=$(echo "$gap_info" | jq -r '.feature_name')
    local contract_type=$(echo "$gap_info" | jq -r '.contract_type')
    local target_file=$(echo "$gap_info" | jq -r '.target_file')
    local target_path="$PROJECT_ROOT/$target_file"
    
    print_status "$CYAN" "Generating: $feature_name -> $contract_type"
    
    # Check if file already exists
    if [[ -f "$target_path" ]] && [[ "$force" != "true" ]]; then
        print_status "$YELLOW" "Contract already exists: $target_path"
        print_status "$YELLOW" "Use --force to overwrite"
        return 0
    fi
    
    # Ensure target directory exists
    mkdir -p "$(dirname "$target_path")"
    
    # Extract feature context
    local feature_context=$(extract_feature_context "$feature_id" "$features_data")
    
    # Select appropriate template
    local template_file=""
    case "$contract_type" in
        "api-contracts")
            template_file="$TEMPLATES_DIR/api-contracts-template.md"
            ;;
        "service-interfaces")
            template_file="$TEMPLATES_DIR/service-interfaces-template.md"
            ;;
        *)
            print_status "$YELLOW" "Warning: No specific template for $contract_type, using service-interfaces template"
            template_file="$TEMPLATES_DIR/service-interfaces-template.md"
            ;;
    esac
    
    if [[ ! -f "$template_file" ]]; then
        print_status "$RED" "Error: Template not found: $template_file"
        return 1
    fi
    
    # Generate contract content
    local contract_content=$(generate_contract_content "$contract_type" "$feature_context" "$template_file")
    
    # Write contract file
    echo "$contract_content" > "$target_path"
    
    # Validate generated contract
    local is_valid=$(validate_generated_contract "$target_path" "$contract_type")
    
    if [[ "$is_valid" == "true" ]]; then
        print_status "$GREEN" "✓ Generated: $target_path"
        
        # Update gap status
        local updated_gaps=$(echo "$gaps_data" | jq --arg id "$gap_id" '.contract_gaps[$id].status = "generated"')
        echo "$updated_gaps" > "$GAPS_FILE"
        
        return 0
    else
        print_status "$RED" "✗ Generation failed validation: $target_path"
        return 1
    fi
}

# Generate contracts in priority order
generate_priority_contracts() {
    local max_count=${1:-5}
    local force=${2:-false}
    
    print_status "$BLUE" "Generating contracts in priority order (max: $max_count)..."
    
    check_prerequisites
    
    local features_data=$(cat "$FEATURES_FILE")
    local gaps_data=$(cat "$GAPS_FILE")
    
    local generated_count=0
    local success_count=0
    
    # Get priority-ordered gap IDs
    while IFS= read -r gap_id && [[ $generated_count -lt $max_count ]]; do
        if [[ -n "$gap_id" ]]; then
            if generate_single_contract "$gap_id" "$gaps_data" "$features_data" "$force"; then
                ((success_count++))
            fi
            ((generated_count++))
            
            # Update gaps data for next iteration
            gaps_data=$(cat "$GAPS_FILE")
        fi
    done < <(echo "$gaps_data" | jq -r '.generation_priority[]')
    
    print_status "$GREEN" "✓ Generation complete: $success_count/$generated_count contracts successfully generated"
}

# Generate contracts for specific feature
generate_feature_contracts() {
    local feature_pattern=$1
    local force=${2:-false}
    
    print_status "$BLUE" "Generating contracts for feature: $feature_pattern"
    
    check_prerequisites
    
    local features_data=$(cat "$FEATURES_FILE")
    local gaps_data=$(cat "$GAPS_FILE")
    
    local generated_count=0
    local success_count=0
    
    # Find matching gap IDs
    while IFS= read -r gap_id; do
        if [[ -n "$gap_id" ]]; then
            local gap_info=$(echo "$gaps_data" | jq --arg id "$gap_id" '.contract_gaps[$id]')
            local feature_name=$(echo "$gap_info" | jq -r '.feature_name')
            local feature_id=$(echo "$gap_info" | jq -r '.feature_id')
            
            # Check if feature matches pattern
            if [[ "$feature_name" == *"$feature_pattern"* ]] || [[ "$feature_id" == *"$feature_pattern"* ]]; then
                if generate_single_contract "$gap_id" "$gaps_data" "$features_data" "$force"; then
                    ((success_count++))
                fi
                ((generated_count++))
                
                # Update gaps data
                gaps_data=$(cat "$GAPS_FILE")
            fi
        fi
    done < <(echo "$gaps_data" | jq -r '.contract_gaps | keys[]')
    
    if [[ $generated_count -eq 0 ]]; then
        print_status "$YELLOW" "No contracts found for feature pattern: $feature_pattern"
    else
        print_status "$GREEN" "✓ Feature generation complete: $success_count/$generated_count contracts generated"
    fi
}

# Handle command line arguments
show_usage() {
    echo "Usage: $0 <command> [options]"
    echo ""
    echo "Commands:"
    echo "  priority [count] [--force]     Generate top priority contracts (default: 5)"
    echo "  feature <name> [--force]       Generate contracts for specific feature"
    echo "  single <gap-id> [--force]      Generate single contract by gap ID"
    echo "  list                           List available gap IDs"
    echo ""
    echo "Examples:"
    echo "  $0 priority 10                 # Generate top 10 priority contracts"
    echo "  $0 feature off-season          # Generate all contracts for off-season-mode"
    echo "  $0 single 003-off-season-mode:api-contracts"
    echo "  $0 list                        # Show all available gap IDs"
    exit 1
}

case "${1:-}" in
    "priority")
        max_count=${2:-5}
        force="false"
        if [[ "${3:-}" == "--force" ]] || [[ "${2:-}" == "--force" ]]; then
            force="true"
            [[ "${2:-}" == "--force" ]] && max_count=5
        fi
        generate_priority_contracts "$max_count" "$force"
        ;;
    "feature")
        if [[ -z "${2:-}" ]]; then
            print_status "$RED" "Error: Feature name required"
            show_usage
        fi
        feature_pattern="$2"
        force="false"
        [[ "${3:-}" == "--force" ]] && force="true"
        generate_feature_contracts "$feature_pattern" "$force"
        ;;
    "single")
        if [[ -z "${2:-}" ]]; then
            print_status "$RED" "Error: Gap ID required"
            show_usage
        fi
        gap_id="$2"
        force="false"
        [[ "${3:-}" == "--force" ]] && force="true"
        
        check_prerequisites
        features_data=$(cat "$FEATURES_FILE")
        gaps_data=$(cat "$GAPS_FILE")
        generate_single_contract "$gap_id" "$gaps_data" "$features_data" "$force"
        ;;
    "list")
        check_prerequisites
        gaps_data=$(cat "$GAPS_FILE")
        echo "Available contract gaps:"
        echo "$gaps_data" | jq -r '.contract_gaps | to_entries[] | "- \(.key): \(.value.feature_name) -> \(.value.contract_type) (\(.value.priority_level) priority)"'
        ;;
    *)
        show_usage
        ;;
esac