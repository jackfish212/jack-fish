#!/bin/bash
# Save session content to .specstory/claude/<date>/session_<id>.md

INPUT=$(cat)
SESSION_ID=$(echo "$INPUT" | jq -r '.session_id // "unknown"')
EVENT_DATE=$(date +%Y-%m-%d)

# Create directory for today's sessions
SESSION_DIR="$CLAUDE_PROJECT_DIR/.specstory/claude/$EVENT_DATE"
mkdir -p "$SESSION_DIR"

# Save session with timestamp
SESSION_FILE="$SESSION_DIR/session_${SESSION_ID}.md"
TIMESTAMP=$(date '+%Y-%m-%d %H:%M:%S')

cat > "$SESSION_FILE" << EOF
# Session: $SESSION_ID
Date: $TIMESTAMP
Event: $(echo "$INPUT" | jq -r '.hook_event_name // "unknown"')

---
EOF

# Append the full event data as JSON for reference
echo "$INPUT" | jq '.' >> "$SESSION_FILE"

exit 0
