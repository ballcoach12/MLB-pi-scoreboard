#!/bin/bash

# standardize-formats.sh
# Standardizes the format of contract documentation
# Usage: ./standardize-formats.sh [file_or_directory]

set -e

TARGET="$1"
if [ -z "$TARGET" ]; then
    TARGET="specs"
fi

# Function to standardize a single file
standardize_file() {
    local file="$1"
    echo "Standardizing $file..."
    
    # Create a temporary file
    local temp_file=$(mktemp)
    
    # 1. Ensure file ends with a newline
    # 2. Remove trailing whitespace from lines
    # 3. Ensure single blank line between sections (basic heuristic)
    # 4. Ensure headers have space after #
    
    # We'll use a simple approach: read line by line and apply fixes
    
    local in_frontmatter=false
    local line_num=0
    local prev_line_empty=false
    
    while IFS= read -r line || [ -n "$line" ]; do
        line_num=$((line_num + 1))
        
        # Trim trailing whitespace
        line="${line%"${line##*[![:space:]]}"}"
        
        # Check for frontmatter/header start
        if [ "$line_num" -eq 1 ] && [[ "$line" == "# "* ]]; then
             echo "$line" >> "$temp_file"
             prev_line_empty=false
             continue
        fi
        
        # Fix headers without space (e.g. ##Header -> ## Header)
        if [[ "$line" =~ ^#+[^[:space:]] ]]; then
            line=$(echo "$line" | sed 's/^\(#+\)\(.*\)/\1 \2/')
        fi
        
        # Output the line
        echo "$line" >> "$temp_file"
        
        if [ -z "$line" ]; then
            prev_line_empty=true
        else
            prev_line_empty=false
        fi
    done < "$file"
    
    # Replace original file
    mv "$temp_file" "$file"
    
    # Apply specific sed replacements for common issues
    
    # 1. Ensure Date/Phase/Status bolding in header
    if grep -q "^Date:" "$file"; then
        sed -i 's/^Date:/**Date**:/' "$file"
    fi
    if grep -q "^Phase:" "$file"; then
        sed -i 's/^Phase:/**Phase**:/' "$file"
    fi
    if grep -q "^Status:" "$file"; then
        sed -i 's/^Status:/**Status**:/' "$file"
    fi
    
    # 2. Ensure code blocks have language (default to text if missing)
    # This is hard to do safely with sed, skipping for now to avoid breaking code
    
    echo "Standardized $file"
}

# Main execution
if [ -f "$TARGET" ]; then
    standardize_file "$TARGET"
elif [ -d "$TARGET" ]; then
    find "$TARGET" -type f -path "*/contracts/*.md" | while read -r file; do
        standardize_file "$file"
    done
else
    echo "Error: Target '$TARGET' not found"
    exit 1
fi

echo "Format standardization complete."
