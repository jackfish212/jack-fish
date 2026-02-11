#!/bin/bash
# Format Go files after Edit or Write operations

INPUT=$(cat)
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

# Only process .go files
if [[ "$FILE_PATH" == *.go ]]; then
    # Check if gofmt/gofumpt is available
    if command -v gofmt &> /dev/null; then
        gofmt -w "$FILE_PATH" 2>/dev/null
    elif command -v gofumpt &> /dev/null; then
        gofumpt -w "$FILE_PATH" 2>/dev/null
    fi
fi

exit 0
