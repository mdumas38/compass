package threads

import (
	"fmt"
	"testing"
	"time"
)

func TestThreadValidation(t *testing.T) {
	tests := []struct {
		name      string
		thread    *Thread
		wantError bool
		errMsg    string
	}{
		{
			name: "complete thread passes validation",
			thread: &Thread{
				ID:               "test-1",
				Name:             "Test Thread",
				Intent:           "Make something work",
				CurrentPosition:  "Started implementation",
				OpenQuestions:    []string{"How to approach?"},
				NextAction:       "Read the docs",
				Blockers:         []string{},
				Status:           ThreadActive,
				CreatedAt:        time.Now(),
			},
			wantError: false,
		},
		{
			name: "missing intent fails validation",
			thread: &Thread{
				ID:               "test-2",
				Name:             "Test Thread",
				Intent:           "",
				CurrentPosition:  "Started",
				OpenQuestions:    []string{"Question?"},
				NextAction:       "Next step",
				Status:           ThreadActive,
				CreatedAt:        time.Now(),
			},
			wantError: true,
			errMsg:    "thread Intent is required (Thread Definition v0)",
		},
		{
			name: "missing current position fails validation",
			thread: &Thread{
				ID:               "test-3",
				Name:             "Test Thread",
				Intent:           "Do something",
				CurrentPosition:  "",
				OpenQuestions:    []string{"Q?"},
				NextAction:       "Next",
				Status:           ThreadActive,
				CreatedAt:        time.Now(),
			},
			wantError: true,
			errMsg:    "thread CurrentPosition is required (Thread Definition v0)",
		},
		{
			name: "empty open questions fails validation",
			thread: &Thread{
				ID:               "test-4",
				Name:             "Test Thread",
				Intent:           "Do something",
				CurrentPosition:  "Underway",
				OpenQuestions:    []string{},
				NextAction:       "Next",
				Status:           ThreadActive,
				CreatedAt:        time.Now(),
			},
			wantError: true,
			errMsg:    "thread OpenQuestions must not be empty (Thread Definition v0)",
		},
		{
			name: "missing next action fails validation",
			thread: &Thread{
				ID:               "test-5",
				Name:             "Test Thread",
				Intent:           "Do something",
				CurrentPosition:  "Underway",
				OpenQuestions:    []string{"Q?"},
				NextAction:       "",
				Status:           ThreadActive,
				CreatedAt:        time.Now(),
			},
			wantError: true,
			errMsg:    "thread NextAction is required (Thread Definition v0)",
		},
		{
			name: "paused without blockers fails validation",
			thread: &Thread{
				ID:               "test-6",
				Name:             "Test Thread",
				Intent:           "Do something",
				CurrentPosition:  "Paused",
				OpenQuestions:    []string{"Q?"},
				NextAction:       "Resume when ready",
				Blockers:         []string{},
				Status:           ThreadPausedWaiting,
				CreatedAt:        time.Now(),
			},
			wantError: true,
			errMsg:    "paused threads must have at least one blocker (Thread Definition v0)",
		},
		{
			name: "paused with blockers passes validation",
			thread: &Thread{
				ID:               "test-7",
				Name:             "Test Thread",
				Intent:           "Do something",
				CurrentPosition:  "Waiting",
				OpenQuestions:    []string{"Q?"},
				NextAction:       "Resume when ready",
				Blockers:         []string{"Waiting for decision"},
				Status:           ThreadPausedWaiting,
				CreatedAt:        time.Now(),
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.thread.ValidateSchema()
			if (err != nil) != tt.wantError {
				t.Fatalf("ValidateSchema() error = %v, wantError %v", err, tt.wantError)
			}
			if err != nil && tt.errMsg != "" && err.Error() != tt.errMsg {
				t.Fatalf("ValidateSchema() error = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestThreadIsSafe(t *testing.T) {
	tests := []struct {
		name      string
		thread    *Thread
		wantSafe  bool
	}{
		{
			name: "complete thread is safe",
			thread: &Thread{
				Intent:          "Do something",
				CurrentPosition: "In progress",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "Next step",
				Blockers:        []string{},
			},
			wantSafe: true,
		},
		{
			name: "thread missing intent is not safe",
			thread: &Thread{
				Intent:          "",
				CurrentPosition: "In progress",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "Next step",
			},
			wantSafe: false,
		},
		{
			name: "thread with empty questions is not safe",
			thread: &Thread{
				Intent:          "Do something",
				CurrentPosition: "In progress",
				OpenQuestions:   []string{},
				NextAction:      "Next step",
			},
			wantSafe: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.thread.IsSafe(); got != tt.wantSafe {
				t.Fatalf("IsSafe() = %v, want %v", got, tt.wantSafe)
			}
		})
	}
}

func TestThreadCanTransitionTo(t *testing.T) {
	tests := []struct {
		name      string
		thread    *Thread
		newStatus ThreadStatus
		canTrans  bool
		desc      string
	}{
		{
			name: "safe active thread can pause",
			thread: &Thread{
				Status:          ThreadActive,
				Intent:          "Do something",
				CurrentPosition: "In progress",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "Next step",
			},
			newStatus: ThreadPausedWaiting,
			canTrans:  true,
			desc:      "Complete thread can transition to paused",
		},
		{
			name: "unsafe active thread cannot pause",
			thread: &Thread{
				Status:          ThreadActive,
				Intent:          "", // Missing required field
				CurrentPosition: "In progress",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "Next step",
			},
			newStatus: ThreadPausedWaiting,
			canTrans:  false,
			desc:      "Incomplete thread cannot pause",
		},
		{
			name: "thread cannot resume without next action",
			thread: &Thread{
				Status:          ThreadPausedWaiting,
				Intent:          "Do something",
				CurrentPosition: "Paused",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "", // Missing required field for resume
				Blockers:        []string{"Blocked"},
			},
			newStatus: ThreadActive,
			canTrans:  false,
			desc:      "Cannot resume without NextAction",
		},
		{
			name: "thread can resume with next action",
			thread: &Thread{
				Status:          ThreadPausedWaiting,
				Intent:          "Do something",
				CurrentPosition: "Paused",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "Resume now",
				Blockers:        []string{"Unblocked"},
			},
			newStatus: ThreadActive,
			canTrans:  true,
			desc:      "Can resume when NextAction defined",
		},
		{
			name: "thread can close from active",
			thread: &Thread{
				Status:          ThreadActive,
				Intent:          "Do something",
				CurrentPosition: "Complete",
				OpenQuestions:   []string{"Q?"},
				NextAction:      "None",
			},
			newStatus: ThreadClosed,
			canTrans:  true,
			desc:      "Active thread can close",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.thread.CanTransitionTo(tt.newStatus); got != tt.canTrans {
				t.Fatalf("CanTransitionTo(%s) = %v, want %v (%s)", tt.newStatus, got, tt.canTrans, tt.desc)
			}
		})
	}
}

func TestCanonicalSeedThreads(t *testing.T) {
	store := NewStore(t.TempDir())
	if err := store.Seed(); err != nil {
		t.Fatalf("Seed() failed: %v", err)
	}

	seedData := canonicalSeedData()
	ids, err := store.ListThreads()
	if err != nil {
		t.Fatalf("ListThreads() failed: %v", err)
	}
	if len(ids) != len(seedData) {
		t.Fatalf("Expected %d seeded threads, got %d", len(seedData), len(ids))
	}

	seenStatus := map[ThreadStatus]bool{}
	for _, sd := range seedData {
		t.Run(fmt.Sprintf("%s: %s", sd.thread.ID, sd.thread.Name), func(t *testing.T) {
			thread, err := store.GetThread(sd.thread.ID)
			if err != nil {
				t.Fatalf("GetThread() failed: %v", err)
			}
			seenStatus[thread.Status] = true

			// Seed threads must satisfy Thread Definition v0
			if err := thread.ValidateSchema(); err != nil {
				t.Fatalf("Thread %s failed validation: %v", thread.ID, err)
			}
			if !thread.IsSafe() {
				t.Fatalf("Thread %s is not safe", thread.ID)
			}
			if _, err := store.GetGroup(thread.GroupID); err != nil {
				t.Fatalf("Thread %s has an unknown group: %v", thread.ID, err)
			}

			// Each seed thread comes with one draft plan and all its steps
			plans, err := store.ListPlans(thread.ID)
			if err != nil {
				t.Fatalf("ListPlans() failed: %v", err)
			}
			if len(plans) != 1 || plans[0].Status != PlanDraft {
				t.Fatalf("Expected one draft plan, got %v", plans)
			}
			steps, err := store.GetPlanSteps(thread.ID, plans[0].ID)
			if err != nil {
				t.Fatalf("GetPlanSteps() failed: %v", err)
			}
			if len(steps) != len(sd.planSteps) {
				t.Fatalf("Expected %d plan steps, got %d", len(sd.planSteps), len(steps))
			}
		})
	}

	// The examples should show every open status
	for _, status := range []ThreadStatus{ThreadActive, ThreadPausedWaiting, ThreadPausedDeprioritized, ThreadParkedLongTerm, ThreadBlocked} {
		if !seenStatus[status] {
			t.Errorf("No seed thread has status %s", status)
		}
	}
}

// LinkedObject Tests

func TestLinkedObject(t *testing.T) {
	tests := []struct {
		name   string
		object *LinkedObject
	}{
		{
			name: "candidate link",
			object: &LinkedObject{
				ID:        "link-1",
				ThreadID:  "THREAD-01",
				Type:      LinkedObjectTypeCandidate,
				ObjectID:  "candidate-042",
				CreatedAt: time.Now(),
			},
		},
		{
			name: "document link with metadata",
			object: &LinkedObject{
				ID:       "link-2",
				ThreadID: "THREAD-02",
				Type:     LinkedObjectTypeDocument,
				ObjectID: "doc-123",
				Metadata: map[string]string{
					"source": "email",
					"date":   "2024-01-20",
				},
				CreatedAt: time.Now(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.object.ID == "" {
				t.Fatal("LinkedObject ID is required")
			}
			if tt.object.ThreadID == "" {
				t.Fatal("LinkedObject ThreadID is required")
			}
			if tt.object.ObjectID == "" {
				t.Fatal("LinkedObject ObjectID is required")
			}
		})
	}
}

// Plan Tests

func TestPlan(t *testing.T) {
	tests := []struct {
		name   string
		plan   *Plan
		status PlanStatus
	}{
		{
			name: "draft plan",
			plan: &Plan{
				ID:          "plan-1",
				ThreadID:    "THREAD-01",
				Description: "Prepare planting day",
				Status:      PlanDraft,
				CreatedAt:   time.Now(),
			},
			status: PlanDraft,
		},
		{
			name: "active plan",
			plan: &Plan{
				ID:          "plan-2",
				ThreadID:    "THREAD-02",
				Description: "Repair the rain barrel",
				Status:      PlanActive,
				CreatedAt:   time.Now(),
			},
			status: PlanActive,
		},
		{
			name: "obsolete plan",
			plan: &Plan{
				ID:          "plan-3",
				ThreadID:    "THREAD-03",
				Description: "Old approach",
				Status:      PlanObsolete,
				CreatedAt:   time.Now(),
			},
			status: PlanObsolete,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.plan.ID == "" {
				t.Fatal("Plan ID is required")
			}
			if tt.plan.ThreadID == "" {
				t.Fatal("Plan ThreadID is required")
			}
			if tt.plan.Description == "" {
				t.Fatal("Plan Description is required")
			}
			if tt.plan.Status != tt.status {
				t.Fatalf("Plan status mismatch: got %s, expected %s", tt.plan.Status, tt.status)
			}
		})
	}
}

// PlanStep Tests

func TestPlanStep(t *testing.T) {
	tests := []struct {
		name   string
		step   *PlanStep
		status PlanStepStatus
	}{
		{
			name: "pending step",
			step: &PlanStep{
				ID:          "step-1",
				PlanID:      "plan-1",
				Description: "Invite volunteers",
				Status:      PlanStepPending,
				CreatedAt:   time.Now(),
			},
			status: PlanStepPending,
		},
		{
			name: "completed step",
			step: &PlanStep{
				ID:          "step-2",
				PlanID:      "plan-1",
				Description: "Lay out tools",
				Status:      PlanStepDone,
				CreatedAt:   time.Now(),
				CompletedAt: func() *time.Time { now := time.Now(); return &now }(),
			},
			status: PlanStepDone,
		},
		{
			name: "skipped step",
			step: &PlanStep{
				ID:          "step-3",
				PlanID:      "plan-2",
				Description: "Order extra seedlings",
				Status:      PlanStepSkipped,
				CreatedAt:   time.Now(),
				CompletedAt: func() *time.Time { now := time.Now(); return &now }(),
			},
			status: PlanStepSkipped,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.step.ID == "" {
				t.Fatal("PlanStep ID is required")
			}
			if tt.step.PlanID == "" {
				t.Fatal("PlanStep PlanID is required")
			}
			if tt.step.Description == "" {
				t.Fatal("PlanStep Description is required")
			}
			if tt.step.Status != tt.status {
				t.Fatalf("PlanStep status mismatch: got %s, expected %s", tt.step.Status, tt.status)
			}
		})
	}
}
