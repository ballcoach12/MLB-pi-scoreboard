#!/bin/bash

# check-sections.sh
# Checks for section consistency and order in contract documentation
# Usage: ./check-sections.sh [file_or_directory]

set -e

TARGET="$1"
if [ -z "$TARGET" ]; then
    TARGET="specs"
fi

# Define expected section orders
# Note: Using arrays for ordered checking
API_SECTIONS=("Overview" "API Endpoints" "Data Models" "Error Handling")
SERVICE_SECTIONS=("Overview" "Service Interfaces" "Data Models" "Error Handling")

# Function to get headers from file
get_headers() {
    grep "^## " "$1" | sed 's/^## //;s/ *$//'
}

# Function to check section order
check_order() {
    local file="$1"
    local file_type="$2"
    local headers
    headers=$(get_headers "$file")
    
    local expected_ref
    if [ "$file_type" == "api" ]; then
        expected_ref=("${API_SECTIONS[@]}")
    else
        expected_ref=("${SERVICE_SECTIONS[@]}")
    fi
    
    local last_index=-1
    local errors=0
    
    # Iterate through found headers
    while IFS= read -r header; do
        # Normalize header for comparison (remove extra spaces, case insensitive match could be added)
        # For now, strict matching or partial matching
        
        local current_index=-1
        
        # Find where this header belongs in the expected list
        for i in "${!expected_ref[@]}"; do
            # Allow "Core Service Interfaces" to match "Service Interfaces"
            if [[ "$header" == *"${expected_ref[$i]}"* ]]; then
                current_index=$i
                break
            fi
        done
        
        if [ "$current_index" -ne -1 ]; then
            if [ "$current_index" -lt "$last_index" ]; then
                echo "  Warning: Section '$header' is out of order (found after '${expected_ref[$last_index]}')"
                errors=$((errors + 1))
            fi
            last_index=$current_index
        fi
        
    done <<< "$headers"
    
    return $errors
}

# Function to check a single file
check_file() {
    local file="$1"
    local errors=0
    
    echo "Checking $file..."
    
    if [[ "$file" == *"api-contracts.md" ]]; then
        if ! check_order "$file" "api"; then
            errors=$((errors + 1))
        fi
    elif [[ "$file" == *"service-interfaces.md" ]]; then
        if ! check_order "$file" "service"; then
            errors=$((errors + 1))
        fi
    fi
    
    if [ "$errors" -eq 0 ]; then
        return 0
    else
        return 1
    fi
}

# Main execution
total_issues=0
if [ -f "$TARGET" ]; then
    if ! check_file "$TARGET"; then
        total_issues=$((total_issues + 1))
    fi
elif [ -d "$TARGET" ]; then
    while read -r file; do
        if ! check_file "$file"; then
            total_issues=$((total_issues + 1))
        fi
    done < <(find "$TARGET" -type f -path "*/contracts/*.md")
else
    echo "Error: Target '$TARGET' not found"
    exit 1
fi

if [ "$total_issues" -gt 0 ]; then
    echo "Found section consistency issues in $total_issues files."
    # We don't exit with 1 here because this might be a warning/informational tool for now,
    # or we can enforce it. Given it's a "checker", let's exit 1 if issues found.
    exit 1
else
    echo "All files passed section consistency check."
    exit 0
fi
