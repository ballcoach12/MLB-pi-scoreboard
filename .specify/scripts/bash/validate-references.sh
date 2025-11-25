#!/bin/bash

# validate-references.sh
# Validates that local file links in markdown contracts exist.

FEATURE_DIR="$1"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory>"
    exit 1
fi

CONTRACTS_DIR="$FEATURE_DIR/contracts"
EXIT_CODE=0

if [ ! -d "$CONTRACTS_DIR" ]; then
    echo "Error: contracts directory not found in $FEATURE_DIR"
    exit 1
fi

echo "Checking references in $CONTRACTS_DIR..."

# Use process substitution to avoid subshell for the while loop
while read -r file; do
    # Extract links: [text](path) -> path
    # We only care about local paths (not http/https)
    # Using grep to find links, then sed to extract path
    
    links=$(grep -o '\[.*\]([^)]*)' "$file")
    
    if [ -z "$links" ]; then
        continue
    fi

    while read -r link; do
        if [ -z "$link" ]; then continue; fi
        
        path=$(echo "$link" | sed -E 's/.*\]\(([^)]*)\)/\1/')
        
        # Skip external links
        if [[ "$path" == http* ]]; then
            continue
        fi
        
        # Skip anchors
        if [[ "$path" == \#* ]]; then
            continue
        fi

        # Resolve path relative to the file
        dir=$(dirname "$file")
        full_path="$dir/$path"
        
        # Handle absolute paths (relative to workspace root if they start with /)
        if [[ "$path" == /* ]]; then
             full_path=".$path"
        fi

        # Check if file exists
        # We need to handle anchors in the path (e.g. file.md#section)
        file_path=$(echo "$full_path" | cut -d'#' -f1)
        
        if [ ! -f "$file_path" ] && [ ! -d "$file_path" ]; then
            echo "  ❌ Broken link in $(basename "$file"): $path"
            EXIT_CODE=1
        fi
    done <<< "$links"

done < <(find "$CONTRACTS_DIR" -name "*.md")

if [ $EXIT_CODE -eq 0 ]; then
    echo "  ✅ No broken links found."
else
    exit 1
fi
