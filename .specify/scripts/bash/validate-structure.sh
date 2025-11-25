#!/bin/bash

# validate-structure.sh
# Validates the structure of contract documentation
# Usage: ./validate-structure.sh [file_or_directory]

set -e

TARGET="$1"
if [ -z "$TARGET" ]; then
    TARGET="specs"
fi

# Function to validate a single file
validate_file() {
    local file="$1"
    local errors=0
    
    # Check for required headers
    if ! grep -q "^# " "$file"; then
        echo "Error: $file missing main title (H1)"
        errors=$((errors + 1))
    fi
    
    if ! grep -q "\*\*Date\*\*:" "$file"; then
        echo "Error: $file missing Date metadata"
        errors=$((errors + 1))
    fi
    
    if ! grep -q "\*\*Phase\*\*:" "$file"; then
        echo "Error: $file missing Phase metadata"
        errors=$((errors + 1))
    fi
    
    if ! grep -q "\*\*Status\*\*:" "$file"; then
        echo "Error: $file missing Status metadata"
        errors=$((errors + 1))
    fi
    
    # Check for required sections based on file type
    if [[ "$file" == *"api-contracts.md" ]]; then
        if ! grep -q "^## Overview" "$file"; then
            echo "Error: $file missing Overview section"
            errors=$((errors + 1))
        fi
        if ! grep -q "^## API Endpoints" "$file" && ! grep -q "^## Endpoints" "$file"; then
            echo "Error: $file missing API Endpoints section"
            errors=$((errors + 1))
        fi
    elif [[ "$file" == *"service-interfaces.md" ]]; then
        if ! grep -q "^## Overview" "$file"; then
            echo "Error: $file missing Overview section"
            errors=$((errors + 1))
        fi
        if ! grep -q "^## Core Service Interfaces" "$file" && ! grep -q "^## Service Interfaces" "$file"; then
            echo "Error: $file missing Service Interfaces section"
            errors=$((errors + 1))
        fi
    fi
    
    if [ "$errors" -eq 0 ]; then
        echo "Valid: $file"
        return 0
    else
        echo "Invalid: $file ($errors errors)"
        return 1
    fi
}

# Main execution
total_errors=0
if [ -f "$TARGET" ]; then
    if ! validate_file "$TARGET"; then
        total_errors=$((total_errors + 1))
    fi
elif [ -d "$TARGET" ]; then
    # Use process substitution to avoid subshell variable scope issues
    while read -r file; do
        if ! validate_file "$file"; then
            total_errors=$((total_errors + 1))
        fi
    done < <(find "$TARGET" -type f -path "*/contracts/*.md")
else
    echo "Error: Target '$TARGET' not found"
    exit 1
fi

if [ "$total_errors" -gt 0 ]; then
    echo "Validation failed with $total_errors invalid files."
    exit 1
else
    echo "All files passed structure validation."
    exit 0
fi
