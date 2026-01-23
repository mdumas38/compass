Compass Agent Runner

Purpose

The Agent Runner exists to make non-deterministic agent behavior safe, governable, and productive without replacing human judgment. It is the missing intake control plane between unstructured human/LLM output and Compass’s deterministic domain logic.

This document captures why the Agent Runner exists, what problems it solves, how it differs from the Compass Reconciler, and the foundational rules that must hold going forward.

⸻

Why This Exists

The Problem Being Solved

Compass currently works because its internal lifecycle is deterministic and principled. However, its input boundary is informal:
	•	Session summaries, transcripts, and agent output are non-deterministic by nature
	•	Ingestion currently relies on trust, manual judgment, or loose parsing
	•	The user (human) is implicitly acting as an unacknowledged control plane

This creates three long-term risks:
	1.	Loss of determinism at the system boundary
	2.	Judgment leakage, where untrusted input bypasses explicit gates
	3.	Scalability limits, where adding agents or tools increases cognitive overhead

The Agent Runner formalizes this boundary.

Why Not “Smarter Agents”

This project explicitly rejects the idea that more intelligence or autonomy in the agent is the solution.

Algorithms that decide replace judgment.
Algorithms that govern structure preserve judgment.

The Agent Runner belongs to the second category.

⸻

Core Insight

Non-deterministic creativity is acceptable at the edges.
Determinism is mandatory at state transitions.

The Agent Runner allows agents to propose freely, while ensuring that:
	•	Only lawful, validated, canonical state changes become real
	•	The system remains replayable, auditable, and calm

This is a controller pattern, not an AI system.

⸻

What the Agent Runner Is

The Agent Runner is a deterministic execution harness that:
	•	Invokes an agent with constrained goals
	•	Enforces strict output contracts
	•	Validates, canonicalizes, and deduplicates proposed changes
	•	Owns all side effects related to ingestion
	•	Produces append-only, auditable events

It is not:
	•	A watcher or sniffer of agent behavior
	•	A replacement for the agent framework (e.g., Letta)
	•	A decision-maker about value or priority

⸻

What the Agent Runner Is Not

Not This	Explanation
A smarter agent	Intelligence lives in the agent, not the runner
A recommender	It never decides importance or value
A workflow engine	It enforces structure, not process
A SaaS abstraction	It is local-first and infrastructure-adjacent


⸻

Relationship to Compass Reconciler

The Agent Runner and the Compass Reconciler are adjacent controllers, not duplicates.

Agent Runner
	•	Controls what is allowed to exist
	•	Operates on untrusted proposals
	•	Owns ingestion, validation, canonicalization
	•	Writes creation events

Question it answers:

“Should this candidate exist at all, and in what exact form?”

Compass Reconciler
	•	Controls how existing things evolve
	•	Operates on stored candidates
	•	Enforces lifecycle invariants
	•	Writes state transitions

Question it answers:

“Given these candidates, what state should they be in?”

The Reconciler must never see malformed or unvalidated input.

⸻

High-Level Flow
	1.	Input Artifact
	•	Session transcript or summary
	2.	Agent Proposal (Non-Deterministic)
	•	Agent generates a structured ingest payload
	3.	Agent Runner Gate (Deterministic)
	•	Schema validation
	•	Field normalization
	•	Canonicalization
	•	Content-addressed IDs
	•	Deduplication
	4.	Append-Only Commit
	•	New candidates written to Compass store
	5.	Optional Trigger
	•	Invoke Compass Reconciler / Evaluation
	6.	Run Report
	•	What was proposed
	•	What was accepted
	•	What was rejected or skipped

⸻

Determinism Rules

The Agent Runner enforces determinism through interfaces, not intelligence.

Allowed to be Non-Deterministic
	•	Agent reasoning
	•	Candidate phrasing
	•	Candidate count

Must Be Deterministic
	•	Schema shape
	•	Field normalization
	•	ID generation
	•	Storage writes
	•	Evaluation triggers

⸻

Foundational Rules (Non-Negotiable)
	1.	Agents propose. Runners decide validity. Humans decide value.
	2.	All side effects are owned by the runner.
	3.	No free-form text enters Compass storage.
	4.	All ingestion is append-only and idempotent.
	5.	Validation errors are explicit and repairable.
	6.	The system must be safe to re-run.

⸻

Design Constraints
	•	Local-first
	•	Zero required maintenance
	•	No background autonomy
	•	Explicit phases (ingest ≠ evaluate ≠ decide)
	•	Compatible with external agent frameworks

⸻

Why This Matters Structurally

This architecture:
	•	Preserves human autonomy
	•	Prevents algorithmic drift
	•	Allows agents without surrendering control
	•	Keeps Compass small, legible, and trustworthy

It encodes a philosophy:

Structure should scale.
Judgment should not.

⸻

Success Criteria

The Agent Runner is successful when:
	•	Agent output can vary without corrupting state
	•	Ingestion is boring and reliable
	•	The user never has to “clean up” after an agent
	•	The system remains understandable months later

⸻

Non-Goals
	•	Predictive scoring
	•	Auto-decision making
	•	Engagement optimization
	•	Real-time agent autonomy

⸻

Summary

The Agent Runner is the intake governor that makes Compass sustainable.

It allows creativity at the edges, determinism at the core, and human judgment at the center.

This is not about automation.
It is about control without coercion.
