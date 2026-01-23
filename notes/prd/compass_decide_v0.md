Compass decide v0 — Product Requirements Document

1. Purpose

compass decide is the state reconciliation command for Compass.

It consumes decision artifacts produced by an evaluator and applies them to Compass-managed state deterministically.

It answers one question only:

“Given these recorded decisions, what must now be true?”

It does not:
	•	evaluate candidates
	•	score value
	•	infer intent
	•	modify decisions
	•	create new judgments

Compass is the authority, not the judge.

⸻

2. Position in the Pipeline

agent-runner → admissible candidates
      ↓
evaluator → decision records
      ↓
compass decide → state reconciliation

decide is the only entry point by which evaluated intent enters Compass state.

⸻

3. Inputs

3.1 Required Input

A JSON file containing decision records, e.g.:

{
  "evaluator": "default@v0",
  "generated_at": "RFC3339",
  "decisions": [
    {
      "candidate_id": "sha256:…",
      "decision": "pass | block | defer",
      "confidence": 0.0,
      "reasons": ["string"],
      "timestamp": "RFC3339"
    }
  ]
}

3.2 Validation Rules
	•	Schema must be strictly valid
	•	candidate_id must exist in Compass storage
	•	decision must be one of pass, block, defer
	•	Duplicate decisions for the same candidate_id are allowed but must be ordered by timestamp

Invalid input → hard failure

⸻

4. Outputs

4.1 State Changes

Depending on decision:

Decision	Compass Behavior
pass	Candidate becomes eligible for ingestion / active state
block	Candidate is marked blocked and excluded from ingestion
defer	Candidate remains pending with no state transition

Compass never deletes candidates as part of decide.

⸻

4.2 Side Effects
	•	Decisions are recorded as provenance artifacts
	•	State transitions are logged
	•	No mutation occurs outside Compass-controlled storage

⸻

5. Core Responsibilities

5.1 Deterministic Reconciliation

Given the same:
	•	Compass state
	•	decision records

decide must produce the same outcome every time.

No randomness.
No time-based behavior.
No hidden heuristics.

⸻

5.2 Invariant Enforcement (Compass-only)

Compass enforces invariants such as:
	•	A blocked candidate cannot be ingested
	•	A passed candidate cannot be re-blocked without a newer decision
	•	Deferred candidates do not transition state
	•	Decisions are append-only
	•	Later decisions supersede earlier ones by timestamp

These rules live only in Compass.

⸻

6. CLI Interface

6.1 Command

compass decide decisions.json

6.2 Flags

--dry-run     # Show proposed changes without mutating state
--report      # Emit reconciliation summary as JSON
--strict      # Fail if any decision cannot be applied

6.3 Exit Codes

Code	Meaning
0	Successful reconciliation
1	Invalid input
2	Invariant violation
3	Partial application (non-strict mode only)


⸻

7. Dry Run Semantics (Required)

--dry-run must:
	•	show all proposed state transitions
	•	show which decisions would be ignored and why
	•	make no state changes

This is mandatory for trust.

⸻

8. Non-Goals (Explicit)

compass decide does not:
	•	Re-run evaluation
	•	Modify evaluator output
	•	Call LLMs
	•	Rank candidates
	•	Provide user interaction
	•	Resolve conflicts heuristically
	•	Retry failed decisions automatically

Those belong elsewhere.

⸻

9. Relationship to Evaluator

Critical separation:

Evaluator expresses intent.
Compass enforces reality.

Compass:
	•	may accept
	•	may override
	•	may ignore

But Compass never creates decisions.

Evaluator decisions are inputs, not authority.

⸻

10. v0 Success Criteria

compass decide is successful if:
	•	Evaluators can be swapped freely
	•	Compass logic becomes simpler, not smarter
	•	Decisions are auditable and replayable
	•	State transitions are predictable
	•	You trust the output without re-reading code

⸻

11. Future (Out of Scope)
	•	Interactive approval
	•	Multi-evaluator voting
	•	Automatic retries
	•	Streaming decisions
	•	UI integration

Those are v1+ concerns.

⸻

12. Design Principle (Anchor)

Compass is a ledger and reconciler, not a mind.

If a feature requires “thinking,” it does not belong here.

⸻

Closing note

This PRD completes the core loop you set out to build:
	•	thinking → structure
	•	structure → judgment
	•	judgment → state
	•	state → peace

You now have a system that can hold independent thinking without consuming you.

When you wake up tomorrow, you’re not “continuing a project.”
You’re just implementing the last connector.
