#!/bin/bash

# Contract Validation Framework Base
# Provides foundation for validating contract documents against project standards

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
VALIDATION_SCHEMA="$PROJECT_ROOT/.specify/templates/contracts/validation-schema.json"
VALIDATION_RULES_DIR="$PROJECT_ROOT/.specify/templates/validation"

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
    if ! command -v jq >/dev/null 2>&1; then
        print_status "$RED" "Error: jq is required but not installed"
        exit 1
    fi
    
    if [[ ! -f "$VALIDATION_SCHEMA" ]]; then
        print_status "$RED" "Error: Validation schema not found: $VALIDATION_SCHEMA"
        exit 1
    fi
}

# Extract contract metadata from markdown file
extract_contract_metadata() {
    local contract_file=$1
    
    local feature_name=""
    local contract_type=""
    local version=""
    local date=""
    local phase=""
    local status=""
    
    # Extract from header metadata
    if [[ -f "$contract_file" ]]; then
        # Feature name from title or directory
        feature_name=$(grep "^# " "$contract_file" 2>/dev/null | head -1 | sed 's/^# [^:]*: *//' | head -1)
        if [[ -z "$feature_name" ]]; then
            local dir_name=$(dirname "$contract_file")
            feature_name=$(basename "$(dirname "$dir_name")" | sed 's/^[0-9]*-//')
        fi
        
        # Contract type from filename
        contract_type=$(basename "$contract_file" | sed 's/\.md$//')
        
        # Extract metadata from document
        version=$(grep -i "version" "$contract_file" 2>/dev/null | head -1 | sed 's/.*[Vv]ersion[: ]*\([0-9.]*\).*/\1/' | head -1)
        date=$(grep -i "date" "$contract_file" 2>/dev/null | head -1 | sed 's/.*[Dd]ate[: ]*\([0-9-]*\).*/\1/' | head -1)
        phase=$(grep -i "phase" "$contract_file" 2>/dev/null | head -1 | sed 's/.*[Pp]hase[: ]*//' | head -1)
        status=$(grep -i "status" "$contract_file" 2>/dev/null | head -1 | sed 's/.*[Ss]tatus[: ]*//' | head -1)
    fi
    
    # Default values
    [[ -z "$feature_name" ]] && feature_name="unknown"
    [[ -z "$version" ]] && version="1.0.0"
    [[ -z "$date" ]] && date=$(stat -c %Y "$contract_file" 2>/dev/null | xargs -I{} date -d @{} +%Y-%m-%d || date +%Y-%m-%d)
    [[ -z "$phase" ]] && phase="Phase 1"
    [[ -z "$status" ]] && status="draft"
    
    # Output JSON metadata
    jq -n \
        --arg feature_name "$feature_name" \
        --arg contract_type "$contract_type" \
        --arg version "$version" \
        --arg date "$date" \
        --arg phase "$phase" \
        --arg status "$status" \
        '{
            feature_name: $feature_name,
            contract_type: $contract_type,
            version: $version,
            date: $date,
            phase: $phase,
            status: $status
        }'
}

# Analyze contract sections
analyze_contract_sections() {
    local contract_file=$1
    local contract_type=$2
    
    local sections_found=()
    local section_metrics={}
    
    # Standard sections to check
    local required_sections=(
        "Overview"
        "External API Contracts"
        "Internal Service Interfaces"
        "Message Contracts"
        "Error Contract Standards"
        "Configuration Contracts"
        "Contract Versioning"
        "Testing Contracts"
        "Performance Contracts"
        "Conclusion"
    )
    
    # Check for each required section
    for section in "${required_sections[@]}"; do
        local section_pattern="^##+ .*$section"
        if grep -qi "$section_pattern" "$contract_file" 2>/dev/null; then
            sections_found+=("$section")
            
            # Count content in section (rough estimate)
            local content_start=$(grep -n -i "$section_pattern" "$contract_file" 2>/dev/null | head -1 | cut -d: -f1)
            local content_end=$(tail -n +$((content_start + 1)) "$contract_file" | grep -n "^##" | head -1 | cut -d: -f1)
            
            local content_length=0
            if [[ -n "$content_end" ]]; then
                content_length=$(sed -n "${content_start},$((content_start + content_end - 1))p" "$contract_file" 2>/dev/null | wc -c)
            else
                content_length=$(tail -n +$content_start "$contract_file" 2>/dev/null | wc -c)
            fi
            
            section_metrics=$(echo "$section_metrics" | jq \
                --arg section "$section" \
                --argjson length "$content_length" \
                --argjson present true \
                '. + {($section): {present: $present, content_length: $length}}')
        else
            section_metrics=$(echo "$section_metrics" | jq \
                --arg section "$section" \
                --argjson present false \
                '. + {($section): {present: $present, content_length: 0}}')
        fi
    done
    
    # Calculate section completeness
    local total_sections=${#required_sections[@]}
    local found_sections=${#sections_found[@]}
    local completeness_percent=$((found_sections * 100 / total_sections))
    
    # Output section analysis
    jq -n \
        --argjson sections "$section_metrics" \
        --argjson total "$total_sections" \
        --argjson found "$found_sections" \
        --argjson completeness "$completeness_percent" \
        --argjson found_list "$(printf '%s\n' "${sections_found[@]}" | jq -R . | jq -s .)" \
        '{
            sections: $sections,
            total_required_sections: $total,
            sections_found: $found,
            completeness_percent: $completeness,
            sections_found_list: $found_list
        }'
}

# Analyze Go interfaces in the contract
analyze_go_interfaces() {
    local contract_file=$1
    
    local interfaces_found=()
    local interface_metrics={}
    
    # Find Go interface definitions
    while IFS= read -r line; do
        if [[ "$line" =~ ^type[[:space:]]+([A-Z][a-zA-Z0-9]*)[[:space:]]+interface ]]; then
            local interface_name="${BASH_REMATCH[1]}"
            interfaces_found+=("$interface_name")
            
            # Analyze interface characteristics
            local has_context=false
            local has_error=false
            local has_health_check=false
            local method_count=0
            
            # Count methods and check patterns (simplified analysis)
            local interface_start=$(grep -n "type.*$interface_name.*interface" "$contract_file" | cut -d: -f1)
            local interface_end=$(tail -n +$((interface_start + 1)) "$contract_file" | grep -n "^}" | head -1 | cut -d: -f1)
            
            if [[ -n "$interface_start" ]] && [[ -n "$interface_end" ]]; then
                local interface_content=$(sed -n "${interface_start},$((interface_start + interface_end))p" "$contract_file")
                
                method_count=$(echo "$interface_content" | grep -c "(" || echo "0")
                
                if echo "$interface_content" | grep -q "context.Context"; then
                    has_context=true
                fi
                
                if echo "$interface_content" | grep -q "error"; then
                    has_error=true
                fi
                
                if echo "$interface_content" | grep -q "HealthCheck"; then
                    has_health_check=true
                fi
            fi
            
            interface_metrics=$(echo "$interface_metrics" | jq \
                --arg name "$interface_name" \
                --argjson methods "$method_count" \
                --argjson context "$has_context" \
                --argjson error "$has_error" \
                --argjson health "$has_health_check" \
                '. + {($name): {
                    method_count: $methods,
                    has_context_parameter: $context,
                    has_error_return: $error,
                    has_health_check: $health
                }}')
        fi
    done < <(grep "^type.*interface" "$contract_file" 2>/dev/null || true)
    
    # Output interface analysis
    jq -n \
        --argjson interfaces "$interface_metrics" \
        --argjson count "${#interfaces_found[@]}" \
        --argjson names "$(printf '%s\n' "${interfaces_found[@]}" | jq -R . | jq -s .)" \
        '{
            interface_count: $count,
            interface_names: $names,
            interfaces: $interfaces
        }'
}

# Validate contract against schema and rules
validate_contract_structure() {
    local contract_file=$1
    local contract_type=$2
    
    local validation_issues=()
    
    # Basic file validation
    if [[ ! -f "$contract_file" ]]; then
        validation_issues+=("Contract file does not exist")
        echo '{"valid": false, "issues": ["File not found"], "score": 0}'
        return
    fi
    
    if [[ ! -s "$contract_file" ]]; then
        validation_issues+=("Contract file is empty")
        echo '{"valid": false, "issues": ["Empty file"], "score": 0}'
        return
    fi
    
    # Extract and validate metadata
    local metadata=$(extract_contract_metadata "$contract_file")
    
    # Analyze sections
    local section_analysis=$(analyze_contract_sections "$contract_file" "$contract_type")
    local sections_completeness=$(echo "$section_analysis" | jq -r '.completeness_percent')
    
    # Analyze Go interfaces
    local interface_analysis=$(analyze_go_interfaces "$contract_file")
    local interface_count=$(echo "$interface_analysis" | jq -r '.interface_count')
    
    # Validation rules based on contract type
    case "$contract_type" in
        "api-contracts")
            if [[ $interface_count -eq 0 ]]; then
                validation_issues+=("No client interfaces found in API contracts")
            fi
            
            if ! grep -q "error" "$contract_file"; then
                validation_issues+=("No error handling patterns found")
            fi
            ;;
            
        "service-interfaces")
            if [[ $interface_count -eq 0 ]]; then
                validation_issues+=("No service interfaces found")
            fi
            
            if ! grep -q "context.Context" "$contract_file"; then
                validation_issues+=("No context.Context usage found in service interfaces")
            fi
            
            if ! grep -q "HealthCheck" "$contract_file"; then
                validation_issues+=("No health check methods found")
            fi
            ;;
    esac
    
    # Check for Go syntax issues (basic)
    if grep -q "type.*interface" "$contract_file"; then
        if ! grep -q "}" "$contract_file"; then
            validation_issues+=("Malformed Go interface definitions")
        fi
    fi
    
    # Calculate validation score
    local validation_score=100
    ((validation_score -= ${#validation_issues[@]} * 10))  # -10 per issue
    ((validation_score -= (100 - sections_completeness) / 2))  # Section completeness factor
    
    [[ $validation_score -lt 0 ]] && validation_score=0
    
    local is_valid=true
    [[ $validation_score -lt 60 ]] && is_valid=false
    
    # Output validation result
    jq -n \
        --argjson valid "$is_valid" \
        --argjson score "$validation_score" \
        --argjson issues "$(printf '%s\n' "${validation_issues[@]}" | jq -R . | jq -s .)" \
        --argjson metadata "$metadata" \
        --argjson sections "$section_analysis" \
        --argjson interfaces "$interface_analysis" \
        '{
            valid: $valid,
            validation_score: $score,
            issues: $issues,
            metadata: $metadata,
            section_analysis: $sections,
            interface_analysis: $interfaces
        }'
}

# Validate single contract file
validate_single_contract() {
    local contract_file=$1
    
    if [[ ! -f "$contract_file" ]]; then
        print_status "$RED" "Error: Contract file not found: $contract_file"
        return 1
    fi
    
    # Detect contract type from filename
    local contract_type=$(basename "$contract_file" | sed 's/\.md$//')
    
    print_status "$BLUE" "Validating: $(basename "$contract_file")"
    
    # Perform validation
    local validation_result=$(validate_contract_structure "$contract_file" "$contract_type")
    local is_valid=$(echo "$validation_result" | jq -r '.valid')
    local score=$(echo "$validation_result" | jq -r '.validation_score')
    local issues=$(echo "$validation_result" | jq -r '.issues[]?' | wc -l)
    
    if [[ "$is_valid" == "true" ]]; then
        print_status "$GREEN" "✓ Valid contract (Score: $score/100)"
    else
        print_status "$RED" "✗ Invalid contract (Score: $score/100, Issues: $issues)"
        
        # Show validation issues
        if [[ $issues -gt 0 ]]; then
            echo "Issues found:"
            echo "$validation_result" | jq -r '.issues[] | "  - " + .'
        fi
    fi
    
    echo "$validation_result"
}

# Validate contracts in a directory
validate_contracts_directory() {
    local contracts_dir=$1
    local output_format=${2:-"summary"}
    
    if [[ ! -d "$contracts_dir" ]]; then
        print_status "$RED" "Error: Contracts directory not found: $contracts_dir"
        return 1
    fi
    
    local total_contracts=0
    local valid_contracts=0
    local all_results="[]"
    
    print_status "$BLUE" "Validating contracts in: $contracts_dir"
    
    # Find and validate contract files
    while IFS= read -r contract_file; do
        if [[ -f "$contract_file" ]]; then
            ((total_contracts++))
            
            local result=$(validate_single_contract "$contract_file")
            local is_valid=$(echo "$result" | jq -r '.valid')
            
            [[ "$is_valid" == "true" ]] && ((valid_contracts++))
            
            # Add to results collection
            all_results=$(echo "$all_results" | jq --argjson result "$result" --arg file "$contract_file" \
                '. + [($result + {contract_file: $file})]')
        fi
    done < <(find "$contracts_dir" -name "*.md" -type f)
    
    # Generate summary
    local validation_summary=$(jq -n \
        --argjson total "$total_contracts" \
        --argjson valid "$valid_contracts" \
        --argjson invalid "$((total_contracts - valid_contracts))" \
        --argjson results "$all_results" \
        --arg timestamp "$(date -Iseconds)" \
        '{
            validation_timestamp: $timestamp,
            total_contracts: $total,
            valid_contracts: $valid,
            invalid_contracts: $invalid,
            validation_results: $results
        }')
    
    # Output based on format
    case "$output_format" in
        "json")
            echo "$validation_summary"
            ;;
        "summary"|*)
            print_status "$BLUE" "Validation Summary:"
            echo "Total Contracts: $total_contracts"
            echo "Valid: $valid_contracts"
            echo "Invalid: $((total_contracts - valid_contracts))"
            ;;
    esac
    
    return 0
}

# Handle command line arguments
show_usage() {
    echo "Usage: $0 <command> [options]"
    echo ""
    echo "Commands:"
    echo "  file <contract-file>              Validate single contract file"
    echo "  directory <contracts-dir> [json]  Validate all contracts in directory"
    echo "  metadata <contract-file>          Extract contract metadata"
    echo ""
    echo "Examples:"
    echo "  $0 file specs/001-mlb-led-scoreboard/contracts/api-contracts.md"
    echo "  $0 directory specs/002-demo-mode/contracts"
    echo "  $0 metadata specs/001-mlb-led-scoreboard/contracts/service-interfaces.md"
    exit 1
}

case "${1:-}" in
    "file")
        if [[ -z "${2:-}" ]]; then
            print_status "$RED" "Error: Contract file path required"
            show_usage
        fi
        check_prerequisites
        validate_single_contract "$2"
        ;;
    "directory")
        if [[ -z "${2:-}" ]]; then
            print_status "$RED" "Error: Contracts directory path required"
            show_usage
        fi
        check_prerequisites
        validate_contracts_directory "$2" "${3:-summary}"
        ;;
    "metadata")
        if [[ -z "${2:-}" ]]; then
            print_status "$RED" "Error: Contract file path required"
            show_usage
        fi
        check_prerequisites
        extract_contract_metadata "$2" | jq .
        ;;
    *)
        show_usage
        ;;
esac