PRD v0: Artifact-First Memory for Crush

Product Name

Crush Workspace Memory (CWM)

Status

Draft – v0 (Foundational)

Owner

You (human-in-the-loop, sovereign)

Target Phase

Wave 0 / Wave 0.5
Single-user, cognition-shaping tooling
Pre-product, pre-automation

⸻

1. Problem Statement

Crush is the correct agent interface for this phase:
artifact-first, deterministic, LSP-aware, inspectable.

However, Crush is intentionally stateless.

Without a memory layer, the cost is:
	•	slow daily re-entry
	•	loss of narrative continuity
	•	repeated re-explanation of intent
	•	cognitive friction when resuming work

Existing “agent memory” systems (e.g. memory-first agents) solve continuity by moving authority into the agent, which introduces:
	•	hidden state
	•	non-determinism
	•	drift
	•	loss of inspectability

This project exists to solve continuity without surrendering authority.

⸻

2. Goal

Enable a user to:

Sit down on any day, invoke Crush, and immediately resume meaningful work without relying on agent-owned memory.

Continuity must be:
	•	explicit
	•	inspectable
	•	versioned
	•	human-legible
	•	reversible

Crush should consume memory artifacts, not own them.

⸻

3. Non-Goals (Explicit)

This system will not:
	•	Implement autonomous agent memory
	•	Auto-write memory without human approval
	•	Attempt long-term “persona” continuity
	•	Use embeddings or vector databases (v0)
	•	Replace Git history
	•	Replace human judgment

If any of the above becomes necessary later, it must be layered on top, not baked in.

⸻

4. Core Design Principles (Invariants)

These are non-negotiable.
	1.	Artifact Sovereignty
All memory lives in files the user can open, diff, and delete.
	2.	Human Authority
Memory writes are never silent or automatic.
	3.	Determinism First
Given the same workspace state, Crush produces the same reasoning context.
	4.	Readable at 2am
Every memory artifact must be understandable without tooling.
	5.	Composable with Git
Git is the primary persistence, rollback, and audit mechanism.

⸻

5. Conceptual Model

Not Agent Memory

This is workspace memory.

The agent does not “remember”.
The agent reads context.

Memory is a shared substrate between:
	•	yesterday-you
	•	today-you
	•	Crush
	•	future tools

⸻

6. System Components

6.1 Workspace Anchor (WORKSPACE.md)

Purpose:
Primary re-entry ramp and authoritative snapshot of intent.

Properties
	•	Single file
	•	Human-written
	•	Short (≤2 pages)
	•	Intentionally updated

Required Sections

# Workspace Anchor

## Current Objective
## Active Threads
## Current State
## Open Questions
## Next Actions
## Last Session Summary

Rules
	•	Crush always loads this file first
	•	Crush may summarize it
	•	Crush may propose edits
	•	Crush may NOT modify it without approval

⸻

6.2 Memory Ledger (memory/)

Purpose:
Narrative continuity and decision trace.

Structure

memory/
├── sessions/
├── decisions/
├── constraints/
├── glossary.md
└── index.yaml

Sessions (memory/sessions/YYYY-MM-DD.md)
Append-only daily records.

Required sections:
	•	What I Did
	•	What Changed
	•	Why It Matters
	•	Notes for Tomorrow

Decisions (memory/decisions/*.yaml)
Explicit, durable decisions.

Example:

id: crush-over-letta
date: 2025-01-02
decision: Use Crush instead of memory-first agents
reasoning:
  - Inspectability > continuity
  - Determinism required
status: active

Constraints (memory/constraints/*.yaml)
Machine-readable guardrails.

⸻

6.3 Memory Index (memory/index.yaml)

Purpose:
Machine-readable summary for tools.

Example:

current_focus:
  - crush-integration
  - memory-schema

important_decisions:
  - crush-over-letta

stable_constraints:
  - deterministic
  - dry-run-first
  - artifact-owned-memory

warnings:
  - no-silent-writes

Rules
	•	Treated as read-optimized
	•	Updated via explicit actions
	•	Never inferred implicitly

⸻

7. Crush Integration

7.1 Context Loading

Crush supports named contexts.

Required context:

crush --context workspace

This context loads:
	•	WORKSPACE.md
	•	memory/index.yaml
	•	last N session entries
	•	relevant source files via LSP

⸻

7.2 Memory Writes (Tool-Driven Only)

Memory updates occur only through explicit commands.

Example:

crush remember "Chose artifact-first memory over agent memory"

Behavior:
	1.	Crush proposes a diff
	2.	User reviews
	3.	User approves or rejects
	4.	Change is written as an artifact

No approval → no write.

⸻

8. User Experience (Day N+1 Test)

Success looks like:
	1.	Open repo
	2.	Read WORKSPACE.md
	3.	Run crush --context workspace
	4.	Ask:
“What was I doing, and what should I do next?”

Crush answers using artifacts, not hallucinated memory.

If this fails, the system has failed.

⸻

9. Why This Is Better Than Agent Memory (For This Phase)

Agent Memory	Workspace Memory
Opaque	Inspectable
Drifts	Deterministic
Agent-owned	User-owned
Hard to debug	Diffable
Magical	Mechanical

This system optimizes for:
	•	trust
	•	clarity
	•	leverage
	•	learning

Not comfort or illusion of intelligence.

⸻

10. Future Extensions (Out of Scope, Explicitly)
	•	Embedding-backed retrieval
	•	Multi-persona memory
	•	Automated summarization pipelines
	•	Multi-user collaboration

All future extensions must:
	•	preserve artifact authority
	•	respect explicit writes
	•	remain explainable

⸻

11. Definition of Done (v0)
	•	Workspace loads correctly into Crush
	•	Memory artifacts readable without tooling
	•	No silent writes possible
	•	User can resume work in <5 minutes
	•	System explainable end-to-end

⸻

Final Note (Intent)

This is not a memory system.

It is a discipline enforced by tooling.

Crush is the executor.
Artifacts are the truth.
You remain the authority.

That is the point.
