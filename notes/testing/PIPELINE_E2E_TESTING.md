# Pipeline End-to-End Testing Guide

This guide walks you through testing the complete pipeline:

```
[agent output] → agent-runner → evaluator → compass decide → compass state
                 (validate)     (decide)    (reconcile)      (authority)
```

## Prerequisites

Build all tools:

```bash
cd ~/repos/github.com/kamiquasi/tools

# Build agent-runner
cd agent-runner && go build -o agent-runner . && cd ..

# Build evaluator
cd evaluator && go build -o evaluator . && cd ..

# Build compass
cd compass && go build -o compass ./cmd/compass && cd ..
```

---

## Test 1: Quick Smoke Test (5 min)

**Goal:** Verify the pipeline works end-to-end with minimal input.

### Step 1: Create agent output

```bash
cat > /tmp/agent_output.json << 'EOF'
[
  {
    "kind": "idea",
    "title": "Add dark mode to compass TUI",
    "body": "The compass inbox TUI could benefit from a dark mode toggle for late-night reviews."
  },
  {
    "kind": "todo",
    "title": "Write pipeline integration tests",
    "body": "Create automated tests that exercise the full agent-runner → evaluator → compass decide flow."
  }
]
EOF
```

### Step 2: Run agent-runner (validation)

```bash
cd ~/repos/github.com/kamiquasi/tools/agent-runner
./agent-runner validate /tmp/agent_output.json --source "smoke-test" > /tmp/validated.json
cat /tmp/validated.json | jq .
```

**Expected:** 2 accepted, 0 rejected, content-addressed IDs generated.

### Step 3: Create evaluator config

```bash
cat > /tmp/eval_config.yaml << 'EOF'
name: smoke-test
version: v1
rules:
  allow_kinds: [idea, todo, try, keep]
limits:
  max_title_length: 200
  max_body_length: 2000
EOF
```

### Step 4: Run evaluator (decision gate)

```bash
cd ~/repos/github.com/kamiquasi/tools/evaluator
./evaluator run /tmp/validated.json --config /tmp/eval_config.yaml > /tmp/decisions.json
cat /tmp/decisions.json | jq .
```

**Expected:** 2 decisions, all "pass" (no blocking rules).

### Step 5: Run compass decide (reconciliation)

```bash
cd ~/repos/github.com/kamiquasi/tools/compass
./compass decide --file /tmp/decisions.json --dry-run
```

**Expected:** Shows 2 errors (candidates don't exist in compass yet).

> **Note:** This is expected! The candidates need to be in compass first. This test verifies the pipeline tooling works.

---

## Test 2: Focus Mode Flow (10 min)

**Goal:** Test mode-based filtering where only TODOs pass through.

### Step 1: Create mixed agent output

```bash
cat > /tmp/mixed_output.json << 'EOF'
[
  {
    "kind": "idea",
    "title": "Build a CLI for habit tracking",
    "body": "A simple habitica-like CLI that tracks daily habits and streaks."
  },
  {
    "kind": "todo",
    "title": "Fix the inbox scroll bug",
    "body": "The inbox TUI sometimes jumps to the wrong position when scrolling fast."
  },
  {
    "kind": "try",
    "title": "Experiment with bubbletea viewports",
    "body": "Try using bubbletea's viewport component for better scroll handling."
  },
  {
    "kind": "todo",
    "title": "Add --verbose flag to compass eval",
    "body": "Show detailed constraint matching output when --verbose is passed."
  }
]
EOF
```

### Step 2: Validate with agent-runner

```bash
cd ~/repos/github.com/kamiquasi/tools/agent-runner
./agent-runner validate /tmp/mixed_output.json --source "focus-test" > /tmp/mixed_validated.json
echo "Validated $(jq '.accepted' /tmp/mixed_validated.json) candidates"
```

### Step 3: Create focus-mode evaluator config

```bash
cat > /tmp/focus_config.yaml << 'EOF'
name: focus-evaluator
version: v1
rules:
  allow_kinds: [idea, todo, try, keep]
limits:
  max_title_length: 200
  max_body_length: 2000
modes:
  focus:
    allow_kinds: [todo]  # Only TODOs in focus mode
EOF
```

### Step 4: Run evaluator in focus mode

```bash
cd ~/repos/github.com/kamiquasi/tools/evaluator
./evaluator run /tmp/mixed_validated.json --config /tmp/focus_config.yaml --mode focus > /tmp/focus_decisions.json
cat /tmp/focus_decisions.json | jq '{passed, blocked, deferred}'
```

**Expected:** 
- `passed: 2` (the two TODOs)
- `blocked: 2` (the idea and try)

### Step 5: Inspect individual decisions

```bash
cat /tmp/focus_decisions.json | jq '.decisions[] | {title: .candidate_id, decision, reasons}'
```

### Step 6: Dry-run compass decide

```bash
cd ~/repos/github.com/kamiquasi/tools/compass
./compass decide --file /tmp/focus_decisions.json --dry-run --report | jq .
```

---

## Test 3: Simulated Agent Session (15 min)

**Goal:** Simulate a realistic agent output session with edge cases.

### Step 1: Create realistic agent output with edge cases

```bash
cat > /tmp/agent_session.json << 'EOF'
[
  {
    "kind": "IDEA",
    "title": "  Add spell checking to notes  ",
    "body": "Integrate aspell or similar for basic spell checking in markdown files."
  },
  {
    "kind": "todo",
    "title": "Review PR #42",
    "body": "The signal-filter PR needs review before merge."
  },
  {
    "kind": "invalid_kind",
    "title": "This should be rejected",
    "body": "Invalid kind should fail validation."
  },
  {
    "kind": "keep",
    "title": "",
    "body": "Missing title should fail."
  },
  {
    "kind": "try",
    "title": "Test ollama for local summarization",
    "body": "See if ollama can replace cloud APIs for quick text summarization tasks."
  },
  {
    "kind": "idea",
    "title": "Blocked idea with bad keyword",
    "body": "This contains SKIP_ME which should trigger blocking."
  },
  {
    "kind": "todo",
    "title": "Duplicate: Review PR #42",
    "body": "The signal-filter PR needs review before merge."
  }
]
EOF
```

### Step 2: Run agent-runner and observe rejections

```bash
cd ~/repos/github.com/kamiquasi/tools/agent-runner
./agent-runner validate /tmp/agent_session.json --source "agent-session" > /tmp/session_validated.json

echo "=== Summary ==="
jq '{proposed, accepted, rejected, duplicates}' /tmp/session_validated.json

echo -e "\n=== Rejections ==="
jq '.rejections[]? | {title: .input.title, errors: [.errors[].message]}' /tmp/session_validated.json
```

**Expected:**
- Proposed: 7
- Accepted: 4 (normalized IDEA, todo, try, blocked idea)
- Rejected: 2 (invalid_kind, missing title)
- Duplicates: 1 (duplicate todo)

### Step 3: Create evaluator with keyword blocking

```bash
cat > /tmp/session_config.yaml << 'EOF'
name: session-evaluator
version: v1
rules:
  allow_kinds: [idea, todo, try, keep]
  block_keywords: [SKIP_ME, IGNORE, TEST_ONLY]
limits:
  max_title_length: 200
  max_body_length: 2000
  min_body_length: 10
EOF
```

### Step 4: Run evaluator

```bash
cd ~/repos/github.com/kamiquasi/tools/evaluator
./evaluator run /tmp/session_validated.json --config /tmp/session_config.yaml > /tmp/session_decisions.json

echo "=== Decision Summary ==="
jq '{evaluator, passed, blocked, deferred}' /tmp/session_decisions.json

echo -e "\n=== Blocked Decisions ==="
jq '.decisions[] | select(.decision == "block") | {id: .candidate_id[0:8], reasons}' /tmp/session_decisions.json
```

**Expected:** 
- The "SKIP_ME" idea should be blocked
- Other valid candidates should pass

### Step 5: Review full pipeline output

```bash
cd ~/repos/github.com/kamiquasi/tools/compass
./compass decide --file /tmp/session_decisions.json --dry-run --report > /tmp/reconcile_report.json
cat /tmp/reconcile_report.json | jq .
```

### Step 6: View human-readable summary

```bash
./compass decide --file /tmp/session_decisions.json --dry-run
```

---

## Test 4: Integration with Real Compass Data (Advanced)

**Goal:** Test reconciliation against actual compass candidates.

### Step 1: Find existing candidates

```bash
# List some real candidate IDs
ls ~/.compass/candidates/ | head -5 | sed 's/.json//'
```

### Step 2: Create decisions for real candidates

```bash
# Replace these IDs with real ones from your compass
REAL_ID_1=$(ls ~/.compass/candidates/ | head -1 | sed 's/.json//')
REAL_ID_2=$(ls ~/.compass/candidates/ | head -2 | tail -1 | sed 's/.json//')

cat > /tmp/real_decisions.json << EOF
{
  "evaluator": "manual-test@v1",
  "timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "total": 2,
  "passed": 1,
  "blocked": 1,
  "deferred": 0,
  "decisions": [
    {
      "candidate_id": "$REAL_ID_1",
      "decision": "pass",
      "confidence": 0.9,
      "reasons": ["manual test - pass"],
      "evaluator": "manual-test@v1",
      "timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    },
    {
      "candidate_id": "$REAL_ID_2",
      "decision": "block",
      "confidence": 0.8,
      "reasons": ["manual test - block"],
      "evaluator": "manual-test@v1",
      "timestamp": "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    }
  ]
}
EOF
```

### Step 3: Dry-run first (ALWAYS!)

```bash
cd ~/repos/github.com/kamiquasi/tools/compass
./compass decide --file /tmp/real_decisions.json --dry-run
```

### Step 4: Apply if satisfied

```bash
# Only run this if dry-run looks correct!
./compass decide --file /tmp/real_decisions.json --report
```

### Step 5: Verify state changes

```bash
# Check the first candidate
jq '.evaluator_record' ~/.compass/candidates/${REAL_ID_1}.json

# Check the second candidate
jq '.evaluator_record' ~/.compass/candidates/${REAL_ID_2}.json
```

---

## Cleanup

```bash
rm -f /tmp/agent_output.json /tmp/validated.json /tmp/eval_config.yaml /tmp/decisions.json
rm -f /tmp/mixed_output.json /tmp/mixed_validated.json /tmp/focus_config.yaml /tmp/focus_decisions.json
rm -f /tmp/agent_session.json /tmp/session_validated.json /tmp/session_config.yaml /tmp/session_decisions.json
rm -f /tmp/real_decisions.json /tmp/reconcile_report.json
```

---

## Quick Reference

| Tool | Command | Input | Output |
|------|---------|-------|--------|
| agent-runner | `validate <file>` | `[{kind, title, body}]` | `{valid: [...], rejections: [...]}` |
| evaluator | `run <file> --config <yaml>` | agent-runner output | `{decisions: [...]}` |
| compass | `decide --file <file>` | evaluator output | state mutations |

### Exit Codes (compass decide)

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Invalid input |
| 2 | Invariant violation |
| 3 | Partial application |

### Evaluator Gates

| Gate | Meaning |
|------|---------|
| pass | Candidate is eligible for compass |
| block | Candidate is excluded |
| defer | No state change (pending) |

---

## Troubleshooting

**"candidate not found" errors**
- The candidate must exist in `~/.compass/candidates/` before reconciliation
- Use prefix matching (first 8 chars of ID usually work)

**"invalid decision" errors**
- Decision must be exactly: `pass`, `block`, or `defer`
- Check JSON for typos

**Evaluator blocking everything**
- Check your config's `allow_kinds` list
- Verify mode overrides if using `--mode`

**No output from agent-runner**
- Ensure input is a JSON array `[...]`
- Check for empty strings in required fields
