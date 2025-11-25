#!/bin/bash

# Contract Validation Framework
# Base validation script for MLB Scoreboard contract documents

set -e

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../../.." && pwd)"
SPECIFY_DIR="$PROJECT_ROOT/.specify"
TEMPLATES_DIR="$SPECIFY_DIR/templates/contracts"
VALIDATION_LOG="$SPECIFY_DIR/validation.log"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Validation counters
TOTAL_CONTRACTS=0
VALID_CONTRACTS=0
ERROR_COUNT=0
WARNING_COUNT=0

# Initialize validation log
init_validation() {
    echo "# Contract Validation Log" > "$VALIDATION_LOG"
    echo "Date: $(date)" >> "$VALIDATION_LOG"
    echo "Framework Version: 1.0.0" >> "$VALIDATION_LOG"
    echo "" >> "$VALIDATION_LOG"
}

# Print colored output
print_status() {
    local color=$1
    local message=$2
    echo -e "${color}${message}${NC}"
}

print_header() {
    local message=$1
    echo ""
    print_status "$BLUE" "===================================================="
    print_status "$BLUE" "$message"
    print_status "$BLUE" "===================================================="
}

print_section() {
    local message=$1
    echo ""
    print_status "$CYAN" ">>> $message"
}

# Validate dependencies
validate_dependencies() {
    print_section "Validating Dependencies"
    
    local missing_deps=()
    
    # Check required tools
    command -v go >/dev/null 2>&1 || missing_deps+=("go")
    command -v jq >/dev/null 2>&1 || missing_deps+=("jq")
    command -v markdown >/dev/null 2>&1 || echo "Warning: markdown tool not found (optional)"
    
    # Check required files
    if [[ ! -f "$TEMPLATES_DIR/validation-schema.json" ]]; then
        missing_deps+=("validation-schema.json")
    fi
    
    if [[ ! -f "$TEMPLATES_DIR/contract-checklist.md" ]]; then
        missing_deps+=("contract-checklist.md")
    fi
    
    if [[ ! -f "$TEMPLATES_DIR/discovery.go" ]]; then
        missing_deps+=("discovery.go")
    fi
    
    if [[ ${#missing_deps[@]} -gt 0 ]]; then
        print_status "$RED" "Error: Missing dependencies:"
        for dep in "${missing_deps[@]}"; do
            echo "  - $dep"
        done
        exit 1
    fi
    
    print_status "$GREEN" "✓ All dependencies validated"
}

# Discover contract documents
discover_contracts() {
    print_section "Discovering Contract Documents"
    
    local config_file="$SPECIFY_DIR/discovery-config.json"
    
    # Create discovery configuration if it doesn't exist
    if [[ ! -f "$config_file" ]]; then
        cat > "$config_file" << EOF
{
  "root_path": "$PROJECT_ROOT",
  "contract_dirs": [
    "specs/001-mlb-led-scoreboard/contracts",
    "specs/002-demo-mode/contracts", 
    "specs/003-off-season-mode/contracts",
    "specs/004-player-stats-mode/contracts",
    "specs/005-web-interface/contracts",
    "specs/006-ebitengine-wasm-renderer/contracts"
  ],
  "file_patterns": [
    "*.md",
    "*-contracts.md",
    "*-interfaces.md"
  ],
  "exclude_patterns": [
    "README.md",
    "*-template.md"
  ],
  "required_sections": [
    "overview",
    "external_api_contracts",
    "internal_service_interfaces",
    "error_contract_standards",
    "testing_contracts"
  ],
  "validation_rules": [
    "structure",
    "content", 
    "references",
    "format"
  ]
}
EOF
    fi
    
    # Compile and run discovery tool
    local discovery_binary="$SPECIFY_DIR/discovery"
    
    cd "$TEMPLATES_DIR"
    go mod init contract-discovery 2>/dev/null || true
    go mod tidy 2>/dev/null || true
    
    if ! go build -o "$discovery_binary" discovery.go; then
        print_status "$RED" "Error: Failed to build discovery tool"
        exit 1
    fi
    
    # Run discovery
    local discovery_output="$SPECIFY_DIR/discovered-contracts.json"
    
    if ! "$discovery_binary" "$config_file" > "$discovery_output"; then
        print_status "$RED" "Error: Contract discovery failed"
        exit 1
    fi
    
    TOTAL_CONTRACTS=$(jq '. | length' "$discovery_output")
    print_status "$GREEN" "✓ Discovered $TOTAL_CONTRACTS contract documents"
    
    # Log discovery results
    echo "## Discovery Results" >> "$VALIDATION_LOG"
    echo "Total contracts found: $TOTAL_CONTRACTS" >> "$VALIDATION_LOG"
    echo "" >> "$VALIDATION_LOG"
    
    jq -r '.[] | "- \(.feature_name): \(.contract_type) (\(.file_path))"' "$discovery_output" >> "$VALIDATION_LOG"
    echo "" >> "$VALIDATION_LOG"
}

# Validate contract structure using JSON schema
validate_structure() {
    local contract_file=$1
    local contract_data=$2
    
    print_section "Validating Structure: $(basename "$contract_file")"
    
    # Create temporary JSON representation of contract for validation
    local temp_json="$SPECIFY_DIR/temp-contract.json"
    echo "$contract_data" > "$temp_json"
    
    # Validate against schema (simplified validation)
    local schema_file="$TEMPLATES_DIR/validation-schema.json"
    
    # Basic structure validation
    local has_metadata=$(echo "$contract_data" | jq -e '.metadata // false' >/dev/null 2>&1 && echo "true" || echo "false")
    local has_sections=$(echo "$contract_data" | jq -e '.sections // false' >/dev/null 2>&1 && echo "true" || echo "false")
    local has_metrics=$(echo "$contract_data" | jq -e '.metrics // false' >/dev/null 2>&1 && echo "true" || echo "false")
    
    local structure_valid=true
    
    if [[ "$has_metadata" == "false" ]]; then
        print_status "$RED" "✗ Missing metadata section"
        ((ERROR_COUNT++))
        structure_valid=false
    fi
    
    if [[ "$has_sections" == "false" ]]; then
        print_status "$RED" "✗ Missing sections analysis"
        ((ERROR_COUNT++))
        structure_valid=false
    fi
    
    if [[ "$has_metrics" == "false" ]]; then
        print_status "$RED" "✗ Missing metrics data"
        ((ERROR_COUNT++))
        structure_valid=false
    fi
    
    if [[ "$structure_valid" == "true" ]]; then
        print_status "$GREEN" "✓ Contract structure is valid"
    fi
    
    rm -f "$temp_json"
}

# Validate contract content
validate_content() {
    local contract_file=$1
    local contract_data=$2
    
    print_section "Validating Content: $(basename "$contract_file")"
    
    local content_valid=true
    
    # Check required sections
    local overview_present=$(echo "$contract_data" | jq -e '.sections.overview.present // false')
    local api_contracts_present=$(echo "$contract_data" | jq -e '.sections.external_api_contracts.present // false')
    local service_interfaces_present=$(echo "$contract_data" | jq -e '.sections.internal_service_interfaces.present // false')
    
    if [[ "$overview_present" == "false" ]]; then
        print_status "$YELLOW" "⚠ Missing overview section"
        ((WARNING_COUNT++))
    fi
    
    if [[ "$api_contracts_present" == "false" ]] && [[ "$service_interfaces_present" == "false" ]]; then
        print_status "$RED" "✗ Missing both API contracts and service interfaces"
        ((ERROR_COUNT++))
        content_valid=false
    fi
    
    # Check interface count
    local interface_count=$(echo "$contract_data" | jq -e '.metrics.interface_count // 0')
    if [[ "$interface_count" -eq 0 ]]; then
        print_status "$YELLOW" "⚠ No Go interfaces defined"
        ((WARNING_COUNT++))
    fi
    
    # Check completeness score
    local completeness_score=$(echo "$contract_data" | jq -e '.metrics.completeness_score // 0')
    local completeness_percent=$(echo "$completeness_score * 100" | bc -l 2>/dev/null || echo "0")
    
    if (( $(echo "$completeness_score < 0.7" | bc -l 2>/dev/null || echo "1") )); then
        print_status "$YELLOW" "⚠ Low completeness score: ${completeness_percent}%"
        ((WARNING_COUNT++))
    else
        print_status "$GREEN" "✓ Good completeness score: ${completeness_percent}%"
    fi
    
    if [[ "$content_valid" == "true" ]]; then
        print_status "$GREEN" "✓ Contract content is valid"
    fi
}

# Validate cross-references
validate_references() {
    local contract_file=$1
    local contract_data=$2
    
    print_section "Validating References: $(basename "$contract_file")"
    
    local references_count=$(echo "$contract_data" | jq -e '.cross_references | length')
    local resolved_count=$(echo "$contract_data" | jq -e '[.cross_references[] | select(.is_resolved == true)] | length')
    local unresolved_count=$((references_count - resolved_count))
    
    if [[ "$unresolved_count" -gt 0 ]]; then
        print_status "$YELLOW" "⚠ $unresolved_count unresolved cross-references"
        ((WARNING_COUNT++))
        
        # Show unresolved references
        echo "$contract_data" | jq -r '.cross_references[] | select(.is_resolved == false) | "  - \(.target_contract) (\(.reference_type))"'
    fi
    
    if [[ "$references_count" -gt 0 ]]; then
        print_status "$GREEN" "✓ Cross-references validated ($resolved_count/$references_count resolved)"
    else
        print_status "$BLUE" "ℹ No cross-references found"
    fi
}

# Generate validation checklist
generate_checklist() {
    local contract_file=$1
    local contract_data=$2
    
    local feature_name=$(echo "$contract_data" | jq -r '.feature_name // "unknown"')
    local contract_type=$(echo "$contract_data" | jq -r '.contract_type // "unknown"')
    local version=$(echo "$contract_data" | jq -r '.version // "1.0.0"')
    local date=$(date +%Y-%m-%d)
    
    local total_items=50  # Approximate based on template
    local completed_items=$(echo "$contract_data" | jq -e '.metrics.required_sections_present // 0')
    local remaining_items=$((total_items - completed_items))
    local completion_percentage=$((completed_items * 100 / total_items))
    
    local checklist_file="$SPECIFY_DIR/checklists/${feature_name}-${contract_type}-checklist.md"
    mkdir -p "$(dirname "$checklist_file")"
    
    # Generate checklist from template
    sed -e "s/{{FEATURE_NAME}}/$feature_name/g" \
        -e "s/{{CONTRACT_TYPE}}/$contract_type/g" \
        -e "s/{{DATE}}/$date/g" \
        -e "s/{{VERSION}}/$version/g" \
        -e "s/{{COMPLETION_PERCENTAGE}}/$completion_percentage/g" \
        -e "s/{{TOTAL_ITEMS}}/$total_items/g" \
        -e "s/{{COMPLETED_ITEMS}}/$completed_items/g" \
        -e "s/{{REMAINING_ITEMS}}/$remaining_items/g" \
        -e "s/{{CRITICAL_ISSUES}}/$ERROR_COUNT/g" \
        -e "s/{{WARNING_COUNT}}/$WARNING_COUNT/g" \
        -e "s/{{SUGGESTION_COUNT}}/0/g" \
        -e "s/{{TIMESTAMP}}/$(date)/g" \
        "$TEMPLATES_DIR/contract-checklist.md" > "$checklist_file"
    
    print_status "$BLUE" "ℹ Generated checklist: $checklist_file"
}

# Run validation for a single contract
validate_contract() {
    local contract_data=$1
    
    local file_path=$(echo "$contract_data" | jq -r '.file_path')
    local feature_name=$(echo "$contract_data" | jq -r '.feature_name')
    local contract_type=$(echo "$contract_data" | jq -r '.contract_type')
    
    print_header "Validating: $feature_name ($contract_type)"
    
    # Reset counters for this contract
    local contract_errors=$ERROR_COUNT
    local contract_warnings=$WARNING_COUNT
    
    # Run validation steps
    validate_structure "$file_path" "$contract_data"
    validate_content "$file_path" "$contract_data"
    validate_references "$file_path" "$contract_data"
    
    # Generate checklist
    generate_checklist "$file_path" "$contract_data"
    
    # Determine if contract passed validation
    local contract_error_delta=$((ERROR_COUNT - contract_errors))
    
    if [[ $contract_error_delta -eq 0 ]]; then
        print_status "$GREEN" "✓ Contract validation PASSED"
        ((VALID_CONTRACTS++))
    else
        print_status "$RED" "✗ Contract validation FAILED ($contract_error_delta errors)"
    fi
    
    # Log results
    echo "### $feature_name ($contract_type)" >> "$VALIDATION_LOG"
    echo "File: $file_path" >> "$VALIDATION_LOG"
    echo "Errors: $contract_error_delta" >> "$VALIDATION_LOG"
    echo "Warnings: $((WARNING_COUNT - contract_warnings))" >> "$VALIDATION_LOG"
    echo "" >> "$VALIDATION_LOG"
}

# Run full validation suite
run_validation() {
    print_header "MLB Scoreboard Contract Validation Framework"
    
    init_validation
    validate_dependencies
    discover_contracts
    
    local discovered_contracts="$SPECIFY_DIR/discovered-contracts.json"
    
    if [[ ! -f "$discovered_contracts" ]] || [[ "$TOTAL_CONTRACTS" -eq 0 ]]; then
        print_status "$YELLOW" "⚠ No contracts found to validate"
        return 0
    fi
    
    # Process each discovered contract
    while IFS= read -r contract_data; do
        validate_contract "$contract_data"
    done < <(jq -c '.[]' "$discovered_contracts")
    
    # Final summary
    print_header "Validation Summary"
    
    print_status "$BLUE" "Total Contracts: $TOTAL_CONTRACTS"
    print_status "$GREEN" "Valid Contracts: $VALID_CONTRACTS"
    print_status "$RED" "Failed Contracts: $((TOTAL_CONTRACTS - VALID_CONTRACTS))"
    print_status "$RED" "Total Errors: $ERROR_COUNT"
    print_status "$YELLOW" "Total Warnings: $WARNING_COUNT"
    
    local success_rate=0
    if [[ $TOTAL_CONTRACTS -gt 0 ]]; then
        success_rate=$((VALID_CONTRACTS * 100 / TOTAL_CONTRACTS))
    fi
    
    print_status "$CYAN" "Success Rate: ${success_rate}%"
    
    # Final validation log entry
    echo "## Summary" >> "$VALIDATION_LOG"
    echo "Total contracts: $TOTAL_CONTRACTS" >> "$VALIDATION_LOG"
    echo "Valid contracts: $VALID_CONTRACTS" >> "$VALIDATION_LOG"
    echo "Success rate: ${success_rate}%" >> "$VALIDATION_LOG"
    echo "Total errors: $ERROR_COUNT" >> "$VALIDATION_LOG"
    echo "Total warnings: $WARNING_COUNT" >> "$VALIDATION_LOG"
    
    print_status "$BLUE" "ℹ Full validation log: $VALIDATION_LOG"
    
    # Exit with appropriate code
    if [[ $ERROR_COUNT -gt 0 ]]; then
        exit 1
    else
        exit 0
    fi
}

# Handle command line arguments
case "${1:-}" in
    "validate")
        run_validation
        ;;
    "discover")
        validate_dependencies
        discover_contracts
        ;;
    "checklist")
        if [[ -z "${2:-}" ]]; then
            echo "Usage: $0 checklist <contract-file>"
            exit 1
        fi
        # Generate checklist for specific contract
        validate_dependencies
        # Implementation would parse specific contract and generate checklist
        ;;
    "clean")
        rm -rf "$SPECIFY_DIR"/*.json "$SPECIFY_DIR"/checklists/ "$SPECIFY_DIR"/discovery
        print_status "$GREEN" "✓ Cleaned validation artifacts"
        ;;
    *)
        echo "Usage: $0 {validate|discover|checklist|clean}"
        echo ""
        echo "Commands:"
        echo "  validate   - Run full contract validation"
        echo "  discover   - Discover contract documents only"
        echo "  checklist  - Generate checklist for specific contract"
        echo "  clean      - Clean validation artifacts"
        exit 1
        ;;
esac