#!/bin/bash

# track-contracts.sh
# Tracks metadata for contract documents across all features
# Usage: ./track-contracts.sh [options]

set -e

# Configuration
SPECS_DIR="${SPECS_DIR:-specs}"
OUTPUT_FILE="${OUTPUT_FILE:-.specify/contract-metadata.json}"
METADATA_DIR=".specify/metadata"

# Ensure metadata directory exists
mkdir -p "$METADATA_DIR"

# Function to extract metadata from a contract file
extract_metadata() {
    local file="$1"
    local feature_dir=$(dirname $(dirname "$file"))
    local feature_name=$(basename "$feature_dir")
    local filename=$(basename "$file")
    local type="${filename%.md}"
    
    # Get last modified timestamp
    if [[ "$OSTYPE" == "darwin"* ]]; then
        local last_modified=$(stat -f %Sm -t %Y-%m-%dT%H:%M:%S "$file")
    else
        local last_modified=$(date -r "$file" +%Y-%m-%dT%H:%M:%S)
    fi
    
    # Extract version if present (looking for **Version**: X.Y.Z or similar)
    local version=$(grep -i "\*\*Version\*\*" "$file" | head -n 1 | sed -E 's/.*\*\*Version\*\*: *([0-9]+\.[0-9]+\.[0-9]+).*/\1/')
    if [ -z "$version" ]; then
        version="0.1.0" # Default if not found
    fi
    
    # Extract status if present
    local status=$(grep -i "\*\*Status\*\*" "$file" | head -n 1 | sed -E 's/.*\*\*Status\*\*: *(.*)/\1/' | tr -d '\r')
    if [ -z "$status" ]; then
        status="Draft"
    fi
    
    # Count sections (lines starting with ## )
    local section_count=$(grep -c "^## " "$file" || true)
    
    # Construct JSON object
    echo "{
      \"filePath\": \"$file\",
      \"documentType\": \"$type\",
      \"featureName\": \"$feature_name\",
      \"version\": \"$version\",
      \"lastModified\": \"$last_modified\",
      \"status\": \"$status\",
      \"sectionCount\": $section_count
    }"
}

# Main execution
echo "Tracking contract metadata..."
echo "[" > "$OUTPUT_FILE"

first=true

# Find all contract files
find "$SPECS_DIR" -type f -path "*/contracts/*.md" | sort | while read -r file; do
    if [ "$first" = true ]; then
        first=false
    else
        echo "," >> "$OUTPUT_FILE"
    fi
    
    extract_metadata "$file" >> "$OUTPUT_FILE"
done

echo "]" >> "$OUTPUT_FILE"

echo "Metadata tracking complete. Output saved to $OUTPUT_FILE"
