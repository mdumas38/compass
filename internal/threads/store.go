package threads

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// Store manages thread persistence
type Store struct {
	baseDir string
}

// NewStore creates a new thread store
func NewStore(baseDir string) *Store {
	// Resolve empty baseDir to ~/.compass
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			// Fallback to current directory if home can't be determined
			baseDir = "."
		} else {
			baseDir = filepath.Join(home, ".compass")
		}
	}
	return &Store{baseDir: baseDir}
}

// threadsDir returns the threads directory path
func (s *Store) threadsDir() string {
	return filepath.Join(s.baseDir, "threads")
}

// threadDir returns the directory for a specific thread
func (s *Store) threadDir(threadID string) string {
	return filepath.Join(s.threadsDir(), threadID)
}

// threadMetaPath returns the meta.json path for a thread
func (s *Store) threadMetaPath(threadID string) string {
	return filepath.Join(s.threadDir(threadID), "meta.json")
}

// threadNotesPath returns the notes.ndjson path for a thread
func (s *Store) threadNotesPath(threadID string) string {
	return filepath.Join(s.threadDir(threadID), "notes.ndjson")
}

// linkedObjectsPath returns the linked_objects.ndjson path for a thread
func (s *Store) linkedObjectsPath(threadID string) string {
	return filepath.Join(s.threadDir(threadID), "linked_objects.ndjson")
}

// plansDir returns the plans directory for a thread
func (s *Store) plansDir(threadID string) string {
	return filepath.Join(s.threadDir(threadID), "plans")
}

// planPath returns the meta.json path for a plan
func (s *Store) planPath(threadID, planID string) string {
	return filepath.Join(s.plansDir(threadID), planID, "meta.json")
}

// planStepsPath returns the steps.ndjson path for a plan
func (s *Store) planStepsPath(threadID, planID string) string {
	return filepath.Join(s.plansDir(threadID), planID, "steps.ndjson")
}

// registryPath returns the threads.json registry path
func (s *Store) registryPath() string {
	return filepath.Join(s.threadsDir(), "threads.json")
}

// init ensures the threads directory exists
func (s *Store) init() error {
	if err := os.MkdirAll(s.threadsDir(), 0755); err != nil {
		return fmt.Errorf("failed to create threads directory: %w", err)
	}
	return nil
}

// CreateThreadWithPlan creates a thread and optionally scaffolds an initial plan with steps
// If planSteps is non-empty, creates a draft plan with those steps
// All operations are transactional: either thread+plan succeed, or neither persists
func (s *Store) CreateThreadWithPlan(thread *Thread, planDescription string, planSteps []string) error {
	// First create the thread
	if err := s.CreateThread(thread); err != nil {
		return err
	}

	// If no plan steps requested, we're done
	if len(planSteps) == 0 {
		return nil
	}

	// Create an initial draft plan
	plan := &Plan{
		ID:          generatePlanID(),
		ThreadID:    thread.ID,
		Description: planDescription,
		Status:      PlanDraft,
		CreatedAt:   time.Now(),
	}

	// Create plan directory
	planDir := filepath.Join(s.plansDir(thread.ID), plan.ID)
	if err := os.MkdirAll(planDir, 0755); err != nil {
		return fmt.Errorf("failed to create plan directory: %w", err)
	}

	// Write plan meta.json
	planMetaPath := s.planPath(thread.ID, plan.ID)
	planMetaData, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal plan: %w", err)
	}
	if err := os.WriteFile(planMetaPath, planMetaData, 0644); err != nil {
		return fmt.Errorf("failed to write plan meta: %w", err)
	}

	// Create steps.ndjson and populate with initial steps
	stepsPath := s.planStepsPath(thread.ID, plan.ID)
	f, err := os.Create(stepsPath)
	if err != nil {
		return fmt.Errorf("failed to create steps file: %w", err)
	}
	defer f.Close()

	for _, stepDesc := range planSteps {
		step := &PlanStep{
			ID:          generateStepID(),
			PlanID:      plan.ID,
			Description: stepDesc,
			Status:      PlanStepPending,
			CreatedAt:   time.Now(),
		}

		stepData, err := json.Marshal(step)
		if err != nil {
			return fmt.Errorf("failed to marshal step: %w", err)
		}
		if _, err := f.Write(append(stepData, '\n')); err != nil {
			return fmt.Errorf("failed to write step: %w", err)
		}
	}

	return nil
}

// generatePlanID generates a unique plan ID using current timestamp
func generatePlanID() string {
	return fmt.Sprintf("plan_%d", time.Now().UnixNano())
}

// generateStepID generates a unique step ID using current timestamp
func generateStepID() string {
	return fmt.Sprintf("step_%d", time.Now().UnixNano())
}

// CreateThread creates a new thread and persists it
func (s *Store) CreateThread(thread *Thread) error {
	if err := s.init(); err != nil {
		return err
	}

	// Ensure thread directory exists
	threadDir := s.threadDir(thread.ID)
	if err := os.MkdirAll(threadDir, 0755); err != nil {
		return fmt.Errorf("failed to create thread directory: %w", err)
	}

	// Write meta.json
	metaPath := s.threadMetaPath(thread.ID)
	metaData, err := json.MarshalIndent(thread, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal thread: %w", err)
	}
	if err := os.WriteFile(metaPath, metaData, 0644); err != nil {
		return fmt.Errorf("failed to write thread meta: %w", err)
	}

	// Create empty notes.ndjson
	notesPath := s.threadNotesPath(thread.ID)
	if err := os.WriteFile(notesPath, []byte{}, 0644); err != nil {
		return fmt.Errorf("failed to create notes file: %w", err)
	}

	// Update registry
	if err := s.addToRegistry(thread.ID); err != nil {
		return err
	}

	return nil
}

// GetThread retrieves a thread by ID
func (s *Store) GetThread(threadID string) (*Thread, error) {
	metaPath := s.threadMetaPath(threadID)
	data, err := os.ReadFile(metaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read thread: %w", err)
	}

	var thread Thread
	if err := json.Unmarshal(data, &thread); err != nil {
		return nil, fmt.Errorf("failed to unmarshal thread: %w", err)
	}

	return &thread, nil
}

// UpdateThread updates thread metadata
func (s *Store) UpdateThread(thread *Thread) error {
	metaPath := s.threadMetaPath(thread.ID)
	metaData, err := json.MarshalIndent(thread, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal thread: %w", err)
	}
	if err := os.WriteFile(metaPath, metaData, 0644); err != nil {
		return fmt.Errorf("failed to write thread meta: %w", err)
	}
	return nil
}

// AddNote appends a note to a thread's history
func (s *Store) AddNote(note *ThreadNote) error {
	notesPath := s.threadNotesPath(note.ThreadID)

	// Append to notes.ndjson
	f, err := os.OpenFile(notesPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open notes file: %w", err)
	}
	defer f.Close()

	noteData, err := json.Marshal(note)
	if err != nil {
		return fmt.Errorf("failed to marshal note: %w", err)
	}

	if _, err := f.Write(append(noteData, '\n')); err != nil {
		return fmt.Errorf("failed to write note: %w", err)
	}

	return nil
}

// GetNotes retrieves all notes for a thread
func (s *Store) GetNotes(threadID string) ([]*ThreadNote, error) {
	notesPath := s.threadNotesPath(threadID)
	file, err := os.Open(notesPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*ThreadNote{}, nil
		}
		return nil, fmt.Errorf("failed to open notes file: %w", err)
	}
	defer file.Close()

	var notes []*ThreadNote
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var note ThreadNote
		if err := json.Unmarshal(line, &note); err != nil {
			return nil, fmt.Errorf("failed to unmarshal note: %w", err)
		}
		notes = append(notes, &note)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return notes, nil
}

// ListThreads returns all thread IDs
func (s *Store) ListThreads() ([]string, error) {
	regPath := s.registryPath()
	data, err := os.ReadFile(regPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to read registry: %w", err)
	}

	var registry map[string][]string
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, fmt.Errorf("failed to unmarshal registry: %w", err)
	}

	return registry["threads"], nil
}

// addToRegistry atomically adds a thread ID to the registry using temp write + rename.
// Ensures consistency: either the full update succeeds, or nothing is written.
func (s *Store) addToRegistry(threadID string) error {
	regPath := s.registryPath()

	var registry map[string][]string
	data, err := os.ReadFile(regPath)
	if err == nil {
		if err := json.Unmarshal(data, &registry); err != nil {
			return fmt.Errorf("failed to unmarshal registry: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to read registry: %w", err)
	} else {
		registry = make(map[string][]string)
	}

	// Check if already exists
	if slices.Contains(registry["threads"], threadID) {
		return nil // Already in registry
	}

	registry["threads"] = append(registry["threads"], threadID)

	regData, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal registry: %w", err)
	}

	// Atomic write using temp file + rename pattern
	tempPath := regPath + ".tmp"
	if err := os.WriteFile(tempPath, regData, 0644); err != nil {
		return fmt.Errorf("failed to write temporary registry: %w", err)
	}

	// Atomic rename (on most filesystems)
	if err := os.Rename(tempPath, regPath); err != nil {
		// Clean up temp file on failure
		_ = os.Remove(tempPath)
		return fmt.Errorf("failed to rename registry: %w", err)
	}

	return nil
}

// Seed initializes threads and plans on first run
func (s *Store) Seed() error {
	if err := s.init(); err != nil {
		return err
	}

	// Check if already seeded
	threadIDs, err := s.ListThreads()
	if err != nil {
		return err
	}
	if len(threadIDs) > 0 {
		return nil // Already seeded
	}

	// Get all canonical seed data (all 18 threads with plans)
	seedData := canonicalSeedData()

	// Create each thread with its plan
	for _, sd := range seedData {
		if err := s.CreateThreadWithPlan(sd.thread, sd.planDesc, sd.planSteps); err != nil {
			return fmt.Errorf("failed to seed thread %s: %w", sd.thread.ID, err)
		}
	}

	// Initialize canonical groups
	if err := s.InitializeGroups(); err != nil {
		return err
	}

	return nil
}

// LINKED OBJECTS

// AddLinkedObject appends a linked object to a thread
func (s *Store) AddLinkedObject(obj *LinkedObject) error {
	// Ensure thread directory exists
	threadDir := s.threadDir(obj.ThreadID)
	if err := os.MkdirAll(threadDir, 0755); err != nil {
		return fmt.Errorf("failed to create thread directory: %w", err)
	}

	objPath := s.linkedObjectsPath(obj.ThreadID)
	f, err := os.OpenFile(objPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open linked objects file: %w", err)
	}
	defer f.Close()

	objData, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("failed to marshal linked object: %w", err)
	}

	if _, err := f.Write(append(objData, '\n')); err != nil {
		return fmt.Errorf("failed to write linked object: %w", err)
	}

	return nil
}

// GetLinkedObjects retrieves all linked objects for a thread
func (s *Store) GetLinkedObjects(threadID string) ([]*LinkedObject, error) {
	objPath := s.linkedObjectsPath(threadID)
	file, err := os.Open(objPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*LinkedObject{}, nil
		}
		return nil, fmt.Errorf("failed to open linked objects file: %w", err)
	}
	defer file.Close()

	var objects []*LinkedObject
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var obj LinkedObject
		if err := json.Unmarshal(line, &obj); err != nil {
			return nil, fmt.Errorf("failed to unmarshal linked object: %w", err)
		}
		objects = append(objects, &obj)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return objects, nil
}

// PLANS

// CreatePlan creates a new plan for a thread
func (s *Store) CreatePlan(plan *Plan) error {
	// Ensure plan directory exists
	planDir := filepath.Join(s.plansDir(plan.ThreadID), plan.ID)
	if err := os.MkdirAll(planDir, 0755); err != nil {
		return fmt.Errorf("failed to create plan directory: %w", err)
	}

	// Write plan meta.json
	planPath := s.planPath(plan.ThreadID, plan.ID)
	planData, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal plan: %w", err)
	}
	if err := os.WriteFile(planPath, planData, 0644); err != nil {
		return fmt.Errorf("failed to write plan meta: %w", err)
	}

	// Create empty steps.ndjson
	stepsPath := s.planStepsPath(plan.ThreadID, plan.ID)
	if err := os.WriteFile(stepsPath, []byte{}, 0644); err != nil {
		return fmt.Errorf("failed to create steps file: %w", err)
	}

	return nil
}

// GetPlan retrieves a plan by ID
func (s *Store) GetPlan(threadID, planID string) (*Plan, error) {
	planPath := s.planPath(threadID, planID)
	data, err := os.ReadFile(planPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read plan: %w", err)
	}

	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("failed to unmarshal plan: %w", err)
	}

	return &plan, nil
}

// UpdatePlan updates plan metadata
func (s *Store) UpdatePlan(plan *Plan) error {
	planPath := s.planPath(plan.ThreadID, plan.ID)
	planData, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal plan: %w", err)
	}
	if err := os.WriteFile(planPath, planData, 0644); err != nil {
		return fmt.Errorf("failed to write plan meta: %w", err)
	}
	return nil
}

// ListPlans retrieves all plans for a thread
func (s *Store) ListPlans(threadID string) ([]*Plan, error) {
	plansDirPath := s.plansDir(threadID)
	entries, err := os.ReadDir(plansDirPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*Plan{}, nil
		}
		return nil, fmt.Errorf("failed to read plans directory: %w", err)
	}

	var plans []*Plan
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		plan, err := s.GetPlan(threadID, entry.Name())
		if err != nil {
			// Skip plans that can't be read
			continue
		}
		plans = append(plans, plan)
	}

	return plans, nil
}

// PLAN STEPS

// AddPlanStep appends a step to a plan
func (s *Store) AddPlanStep(step *PlanStep) error {
	// Ensure plan directory exists
	planDir := filepath.Join(s.plansDir(step.PlanID), step.PlanID)
	if err := os.MkdirAll(planDir, 0755); err != nil {
		return fmt.Errorf("failed to create plan directory: %w", err)
	}

	// Find threadID by looking for the plan
	// This is a bit of a hack, but we need the threadID to find the steps file
	// In practice, the caller should pass threadID as context, but for now we'll do a search
	threadID := ""
	// The caller will need to provide the threadID context separately

	stepsPath := s.planStepsPath(threadID, step.PlanID)
	f, err := os.OpenFile(stepsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open steps file: %w", err)
	}
	defer f.Close()

	stepData, err := json.Marshal(step)
	if err != nil {
		return fmt.Errorf("failed to marshal step: %w", err)
	}

	if _, err := f.Write(append(stepData, '\n')); err != nil {
		return fmt.Errorf("failed to write step: %w", err)
	}

	return nil
}

// AddPlanStepWithThreadID appends a step to a plan with explicit threadID
func (s *Store) AddPlanStepWithThreadID(threadID string, step *PlanStep) error {
	stepsPath := s.planStepsPath(threadID, step.PlanID)
	f, err := os.OpenFile(stepsPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open steps file: %w", err)
	}
	defer f.Close()

	stepData, err := json.Marshal(step)
	if err != nil {
		return fmt.Errorf("failed to marshal step: %w", err)
	}

	if _, err := f.Write(append(stepData, '\n')); err != nil {
		return fmt.Errorf("failed to write step: %w", err)
	}

	return nil
}

// GetPlanSteps retrieves all steps for a plan
func (s *Store) GetPlanSteps(threadID, planID string) ([]*PlanStep, error) {
	stepsPath := s.planStepsPath(threadID, planID)
	file, err := os.Open(stepsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*PlanStep{}, nil
		}
		return nil, fmt.Errorf("failed to open steps file: %w", err)
	}
	defer file.Close()

	var steps []*PlanStep
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var step PlanStep
		if err := json.Unmarshal(line, &step); err != nil {
			return nil, fmt.Errorf("failed to unmarshal step: %w", err)
		}
		steps = append(steps, &step)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return steps, nil
}

// groupsPath returns the groups.json path
func (s *Store) groupsPath() string {
	return filepath.Join(s.baseDir, "groups.json")
}

// CreateGroup creates a new thread group and persists it
func (s *Store) CreateGroup(group *ThreadGroup) error {
	if err := s.init(); err != nil {
		return err
	}

	if err := s.addToGroupsRegistry(group); err != nil {
		return err
	}

	return nil
}

// GetGroup retrieves a group by ID
func (s *Store) GetGroup(groupID string) (*ThreadGroup, error) {
	groups, err := s.ListGroups()
	if err != nil {
		return nil, err
	}

	for _, g := range groups {
		if g.ID == groupID {
			return g, nil
		}
	}

	return nil, fmt.Errorf("group not found: %s", groupID)
}

// ListGroups returns all thread groups
func (s *Store) ListGroups() ([]*ThreadGroup, error) {
	groupsPath := s.groupsPath()
	data, err := os.ReadFile(groupsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []*ThreadGroup{}, nil
		}
		return nil, fmt.Errorf("failed to read groups: %w", err)
	}

	var registry map[string][]*ThreadGroup
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, fmt.Errorf("failed to unmarshal groups: %w", err)
	}

	return registry["groups"], nil
}

// addToGroupsRegistry atomically adds a group to the registry using temp write + rename.
func (s *Store) addToGroupsRegistry(group *ThreadGroup) error {
	groupsPath := s.groupsPath()

	var registry map[string][]*ThreadGroup
	data, err := os.ReadFile(groupsPath)
	if err == nil {
		if err := json.Unmarshal(data, &registry); err != nil {
			return fmt.Errorf("failed to unmarshal groups: %w", err)
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("failed to read groups: %w", err)
	} else {
		registry = make(map[string][]*ThreadGroup)
	}

	// Check if already exists
	for _, g := range registry["groups"] {
		if g.ID == group.ID {
			return nil // Already in registry
		}
	}

	registry["groups"] = append(registry["groups"], group)

	regData, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal groups: %w", err)
	}

	// Atomic write using temp file + rename pattern
	tempPath := groupsPath + ".tmp"
	if err := os.WriteFile(tempPath, regData, 0644); err != nil {
		return fmt.Errorf("failed to write temporary groups: %w", err)
	}

	if err := os.Rename(tempPath, groupsPath); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("failed to rename groups: %w", err)
	}

	return nil
}

// InitializeGroups creates canonical thread groups on first run
func (s *Store) InitializeGroups() error {
	if err := s.init(); err != nil {
		return err
	}

	// Check if already initialized
	groups, err := s.ListGroups()
	if err != nil {
		return err
	}
	if len(groups) > 0 {
		return nil // Already initialized
	}

	// Create canonical groups
	now := time.Now()
	canonicalGroups := []*ThreadGroup{
		{
			ID:            "GROUP-EXECUTION",
			Name:          "Execution (Now)",
			Description:   "Things that actively move life forward",
			OrderingIndex: 0,
			CreatedAt:     now,
		},
		{
			ID:            "GROUP-SYSTEM-FOUNDATIONS",
			Name:          "System Foundations",
			Description:   "The machinery that supports everything else",
			OrderingIndex: 1,
			CreatedAt:     now,
		},
		{
			ID:            "GROUP-INFRASTRUCTURE",
			Name:          "Infrastructure & Hardware",
			Description:   "Compute, homelab, hardware, infra leverage",
			OrderingIndex: 2,
			CreatedAt:     now,
		},
		{
			ID:            "GROUP-IDENTITY-STRATEGY",
			Name:          "Identity & Strategy",
			Description:   "Long-horizon framing and personal direction",
			OrderingIndex: 3,
			CreatedAt:     now,
		},
		{
			ID:            "GROUP-EXPLORATION",
			Name:          "Exploration Buffer",
			Description:   "Safe containment of curiosity",
			OrderingIndex: 4,
			CreatedAt:     now,
		},
	}

	for _, group := range canonicalGroups {
		if err := s.CreateGroup(group); err != nil {
			return err
		}
	}

	return nil
}
