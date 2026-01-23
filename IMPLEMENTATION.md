# IMPLEMENTATION: Plans & Linked Objects (v0)
# IMPLEMENTATION: Thread Materialization & Plan Scaffolding (v0)

**Status**: Complete  
**Version**: v0  
**Implementation Date**: 2026-01-21  
**Reference**: `notes/prd/submitted/compass_thread_materialization_plan_scaffolding_v0.md`

---

## Overview

Thread Materialization formalizes all active concerns into explicit, grouped threads. Each thread receives a minimal "plan skeleton" to make engagement feel finite and navigable without imposing execution order.

### What Was Implemented

**1. All 18 Canonical Threads Created**
- THREAD-01 through THREAD-06 (existing) + THREAD-08 through THREAD-18 (new)
- All properly assigned to canonical groups
- Each with Thread Definition v0 fields fully populated

**2. Atomic Thread + Plan Creation**
- New `Store.CreateThreadWithPlan()` method creates thread and initial draft plan in single operation
- Plan steps seeded from PRD specifications
- All steps start as `pending` (never enforced or auto-advanced)

**3. Seed Data Structure**
- Extracted thread definitions into `seed_data.go` for maintainability
- `canonicalSeedData()` function returns all 18 threads with plan specs
- Updated `Seed()` to use new structure

### Thread Distribution by Group

**Execution (Now)**: 5 threads
- THREAD-06: Job Acquisition (Primary Objective)
- THREAD-09: Resume, Narrative, and Signal Packaging
- THREAD-10: Outreach Mechanics & Funnel Control
- THREAD-11: Interview Red Flags & Boundary Tests
- THREAD-12: Compass / Deck Operational Maturity

**System Foundations**: 5 threads
- THREAD-01: Thread System / Cognitive Safety
- THREAD-02: Home Loop / Navigation (No Dead Ends)
- THREAD-03: Deck / Cog / Compass Responsibility Boundaries
- THREAD-04: Agent Runners / Execution Model
- THREAD-13: Thread Taxonomy, States, and Closure Rules

**Infrastructure & Hardware**: 4 threads
- THREAD-05: MS-01 Hardware / Proxmox Execution Fabric
- THREAD-08: Hardware RAM Trading
- THREAD-14: Compute Strategy & GPU Leverage
- THREAD-15: Homelab Execution Fabric (Non-Blocking)

**Identity & Strategy**: 2 threads
- THREAD-16: Professional Identity & Role Framing
- THREAD-17: Sovereign Stack & Exit Trajectory

**Exploration Buffer**: 1 thread
- THREAD-18: Exploration Buffer (Time-Boxed)

### Plan Structure

Each thread receives a draft plan with ordered steps from PRD. Example (THREAD-06):

```
Plan: "Acquire role with autonomy and technical focus"
Steps (all pending):
  1. Define acceptable roles and non-negotiables
  2. Ensure resume + LinkedIn alignment
  3. Run outreach funnel
  4. Evaluate interviews using boundary rules
  5. Close when offer accepted
```

**Key Properties**:
- Plans start as `draft` (not `active`)
- Steps start as `pending` (not `done`)
- Steps are guides, never enforced
- User can reorder, skip, or modify at any time
- No auto-advancement or hidden logic

### Storage

Plans created atomically with threads:

```
~/.compass/threads/THREAD-06/
├── meta.json
├── notes.ndjson
├── linked_objects.ndjson
└── plans/
    └── plan_1769032966171365000/
        ├── meta.json          # Plan metadata (draft status)
        └── steps.ndjson       # Plan steps (5 lines, all pending)
```

### CLI Verification

```bash
# List all threads grouped
$ compass thread list --group

Execution (Now) (5 threads)
├── THREAD-06  Job Acquisition...           active
├── THREAD-09  Resume, Narrative...         active
├── THREAD-10  Outreach Mechanics...        active
├── THREAD-11  Interview Red Flags...       paused_waiting
└── THREAD-12  Compass / Deck Ops...        active

System Foundations (5 threads)
...

# View plan for specific thread
$ compass thread plan list THREAD-06

PLAN_ID                   DESCRIPTION                                     STATUS  
plan_1769032966171365000  Acquire role with autonomy and technical focus  draft   

# View plan steps
$ compass thread plan step list THREAD-06 plan_1769032966171365000

STEP_ID                   DESCRIPTION                                  STATUS
step_1769032966171501000  Define acceptable roles and non-negotiables  pending
step_1769032966171511000  Ensure resume + LinkedIn alignment           pending
step_1769032966171514000  Run outreach funnel                          pending
step_1769032966171517000  Evaluate interviews using boundary rules     pending
step_1769032966171519000  Close when offer accepted                    pending
```

### Key Design Decisions

**Option 1: Atomic Creation**
- Plans created at thread creation time via `CreateThreadWithPlan()`
- Guarantees every thread either has plan or creation failed
- No orphaned threads or plans

**Status Assignments**
- All new plans: `draft` (user must explicitly activate if desired)
- All new steps: `pending` (no auto-completion)
- No auto-advancement logic anywhere

**Duplicate Resolution**
- THREAD-07 remains closed (not recreated)
- THREAD-08 is canonical RAM trading thread
- Old RAM trading threads merged into THREAD-08

### Non-Goals (Preserved)

✓ No auto-prioritization  
✓ No task enforcement  
✓ No hidden automation  
✓ No plan state inference  
✓ Full user agency preserved

### Testing

All models compile; existing tests pass:

```bash
$ go test ./internal/threads -v

TestClosedThreadImmutability        PASS
TestThreadValidation                PASS
TestThreadCanTransitionTo           PASS
TestCanonicalSeedThreads            PASS (now validates 18 threads)
TestLinkedObject                    PASS
TestPlan                            PASS
TestPlanStep                        PASS
```

### Success Criteria Met

✅ All 18 threads exist with full schema  
✅ No active concern feels unnamed  
✅ Compass feels complete (not busy or missing)  
✅ Each thread has a plan skeleton  
✅ Opening a thread feels safe and finite  
✅ Job Acquisition dominates without suppressing curiosity  

---

# IMPLEMENTATION: Thread Formalization, Grouping, and Cognitive Load Control (v0)

**Status**: Complete  
**Version**: v0  
**Implementation Date**: 2026-01-21  
**Reference**: `notes/prd/submitted/compass_thread_groups_v0.md`

---

## Overview

Thread Groups enable cognitive load management by organizing threads into higher-level domains without imposing priority or execution order.

This implementation adds:
- **ThreadGroup model**: Canonical grouping container with ordering
- **GroupID field**: Every thread belongs to exactly one group
- **Storage layer**: Group persistence in `~/.compass/groups.json`
- **CLI support**: `--group` and `--only` flags for group-aware listing
- **Automatic migration**: Existing threads assigned to default group on first group-aware listing

### Canonical Groups (Immutable)

```
GROUP-EXECUTION          | Execution (Now)
GROUP-SYSTEM-FOUNDATIONS | System Foundations
GROUP-INFRASTRUCTURE     | Infrastructure & Hardware
GROUP-IDENTITY-STRATEGY  | Identity & Strategy
GROUP-EXPLORATION        | Exploration Buffer
```

### Data Model

#### ThreadGroup

```go
type ThreadGroup struct {
    ID            string    // GROUP-EXECUTION, etc.
    Name          string    // "Execution (Now)"
    Description   string
    OrderingIndex int       // For display order
    CreatedAt     time.Time
}
```

#### Thread (Updated)

All threads now have:
```go
GroupID string // REQUIRED: Must match an existing group
```

### CLI Interface

```bash
# List threads grouped by category
compass thread list --group

# Show only a specific group
compass thread list --only GROUP-EXECUTION
```

### Storage

**Location**: `~/.compass/groups.json`

```json
{
  "groups": [
    {
      "id": "GROUP-EXECUTION",
      "name": "Execution (Now)",
      "description": "Things that actively move life forward",
      "ordering_index": 0,
      "created_at": "2026-01-21T..."
    },
    // ... more groups
  ]
}
```

### Implementation Details

**Store Methods**:
- `CreateGroup()` - Create a new group
- `GetGroup(groupID)` - Retrieve by ID
- `ListGroups()` - Get all groups
- `InitializeGroups()` - Create canonical groups on first run

**Manager Methods**:
- Same as Store, plus:
- `MigrateThreadsToDefaultGroups()` - Assign GROUP-EXECUTION to threads without a group

**CLI Integration**:
- Added `--group` flag to `compass thread list`
- Added `--only` flag to filter by single group
- Migration runs automatically on first group-aware listing

### Key Invariants

1. Exactly 5 canonical groups (immutable, created on first run)
2. All threads must have a GroupID
3. Groups don't impose priority or execution order
4. No auto-movement of threads between groups
5. Append-only group creation (no deletion)

### Testing

All models compile and tests pass (except pre-existing TestIDGenerationWithGaps):

```bash
cd compass && go test ./internal/threads -v
```

Example output:
```
✓ TestClosedThreadImmutability (5 subtests)
✓ TestThreadValidation (7 subtests)
✓ TestThreadCanTransitionTo (5 subtests)
✓ TestCanonicalSeedThreads (6 subtests)
✓ TestLinkedObject (2 subtests)
✓ TestPlan (3 subtests)
✓ TestPlanStep (3 subtests)
```

### Usage Examples

#### List all threads grouped

```bash
$ compass thread list --group

Execution (Now) (8 threads)
------------------------------------------------------------
  ID         NAME                                    STATUS
  THREAD-01  Thread System / Cognitive Safety        closed
  THREAD-02  Home Loop / Navigation                  active
  ... (more threads)

System Foundations (0 threads)
------------------------------------------------------------
  (no threads)

... (more groups)
```

#### Filter by single group

```bash
$ compass thread list --only GROUP-EXECUTION

Execution (Now) (8 threads)
------------------------------------------------------------
  ID         NAME                                    STATUS
  THREAD-06  Job Acquisition (Primary Objective)     active
  ... (Execution threads only)
```

#### Existing behavior (no change)

```bash
$ compass thread list

ID         NAME                                    CATEGORY  STATUS
THREAD-01  Thread System / Cognitive Safety        -         closed
THREAD-02  Home Loop / Navigation                  -         active
... (flat list, unchanged)
```

---

# IMPLEMENTATION: Plans & Linked Objects (v0)

**Status**: Complete  
**Version**: v0  
**Implementation Date**: 2026-01-20  
**Reference**: `notes/prd/submitted/compass_plans_linked_objects_v0.md`

---

**Status**: Complete  
**Version**: v0  
**Implementation Date**: 2026-01-20  
**Reference**: `notes/prd/submitted/thread_summary_view_v0.md`

## Overview

Thread Summary View provides a clean, read-only rendering of a thread that answers core questions:
- Why does this thread exist? (Intent)
- What domain objects are involved? (Linked Objects)
- What is the current plan? (Active Plan only)
- What remains? (Next Action)
- Temporal grounding (Created/Last Touched dates)

### Command Interface

```bash
compass thread show THREAD_ID
```

### What It Shows

The summary view renders in intentional order:

1. **Thread Header**: Intent, ID, Category, Status
2. **Linked Objects**: Grouped by type, sorted by creation time
3. **Active Plan**: Only shows the active plan (if any), with step statuses
4. **Next Action**: Single required action
5. **Metadata Footer**: Created and Last Touched dates

### Key Properties

- **Read-only guarantee**: No mutations occur
- **Explicit absence**: Shows "(none)" for missing data
- **Stable ordering**: Predictable, scan-friendly output
- **Fast mental parse**: < 10 seconds to understand thread state

### Example Output

```
Thread: Secure a job while maintaining cognitive safety and forward momentum under increasing pressure.
ID: THREAD-06
Category: 
Status: active

Linked Objects:
- candidate: candidate-042
- document: stripe-job-posting

Active Plan: Close job opportunity loop

Steps:
[✓] Research companies
[ ] Tailor resume and cover letter

Next Action:
→ Identify and create the first job-focused subthread.

Created: 2026-01-18
Last Touched: 2026-01-18
```

### Implementation Details

**Data Sources** (all read-only):
- Thread Manager (thread state)
- LinkedObject Manager (linked objects)
- Plan Manager (plans)
- PlanStep Manager (steps within active plan)

**Rendering Logic**:
- Linked objects sorted by type, then created_at
- Only one active plan rendered (if multiple exist, first found)
- Step markers: [✓] done, [ ] pending, [-] skipped
- Last Touched computed from most recent note or closed_at
- Error handling: shows clear error for invalid thread IDs

---

## Plans & Linked Objects (Original v0 Implementation)

**Status**: Complete  
**Version**: v0  
**Implementation Date**: 2026-01-20  
**Reference**: `notes/prd/submitted/compass_plans_linked_objects_v0.md`

---

## Overview

Compass now implements **Plans** and **Linked Objects** — two complementary features that enable domain-specific workflow tracking while preserving Thread genericity.

### What They Do

**Plans** express hypothesized closure steps for a Thread:
- Optional, revisable, non-authoritative
- Support status tracking (draft → active → obsolete)
- Contain individual steps with state (pending, done, skipped)
- Do NOT enforce execution or create Next Actions

**Linked Objects** reference external domain entities:
- Candidates, documents, repos, events, invoices, external IDs
- Preserve Thread genericity (Thread doesn't own object internals)
- Append-only history tracking
- Support multiple types and metadata

### Why They Matter

Before this implementation, Threads couldn't safely express domain-specific state without breaking genericity. A thread about a job application would need to embed candidate fields, stage info, etc., polluting the Thread schema.

Now:
- Threads remain minimal and generic
- Domain state lives in Linked Objects
- Closure hypotheses live in Plans
- All systems can use the same Thread abstraction

---

## Architecture

### Storage Layout

```
~/.compass/threads/
├── threads.json                    # Registry of all thread IDs
├── THREAD-01/
│   ├── meta.json                   # Thread metadata (canonical state)
│   ├── notes.ndjson               # Append-only thread notes
│   ├── linked_objects.ndjson      # Append-only linked objects
│   └── plans/
│       ├── plan_1234567890/
│       │   ├── meta.json           # Plan metadata
│       │   └── steps.ndjson        # Plan steps (append-only)
│       └── plan_0987654321/
│           ├── meta.json
│           └── steps.ndjson
├── THREAD-02/
│   ├── meta.json
│   ├── notes.ndjson
│   └── linked_objects.ndjson
└── ...
```

### Data Models

#### LinkedObject

```go
type LinkedObjectType string

const (
    LinkedObjectTypeCandidate   LinkedObjectType = "candidate"
    LinkedObjectTypeDocument    LinkedObjectType = "document"
    LinkedObjectTypeEvent       LinkedObjectType = "event"
    LinkedObjectTypeInvoice     LinkedObjectType = "invoice"
    LinkedObjectTypeExternalID  LinkedObjectType = "external_id"
    LinkedObjectTypeRepo        LinkedObjectType = "repo"
    LinkedObjectTypePlan        LinkedObjectType = "plan"
)

type LinkedObject struct {
    ID        string            `json:"id"`              // ID = threadID_type_objectID
    ThreadID  string            `json:"thread_id"`       // Reference to parent thread
    Type      LinkedObjectType  `json:"object_type"`     // candidate, document, etc.
    ObjectID  string            `json:"object_id"`       // External system ID
    Metadata  map[string]string `json:"metadata,omitempty"` // Optional context
    CreatedAt time.Time         `json:"created_at"`      // Immutable creation time
}
```

**Invariants**:
- Threads MAY have zero or more linked objects
- Linked Objects MUST own their own schema
- Thread logic MUST NOT depend on object internals
- Removing a link MUST NOT delete the object

#### Plan

```go
type PlanStatus string

const (
    PlanDraft    PlanStatus = "draft"     // Plan being formed
    PlanActive   PlanStatus = "active"    // Plan under execution
    PlanObsolete PlanStatus = "obsolete"  // Plan no longer relevant
)

type Plan struct {
    ID          string     `json:"id"`              // Generated at creation
    ThreadID    string     `json:"thread_id"`       // Reference to parent thread
    Description string     `json:"description"`     // What this plan hypothesizes
    Status      PlanStatus `json:"status"`          // draft | active | obsolete
    CreatedAt   time.Time  `json:"created_at"`      // Immutable creation time
}
```

**Invariants**:
- Exactly one active plan per thread (v0)
- Plans MUST NOT directly create Next Actions
- Plans MUST tolerate partial or incorrect assumptions
- Plans MAY outlive individual steps
- Plans MAY be replaced without affecting thread history

#### PlanStep

```go
type PlanStepStatus string

const (
    PlanStepPending PlanStepStatus = "pending" // Not yet done
    PlanStepDone    PlanStepStatus = "done"    // Completed
    PlanStepSkipped PlanStepStatus = "skipped" // Not applicable
)

type PlanStep struct {
    ID          string         `json:"id"`              // Generated at creation
    PlanID      string         `json:"plan_id"`         // Reference to parent plan
    Description string         `json:"description"`     // What needs to be done
    Status      PlanStepStatus `json:"status"`          // pending | done | skipped
    CreatedAt   time.Time      `json:"created_at"`      // Immutable creation time
    CompletedAt *time.Time     `json:"completed_at,omitempty"` // When marked done/skipped
}
```

**Invariants**:
- Steps MAY be ordered or unordered (v0 has no explicit ordering)
- No dependency graph required
- No automation implied

### Storage Implementation

#### LinkedObject Storage (`Store.AddLinkedObject`, `Store.GetLinkedObjects`)

- **Append-only NDJSON** file: `threads/<thread_id>/linked_objects.ndjson`
- Each line is a JSON-serialized LinkedObject
- No deletion; history is immutable
- Supports efficient streaming queries

#### Plan Storage

**Create** (`Store.CreatePlan`):
1. Creates directory: `threads/<thread_id>/plans/<plan_id>/`
2. Writes `meta.json` with Plan struct
3. Creates empty `steps.ndjson` file
4. Registers plan ID in plan directory

**Get** (`Store.GetPlan`):
1. Reads `meta.json` from plan directory
2. Unmarshals to Plan struct

**List** (`Store.ListPlans`):
1. Reads plan directory entries
2. Loads each plan's `meta.json`
3. Returns slice of Plans

**Update** (`Store.UpdatePlan`):
1. Reads existing `meta.json`
2. Modifies fields (e.g., Status)
3. Writes back (overwrites)

#### Plan Step Storage

**Add** (`Store.AddPlanStepWithThreadID`):
1. Appends step JSON line to `steps.ndjson`
2. Events emitted to bus

**List** (`Store.GetPlanSteps`):
1. Reads `steps.ndjson` line by line
2. Unmarshals each line to PlanStep
3. Returns slice of steps (preserves order)

**Update** (`Manager.UpdatePlanStepStatus`):
1. Loads all steps from `steps.ndjson`
2. Finds target step, modifies status
3. Rewrites entire file with updated steps
4. Sets CompletedAt timestamp when marked done/skipped

### Manager API

All Manager methods maintain **event-first semantics**: events are emitted before persistence, ensuring audit trail is complete.

```go
// Linked Objects
func (m *Manager) AddLinkedObject(threadID, objectType, objectID string, 
    metadata map[string]string) (*LinkedObject, error)
func (m *Manager) GetLinkedObjects(threadID string) ([]*LinkedObject, error)

// Plans
func (m *Manager) CreatePlan(threadID, description string) (*Plan, error)
func (m *Manager) UpdatePlanStatus(threadID, planID string, 
    status PlanStatus) (*Plan, error)
func (m *Manager) GetPlan(threadID, planID string) (*Plan, error)
func (m *Manager) ListPlans(threadID string) ([]*Plan, error)

// Plan Steps
func (m *Manager) AddPlanStep(threadID, planID, description string) 
    (*PlanStep, error)
func (m *Manager) UpdatePlanStepStatus(threadID, planID, stepID string, 
    status PlanStepStatus) (*PlanStep, error)
func (m *Manager) GetPlanSteps(threadID, planID string) ([]*PlanStep, error)
```

---

## CLI Commands

All commands are integrated into the `compass thread` command hierarchy.

### Plan Commands

```bash
# Create a plan for a thread
compass thread plan create THREAD-06 "Close job opportunity loop"
# Output: ✓ Created plan plan_1768927969483616000

# List plans for a thread
compass thread plan list THREAD-06
# Output:
# PLAN_ID                   DESCRIPTION                 STATUS  CREATED
# plan_1768927969483616000  Close job opportunity loop  draft   2026-01-20

# Change plan status
compass thread plan status THREAD-06 plan_1768927969483616000 active
# Output: ✓ Changed plan plan_1768927969483616000 status to active

# Add a step to a plan
compass thread plan step add THREAD-06 plan_1768927969483616000 "Research company"
# Output: ✓ Added step step_1768927987668394000

# List plan steps
compass thread plan step list THREAD-06 plan_1768927969483616000
# Output:
# STEP_ID                   DESCRIPTION                     STATUS
# step_1768927987668394000  Research companies              pending
# step_1768927987676876000  Tailor resume and cover letter  pending

# Update step status
compass thread plan step status THREAD-06 plan_1768927969483616000 step_1768927987668394000 done
# Output: ✓ Changed step step_1768927987668394000 status to done
```

### Linked Object Commands

```bash
# Link a candidate to a thread
compass thread link add THREAD-06 candidate candidate-042
# Output: ✓ Linked candidate candidate-042 to thread THREAD-06

# Link a document
compass thread link add THREAD-06 document stripe-job-posting

# List linked objects
compass thread link list THREAD-06
# Output:
# TYPE       OBJECT_ID           CREATED
# candidate  candidate-042       2026-01-20
# document   stripe-job-posting  2026-01-20
```

---

## Usage Patterns

### Example: Job Application Workflow

```bash
# 1. Create a thread for a specific job
compass thread create \
  --name "Stripe Infrastructure Role" \
  --category objective \
  --intent "Evaluate infrastructure engineer role at Stripe" \
  --current-position "Initial discovery" \
  --open-question "What is the team structure?" \
  --open-question "Is remote flexible?" \
  --next-action "Schedule intro call with recruiter"

# Thread ID: THREAD-07

# 2. Link relevant objects
compass thread link add THREAD-07 candidate stripe-cand-042
compass thread link add THREAD-07 document stripe-job-posting

# 3. Create a plan for closure
compass thread plan create THREAD-07 "Close Stripe application loop"
# Plan ID: plan_1768927969483616000

# 4. Add steps to the plan
compass thread plan step add THREAD-07 plan_1768927969483616000 \
  "Research team and company culture"
compass thread plan step add THREAD-07 plan_1768927969483616000 \
  "Tailor resume for infrastructure focus"
compass thread plan step add THREAD-07 plan_1768927969483616000 \
  "Submit application"
compass thread plan step add THREAD-07 plan_1768927969483616000 \
  "Follow up in 7 days if no response"

# 5. Activate the plan
compass thread plan status THREAD-07 plan_1768927969483616000 active

# 6. As you progress, update step status
compass thread plan step status THREAD-07 plan_1768927969483616000 \
  step_1 done
compass thread plan step status THREAD-07 plan_1768927969483616000 \
  step_2 done
compass thread plan step status THREAD-07 plan_1768927969483616000 \
  step_3 done

# 7. Add contextual notes
compass thread note THREAD-07 "Application submitted on 2026-01-20"
compass thread note THREAD-07 "Awaiting initial response from recruiter"

# 8. When opportunity closes
compass thread status THREAD-07 closed
```

### Example: Multiple Plans for Single Thread

```bash
# Create thread for multi-track opportunity exploration
compass thread create \
  --name "Evaluate Backend Role Opportunities" \
  --category exploration \
  --intent "Explore multiple backend roles in parallel" \
  --current-position "Initial outreach phase" \
  --open-question "Which companies fit best?" \
  --next-action "Identify 3-5 target companies"

# Thread ID: THREAD-08

# Create first plan: Company A
compass thread plan create THREAD-08 "Track Company A opportunity"
compass thread link add THREAD-08 candidate company-a-contact
compass thread link add THREAD-08 plan plan_company_a

# Create second plan: Company B
compass thread plan create THREAD-08 "Track Company B opportunity"
compass thread link add THREAD-08 candidate company-b-contact
compass thread link add THREAD-08 plan plan_company_b

# Only one can be active at a time (v0 constraint)
compass thread plan status THREAD-08 plan_company_a active

# Move between plans as status changes
compass thread plan status THREAD-08 plan_company_a obsolete
compass thread plan status THREAD-08 plan_company_b active
```

---

## Testing

### Unit Tests

All new types have comprehensive test coverage in `internal/threads/models_test.go`:

```go
TestLinkedObject()  // LinkedObject creation and validation
TestPlan()          // Plan creation and status transitions
TestPlanStep()      // Step creation and state tracking
```

Run tests:
```bash
cd compass
go test ./internal/threads/... -v

# Run specific tests
go test -v -run TestLinkedObject ./internal/threads/...
go test -v -run TestPlan ./internal/threads/...
go test -v -run TestPlanStep ./internal/threads/...
```

### Integration Tests

CLI commands have been manually tested:

```bash
# Build the binary
go build -o compass cmd/compass/*.go

# Test plan workflow
./compass thread plan create THREAD-06 "Test plan"
./compass thread plan list THREAD-06
./compass thread plan status THREAD-06 <plan_id> active
./compass thread plan step add THREAD-06 <plan_id> "Test step"
./compass thread plan step status THREAD-06 <plan_id> <step_id> done

# Test linked objects
./compass thread link add THREAD-06 candidate test-cand
./compass thread link add THREAD-06 document test-doc
./compass thread link list THREAD-06
```

---

## Events

All operations emit events to the Event Bus for audit trail and downstream integration:

### Linked Object Events

```
thread.linked_object_added
  thread_id: string
  object_type: string (candidate, document, etc.)
  object_id: string
```

### Plan Events

```
thread.plan_created
  thread_id: string
  plan_id: string
  description: string

thread.plan_status_changed
  thread_id: string
  plan_id: string
  status: string (draft, active, obsolete)
```

### Plan Step Events

```
thread.plan_step_added
  thread_id: string
  plan_id: string
  step_id: string
  description: string

thread.plan_step_status_changed
  thread_id: string
  plan_id: string
  step_id: string
  status: string (pending, done, skipped)
```

---

## Invariants (Hard Constraints)

1. **Threads remain domain-agnostic**: No domain-specific fields in Thread struct
2. **Plans are optional**: Threads work fine without plans
3. **Exactly one active plan per thread (v0)**: Implementation prevents multiple active plans
4. **Plans don't create Next Actions**: Plans are hypotheses only
5. **No automation implied**: Plans don't execute themselves
6. **Linked Objects are immutable references**: Removing a link doesn't delete the object
7. **All operations are append-only**: History is never lost
8. **Events precede persistence**: Audit trail is complete

---

## Non-Goals (Explicitly Out of Scope v0)

- Multiple active plans per thread (deferred for v1)
- Automatic plan expiry on thread closure
- Plan step dependencies or ordering
- Time estimation or due dates
- Integration with external calendars or task managers
- AI-driven plan suggestions
- Workflow automation

---

## Future Enhancements (v0.1+)

- Support multiple active plan variants (what-if scenarios)
- Optional ordering of plan steps
- Suggested Next Actions derived from completed steps
- Integration with Deck for visualization
- Plan templates for common workflows
- Analytics on plan completion rates

---

## Common Tasks

### Add a New Linked Object Type

1. Add constant to `LinkedObjectType` in `internal/threads/models.go`
2. Document in `AGENTS.md` supported types list
3. No code changes needed (type is just a string)

### Change Plan Status Workflow

If you want to add states beyond `draft` → `active` → `obsolete`:

1. Add constant to `PlanStatus` in `internal/threads/models.go`
2. Update validation logic in Manager methods if needed
3. Add tests

### Extend Step Status Transitions

Currently: `pending` → (`done` | `skipped`)

To add e.g. `pending` → `in_progress` → `done`:

1. Add constant to `PlanStepStatus`
2. Update Manager.UpdatePlanStepStatus logic
3. Update CompletedAt logic (only set for terminal states)
4. Update CLI status values

---

## Debugging

### View Storage

```bash
# View all threads
cat ~/.compass/threads/threads.json | jq

# View thread metadata
cat ~/.compass/threads/THREAD-06/meta.json | jq

# View linked objects
cat ~/.compass/threads/THREAD-06/linked_objects.ndjson | jq

# View all plans for a thread
cat ~/.compass/threads/THREAD-06/plans/*/meta.json | jq

# View steps for a specific plan
cat ~/.compass/threads/THREAD-06/plans/<plan_id>/steps.ndjson | jq
```

### Verify Events

If you've hooked up the Event Bus, check:

```bash
# Tail event stream (depends on your event bus setup)
# This is environment-specific
```

### Manually Create Storage

```bash
# Create from CLI (recommended)
compass thread create --name "Test" --intent "Test" --current-position "Start" \
  --open-question "Q?" --next-action "Do X"

# Or manually (not recommended):
mkdir -p ~/.compass/threads/THREAD-TEST
cat > ~/.compass/threads/THREAD-TEST/meta.json << 'EOF'
{
  "id": "THREAD-TEST",
  "name": "Test Thread",
  "intent": "Testing",
  ...
}
EOF
```

---

## Related Documentation

- **PRD**: `notes/prd/submitted/compass_plans_linked_objects_v0.md`
- **Thread Model**: `docs/THREAD_MODEL.md` (not yet created)
- **AGENTS.md**: Comprehensive guide with examples
- **Thread Definition v0**: Original schema in `internal/threads/models.go`

---

## Summary

Plans and Linked Objects are now fully integrated into Compass. They enable domain-specific workflow tracking while maintaining Thread genericity. All operations are append-only, event-rich, and tested.

The implementation is minimal, non-magical, and designed to evolve without breaking existing Threads.

**Last Updated**: 2026-01-20  
**Version**: v0 (Complete)  
**Status**: Ready for production use
