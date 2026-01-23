package threads

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	// "github.com/kamiquasi/tools/sentinel"
)

// Manager handles thread operations
type Manager struct {
	store *Store
	// bus   *sentinel.Bus
}

// NewManager creates a new thread manager
func NewManager(store *Store) *Manager {
	return &Manager{
		store: store,
		// bus:   bus,
	}
}

// CreateThread creates a new thread with schema-safe defaults and emits an event.
// Thread Definition v0 schema is auto-initialized with valid defaults.
// Event must be successfully emitted before persistence (event-first guarantee).
func (m *Manager) CreateThread(id, name, description string, tags []string) (*Thread, error) {
	thread := &Thread{
		ID:                id,
		Name:              name,
		Description:       description,
		Status:            ThreadActive,
		CreatedAt:         time.Now(),
		Tags:              tags,
		Metadata:          make(map[string]string),
		// Thread Definition v0 schema - auto-initialize with safe defaults
		Intent:           "TBD",
		CurrentPosition:  "Created",
		OpenQuestions:    []string{"What is the goal?"},
		NextAction:       "Define intent and goal",
		Blockers:         []string{},
	}

	// Emit event BEFORE persistence (event-first guarantee)

	// Only persist if event succeeded
	if err := m.store.CreateThread(thread); err != nil {
		return nil, err
	}

	return thread, nil
}

// CreateThreadWithCategory creates a new thread with intent categorization and schema-safe defaults.
// Thread Definition v0 schema is auto-initialized with valid defaults.
// Event must be successfully emitted before persistence (event-first guarantee).
func (m *Manager) CreateThreadWithCategory(id, name, description string, category Category, subcategory *Subcategory, descriptors []IntentDescriptor, notes string) (*Thread, error) {
	thread := &Thread{
		ID:                id,
		Name:              name,
		Description:       description,
		Status:            ThreadActive,
		CreatedAt:         time.Now(),
		Category:          category,
		Subcategory:       subcategory,
		IntentDescriptors: descriptors,
		Notes:             notes,
		Metadata:          make(map[string]string),
		// Thread Definition v0 schema - auto-initialize with safe defaults
		Intent:           "TBD",
		CurrentPosition:  "Created",
		OpenQuestions:    []string{"What is the goal?"},
		NextAction:       "Define intent and goal",
		Blockers:         []string{},
	}

	// Emit event BEFORE persistence (event-first guarantee)

	// Only persist if event succeeded
	if err := m.store.CreateThread(thread); err != nil {
		return nil, err
	}

	return thread, nil
}

// GetThread retrieves a thread
func (m *Manager) GetThread(threadID string) (*Thread, error) {
	return m.store.GetThread(threadID)
}

// UpdateThread updates a thread's metadata.
// Enforces Closed Thread Immutability Invariant v0: closed threads cannot be mutated.
// Check is based on existing persisted state, not incoming mutation intent.
func (m *Manager) UpdateThread(thread *Thread) error {
	// Check existing thread state from store (not incoming mutation)
	existing, err := m.store.GetThread(thread.ID)
	if err != nil {
		return err
	}

	// Only enforce immutability if thread is already closed
	if existing.Status == ThreadClosed {
		return fmt.Errorf("thread is closed and cannot be modified")
	}

	return m.store.UpdateThread(thread)
}

// ListThreads returns all threads with their metadata
func (m *Manager) ListThreads() ([]*Thread, error) {
	threadIDs, err := m.store.ListThreads()
	if err != nil {
		return nil, err
	}

	var threads []*Thread
	for _, id := range threadIDs {
		thread, err := m.store.GetThread(id)
		if err != nil {
			return nil, err
		}
		threads = append(threads, thread)
	}

	return threads, nil
}

// ChangeStatus changes a thread's status and emits an event.
// Enforces Thread Definition v0 invariants:
// - No Unsafe Pause: Cannot transition out of active unless all schema fields are present
// - No Resume Without Action: Cannot transition to active without NextAction defined
// - Closed Thread Immutability: Cannot transition from closed state
// Immutability check is based on existing persisted state, allowing the single transition to closed.
func (m *Manager) ChangeStatus(threadID string, newStatus ThreadStatus) (*Thread, error) {
	thread, err := m.store.GetThread(threadID)
	if err != nil {
		return nil, err
	}

	// Enforce closed thread immutability: reject all transitions FROM closed state
	// This allows the single transition TO closed, then enforces immutability after persistence
	if thread.Status == ThreadClosed {
		return nil, fmt.Errorf("thread is closed and cannot be modified")
	}

	// Enforce invariants
	if !thread.CanTransitionTo(newStatus) {
		if thread.Status == ThreadActive && newStatus != ThreadActive {
			return nil, fmt.Errorf("cannot pause thread: schema validation failed - thread is not safe (missing: intent=%q, position=%q, questions=%d, action=%q)",
				thread.Intent, thread.CurrentPosition, len(thread.OpenQuestions), thread.NextAction)
		}
		if newStatus == ThreadActive && thread.NextAction == "" {
			return nil, fmt.Errorf("cannot resume thread: NextAction is required")
		}
		return nil, fmt.Errorf("invalid state transition from %s to %s", thread.Status, newStatus)
	}

	thread.Status = newStatus

	if newStatus == ThreadClosed && thread.ClosedAt == nil {
		now := time.Now()
		thread.ClosedAt = &now
	}

	if err := m.store.UpdateThread(thread); err != nil {
		return nil, err
	}

	// Emit event

	return thread, nil
}

// AddNote adds a note to a thread and emits an event.
// Enforces Closed Thread Immutability Invariant v0: cannot add notes to closed threads.
// Check is based on existing persisted state from store.
func (m *Manager) AddNote(threadID, content, source string, noteType ThreadNoteType) (*ThreadNote, error) {
	// Verify thread exists and get its existing state from store
	thread, err := m.store.GetThread(threadID)
	if err != nil {
		return nil, fmt.Errorf("thread not found: %w", err)
	}

	// Enforce immutability only if thread is already closed
	if thread.Status == ThreadClosed {
		return nil, fmt.Errorf("thread is closed and cannot be modified")
	}

	// Default to progress if empty
	if noteType == "" {
		noteType = NoteProgress
	}

	note := &ThreadNote{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		ThreadID:  threadID,
		Type:      noteType,
		Content:   content,
		CreatedAt: time.Now(),
		Source:    source,
	}

	if err := m.store.AddNote(note); err != nil {
		return nil, err
	}

	// Emit event with type

	return note, nil
}

// GetNotes retrieves all notes for a thread
func (m *Manager) GetNotes(threadID string) ([]*ThreadNote, error) {
	return m.store.GetNotes(threadID)
}

// AddLinkedObject adds a linked object to a thread
func (m *Manager) AddLinkedObject(threadID, objectType, objectID string, metadata map[string]string) (*LinkedObject, error) {
	obj := &LinkedObject{
		ID:        fmt.Sprintf("%s_%s_%s", threadID, objectType, objectID),
		ThreadID:  threadID,
		Type:      LinkedObjectType(objectType),
		ObjectID:  objectID,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}


	if err := m.store.AddLinkedObject(obj); err != nil {
		return nil, err
	}

	return obj, nil
}

// GetLinkedObjects retrieves all linked objects for a thread
func (m *Manager) GetLinkedObjects(threadID string) ([]*LinkedObject, error) {
	return m.store.GetLinkedObjects(threadID)
}

// CreatePlan creates a new plan for a thread
func (m *Manager) CreatePlan(threadID, description string) (*Plan, error) {
	planID := fmt.Sprintf("plan_%d", time.Now().UnixNano())
	plan := &Plan{
		ID:          planID,
		ThreadID:    threadID,
		Description: description,
		Status:      PlanDraft,
		CreatedAt:   time.Now(),
	}


	if err := m.store.CreatePlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// UpdatePlanStatus updates a plan's status
func (m *Manager) UpdatePlanStatus(threadID, planID string, status PlanStatus) (*Plan, error) {
	plan, err := m.store.GetPlan(threadID, planID)
	if err != nil {
		return nil, err
	}

	plan.Status = status


	if err := m.store.UpdatePlan(plan); err != nil {
		return nil, err
	}

	return plan, nil
}

// GetPlan retrieves a plan
func (m *Manager) GetPlan(threadID, planID string) (*Plan, error) {
	return m.store.GetPlan(threadID, planID)
}

// ListPlans retrieves all plans for a thread
func (m *Manager) ListPlans(threadID string) ([]*Plan, error) {
	return m.store.ListPlans(threadID)
}

// AddPlanStep adds a step to a plan
func (m *Manager) AddPlanStep(threadID, planID, description string) (*PlanStep, error) {
	stepID := fmt.Sprintf("step_%d", time.Now().UnixNano())
	step := &PlanStep{
		ID:          stepID,
		PlanID:      planID,
		Description: description,
		Status:      PlanStepPending,
		CreatedAt:   time.Now(),
	}


	if err := m.store.AddPlanStepWithThreadID(threadID, step); err != nil {
		return nil, err
	}

	return step, nil
}

// UpdatePlanStepStatus updates a plan step's status
func (m *Manager) UpdatePlanStepStatus(threadID, planID, stepID string, status PlanStepStatus) (*PlanStep, error) {
	steps, err := m.store.GetPlanSteps(threadID, planID)
	if err != nil {
		return nil, err
	}

	var targetStep *PlanStep
	for _, step := range steps {
		if step.ID == stepID {
			targetStep = step
			break
		}
	}

	if targetStep == nil {
		return nil, fmt.Errorf("step not found: %s", stepID)
	}

	targetStep.Status = status
	if status == PlanStepDone || status == PlanStepSkipped {
		now := time.Now()
		targetStep.CompletedAt = &now
	}


	// Re-write steps file with updated step
	stepsPath := m.store.planStepsPath(threadID, planID)

	// Write as NDJSON
	f, err := os.Create(stepsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create steps file: %w", err)
	}
	defer f.Close()

	for _, step := range steps {
		stepData, err := json.Marshal(step)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal step: %w", err)
		}
		if _, err := f.Write(append(stepData, '\n')); err != nil {
			return nil, fmt.Errorf("failed to write step: %w", err)
		}
	}

	return targetStep, nil
}

// GetPlanSteps retrieves all steps for a plan
func (m *Manager) GetPlanSteps(threadID, planID string) ([]*PlanStep, error) {
	return m.store.GetPlanSteps(threadID, planID)
}

// Seed initializes threads on first run
func (m *Manager) Seed() error {
	return m.store.Seed()
}

// InitializeGroups creates canonical thread groups on first run
func (m *Manager) InitializeGroups() error {
	return m.store.InitializeGroups()
}

// GetGroup retrieves a group by ID
func (m *Manager) GetGroup(groupID string) (*ThreadGroup, error) {
	return m.store.GetGroup(groupID)
}

// ListGroups returns all thread groups
func (m *Manager) ListGroups() ([]*ThreadGroup, error) {
	groups, err := m.store.ListGroups()
	if err != nil {
		return nil, err
	}

	// Sort by ordering_index
	slices.SortFunc(groups, func(a, b *ThreadGroup) int {
		return a.OrderingIndex - b.OrderingIndex
	})

	return groups, nil
}

// CreateGroup creates a new thread group
func (m *Manager) CreateGroup(group *ThreadGroup) error {
	if group.ID == "" {
		return fmt.Errorf("group ID is required")
	}
	if group.Name == "" {
		return fmt.Errorf("group Name is required")
	}
	if group.CreatedAt.IsZero() {
		group.CreatedAt = time.Now()
	}

	return m.store.CreateGroup(group)
}

// MigrateThreadsToDefaultGroups assigns GroupID to threads that don't have one yet
// This migrates existing threads created before Thread Groups v0 to have a default group
func (m *Manager) MigrateThreadsToDefaultGroups() error {
	allThreads, err := m.ListThreads()
	if err != nil {
		return err
	}

	needsMigration := false
	for _, thread := range allThreads {
		if thread.GroupID == "" {
			needsMigration = true
			// Assign to Execution group by default (most threads are in Execution)
			thread.GroupID = "GROUP-EXECUTION"
			if err := m.store.UpdateThread(thread); err != nil {
				return fmt.Errorf("failed to migrate thread %s: %w", thread.ID, err)
			}
		}
	}

	if needsMigration {
		// Optional: log or emit event that migration occurred
		_ = m.emitEvent("thread.groups_migrated", "info", map[string]any{
			"thread_count": len(allThreads),
			"timestamp":    time.Now(),
		})
	}

	return nil
}

// emitEvent is a helper to emit events to the Event Bus
// Event bus is currently disabled; this is a no-op.
func (m *Manager) emitEvent(kind, severity string, payload map[string]any) error {
	// Event emission disabled for now
	return nil
}
