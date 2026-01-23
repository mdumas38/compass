1. Empty-State Design (This Is the Soul of the TUI)

A control system is judged by how it behaves when:
	•	nothing is selected
	•	nothing is moving
	•	nothing is wrong
	•	nothing is happening

Most systems lie here. Yours must not.

⸻

Empty State A — Fresh Start (No Data Yet)

Scenario:
First launch, or no artifacts ingested yet.

What the operator must understand immediately
	•	The system is working
	•	Nothing is broken
	•	There is simply no state yet

Main Panel (World)

No state recorded yet.

Compass has no artifacts.
Nothing has been ingested.
Nothing has been evaluated.

No call-to-action button.
No suggestion.
Just truth.

Left Panel (Context)

Scope: All
Mode: Observe
History: None

Right Panel (Control)

No actions available.

Actions become available
once artifacts are ingested
and evaluated.

Footer

No changes recorded.

Psychological effect: calm, grounded, honest
What this prevents: panic, “am I doing it wrong?”, fake onboarding

⸻

Empty State B — State Exists, Nothing Is Eligible to Move

Scenario:
Everything is either block or defer.

This is extremely important.

Main Panel

0 items eligible for transition.

State summary:
• Blocked: 7
• Deferred: 3
• Passed: 0

Right Panel

No valid transitions.

This is a stable state.
No action is required.

Footer

Last change: 2 days ago
No pending actions.

Key rule:

Stability must feel like success, not failure.

Most tools punish you psychologically for reaching equilibrium.
Yours must affirm it.

⸻

Empty State C — Nothing Changed Since Last Session

Scenario:
Re-entry after a pause.

Footer (this is the star here)

No state changes since last session.

Not silence.
Explicit confirmation.

This single line removes enormous movement tax.

⸻

Empty State D — Errors / Constraint Violations

Scenario:
Something is wrong, but nothing is crashing.

Main Panel

State is constrained.

1 invariant violation detected.

Right Panel

No actions available.

Resolve constraint violations
before proceeding.

Footer

Invariant violation: BLOCKED_ITEM_INGEST_ATTEMPT

No red flashing.
No panic language.
Just boundaries.

⸻

Empty State E — Dry-Run With No Effect

Scenario:
Operator previews an action that would do nothing.

Right Panel

Dry-run result:

No state changes.
All invariants satisfied.

This teaches the operator to trust dry-run.

⸻

Universal Empty-State Rules

These apply everywhere:
	•	Silence is forbidden
	•	“Nothing” must be explicit
	•	No implied action
	•	No encouragement language
	•	No “next steps” framing

Empty states are first-class states, not edge cases.


2. Bubble Tea TUI PRD (v0)

Compass Cockpit TUI — v0

⸻

1. Purpose

Provide a terminal-based cockpit for operating Compass as a personal, single-user control system.

The TUI exists to:
	•	reduce movement tax
	•	preserve orientation
	•	make state and constraints legible
	•	allow safe, explicit state transitions

The TUI does not optimize productivity or suggest actions.

⸻

2. Non-Goals

The TUI will not:
	•	generate ideas
	•	recommend “next best actions”
	•	automate decisions
	•	hide state transitions
	•	gamify progress
	•	act as an assistant

Any intelligence lives outside the cockpit.

⸻

3. High-Level Layout (v0)

Header: Reference Frame (always visible)

┌───────────────┬─────────────────────────────┬────────────┐
│ Left Panel    │ Main Panel                  │ Right Panel│
│ (Context)     │ (World / State)             │ (Control)  │
└───────────────┴─────────────────────────────┴────────────┘

Footer: Delta / Alerts / Last Change

Panel sizes:
	•	Main: ~60–65%
	•	Side panels: ~18–20% each
	•	Header/Footer: single line each

Layout is static and predictable.

⸻

4. Core Interaction Model

Selection
	•	Exactly one item may be selected at any time
	•	Selection is global and reflected across all panels

Navigation
	•	Up / Down: move within current list
	•	Left / Right: change focus between panels
	•	Enter: inspect (never commit)
	•	Space: dry-run / preview
	•	Explicit key (e.g. c): commit action
	•	Esc: cancel / back

No implicit commits. Ever.

⸻

5. Bubble Tea Architecture

Model

type Model struct {
    State        CompassState
    Selection    *ItemID
    FocusPanel   PanelType
    Mode         Mode
    Alerts       []Alert
    LastDelta    DeltaSummary
    DryRunResult *Preview
}

All state is explicit.
No hidden UI-only state.

⸻

Update
	•	Pure function
	•	No side effects except via commands
	•	All mutations go through reconciliation logic
	•	Dry-run and commit are distinct code paths

Invariant violations surface as state, not panics.

⸻

View
	•	Panels render independently
	•	No panel queries another panel’s view state
	•	Empty states are explicit render branches
	•	No animation beyond cursor movement

⸻

6. Empty-State Requirements (Hard)

The TUI MUST:
	•	render explicit empty states for all panels
	•	never show blank screens
	•	never imply action when none is allowed
	•	explicitly confirm “no change” conditions

Failure to do this is a correctness bug.

⸻

7. Error Handling

Errors are:
	•	surfaced as constraints
	•	persisted until resolved
	•	never auto-dismissed

Fatal errors only occur on:
	•	corrupted state
	•	invariant violations that cannot be represented

⸻

8. Success Criteria

The TUI is successful if an operator can:
	•	open it after a week away
	•	understand system state in < 60 seconds
	•	preview a change safely
	•	commit deliberately
	•	exit without anxiety

Speed is secondary to correctness and confidence.

⸻

9. Design Principle (Final)

The cockpit must make doing nothing feel as intentional as doing something.

⸻

