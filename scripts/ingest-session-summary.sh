#!/bin/bash
# ingest-session-summary.sh
# Extracts Next Actions from session summaries and ingests into Compass
#
# Usage: ./ingest-session-summary.sh [file.md]
#        ./ingest-session-summary.sh --all

set -euo pipefail

COMPASS_DIR="${COMPASS_DIR:-$HOME/.compass}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
COMPASS_BIN="${SCRIPT_DIR}/../compass"
SUMMARIES_DIR="${SCRIPT_DIR}/../notes/session_summaries"

# Extract TODO markers from a session summary markdown file
extract_todos() {
    local file="$1"
    local date
    date=$(basename "$file" .md)
    
    # Extract lines between "## Next Actions" and next "##" heading
    # Convert "- [ ] task" to "TODO: task"
    awk '
        /^## Next Actions/ { capture=1; next }
        /^## / && capture { capture=0 }
        capture && /^- \[ \]/ {
            sub(/^- \[ \] /, "")
            print "TODO: " $0
            print "From session summary " FILENAME
            print ""
        }
    ' FILENAME="$date" "$file"
}

# Process a single file
process_file() {
    local file="$1"
    local tmpfile
    tmpfile=$(mktemp)
    
    extract_todos "$file" > "$tmpfile"
    
    if [ -s "$tmpfile" ]; then
        echo "Processing: $file"
        "$COMPASS_BIN" ingest --file "$tmpfile"
    else
        echo "No Next Actions found in: $file"
    fi
    
    rm -f "$tmpfile"
}

# Main
if [ "${1:-}" = "--all" ]; then
    for f in "$SUMMARIES_DIR"/*.md; do
        [ -f "$f" ] && process_file "$f"
    done
elif [ -n "${1:-}" ]; then
    process_file "$1"
else
    echo "Usage: $0 [file.md | --all]"
    echo ""
    echo "Examples:"
    echo "  $0 notes/session_summaries/2025-12-30.md"
    echo "  $0 --all"
    exit 1
fi
