# AGENTS.md

Agent guide for working effectively in the Compass codebase.

## Project Overview

**Compass** is a local-first reconciliation engine that turns raw signal (transcripts, notes) into explicit decisions. It implements a controller pattern with deterministic state transitions:

1. **Ingest**: Extract candidates from transcripts using markers
2. **Evaluate**: Score candidates against constraints
3. **Decide**: Record human decisions with reasoning
4. **Report**: Generate daily summaries

**Storage location**: `~/.compass/`

**Philosophy**: Algorithms that govern structure preserve judgment. Non-deterministic creativity is acceptable at the edges; determinism is mandatory at state transitions.

## Project Structure

```
compass/
├── cmd/compass/          # CLI commands (cobra)
│   ├── main.go          # Root command and entry point
│   ├── thread.go        # Thread lifecycle management (CRUD, plans, linked objects)
│   ├── ingest.go        # Extract candidates from transcripts or freeform text
│   ├── freeform_review.go # TUI for reviewing freeform proposals
│   ├── eval.go          # Evaluate candidates against constraints
│   ├── decide.go        # Record human decisions
│   ├── inbox.go         # TUI for reviewing evaluated candidates
│   ├── view.go          # View candidate details
│   └── report.go        # Generate daily reports
├── internal/
│   ├── models/          # Core data structures (Candidate, FreeformCapture, CandidateProposal)
│   ├── threads/         # Thread Definition v0: Thread, Plan, PlanStep, LinkedObject models + storage
│   ├── extract/         # Marker-based extraction from transcripts
│   ├── freeform/        # Freeform text ingestion and proposal generation
│   ├── engine/          # Constraint evaluation engine
│   ├── reconcile/       # Controller pattern implementation
│   ├── storage/         # File-backed persistence layer (candidates, constraints, inbox)
│   └── tui/             # (empty placeholder)
├── docs/
│   ├── EXTRACTION.md    # Extraction grammar specification
│   └── THREAD_MODEL.md  # Thread Definition v0, Plans, and Linked Objects
├── IMPLEMENTATION.md    # Plans & Linked Objects v0 implementation guide
└── notes/               # Project notes, PRD, session summaries
```

## Essential Commands

### Build and Run

```bash
# Build the binary
go build -o compass ./cmd/compass

# Run tests (all pass)
go test ./...

# Run tests with verbose output
go test ./... -v

# Build and install to $GOPATH/bin
go install ./cmd/compass
```

### Using Compass

**Marker-based ingestion** (traditional):

```bash
# Extract candidates from transcripts
compass ingest --transcripts ~/notes/
compass ingest --file ~/notes/2025-12-29.txt
```

**Freeform ingestion** (v0):

```bash
# Ingest unstructured text from file or stdin
compass ingest --freeform ~/notes/memo.txt
echo "IDEA: Store everything locally" | compass ingest --freeform -

# Review proposed candidates from freeform capture
compass freeform-review <capture_id>
```

**Generator ingestion** (proposals from analysis tools):

```bash
# Ingest generator output JSON (direct to candidates, no review stage)
compass ingest --generator proposals.json

# Pipe from generator or other tools
generator generate code.txt | compass ingest --generator -
```

**Core workflow**:

```bash
# Evaluate candidates against constraints
compass eval              # Evaluate new candidates
compass eval --all        # Re-evaluate all
compass eval --dry-run    # Show what would be evaluated

# Review candidates in TUI
compass inbox

# View candidate details
compass view <id>         # Full or partial ID

# Record a decision
compass decide <id> pass  "Too much ops overhead"
compass decide <id> keep  "Fits local-first philosophy"
compass decide <id> try
compass decide <id> watch

# Generate reports
compass report --today
compass report --all
compass report --save     # Save to reports/YYYY-MM-DD.md

# General help
compass --help
compass <command> --help
```

---

## Thread Management (v0)

Compass now supports **Threads** — durable containers of work with optional **Plans** and **Linked Objects**. This preserves Compass's genericity while enabling domain-specific workflow tracking.

### Core Concepts

**Thread**: A first-class work unit with intent, current position, open questions, next action, and optional blockers.

**Linked Object**: An external domain entity linked to a thread (candidate, document, repo, plan, etc.). Threads don't own their internals; they reference them.

**Plan**: A hypothesis about steps required to close a thread. Plans are optional, revisable, and non-authoritative (they describe belief, not mandate).

**Plan Step**: Individual step within a plan with status tracking (pending, done, skipped).

### Creating and Managing Threads

```bash
# Create a new thread
compass thread create --name "Explore Stripe job" \
  --description "Evaluate infrastructure role" \
  --category objective \
  --intent "Determine fit and interest" \
  --current-position "Initial research phase" \
  --open-question "What is the team structure?" \
  --next-action "Schedule intro call"

# List all threads
compass thread list

# Show thread details with notes
compass thread show THREAD-06

# Add a note to thread history
compass thread note THREAD-06 "Contacted recruiter via LinkedIn"

# Change thread status (active, paused_waiting, blocked, closed, etc.)
compass thread status THREAD-06 paused_waiting
```

### Managing Plans

Plans express hypothesized closure steps without automation:

```bash
# Create a plan for a thread
compass thread plan create THREAD-06 "Close job opportunity loop"

# List plans for a thread
compass thread plan list THREAD-06

# Change plan status (draft → active → obsolete)
compass thread plan status THREAD-06 <plan_id> active

# Add steps to a plan
compass thread plan step add THREAD-06 <plan_id> "Research company"
compass thread plan step add THREAD-06 <plan_id> "Tailor resume and cover letter"
compass thread plan step add THREAD-06 <plan_id> "Submit application"

# List plan steps
compass thread plan step list THREAD-06 <plan_id>

# Update step status (pending → done | skipped)
compass thread plan step status THREAD-06 <plan_id> <step_id> done
```

**Plan Invariants**:
- Exactly one active plan per thread (v0)
- Plans do NOT directly create Next Actions
- Plans do NOT enforce execution
- Plans MAY be replaced or marked obsolete without affecting thread history

### Managing Linked Objects

Link external entities to threads to preserve thread genericity:

```bash
# Link a candidate to a thread
compass thread link add THREAD-06 candidate candidate-042

# Link a document
compass thread link add THREAD-06 document stripe-job-posting

# Link a plan (plans are also linked objects)
compass thread link add THREAD-06 plan <plan_id>

# List all linked objects for a thread
compass thread link list THREAD-06
```

**Supported object types**:
- `candidate` — Job candidate or person
- `document` — File, webpage, or reference
- `event` — Calendar event or meeting
- `invoice` — Financial record
- `external_id` — Reference to external system (Jira, etc.)
- `repo` — Repository or PR
- `plan` — Plans linked to thread for closure tracking

**Linked Object Invariants**:
- Threads MAY have zero or more linked objects
- Removing a link does NOT delete the object
- Thread logic MUST NOT depend on object internals (genericity preserved)

### Example Workflow

```bash
# 1. Create a thread for a job opportunity
compass thread create --name "Stripe Infrastructure Role" \
  --category objective \
  --intent "Evaluate infrastructure engineer role at Stripe" \
  --current-position "Initial discovery" \
  --open-question "What is the team structure?" \
  --open-question "Is remote flexible?" \
  --next-action "Schedule intro call with recruiter"

# 2. Link a candidate record
compass thread link add THREAD-07 candidate stripe-cand-042

# 3. Link the job posting document
compass thread link add THREAD-07 document stripe-job-posting

# 4. Create a plan for closure
compass thread plan create THREAD-07 "Close Stripe application loop"

# 5. Add steps to the plan
compass thread plan step add THREAD-07 <plan_id> "Research team and company culture"
compass thread plan step add THREAD-07 <plan_id> "Tailor resume for infrastructure focus"
compass thread plan step add THREAD-07 <plan_id> "Submit application"
compass thread plan step add THREAD-07 <plan_id> "Follow up in 7 days if no response"

# 6. Activate the plan
compass thread plan status THREAD-07 <plan_id> active

# 7. Update plan steps as you progress
compass thread plan step status THREAD-07 <plan_id> <step1_id> done
compass thread plan step status THREAD-07 <plan_id> <step2_id> done
compass thread plan step status THREAD-07 <plan_id> <step3_id> done

# 8. Add notes to thread as context builds
compass thread note THREAD-07 "Application submitted on 2026-01-20"

# 9. When closed, mark thread as done
compass thread status THREAD-07 closed
```

## Ingestion Methods

Compass supports three ingestion workflows:

### 1. Marker-Based Ingestion (Traditional)

Use explicit markers (`IDEA:`, `TODO:`, `TRY:`, `KEEP:`) in plain text files. Candidates are extracted immediately and deterministically.

**When to use**: Structured notes, well-organized transcripts, pre-edited content.

**Workflow**:
```bash
compass ingest --file transcript.txt  # Extract marked candidates
compass eval                           # Score them
compass inbox                          # Review in TUI
```

### 2. Freeform Ingestion (v0)

Ingest unstructured text without pre-existing markers. Compass:
1. **Captures** the text verbatim (immutable record)
2. **Analyzes** structure (paragraphs, themes, potential markers)
3. **Proposes** candidates from detected markers or structural hints
4. **Reviews** proposals interactively in TUI
5. **Accepts** proposals that convert to standard candidates

**When to use**: Voice transcripts, unedited notes, rapid thought capture, exploration.

**Workflow**:
```bash
echo "Store locally, not in cloud" | compass ingest --freeform -
# ↓ Creates a capture and generates proposals
compass freeform-review <capture_id>  # Accept/reject proposals interactively
compass eval                           # Score accepted proposals
compass inbox                          # Review in TUI
```

**Key invariant**: Freeform ingestion **never auto-decides** and **never auto-accepts** proposals. All conversions require explicit human approval.

**Safety by design** (see `notes/prd/freeform_ingestion_prd_v0.md` Appendix A):
- No silent disambiguation
- All transformations are observable
- Original text is immutable
- No special authority given to any input source

### 3. Generator Ingestion (Proposals from Analysis Tools)

Accept JSON proposals from the generator or other analysis tools. Generator proposals flow directly to candidates (no intermediate review stage, since generator is deterministic and neutral).

**When to use**: Proposals from code analysis, tooling output, automated recommendations.

**Workflow**:
```bash
generator generate code.txt | compass ingest --generator -
# ↓ Direct candidates (already vetted by generator's neutral phrasing)
compass eval                # Score them
compass inbox              # Review in TUI
```

**Key principle**: Generator output is **deterministic and neutral** (never "should", "must", "critical"). Compass deduplicates, evaluates, and humans decide.

**Example end-to-end**:
```bash
# Analyze codebase structure
generator generate ./src/ > proposals.json

# Ingest proposals
compass ingest --generator proposals.json

# Evaluate against policy
compass eval

# Review decisions
compass inbox
```

---

## Core Concepts

### Candidate Lifecycle

1. **New** → Created during ingestion
2. **Evaluated** → Scored against constraints
3. **Decided** → Human decision recorded

### Candidate Structure

```go
type Candidate struct {
    ID         string      // Content-addressed (sha256 of kind+title+body, 16 chars)
    Kind       Kind        // idea, todo, try, keep
    Source     string      // "transcript"
    Title      string
    Body       string
    Evidence   []string    // Title + first 2 body lines
    CreatedAt  time.Time
    Status     Status      // new, evaluated, decided
    Provenance *Provenance // source_file, start_line, end_line
    Evaluation *Evaluation // score, reasons, tags, constraints_hash
    Decision   *Decision   // value, note, decided_at
}
```

### Decision Values

- **pass**: Explicitly drop/ignore
- **keep**: Keep as future building block
- **try**: Schedule an experiment
- **watch**: Monitor, don't act yet

### Freeform Capture & Proposal Structures

**FreeformCapture** (immutable record):
```go
type FreeformCapture struct {
    ID        string    // Content-addressed: sha256(source + text)[:16]
    Source    string    // "voice", "note", "memo", etc.
    SourceRef string    // Human-readable source reference
    Text      string    // Verbatim input text (never modified)
    CreatedAt time.Time
    CharCount int
}
```

**CandidateProposal** (suggested extraction):
```go
type CandidateProposal struct {
    ID             string      // Content-addressed: sha256(capture_id + kind + title + body)[:16]
    CaptureID      string      // Reference to parent capture
    Kind           Kind        // idea, todo, try, keep (from explicit marker or heuristic)
    Title          string
    Body           string
    Confidence     float64     // 0.0-1.0 (1.0 = explicit marker, <1.0 = heuristic)
    Reason         string      // Why this proposal was generated ("Explicit IDEA marker", "Structural hint", etc.)
    TextSpan       TextSpan    // Character range in original capture
    Status         ProposalStatus  // proposed, accepted, rejected, merged
    CreatedAt      time.Time
}
```

**TextSpan** (points back to source):
```go
type TextSpan struct {
    StartChar int  // Character offset in capture text
    EndChar   int  // Inclusive end offset
}
```

**ProposalStatus** workflow:
- **proposed**: Initial state after creation
- **accepted**: Human approved; will convert to Candidate
- **rejected**: Human declined; discarded
- **merged**: Accepted proposal converted to Candidate (immutable afterward)

### Extraction Grammar

Candidates are extracted from `.txt` files using **marker-based extraction**:

```
IDEA: <title>
<body lines>
<blank line or next marker>

TODO: <title>
<body>

TRY: <title>
<body>

KEEP: <title>
<body>
```

**Markers are case-insensitive**: `IDEA:`, `idea:`, `Idea:` all work.

**Regex**: `(?i)^(IDEA|TODO|TRY|KEEP):\s*(.+)$`

**Body collection**: Everything after marker until blank line or next marker.

**ID generation**: Content-addressed via `sha256(kind + "\n" + title + "\n" + body)`, normalized (trim whitespace, collapse multiple spaces), truncated to 16 hex chars.

See `docs/EXTRACTION.md` for full specification.

### Storage Layout

```
~/.compass/
├── inbox.jsonl              # Append-only ingest events (audit trail)
├── candidates/
│   └── <id>.json           # One file per candidate (canonical state)
├── freeform/                # Freeform text captures and proposals
│   ├── captures/
│   │   └── <capture_id>.json    # Verbatim capture from text (immutable)
│   └── proposals/
│       └── <proposal_id>.json   # Suggested candidate extraction from capture
├── constraints/
│   └── active.json         # Current policy (positive, negative, block)
├── reports/
│   └── YYYY-MM-DD.md       # Daily reports
└── logs/                   # (placeholder)
```

### Constraint Evaluation

Constraints are defined in `~/.compass/constraints/active.json`:

```json
{
  "positive": [
    {
      "id": "local_first",
      "weight": 15,
      "description": "Aligns with local-first philosophy",
      "match": ["local", "offline", "file-based"]
    }
  ],
  "negative": [
    {
      "id": "ops_heavy",
      "weight": -20,
      "description": "Requires significant operational overhead",
      "match": ["kubernetes", "cluster", "distributed"]
    }
  ],
  "block": [
    {
      "id": "out_of_scope",
      "weight": 0,
      "description": "Outside project scope",
      "match": ["web scraping", "blockchain"]
    }
  ]
}
```

**Scoring**:
- Base score: 50
- Add/subtract weights from matched constraints
- Clamp to 0-100
- Blocked candidates: score = 0, auto-decided as "pass"

**Matching**: Case-insensitive substring search in title, body, and evidence.

**Reasons**: Top 3 matched constraints by weight magnitude.

**Tags**: Matched constraint IDs.

### Controller Pattern (Reconciliation)

The reconciler ensures candidates move through states according to invariants:

1. All new candidates should become evaluated
2. Blocked candidates should be auto-decided as pass
3. Re-evaluation happens when policy hash changes

**Idempotency**: Running eval twice produces the same result.

## Code Conventions

### Go Version

- **Required**: Go 1.23.0+
- **Current**: go1.25.5 darwin/arm64 (on this machine)

### Dependencies

- **CLI**: `github.com/spf13/cobra` v1.8.1
- **TUI**: `github.com/charmbracelet/bubbletea` v1.2.4, `bubbles` v0.20.0, `lipgloss` v1.0.0
- No external AI/LLM dependencies in main codebase

### File Organization

- **Commands**: Each command is a separate file in `cmd/compass/`
- **Internal packages**: Domain logic is in `internal/`
- **Storage**: File-backed, JSON for candidates/policy, JSONL for append-only logs
- **Tests**: Co-located with implementation (`*_test.go`)

### Naming Conventions

- **Packages**: Single word, lowercase (e.g., `models`, `extract`, `engine`)
- **Files**: Lowercase with underscores (e.g., `models_test.go`)
- **Types**: PascalCase (e.g., `Candidate`, `Evaluation`)
- **Functions**: PascalCase for exported, camelCase for internal
- **Constants**: PascalCase with type prefix (e.g., `StatusNew`, `DecisionPass`)

### Error Handling

- Return errors, don't panic
- Use descriptive error messages
- Continue processing on non-critical errors (e.g., corrupted candidate files during bulk load)
- Storage operations use mutex locks (`sync.RWMutex`)

### Testing

- **Pattern**: Table-driven tests
- **Coverage**: Core logic (models, extract, engine, reconcile) has tests
- **Test data**: Use in-memory temp files or fixtures
- **Test names**: `Test<Function>_<Behavior>` (e.g., `TestGenerateID_Stable`)

## Important Patterns

### Content-Addressed IDs

IDs are deterministic and based on content:

```go
// ID = sha256(kind + "\n" + title + "\n" + body)
id := models.GenerateID(kind, title, body)
```

Normalization ensures whitespace variations don't create duplicates.

### Append-Only Inbox

`inbox.jsonl` is an audit trail. Each ingest appends an event, even if the candidate already exists. This preserves provenance history.

### Candidate Updates Are Atomic

When evaluating or deciding, load the candidate, modify it, and save it back. The file is the source of truth.

```go
c, _ := store.LoadCandidate(id)
c.Evaluation = engine.Evaluate(c)
c.Status = models.StatusEvaluated
store.SaveCandidate(c)
```

### Policy Hash Tracking

`evaluation.constraints_hash` tracks which policy version was used. Re-evaluation happens when the hash changes.

### TUI Implementation

Uses `bubbletea` for the inbox command. Controls:
- `j/k`: Move up/down
- `p/k/t/w`: Decision shortcuts (pass/keep/try/watch)
- `enter`: View details
- `q`: Quit

### Freeform Review TUI

Used by `compass freeform-review <capture_id>` to interactively accept/reject proposals:

- `j/k`: Navigate proposals
- `a`: Accept proposal (will convert to candidate)
- `r`: Reject proposal (discard)
- `enter`: Accept current proposal
- `q`: Quit and exit

**Accepted proposals are immediately**:
1. Marked with status "accepted"
2. Saved to `~/.compass/freeform/proposals/<id>.json`
3. Converted to standard candidates (which then flow through eval → inbox)
4. Event `candidate.accepted` emitted to event bus

**Rejected proposals**:
1. Marked with status "rejected"
2. Saved for reference/audit trail
3. Never reach evaluation or decisions

**Workflow**:
```bash
# Step 1: Ingest creates capture + proposals, shows summary
compass ingest --freeform memo.txt
# Output: Capture abc123def456 with 3 proposals detected

# Step 2: Review proposals interactively
compass freeform-review abc123def456
# TUI shows each proposal with title, confidence, reason

# Step 3: Accept/reject each one; accepted proposals auto-convert to candidates

# Step 4: Continue normal workflow
compass eval && compass inbox
```

## Important Gotchas

### Deduplication

Same content (kind + title + body) produces the same ID. If you ingest the same candidate from different files:
- Only one canonical candidate exists in `candidates/<id>.json`
- Each ingest appends to `inbox.jsonl` (audit trail)
- Provenance reflects most recent source

### Case-Insensitive Markers

Extraction accepts `IDEA:`, `idea:`, `Idea:`, etc. The regex is `(?i)^(IDEA|TODO|TRY|KEEP):\s*(.+)$`.

### Blank Lines End Bodies

A blank line terminates the body of a candidate. This is intentional for clean separation.

### Blocked Candidates Auto-Decide

When a candidate matches a block constraint, the reconciler automatically decides it as "pass". The human doesn't see it in the inbox.

### Policy Changes Trigger Re-Evaluation

Changing `constraints/active.json` changes the policy hash. Re-run `compass eval` to re-score candidates.

### Partial ID Matching

Commands like `view` and `decide` accept partial IDs (prefixes). If multiple candidates match, an error is returned.

### Storage Is Local-First

Everything is in `~/.compass/`. No cloud, no database, no network calls. This is a core principle.

### Freeform Captures Are Immutable

Once captured, the original text in `~/.compass/freeform/captures/<id>.json` is never modified. Structural analysis and proposals are stored separately. This ensures:
- You always have the original input
- Analysis can be re-done with different heuristics
- Audit trail is complete and reversible

### Freeform Proposals Never Auto-Accept

Proposals are **always** in a "proposed" state until explicitly accepted by human review. Even if confidence is 1.0 (explicit marker), acceptance requires interactive confirmation. This is a permanent invariant (see `notes/prd/freeform_ingestion_prd_v0.md` Appendix A).

### Freeform Never Auto-Decide

Freeform workflow never skips stages:
- Never auto-evaluates proposals
- Never auto-decides accepted proposals
- Never creates blocked/filtered candidates

All proposals must flow through the standard pipeline: Review → Eval → Inbox → Decide.

### Confidence Scores Indicate Detection Method, Not Authority

Confidence in a proposal reflects **how it was detected**, not its importance or correctness:
- **1.0**: Explicit marker found (e.g., "IDEA: ...")
- **0.9**: Strong structural hint (paragraph + capitalization pattern)
- **<0.9**: Weak hint (single keyword, uncertain context)

All proposals are equally authoritative once approved by human review.

### Unit Tests

All core packages have tests:
- `internal/models`: ID generation, normalization, validation
- `internal/extract`: Marker parsing, body collection, evidence building
- `internal/engine`: Constraint matching, scoring, blocking
- `internal/reconcile`: Idempotency, state transitions, auto-decisions

### Running Tests

```bash
# All tests (fast, cached)
go test ./...

# Verbose output
go test ./... -v

# Specific package
go test ./internal/models -v

# With race detector
go test ./... -race
```

### Test Coverage

Core logic is well-tested. TUI and command wiring are not (manual testing).

## Common Tasks

### Adding a New Marker

1. Add to `models.Kind` enum in `internal/models/models.go`
2. Update `parseKind()` in `internal/extract/extract.go`
3. Update marker regex pattern if needed
4. Update `docs/EXTRACTION.md`
5. Add test cases

### Adding a New Constraint

Edit `~/.compass/constraints/active.json`:

```json
{
  "positive": [
    {
      "id": "new_constraint",
      "weight": 10,
      "description": "Why this is good",
      "match": ["keyword1", "keyword2"]
    }
  ]
}
```

Run `compass eval` to re-evaluate candidates.

### Adding a New Command

1. Create `cmd/compass/<command>.go`
2. Define cobra command with `Use`, `Short`, `Long`, `RunE`
3. Register with `rootCmd.AddCommand()` in `init()`
4. Implement `run<Command>()` function
5. Update `compass --help` output

### Debugging Extraction

Create a test transcript:

```
IDEA: Test extraction
This is the body.
It continues here.

TODO: Another item
```

Run:

```bash
compass ingest --file test.txt
compass inbox  # Review extracted candidates
```

### Working with Freeform Ingestion

**Ingesting voice transcripts or unstructured notes**:

```bash
# From file
compass ingest --freeform transcript.txt

# From stdin (pipe or redirect)
echo "IDEA: Simplify UI components" | compass ingest --freeform -
cat notes.txt | compass ingest --freeform -
```

**After ingestion**, review the output to find the capture ID:
```
Capture ID: abc123def456
Structure: 3 paragraphs, 2 potential markers
Proposals: 2 candidates suggested
```

**Review proposals in TUI**:
```bash
compass freeform-review abc123def456
# Interactive review: accept (a), reject (r), quit (q)
```

**Expected workflow after review**:
```bash
compass eval              # Score accepted proposals (they're now candidates)
compass inbox             # Review in main TUI
compass decide <id> keep "Good idea to implement"
```

**Debugging freeform captures**:
```bash
# View capture metadata
cat ~/.compass/freeform/captures/<capture_id>.json | jq

# View proposals for a capture
cat ~/.compass/freeform/proposals/*.json | jq 'select(.capture_id == "abc123...")'

# Check which became candidates
ls ~/.compass/candidates/ | head -5
cat ~/.compass/candidates/<some_id>.json | jq '.provenance'  # Shows source
```

### Inspecting Storage

```bash
# View candidate file
cat ~/.compass/candidates/<id>.json | jq

# View inbox (audit trail)
cat ~/.compass/inbox.jsonl | jq

# View policy
cat ~/.compass/constraints/active.json | jq

# List all candidates
ls ~/.compass/candidates/
```

## Architecture Principles

### Determinism

- Same input → same output
- IDs are content-addressed
- Evaluation is pure function of (candidate, policy)
- No timestamps in ID generation

### Local-First

- No network calls
- No cloud dependencies
- File-based storage
- Works offline

### Controller Pattern

- Reconciler ensures invariants hold
- Idempotent operations
- State transitions are explicit
- Append-only audit trail

### Separation of Concerns

- **Extract**: Pure parsing, no decisions
- **Engine**: Pure scoring, no storage
- **Reconcile**: Orchestration, enforces invariants
- **Storage**: Persistence, no business logic
- **Commands**: Wiring, user interaction

### Governance Over Intelligence

From the PRD:

> Algorithms that decide replace judgment.  
> Algorithms that govern structure preserve judgment.

Compass is a governance tool, not a decision-making AI. The human decides; Compass structures and tracks.

## Related Concepts

### Agent Runner (Future)

The `notes/prd/compass_agent_runner_v0.md` describes a future component that:
- Invokes agents with constrained goals
- Enforces output contracts
- Validates and canonicalizes proposed changes
- Produces append-only events

This is **not yet implemented**. The current system ingests from static transcript files.

### Letta Integration

The `.letta/` directory suggests integration with Letta (agent framework). This is not yet wired into the main Compass workflow.

## Tips for Agents

1. **Read before editing**: Always view files first, especially to understand exact whitespace and structure.

2. **Run tests after changes**: `go test ./...` is fast and catches regressions.

3. **Respect determinism**: Don't add randomness, timestamps in IDs, or non-reproducible behavior to core logic.

4. **Follow existing patterns**: Look at similar code (e.g., other commands) before adding new features.

5. **Check storage after operations**: Use `cat ~/.compass/candidates/<id>.json | jq` to verify changes.

6. **Use exact error messages**: If a command fails, read the full error output. Storage errors often indicate missing directories or permissions.

7. **Understand the lifecycle**: New → Evaluated → Decided. Don't skip states or create invalid transitions.

8. **Policy is external**: Don't hardcode constraint logic. Load from `constraints/active.json`.

9. **Candidates are immutable once decided**: Don't modify evaluation or decision fields after they're set (unless explicitly re-evaluating).

10. **The binary is local**: `./compass` is the built binary. Use it for manual testing.

## Documentation

- **Extraction spec**: `docs/EXTRACTION.md` - Full grammar and examples
- **PRD**: `notes/prd/compass_agent_runner_v0.md` - Design philosophy
- **Session notes**: `notes/session_summaries/` - Development history
- **This file**: `AGENTS.md` - You are here

## Quick Reference

| Command | Purpose |
|---------|---------|
| `go build -o compass ./cmd/compass` | Build binary |
| `go test ./...` | Run all tests |
| `compass ingest --file <path>` | Extract candidates (marker-based) |
| `compass ingest --freeform <path>` | Ingest unstructured text |
| `compass ingest --generator <path>` | Ingest generator output JSON |
| `compass freeform-review <id>` | Review freeform proposals in TUI |
| `compass eval` | Evaluate new candidates |
| `compass inbox` | Review in TUI |
| `compass decide <id> <decision>` | Record decision |
| `compass view <id>` | View candidate details |
| `compass report --today` | Generate report |

| Status | Meaning |
|--------|---------|
| `new` | Extracted, not yet evaluated |
| `evaluated` | Scored against constraints |
| `decided` | Human decision recorded |

| Decision | Meaning |
|----------|---------|
| `pass` | Drop/ignore |
| `keep` | Future building block |
| `try` | Schedule experiment |
| `watch` | Monitor, don't act |

| ProposalStatus | Meaning |
|---|---|
| `proposed` | Initial state after freeform capture |
| `accepted` | Human approved; will convert to Candidate |
| `rejected` | Human declined; discarded |
| `merged` | Converted to Candidate (immutable) |

| Storage Path | Purpose |
|--------------|---------|
| `~/.compass/inbox.jsonl` | Append-only audit trail |
| `~/.compass/candidates/<id>.json` | Canonical state |
| `~/.compass/freeform/captures/<id>.json` | Immutable original text captures |
| `~/.compass/freeform/proposals/<id>.json` | Proposed candidates from freeform |
| `~/.compass/constraints/active.json` | Policy |
| `~/.compass/reports/<date>.md` | Daily reports |

---

**Last updated**: 2026-01-04  
**Go version**: 1.23.0+  
**Project status**: Functional v0 (marker-based + freeform ingestion v0), active development
