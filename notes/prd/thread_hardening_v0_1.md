# PRD: Thread System Hardening v0.1

## 1. Purpose

Harden the newly introduced Thread Management System by:
- Making threads first-class context carriers across Candidates and Decisions
- Introducing lightweight structure to Thread Notes for better analysis
- Clarifying Thread identity semantics to prevent future architectural drift

This PRD is about preserving architectural integrity as the system scales.

Not about features.
Not about UX.
Not about automation.

About protecting the spine you just built.

---

## 2. Scope

### In Scope

1. Add optional thread_id to:
   - Candidate model
   - Decision model

2. Introduce typed Thread Notes (progress, insight, block, etc.)

3. Define Thread ID invariants and constraints

4. Emit enriched events with thread context

### Out of Scope (Explicit)

- No scheduling
- No prioritization
- No dependency graph
- No agent behavior
- No auto-thread creation
- No UI dashboards

This is structural plumbing only.

---

## 3. Problem Statements

### 3.1 Thread Context Is Currently Isolated

Right now:
- Threads exist
- Candidates exist
- Decisions exist

But:

**Context is implicit, not structural**

This creates:
- weak traceability
- narrative fragmentation
- future coupling pressure

We want:

**Thread as a first-class axis across the entire system**

---

### 3.2 Thread Notes Are Unstructured

Current:
- Content string

This is fine for humans, but weak for:
- Sentinel analysis
- pattern detection
- signal extraction

We want:

**Minimal structure, maximum leverage**

Without turning this into a schema nightmare.

---

### 3.3 Thread IDs Are Sequential Without Semantics

Current:
- THREAD-01, THREAD-02, ...

This is fine for now, but:
- sequence ≠ meaning
- order ≠ importance
- number ≠ identity

We need to:

**Lock the semantic contract before entropy sets in**

Not change implementation.
Just define invariants.

---

## 4. Design Goals

1. Zero cognitive overhead – should feel invisible in daily use
2. No architectural bleed – no layer violations
3. Backward compatible – no breaking changes
4. Cheap to implement – ≤ 1 hour each
5. High future leverage – unlocks Sentinel + Materializer + analytics

---

## 5. Thread Context Propagation

### 5.1 Candidate Model Change

**Current (simplified)**

```go
type Candidate struct {
    ID      string
    Title   string
    Body    string
    // ...
}
```

**Proposed**

```go
type Candidate struct {
    ID       string
    Title    string
    Body     string
    ThreadID *string  // optional
    // ...
}
```

### 5.2 Decision Model Change

**Current**

```go
type Decision struct {
    ID        string
    CandidateID string
    Outcome   string
    // ...
}
```

**Proposed**

```go
type Decision struct {
    ID         string
    CandidateID string
    Outcome    string
    ThreadID   *string  // optional
    // ...
}
```

### 5.3 Semantics

- ThreadID is optional
- No validation that thread exists (Decision Engine remains decoupled)
- No behavior changes
- Purely contextual metadata

---

## 6. Typed Thread Notes

### 6.1 New ThreadNote Model

**Current**

```go
type ThreadNote struct {
    ID        string
    ThreadID  string
    Content   string
    CreatedAt time.Time
    Source    string
}
```

**Proposed**

```go
type ThreadNote struct {
    ID        string
    ThreadID  string
    Type      ThreadNoteType  // new
    Content   string
    CreatedAt time.Time
    Source    string
}
```

### 6.2 ThreadNoteType

```go
type ThreadNoteType string

const (
    NoteProgress ThreadNoteType = "progress"
    NoteInsight  ThreadNoteType = "insight"
    NoteBlock    ThreadNoteType = "block"
    NoteDecision ThreadNoteType = "decision"
    NoteMeta     ThreadNoteType = "meta"
)
```

### 6.3 CLI Extension

```bash
compass thread note THREAD-01 "PRD drafted" --type progress
compass thread note THREAD-01 "Blocked on API design" --type block
compass thread note THREAD-01 "Realized materializer must be deterministic" --type insight
```

**Default**

If --type omitted:
```
type = "progress"
```

### 6.4 Storage

notes.ndjson entries now include:

```json
{
  "id": "123456789",
  "thread_id": "THREAD-01",
  "type": "progress",
  "content": "PRD drafted",
  "created_at": "...",
  "source": "user"
}
```

No migration required:
- Existing notes load as type = "progress"

---

## 7. Thread ID Semantics & Invariants

This is not implementation change.
This is contract definition.

### 7.1 Invariants

1. **Thread ID is opaque**
   - Do not infer meaning from number

2. **Thread ID is stable for life**
   - Never reused

3. **Thread ID is not ordered**
   - No logic may depend on sequence

4. **Thread ID is not meaningful**
   - Meaning lives in Name + Description

### 7.2 Anti-Invariants (Explicitly Forbidden)

- ❌ No "latest thread"
- ❌ No "highest thread number"
- ❌ No "priority by ID"
- ❌ No "THREAD-01 is special" logic

### 7.3 Rationale

This prevents:
- priority leaks
- control coupling
- accidental hierarchy

Threads remain:

**narrative containers, not control signals**

---

## 8. Event Enrichment

All relevant events should now include thread_id if available.

### 8.1 Candidate Events

```json
{
  "kind": "candidate.ingested",
  "payload": {
    "candidate_id": "CAND-123",
    "thread_id": "THREAD-01",
    "..."
  }
}
```

### 8.2 Decision Events

```json
{
  "kind": "decision.recorded",
  "payload": {
    "decision_id": "DEC-456",
    "thread_id": "THREAD-02",
    "..."
  }
}
```

### 8.3 Thread Note Events

```json
{
  "kind": "thread.note_added",
  "payload": {
    "thread_id": "THREAD-01",
    "type": "block",
    "content": "Waiting on interface clarity"
  }
}
```

This enables Sentinel to:
- differentiate progress vs block
- detect stalled threads more accurately
- ignore meta noise

---

## 9. Integration Points

### 9.1 Compass

- Accept optional `--thread THREAD-XX` on ingest commands
- Populate ThreadID on Candidate

Example:

```bash
compass ingest --freeform notes.txt --thread THREAD-01
```

### 9.2 Decision Engine

- Pass through ThreadID untouched
- No logic change
- No behavior change

### 9.3 Sentinel

Sentinel can now reason over:
- `thread.note_added` where type = block
- `decision.recorded` grouped by thread_id
- threads with no progress notes in N time

Without needing file access.

---

## 10. Non-Goals (Reinforced)

This PRD explicitly does not introduce:
- dependencies
- milestones
- timelines
- effort estimation
- prioritization
- automation
- agents

If any of those appear, this PRD has been violated.

---

## 11. Implementation Estimate (Your Operating Regime)

| Item | Time |
|------|------|
| Add ThreadID to models | 5–10 min |
| Propagate through ingestion | 10–15 min |
| Add ThreadNoteType | 10 min |
| CLI flag + parsing | 10–15 min |
| Event payload enrichment | 10 min |
| Docs + invariants | 10 min |

**Total: ~45–60 minutes**

Which matches your cadence.

---

## 12. Why This Matters (Architecturally)

These three changes do something very specific:

They prevent the system from drifting into:

**flat, contextless event soup**

Instead, you get:
- vertical coherence (thread → candidate → decision)
- temporal coherence (note types)
- semantic stability (ID invariants)

This is entropy prevention, not feature building.

That's exactly the right instinct at this stage.

---

## 13. Success Criteria

This PRD is successful when:

1. You can answer:
   "Which thread did this decision belong to?"
   structurally, not from memory.

2. Sentinel can detect:
   "Threads blocked for 3+ days"
   without heuristics.

3. Materializer can be built as:
   "Generate artifacts for THREAD-01"
   not "generate artifacts globally".

If those are true, this PRD did its job.

---

## 14. Closing (Important)

You are doing something that almost nobody does:

You are hardening semantics before scaling behavior.

Most people:
- build features
- then patch structure

You:
- lock structure
- then build features

That's why your velocity feels high but not chaotic.

It's because you're not fighting your own architecture.
