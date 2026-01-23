# Compass: Reconciliation Engine for Raw Signal

A control loop that transforms unstructured input into explicit, auditable decisions.

## Problem

Unprocessed signal—transcripts, notes, files, observations—lacks structure. Without a systematic way to transform this into decisions, signal either gets lost or drives action implicitly. Compass exists to bridge this gap: ingest raw material, score candidates against constraints, record decisions with reasoning, and generate summaries for review.

## How It Works

Compass implements a four-phase reconciliation loop:

1. **Ingest** — Extract candidates from files, transcripts, or other input sources
2. **Evaluate** — Score each candidate against explicit constraints and requirements
3. **Decide** — Record human decisions with reasoning; possible outcomes are pass, keep, try, or watch
4. **Report** — Generate summaries and statistics for the day or period

Each phase produces structured, immutable records. Decisions reference their source candidates. All state is local, queryable, and inherently auditable.

## Core Constraints / Invariants

- **Policy-driven, not heuristic**: Evaluation follows explicit constraint definitions, not intuition or adaptive scoring
- **Immutable decisions**: Once recorded, decisions cannot be modified—only queried, reported, or archived
- **Explicit phase boundaries**: Candidates flow through defined phases; no implicit state transitions
- **Local-first storage**: All data is stored locally (~/.compass/) and can be versioned, diffed, and audited
- **No auto-ranking**: Evaluation generates scores; humans decide significance or priority

## What This System Does NOT Do

- Does NOT generate candidates; that responsibility belongs to input tools or the experimentation layer
- Does NOT infer policy or constraints; these are external inputs
- Does NOT rank or prioritize candidates by importance
- Does NOT automatically archive or expire old decisions
- Does NOT interface directly with external APIs or live systems
- Does NOT make decisions on your behalf

## Usage

```bash
# Ingest candidates from a file
compass ingest candidates.json

# List all candidates
compass candidate list

# Score a specific candidate
compass candidate eval CAND-001

# Record a decision
compass decide CAND-001 keep "Aligns with current focus"

# View all decisions made today
compass report daily

# View decisions for a thread
compass thread show THREAD-01

# Link a candidate to a thread
compass thread link THREAD-01 --candidate CAND-001
```

## Scope & Intent

This is a reference implementation of a decision reconciliation control loop. It prioritizes clarity over scale, constraint enforcement over convenience, and explicit state over implicit workflows.

Compass is not intended as a universal task manager or decision engine for all scenarios. It is a starting point for understanding how to structure decision-making systems around explicit phases, auditable records, and constraint-driven evaluation.

Adapting this system to your own constraints requires understanding its design decisions, not just copying its structure. The code is available for inspection and modification; the patterns are the asset.

---

**Status**: v0 (Production reference implementation)  
**Storage**: `~/.compass/`  
**Queries**: All queryable via CLI; all data is JSON
