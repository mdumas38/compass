# Compass: Reconciliation Engine for Raw Signal

Compass is a local-first Go CLI for turning raw notes, tasks, observations, and transcripts into explicit, auditable decisions.

It is a small reference implementation of a control-plane pattern I use in production engineering work: make ambiguous state legible, evaluate it against explicit constraints, record the decision, and leave a trail that can be reviewed later.

## Why this matters

Operational systems often fail quietly. Tickets, logs, pipeline outputs, human notes, and incident observations arrive as unstructured signal. If that signal is not reconciled into explicit state, decisions happen implicitly and become hard to audit.

Compass demonstrates a simple loop for making that work reproducible:

```text
raw signal -> candidates -> evaluation -> decision -> report
```

The goal is not to automate judgment. The goal is to create a reliable path from messy input to clear, reviewable decisions.

## What it demonstrates

- Local-first workflow state stored as files
- Explicit phase boundaries instead of hidden transitions
- Constraint-driven evaluation rather than intuition-only triage
- Immutable decision records with provenance
- Reports that summarize what changed and why

## How it works

Compass implements a four-phase reconciliation loop:

1. **Ingest** — Extract candidates from files, transcripts, or other input sources
2. **Evaluate** — Score each candidate against explicit constraints and requirements
3. **Decide** — Record human decisions with reasoning; possible outcomes are `pass`, `keep`, `try`, or `watch`
4. **Report** — Generate summaries and statistics for the day or period

Each phase produces structured records. Decisions reference their source candidates. State is local, queryable, and inherently auditable.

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

## Core constraints

- **Policy-driven, not heuristic** — evaluation follows explicit constraints
- **Immutable decisions** — decisions are recorded, not rewritten
- **Explicit phase boundaries** — candidates move through defined stages
- **Local-first storage** — state lives under `~/.compass/`
- **Human decision point** — Compass evaluates; humans decide significance and priority

## What this system does not do

- It does not generate candidates
- It does not infer policy or constraints
- It does not auto-rank priorities
- It does not interface directly with external APIs or live systems
- It does not make decisions on your behalf

## Related control-plane projects

Compass is part of a small set of reference implementations for diagnosable operational systems:

- **Compass** — reconcile raw signal into auditable decisions
- **Gate** — validate structured intent before mutation
- **Warden** — enforce legitimacy and prune unauthorized state

Together, they explore a production engineering idea: systems become easier to operate when state transitions, boundaries, and recovery paths are explicit.

## Scope and status

This is a v0 reference implementation. It prioritizes clarity over scale, constraint enforcement over convenience, and explicit state over implicit workflows.

**Status:** v0 reference implementation  
**Language:** Go  
**Storage:** `~/.compass/`  
**State format:** JSON
