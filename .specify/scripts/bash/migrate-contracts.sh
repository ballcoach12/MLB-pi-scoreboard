#!/bin/bash

# migrate-contracts.sh
# Migrates contract documents to newer versions or formats.
# Usage: ./migrate-contracts.sh [feature_dir] [target_version]

FEATURE_DIR="$1"
TARGET_VERSION="$2"

if [ -z "$FEATURE_DIR" ]; then
    echo "Usage: $0 <feature-directory> [target-version]"
    exit 1
fi

echo "Migrating contracts in $FEATURE_DIR..."

# Example migration: Ensure "Status" header exists
CONTRACTS_DIR="$FEATURE_DIR/contracts"

if [ -d "$CONTRACTS_DIR" ]; then
    for file in "$CONTRACTS_DIR"/*.md; do
        if [ -f "$file" ]; then
            if ! grep -q "^\*\*Status\*\*:" "$file"; then
                echo "  Migrating $file: Adding Status header..."
                # Insert Status after Phase
                sed -i '/^\*\*Phase\*\*:/a **Status**: Draft' "$file"
            fi
            
            # Example: Rename "External API Integrations" to "External API Contracts"
            if grep -q "## External API Integrations" "$file"; then
                 echo "  Migrating $file: Renaming API section..."
                 sed -i 's/## External API Integrations/## External API Contracts/' "$file"
            fi
        fi
    done
fi

echo "Migration complete."
