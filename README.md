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
# Ingest candidates from a transcript file
compass ingest --file notes.txt

# Evaluate every new candidate against ~/.compass/constraints/active.json
compass eval

# Review evaluated candidates interactively
compass inbox

# Inspect a candidate from a script or the terminal
compass view CAND-001

# Record a human decision
compass decide CAND-001 keep "Aligns with current focus"

# Summarize today's decisions
compass report --today

# Create a thread and link a candidate
compass thread create --name "Research" --description "Evaluate local-first tooling"
compass thread link add THREAD-01 candidate CAND-001
```

Candidate IDs may be supplied as unambiguous prefixes. `compass inbox` is the interactive review surface; use `compass view <id>` for scriptable readback.

## Clean-clone walkthrough

Prerequisite: Go 1.24.0 or later.

```bash
git clone https://github.com/mdumas38/compass.git
cd compass
go run ./cmd/compass --help
./scripts/smoke-walkthrough.sh
```

The smoke test builds Compass into a temporary directory and uses a temporary `HOME`; it does not modify your checkout or normal Compass state. It copies `examples/walkthrough/policy.json` into the temporary policy directory and ingests the synthetic `examples/walkthrough/transcript.txt`.

The walkthrough proves one candidate is ingested and evaluated, records a `keep` decision, rejects a second decision with `decision is immutable`, reports one keep, creates `THREAD-01`, links the candidate, and prints `Compass walkthrough smoke test passed`. The script resolves the repository root from its own path, so it can also be invoked from outside the checkout.

Human decisions are immutable once saved: replacement or removal is rejected at the shared candidate write boundary. Evaluator gate records remain separately mutable because they are not human decisions.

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
