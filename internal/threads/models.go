package threads

import (
	"fmt"
	"time"
)

// ThreadStatus represents the lifecycle state of a Thread (Thread Definition v0)
type ThreadStatus string

const (
	ThreadActive            ThreadStatus = "active"
	ThreadPausedWaiting     ThreadStatus = "paused_waiting"
	ThreadPausedDeprioritized ThreadStatus = "paused_deprioritized"
	ThreadParkedLongTerm    ThreadStatus = "parked_long_term"
	ThreadBlocked           ThreadStatus = "blocked"
	ThreadClosed            ThreadStatus = "closed"
)

// ThreadNoteType represents the category of a thread note
type ThreadNoteType string

const (
	NoteProgress ThreadNoteType = "progress"
	NoteInsight  ThreadNoteType = "insight"
	NoteBlock    ThreadNoteType = "block"
	NoteDecision ThreadNoteType = "decision"
	NoteMeta     ThreadNoteType = "meta"
)

// Category represents the primary intent category of a thread
type Category string

const (
	CategoryObjective   Category = "objective"
	CategoryExploration Category = "exploration"
	CategoryTension     Category = "tension"
	CategoryBackground  Category = "background"
	CategoryIdentity    Category = "identity"
	CategoryDeferred    Category = "deferred"
)

var AllCategories = []Category{
	CategoryObjective,
	CategoryExploration,
	CategoryTension,
	CategoryBackground,
	CategoryIdentity,
	CategoryDeferred,
}

// Subcategory represents optional refinement of intent
type Subcategory string

const (
	// Objective subcategories
	SubcategoryFinancial Subcategory = "financial"
	SubcategoryCareer    Subcategory = "career"
	SubcategoryHealth    Subcategory = "health"
	SubcategoryCreative  Subcategory = "creative"
	SubcategorySystems   Subcategory = "systems"

	// Exploration subcategories
	SubcategoryTechnical   Subcategory = "technical"
	SubcategoryConceptual  Subcategory = "conceptual"
	SubcategoryMarket      Subcategory = "market"
	SubcategoryPersonal    Subcategory = "personal"

	// Tension subcategories
	SubcategoryValues    Subcategory = "values"
	SubcategoryTime      Subcategory = "time"
	SubcategoryEnergy    Subcategory = "energy"
	SubcategoryTradeoffs Subcategory = "tradeoffs"

	// Background subcategories
	SubcategorySocial         Subcategory = "social"
	SubcategoryEnvironmental  Subcategory = "environmental"
	SubcategoryCognitive      Subcategory = "cognitive"
)

// IntentDescriptor describes the intent energy
type IntentDescriptor string

const (
	DescriptorPreserve   IntentDescriptor = "preserve"
	DescriptorObserve    IntentDescriptor = "observe"
	DescriptorReduce     IntentDescriptor = "reduce"
	DescriptorIncrease   IntentDescriptor = "increase"
	DescriptorDecideLater IntentDescriptor = "decide_later"
	DescriptorUnderstand IntentDescriptor = "understand"
	DescriptorResolve    IntentDescriptor = "resolve"
	DescriptorAvoid      IntentDescriptor = "avoid"
	DescriptorPrepare    IntentDescriptor = "prepare"
	DescriptorMaintain   IntentDescriptor = "maintain"
)

var AllDescriptors = []IntentDescriptor{
	DescriptorPreserve,
	DescriptorObserve,
	DescriptorReduce,
	DescriptorIncrease,
	DescriptorDecideLater,
	DescriptorUnderstand,
	DescriptorResolve,
	DescriptorAvoid,
	DescriptorPrepare,
	DescriptorMaintain,
}

// GetSubcategoriesForCategory returns valid subcategories for a category
func GetSubcategoriesForCategory(cat Category) []Subcategory {
	switch cat {
	case CategoryObjective:
		return []Subcategory{
			SubcategoryFinancial,
			SubcategoryCareer,
			SubcategoryHealth,
			SubcategoryCreative,
			SubcategorySystems,
		}
	case CategoryExploration:
		return []Subcategory{
			SubcategoryTechnical,
			SubcategoryConceptual,
			SubcategoryMarket,
			SubcategoryPersonal,
		}
	case CategoryTension:
		return []Subcategory{
			SubcategoryValues,
			SubcategoryTime,
			SubcategoryEnergy,
			SubcategoryTradeoffs,
		}
	case CategoryBackground:
		return []Subcategory{
			SubcategoryFinancial,
			SubcategorySocial,
			SubcategoryEnvironmental,
			SubcategoryCognitive,
		}
	default:
		return []Subcategory{}
	}
}

// ThreadGroup represents a cognitive container for organizing related threads.
// Per PRD: Thread Groups cluster related threads to reduce surface complexity while preserving independence.
// Invariant: Threads belong to exactly one group; groups do not impose priority or execution order.
type ThreadGroup struct {
	ID            string    `json:"id"`              // GROUP-EXECUTION, GROUP-SYSTEM-FOUNDATIONS, etc.
	Name          string    `json:"name"`            // "Execution (Now)", "System Foundations"
	Description   string    `json:"description"`
	OrderingIndex int       `json:"ordering_index"`  // For display order
	CreatedAt     time.Time `json:"created_at"`
}

// Thread is a first-class durable unit of work.
// Schema defined in Thread Definition v0 PRD.
type Thread struct {
	ID                 string            `json:"id"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	Status             ThreadStatus      `json:"status"`
	CreatedAt          time.Time         `json:"created_at"`
	ClosedAt           *time.Time        `json:"closed_at,omitempty"`
	Tags               []string          `json:"tags,omitempty"`
	Metadata           map[string]string `json:"metadata,omitempty"`
	Category           Category          `json:"category"`
	Subcategory        *Subcategory      `json:"subcategory,omitempty"`
	IntentDescriptors  []IntentDescriptor `json:"intent_descriptors,omitempty"`
	Notes              string            `json:"notes,omitempty"`

	// Thread Definition v0 Schema Fields
	// Intent: Why does this thread exist at all? (Captures original motivation)
	Intent string `json:"intent"`

	// CurrentPosition: Where did work stop most recently? (Anchors resumption point)
	CurrentPosition string `json:"current_position"`

	// OpenQuestions: What is explicitly unresolved?
	OpenQuestions []string `json:"open_questions"`

	// NextAction: What is the very first concrete step to take when resuming? (Required, must be exactly one action)
	NextAction string `json:"next_action"`

	// Blockers: Why might this thread be paused or inactive?
	Blockers []string `json:"blockers"`

	// GroupID: Thread Group this thread belongs to (Thread Groups v0)
	// Invariant: Must belong to exactly one group.
	GroupID string `json:"group_id"`
}

// ThreadNote is an append-only entry in a thread's history
type ThreadNote struct {
	ID        string         `json:"id"`
	ThreadID  string         `json:"thread_id"`
	Type      ThreadNoteType `json:"type"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	Source    string         `json:"source"` // user | system | agent
}

// IsSafe returns true if a thread has all required schema fields populated.
// Invariant: No Unsafe Pause - A thread cannot transition out of active unless all schema fields are present.
func (t *Thread) IsSafe() bool {
	if t.Intent == "" {
		return false
	}
	if t.CurrentPosition == "" {
		return false
	}
	if len(t.OpenQuestions) == 0 {
		return false
	}
	if t.NextAction == "" {
		return false
	}
	// Blockers can be empty (list of strings can be empty)
	return true
}

// CanTransitionTo checks if a state transition is valid.
// Invariant: No Unsafe Pause - Cannot transition out of active without being safe.
// Invariant: No Resume Without Action - Cannot transition to active without NextAction defined.
func (t *Thread) CanTransitionTo(newStatus ThreadStatus) bool {
	// Transitioning OUT of active: must be safe
	if t.Status == ThreadActive && newStatus != ThreadActive {
		return t.IsSafe()
	}

	// Transitioning TO active: must have NextAction
	if newStatus == ThreadActive && t.NextAction == "" {
		return false
	}

	return true
}

// ValidateSchema ensures all required fields for a given status are present.
func (t *Thread) ValidateSchema() error {
	if t.ID == "" {
		return fmt.Errorf("thread ID is required")
	}
	if t.Name == "" {
		return fmt.Errorf("thread Name is required")
	}
	if t.Intent == "" {
		return fmt.Errorf("thread Intent is required (Thread Definition v0)")
	}
	if t.CurrentPosition == "" {
		return fmt.Errorf("thread CurrentPosition is required (Thread Definition v0)")
	}
	if len(t.OpenQuestions) == 0 {
		return fmt.Errorf("thread OpenQuestions must not be empty (Thread Definition v0)")
	}
	if t.NextAction == "" {
		return fmt.Errorf("thread NextAction is required (Thread Definition v0)")
	}

	// If paused, at least one blocker must be present
	if t.Status == ThreadPausedWaiting || t.Status == ThreadPausedDeprioritized ||
		t.Status == ThreadParkedLongTerm || t.Status == ThreadBlocked {
		if len(t.Blockers) == 0 {
			return fmt.Errorf("paused threads must have at least one blocker (Thread Definition v0)")
		}
	}

	return nil
}

// LinkedObjectType represents the type of external object linked to a thread
type LinkedObjectType string

const (
	LinkedObjectTypeCandidate LinkedObjectType = "candidate"
	LinkedObjectTypeDocument  LinkedObjectType = "document"
	LinkedObjectTypeEvent     LinkedObjectType = "event"
	LinkedObjectTypeInvoice   LinkedObjectType = "invoice"
	LinkedObjectTypeExternalID LinkedObjectType = "external_id"
	LinkedObjectTypeRepo      LinkedObjectType = "repo"
	LinkedObjectTypePlan      LinkedObjectType = "plan"
	LinkedObjectTypeSubmission LinkedObjectType = "submission"
)

// LinkedObject represents a reference from a Thread to a domain-specific entity.
// Linked Objects preserve Thread genericity by allowing external schema attachment.
// Per PRD: Linked Objects MUST own their own schema; Thread logic MUST NOT depend on object internals.
type LinkedObject struct {
	ID        string            `json:"id"`
	ThreadID  string            `json:"thread_id"`
	Type      LinkedObjectType  `json:"object_type"`
	ObjectID  string            `json:"object_id"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}

// PlanStatus represents the lifecycle of a plan
type PlanStatus string

const (
	PlanDraft    PlanStatus = "draft"
	PlanActive   PlanStatus = "active"
	PlanObsolete PlanStatus = "obsolete"
)

// Plan represents a hypothesis about steps required to close a Thread.
// Per PRD: Plans are optional, revisable, explicit, and non-authoritative.
// Exactly one active plan per thread (v0).
type Plan struct {
	ID          string     `json:"id"`
	ThreadID    string     `json:"thread_id"`
	Description string     `json:"description"`
	Status      PlanStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

// PlanStepStatus represents the state of a plan step
type PlanStepStatus string

const (
	PlanStepPending PlanStepStatus = "pending"
	PlanStepDone    PlanStepStatus = "done"
	PlanStepSkipped PlanStepStatus = "skipped"
)

// PlanStep represents a single step within a Plan.
// Per PRD: Steps MAY be ordered or unordered; no dependency graph required.
type PlanStep struct {
	ID          string         `json:"id"`
	PlanID      string         `json:"plan_id"`
	Description string         `json:"description"`
	Status      PlanStepStatus `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
}
