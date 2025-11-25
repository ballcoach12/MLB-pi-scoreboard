#!/bin/bash

# dependency-graph.sh
# Generates a DOT file representing dependencies between features based on links.

SPECS_DIR="specs"
OUTPUT_FILE="contract-dependencies.dot"

echo "digraph ContractDependencies {" > "$OUTPUT_FILE"
echo "  rankdir=LR;" >> "$OUTPUT_FILE"
echo "  node [shape=box, style=filled, fillcolor=lightblue];" >> "$OUTPUT_FILE"

for feature_dir in "$SPECS_DIR"/*; do
    if [ -d "$feature_dir" ]; then
        feature_name=$(basename "$feature_dir")
        if [[ "$feature_name" == .* ]]; then continue; fi

        # Define node
        echo "  \"$feature_name\";" >> "$OUTPUT_FILE"

        # Find links to other features
        # We look for links containing "specs/XXX" or "../XXX"
        
        grep -r -h "specs/" "$feature_dir" 2>/dev/null | while read -r match; do
            # Extract target feature from path
            # This is a heuristic
            target=$(echo "$match" | grep -o 'specs/[0-9][0-9][0-9]-[a-z0-9-]*' | head -1 | cut -d'/' -f2)
            
            if [ ! -z "$target" ] && [ "$target" != "$feature_name" ]; then
                echo "  \"$feature_name\" -> \"$target\";" >> "$OUTPUT_FILE"
            fi
        done
    fi
done

# Remove duplicates (sort | uniq) is hard inside the loop structure without temp files
# But DOT handles duplicate edges fine (it just draws them multiple times or overlaps)
# To be cleaner, we could post-process.

echo "}" >> "$OUTPUT_FILE"

echo "Dependency graph generated: $OUTPUT_FILE"
echo "Render with: dot -Tpng $OUTPUT_FILE -o dependencies.png"
