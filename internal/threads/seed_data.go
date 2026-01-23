package threads

import "time"

// seedThreadData holds thread definition + plan scaffold
type seedThreadData struct {
	thread    *Thread
	planDesc  string
	planSteps []string
}

// canonicalSeedData returns all 18 threads to be created on first run
// Corresponds to PRD: Thread Materialization & Plan Scaffolding v0
func canonicalSeedData() []seedThreadData {
	now := time.Now()

	return []seedThreadData{
		// ============ GROUP-SYSTEM-FOUNDATIONS (existing threads) ============
		{
			thread: &Thread{
				ID:          "THREAD-01",
				Name:        "Thread System / Cognitive Safety",
				Description: "Define and enforce a minimal thread contract for safe pausing and resuming",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"system", "safety"},
				Intent:      "Define and enforce a minimal thread contract that allows work to be paused, resumed, and navigated without cognitive loss or overwhelm.",
				CurrentPosition: "Thread Definition v0 schema and invariants are implemented and enforced in code, but downstream systems (navigation, home loop) have not yet been integrated.",
				OpenQuestions: []string{
					"How should the Home loop surface thread state?",
					"How should unsafe threads be visually indicated?",
					"Should review be mandatory before certain transitions?",
				},
				NextAction: "Define the Home loop contract for thread navigation.",
				Blockers:   []string{},
				GroupID:    "GROUP-SYSTEM-FOUNDATIONS",
			},
			planDesc: "Establish thread contract and safety model",
			planSteps: []string{
				"Finalize Thread Definition v0 schema",
				"Implement safety invariants",
				"Integrate with Home Loop navigation",
				"Validate with real workflows",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-02",
				Name:        "Home Loop / Navigation (No Dead Ends)",
				Description: "Create a closed-loop navigation model with no dead ends",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"navigation", "ux"},
				Intent:      "Create a closed-loop navigation model where every interaction resolves to a stable state (Home, Thread, Review) with no dead ends.",
				CurrentPosition: "Conceptual agreement reached on closed-loop navigation, but canonical threads are not yet surfaced in Deck or Cog. Without thread visibility, a Home loop cannot be implemented or validated.",
				OpenQuestions: []string{
					"What are the minimal Home actions?",
					"What is the default return after thread interaction?",
					"How is \"review\" triggered?",
				},
				NextAction: "Write a minimal Home Loop v0 specification.",
				Blockers: []string{
					"Thread System schema must be finalized (now complete)",
					"Deck does not currently surface canonical threads from Compass",
					"Thread state is not yet observable outside Compass",
				},
				GroupID: "GROUP-SYSTEM-FOUNDATIONS",
			},
			planDesc: "Implement closed-loop navigation",
			planSteps: []string{
				"Define minimal Home actions",
				"Establish stable return states",
				"Wire Deck to surface threads",
				"Test navigation cycles",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-03",
				Name:        "Deck / Cog / Compass Responsibility Boundaries",
				Description: "Clearly define responsibilities for each system component",
				Status:      ThreadPausedDeprioritized,
				CreatedAt:   now,
				Tags:        []string{"architecture", "documentation"},
				Intent:      "Clearly define what Deck, Cog, and Compass are each responsible for so thread logic, navigation, and state transitions remain coherent and debuggable.",
				CurrentPosition: "Responsibilities are implicitly understood but not formally documented as a single source of truth.",
				OpenQuestions: []string{
					"Where does thread state mutation live?",
					"Who enforces invariants at runtime?",
					"What is Deck allowed to do vs observe?",
				},
				NextAction: "Draft a responsibility map document for Deck, Cog, and Compass.",
				Blockers:   []string{"Deprioritized in favor of Home Loop and Thread navigation work"},
				GroupID:    "GROUP-SYSTEM-FOUNDATIONS",
			},
			planDesc: "Document system responsibility boundaries",
			planSteps: []string{
				"Define responsibilities per system",
				"Document invariants",
				"Avoid refactors during Job Acquisition",
				"Resume only when pressure returns",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-04",
				Name:        "Agent Runners / Execution Model",
				Description: "Determine agent execution strategy with authority and safety preserved",
				Status:      ThreadParkedLongTerm,
				CreatedAt:   now,
				Tags:        []string{"agents", "execution"},
				Intent:      "Determine how and where agents execute work in a way that preserves authority, safety, and cognitive separation from the user's primary machine.",
				CurrentPosition: "Multiple execution models explored (Docker, Lima, bwrap, remote runners), with consensus forming around remote execution, but no decision record exists.",
				OpenQuestions: []string{
					"What is the minimal execution contract?",
					"How are artifacts returned?",
					"What authority boundaries are enforced?",
				},
				NextAction: "Write an Agent Execution ADR capturing the current decision state.",
				Blockers:   []string{"Home Loop not finalized", "Thread navigation still in flux"},
				GroupID:    "GROUP-SYSTEM-FOUNDATIONS",
			},
			planDesc: "Capture agent execution models",
			planSteps: []string{
				"Capture ideas only",
				"Avoid implementation",
				"Revisit post-job",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-13",
				Name:        "Thread Taxonomy, States, and Closure Rules",
				Description: "Formalize thread lifecycle and taxonomy for sustainable use",
				Status:      ThreadPausedDeprioritized,
				CreatedAt:   now,
				Tags:        []string{"system", "taxonomy"},
				Intent:      "Establish clear, enforceable rules for thread creation, lifecycle transitions, and closure so the system scales without becoming chaotic.",
				CurrentPosition: "Threads exist; lifecycle is partially enforced; closure rules are implicit.",
				OpenQuestions: []string{
					"What transitions are legal?",
					"When can a thread be closed?",
					"What prevents zombie threads?",
				},
				NextAction: "Observe current friction and document real problems.",
				Blockers:   []string{"Deprioritized while Job Acquisition active"},
				GroupID:    "GROUP-SYSTEM-FOUNDATIONS",
			},
			planDesc: "Formalize thread taxonomy and lifecycle",
			planSteps: []string{
				"Observe current friction",
				"Document real problems",
				"Propose rules only when necessary",
			},
		},

		// ============ GROUP-EXECUTION (Job Acquisition & Career) ============
		{
			thread: &Thread{
				ID:          "THREAD-06",
				Name:        "Job Acquisition (Primary Objective)",
				Description: "Pursue backend / infrastructure roles in alignment with sovereignty goals",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"objective", "career"},
				Intent:      "Acquire a role that advances system independence and technical leadership while preserving cognitive safety and long-term autonomy.",
				CurrentPosition: "Thread system groundwork complete; system now capable of holding multiple parallel efforts safely.",
				OpenQuestions: []string{
					"Which job-related subthreads should be activated first?",
					"How should outreach, prep, and applications be threaded?",
				},
				NextAction: "Identify and create the first job-focused subthread.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Acquire role with autonomy and technical focus",
			planSteps: []string{
				"Define acceptable roles and non-negotiables",
				"Ensure resume + LinkedIn alignment",
				"Run outreach funnel",
				"Evaluate interviews using boundary rules",
				"Close when offer accepted",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-09",
				Name:        "Resume, Narrative, and Signal Packaging",
				Description: "Finalize resume, headline, and professional narrative",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"career", "narrative"},
				Intent:      "Create a coherent, parser-safe resume and professional narrative that accurately represents technical capabilities and sovereignty goals.",
				CurrentPosition: "Resume structure agreed; narrative threads exist but not unified.",
				OpenQuestions: []string{
					"How should BG Labs be positioned?",
					"What is the single authentic story?",
				},
				NextAction: "Finalize resume JSON and lock narrative.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Package professional narrative and signals",
			planSteps: []string{
				"Finalize resume JSON (parser-safe)",
				"Lock headline and role framing",
				"Decide BG Labs placement strategy",
				"Produce one canonical story",
				"Mark complete when artifacts stabilize",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-10",
				Name:        "Outreach Mechanics & Funnel Control",
				Description: "Design and execute outreach funnel with tracking",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"career", "outreach"},
				Intent:      "Create a repeatable, low-friction outreach process that generates signal without creating overwhelm.",
				CurrentPosition: "Outreach targets identified; process not yet formalized.",
				OpenQuestions: []string{
					"Which channels are worth the time?",
					"What is the minimum viable template?",
				},
				NextAction: "Choose outreach channels and test first batch.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Design and execute outreach funnel",
			planSteps: []string{
				"Choose outreach channels (LinkedIn, referrals, etc.)",
				"Define low-effort outreach template",
				"Decide logging strategy",
				"Run small batch tests",
				"Adjust based on response signal",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-11",
				Name:        "Interview Red Flags & Boundary Tests",
				Description: "Define walkaway conditions and boundary tests for interviews",
				Status:      ThreadPausedWaiting,
				CreatedAt:   now,
				Tags:        []string{"career", "boundaries"},
				Intent:      "Establish clear, pre-defined boundary conditions so interviews are evaluated objectively, not reactively.",
				CurrentPosition: "Red flags understood intuitively; not yet formalized.",
				OpenQuestions: []string{
					"What are the deal-breakers?",
					"How do we test boundaries in real time?",
				},
				NextAction: "Define explicit red flags and walk-away conditions.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Define and apply boundary tests",
			planSteps: []string{
				"Define explicit red flags",
				"Define walk-away conditions",
				"Create interview question set",
				"Apply consistently",
				"Close only when obsolete",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-12",
				Name:        "Compass / Deck Operational Maturity",
				Description: "Identify and resolve friction in daily tool usage",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"system", "operations"},
				Intent:      "Build sufficient comfort and trust in Compass/Deck through daily use and targeted fixes, without expanding scope.",
				CurrentPosition: "Both tools functional; usability friction exists.",
				OpenQuestions: []string{
					"What's slowing down interaction?",
					"What small fixes create confidence?",
				},
				NextAction: "Identify friction while using Compass daily.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXECUTION",
			},
			planDesc: "Improve system comfort and reliability",
			planSteps: []string{
				"Identify friction while using Compass daily",
				"Patch only pain points",
				"Avoid feature creep",
				"Build trust in system",
				"Pause when calm is restored",
			},
		},

		// ============ GROUP-INFRASTRUCTURE (Hardware & Compute) ============
		{
			thread: &Thread{
				ID:          "THREAD-05",
				Name:        "MS-01 Hardware / Proxmox Execution Fabric",
				Description: "Bring up dedicated execution fabric for agent runners",
				Status:      ThreadBlocked,
				CreatedAt:   now,
				Tags:        []string{"hardware", "infrastructure"},
				Intent:      "Bring up MS-01 machines as a dedicated execution fabric for agent runners, separate from the user's macOS environment.",
				CurrentPosition: "Hardware acquired but not yet provisioned; RAM upgrade required before cluster bring-up.",
				OpenQuestions: []string{
					"VM vs LXC for agent workers?",
					"How many workers per node?",
					"How are jobs dispatched and tracked?",
				},
				NextAction: "Install RAM and boot first MS-01 into Proxmox.",
				Blockers:   []string{"RAM not installed", "Agent Execution Model not finalized"},
				GroupID:    "GROUP-INFRASTRUCTURE",
			},
			planDesc: "Provision execution fabric for agents",
			planSteps: []string{
				"Identify blocking constraints",
				"Decide whether unblock is worth it",
				"Park if not",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-14",
				Name:        "Compute Strategy & GPU Leverage",
				Description: "Define compute strategy and GPU utilization roadmap",
				Status:      ThreadParkedLongTerm,
				CreatedAt:   now,
				Tags:        []string{"hardware", "strategy"},
				Intent:      "Evaluate GPU leverage opportunities and define long-term compute strategy without distraction from primary objectives.",
				CurrentPosition: "GPU acquisition deferred; strategy not yet considered.",
				OpenQuestions: []string{
					"Which GPU architectures matter?",
					"When is GPU ROI positive?",
				},
				NextAction: "Collect data points without implementation pressure.",
				Blockers:   []string{"Income stability not yet established"},
				GroupID:    "GROUP-INFRASTRUCTURE",
			},
			planDesc: "Evaluate compute and GPU strategy",
			planSteps: []string{
				"Collect data points",
				"Ignore hype",
				"Decide post-income stability",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-15",
				Name:        "Homelab Execution Fabric (Non-Blocking)",
				Description: "Optional experimentation with homelab setup",
				Status:      ThreadParkedLongTerm,
				CreatedAt:   now,
				Tags:        []string{"hardware", "experimentation"},
				Intent:      "Safe container for homelab ideas and experiments without obligation to execute.",
				CurrentPosition: "Ideas exist; no implementation pressure.",
				OpenQuestions: []string{
					"What's worth experimenting with?",
				},
				NextAction: "Keep ideas only; no obligation to act.",
				Blockers:   []string{"None; explicitly optional"},
				GroupID:    "GROUP-INFRASTRUCTURE",
			},
			planDesc: "Safe space for homelab exploration",
			planSteps: []string{
				"Keep ideas only",
				"No obligation to act",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-08",
				Name:        "Hardware RAM Trading",
				Description: "Archive and lessons from RAM trading activities",
				Status:      ThreadParkedLongTerm,
				CreatedAt:   now,
				Tags:        []string{"hardware", "archived"},
				Intent:      "Preserve lessons learned from RAM trading without reopening the opportunity.",
				CurrentPosition: "Activity concluded; lessons documented.",
				OpenQuestions: []string{},
				NextAction: "Archive lessons learned; do not reopen casually.",
				Blockers:   []string{},
				GroupID:    "GROUP-INFRASTRUCTURE",
			},
			planDesc: "Archive RAM trading activities",
			planSteps: []string{
				"Archive lessons learned",
				"Do not reopen casually",
			},
		},

		// ============ GROUP-IDENTITY-STRATEGY (Long-Term Vision) ============
		{
			thread: &Thread{
				ID:          "THREAD-16",
				Name:        "Professional Identity & Role Framing",
				Description: "Reconcile professional identity with technical reality and goals",
				Status:      ThreadPausedWaiting,
				CreatedAt:   now,
				Tags:        []string{"identity", "career"},
				Intent:      "Explicitly reconcile tensions between current role framing and authentic technical identity.",
				CurrentPosition: "Tensions understood implicitly; not yet named explicitly.",
				OpenQuestions: []string{
					"What title feels true?",
					"How do we reconcile 'builder' vs 'systems thinker'?",
				},
				NextAction: "Name tensions explicitly and work toward reconciliation.",
				Blockers:   []string{},
				GroupID:    "GROUP-IDENTITY-STRATEGY",
			},
			planDesc: "Clarify and reconcile professional identity",
			planSteps: []string{
				"Name tensions explicitly",
				"Reconcile title vs reality",
				"Feed conclusions into resume",
				"Pause once clarity emerges",
			},
		},
		{
			thread: &Thread{
				ID:          "THREAD-17",
				Name:        "Sovereign Stack & Exit Trajectory",
				Description: "Define long-term autonomy and exit trajectory",
				Status:      ThreadParkedLongTerm,
				CreatedAt:   now,
				Tags:        []string{"strategy", "sovereignty"},
				Intent:      "Capture vision for technical autonomy and exit trajectory without execution pressure.",
				CurrentPosition: "Vision exists; not yet formally captured.",
				OpenQuestions: []string{
					"What does sovereignty mean operationally?",
					"What's the exit strategy?",
				},
				NextAction: "Capture vision for annual review.",
				Blockers:   []string{"No execution pressure"},
				GroupID:    "GROUP-IDENTITY-STRATEGY",
			},
			planDesc: "Capture long-term autonomy vision",
			planSteps: []string{
				"Capture vision",
				"No execution pressure",
				"Revisit annually or post-job",
			},
		},

		// ============ GROUP-EXPLORATION (Safe Curiosity Buffer) ============
		{
			thread: &Thread{
				ID:          "THREAD-18",
				Name:        "Exploration Buffer (Time-Boxed)",
				Description: "Safe container for interesting ideas and experiments",
				Status:      ThreadActive,
				CreatedAt:   now,
				Tags:        []string{"exploration", "experiments"},
				Intent:      "Preserve space for genuine curiosity without letting exploration borrow urgency from primary objectives.",
				CurrentPosition: "Ideas accumulate; container exists but undisciplined.",
				OpenQuestions: []string{
					"What deserves 30 minutes?",
					"What deserves a full thread?",
				},
				NextAction: "Log interesting ideas; time-box exploration.",
				Blockers:   []string{},
				GroupID:    "GROUP-EXPLORATION",
			},
			planDesc: "Manage exploration with time discipline",
			planSteps: []string{
				"Log interesting ideas",
				"Time-box exploration",
				"Promote ideas only if pressure persists",
			},
		},
	}
}
