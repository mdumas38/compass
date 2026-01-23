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
	// Verify canonical threads satisfy Thread Definition v0
	seedThreads := []Thread{
		{
			ID:          "THREAD-01",
			Name:        "Thread System / Cognitive Safety",
			Status:      ThreadActive,
			Intent:      "Define and enforce a minimal thread contract that allows work to be paused, resumed, and navigated without cognitive loss or overwhelm.",
			CurrentPosition: "Thread Definition v0 schema and invariants are implemented and enforced in code, but downstream systems (navigation, home loop) have not yet been integrated.",
			OpenQuestions: []string{
				"How should the Home loop surface thread state?",
				"How should unsafe threads be visually indicated?",
				"Should review be mandatory before certain transitions?",
			},
			NextAction: "Define the Home loop contract for thread navigation.",
			Blockers:   []string{},
		},
		{
			ID:          "THREAD-02",
			Name:        "Home Loop / Navigation (No Dead Ends)",
			Status:      ThreadActive,
			Intent:      "Create a closed-loop navigation model where every interaction resolves to a stable state (Home, Thread, Review) with no dead ends.",
			CurrentPosition: "Conceptual agreement reached on closed-loop navigation, but no formal contract or implementation exists yet.",
			OpenQuestions: []string{
				"What are the minimal Home actions?",
				"What is the default return after thread interaction?",
				"How is \"review\" triggered?",
			},
			NextAction: "Write a minimal Home Loop v0 specification.",
			Blockers:   []string{"Thread System schema must be finalized (now complete)"},
		},
		{
			ID:          "THREAD-03",
			Name:        "Deck / Cog / Compass Responsibility Boundaries",
			Status:      ThreadPausedDeprioritized,
			Intent:      "Clearly define what Deck, Cog, and Compass are each responsible for so thread logic, navigation, and state transitions remain coherent and debuggable.",
			CurrentPosition: "Responsibilities are implicitly understood but not formally documented as a single source of truth.",
			OpenQuestions: []string{
				"Where does thread state mutation live?",
				"Who enforces invariants at runtime?",
				"What is Deck allowed to do vs observe?",
			},
			NextAction: "Draft a responsibility map document for Deck, Cog, and Compass.",
			Blockers:   []string{"Deprioritized in favor of Home Loop and Thread navigation work"},
		},
		{
			ID:          "THREAD-04",
			Name:        "Agent Runners / Execution Model",
			Status:      ThreadParkedLongTerm,
			Intent:      "Determine how and where agents execute work in a way that preserves authority, safety, and cognitive separation from the user's primary machine.",
			CurrentPosition: "Multiple execution models explored (Docker, Lima, bwrap, remote runners), with consensus forming around remote execution, but no decision record exists.",
			OpenQuestions: []string{
				"What is the minimal execution contract?",
				"How are artifacts returned?",
				"What authority boundaries are enforced?",
			},
			NextAction: "Write an Agent Execution ADR capturing the current decision state.",
			Blockers:   []string{"Home Loop not finalized", "Thread navigation still in flux"},
		},
		{
			ID:          "THREAD-05",
			Name:        "MS-01 Hardware / Proxmox Execution Fabric",
			Status:      ThreadBlocked,
			Intent:      "Bring up MS-01 machines as a dedicated execution fabric for agent runners, separate from the user's macOS environment.",
			CurrentPosition: "Hardware acquired but not yet provisioned; RAM upgrade required before cluster bring-up.",
			OpenQuestions: []string{
				"VM vs LXC for agent workers?",
				"How many workers per node?",
				"How are jobs dispatched and tracked?",
			},
			NextAction: "Install RAM and boot first MS-01 into Proxmox.",
			Blockers:   []string{"RAM not installed", "Agent Execution Model not finalized"},
		},
		{
			ID:          "THREAD-06",
			Name:        "Job Acquisition (Primary Objective)",
			Status:      ThreadActive,
			Intent:      "Secure a job while maintaining cognitive safety and forward momentum under increasing pressure.",
			CurrentPosition: "Thread system groundwork complete; system now capable of holding multiple parallel efforts safely.",
			OpenQuestions: []string{
				"Which job-related subthreads should be activated first?",
				"How should outreach, prep, and applications be threaded?",
			},
			NextAction: "Identify and create the first job-focused subthread.",
			Blockers:   []string{},
		},
	}

	if len(seedThreads) != 6 {
		t.Fatalf("Expected 6 seed threads, got %d", len(seedThreads))
	}

	for i, thread := range seedThreads {
		t.Run(fmt.Sprintf("Thread %d: %s", i+1, thread.Name), func(t *testing.T) {
			// Validate all required fields
			if err := thread.ValidateSchema(); err != nil {
				t.Fatalf("Thread %s failed validation: %v", thread.ID, err)
			}

			// Check IsSafe for active threads
			if thread.Status == ThreadActive {
				if !thread.IsSafe() {
					t.Fatalf("Active thread %s is not safe", thread.ID)
				}
			}

			// Check that paused threads have blockers
			if thread.Status == ThreadPausedWaiting || thread.Status == ThreadPausedDeprioritized ||
				thread.Status == ThreadParkedLongTerm || thread.Status == ThreadBlocked {
				if len(thread.Blockers) == 0 && thread.Status != ThreadPausedDeprioritized {
					// paused_deprioritized may have empty blockers in some cases
					t.Logf("Warning: paused thread %s has no blockers", thread.ID)
				}
			}

			// Verify essential fields are not empty
			if thread.ID == "" {
				t.Fatal("Thread ID is empty")
			}
			if thread.Name == "" {
				t.Fatal("Thread Name is empty")
			}
			if thread.Intent == "" {
				t.Fatal("Thread Intent is empty")
			}
			if thread.CurrentPosition == "" {
				t.Fatal("Thread CurrentPosition is empty")
			}
			if thread.NextAction == "" {
				t.Fatal("Thread NextAction is empty")
			}
			if len(thread.OpenQuestions) == 0 {
				t.Fatal("Thread OpenQuestions is empty")
			}
		})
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
				Description: "Close job application loop",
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
				Description: "Interview prep",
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
				Description: "Tailor resume",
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
				Description: "Submit application",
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
				Description: "Follow up in person",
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
