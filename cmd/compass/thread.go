package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/kamiquasi/tools/compass/internal/threads"
	"github.com/spf13/cobra"
)

// parseThreadID extracts the numeric part from a thread ID like "THREAD-07"
func parseThreadID(id string) int {
	if !strings.HasPrefix(id, "THREAD-") {
		return 0
	}
	numStr := strings.TrimPrefix(id, "THREAD-")
	num, _ := strconv.Atoi(numStr)
	return num
}

// maxExistingThreadID finds the maximum numeric ID among all existing threads
// Returns 0 if no threads exist
func maxExistingThreadID(threadIDs []string) int {
	max := 0
	for _, id := range threadIDs {
		if num := parseThreadID(id); num > max {
			max = num
		}
	}
	return max
}

// generateNextThreadID generates the next thread ID based on existing IDs
// Handles gaps gracefully (e.g., if THREAD-03 is deleted, next is still THREAD-07)
func generateNextThreadID(threadIDs []string) string {
	max := maxExistingThreadID(threadIDs)
	return fmt.Sprintf("THREAD-%02d", max+1)
}

var threadCmd = &cobra.Command{
	Use:   "thread",
	Short: "Manage work threads",
	Long: `Manage threads - long-lived work streams that structure your work over time.

Threads are first-class entities with lifecycle, history, and observability.`,
}

var threadCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new thread",
	Long:  `Create a new thread with a name and description.`,
	RunE:  runThreadCreate,
}

var threadListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all threads",
	RunE:  runThreadList,
}

var threadShowCmd = &cobra.Command{
	Use:   "show THREAD_ID",
	Short: "Show thread details and notes",
	Args:  cobra.ExactArgs(1),
	RunE:  runThreadShow,
}

var threadNoteCmd = &cobra.Command{
	Use:   "note THREAD_ID [CONTENT...]",
	Short: "Add a note to a thread",
	Long:  `Add an append-only note to a thread's history.`,
	Args:  cobra.MinimumNArgs(1),
	RunE:  runThreadNote,
}

var threadStatusCmd = &cobra.Command{
	Use:   "status THREAD_ID STATUS",
	Short: "Change thread status",
	Long:  `Change a thread's status (active, paused_waiting, paused_deprioritized, parked_long_term, blocked, closed).`,
	Args:  cobra.ExactArgs(2),
	RunE:  runThreadStatus,
}

func init() {
	rootCmd.AddCommand(threadCmd)
	threadCmd.AddCommand(threadCreateCmd)
	threadCmd.AddCommand(threadListCmd)
	threadCmd.AddCommand(threadShowCmd)
	threadCmd.AddCommand(threadNoteCmd)
	threadCmd.AddCommand(threadStatusCmd)
	threadCmd.AddCommand(threadPlanCmd)
	threadCmd.AddCommand(threadLinkCmd)

	threadPlanCmd.AddCommand(threadPlanCreateCmd)
	threadPlanCmd.AddCommand(threadPlanListCmd)
	threadPlanCmd.AddCommand(threadPlanStatusCmd)
	threadPlanCmd.AddCommand(threadPlanStepCmd)

	threadPlanStepCmd.AddCommand(threadPlanStepAddCmd)
	threadPlanStepCmd.AddCommand(threadPlanStepListCmd)
	threadPlanStepCmd.AddCommand(threadPlanStepStatusCmd)

	threadLinkCmd.AddCommand(threadLinkAddCmd)
	threadLinkCmd.AddCommand(threadLinkListCmd)

	threadCreateCmd.Flags().StringP("name", "n", "", "Thread name (optional if using interactive)")
	threadCreateCmd.Flags().StringP("description", "d", "", "Thread description (optional)")
	threadCreateCmd.Flags().StringSliceP("tags", "t", []string{}, "Optional tags")
	threadCreateCmd.Flags().StringP("category", "c", "", "Intent category (objective, exploration, tension, background, identity, deferred)")
	threadCreateCmd.Flags().StringP("subcategory", "s", "", "Subcategory (optional)")
	threadCreateCmd.Flags().StringSliceP("descriptors", "e", []string{}, "Intent descriptors (optional)")
	threadCreateCmd.Flags().BoolP("interactive", "i", false, "Use interactive guided creation")
	
	// Thread Definition v0 fields
	threadCreateCmd.Flags().String("intent", "", "Why this thread exists (required for non-interactive)")
	threadCreateCmd.Flags().String("current-position", "", "Where work stopped (required for non-interactive)")
	threadCreateCmd.Flags().StringSlice("open-question", []string{}, "Open questions (repeatable, required for non-interactive)")
	threadCreateCmd.Flags().String("next-action", "", "First step to take when resuming (required for non-interactive)")
	threadCreateCmd.Flags().StringSlice("blocker", []string{}, "Blockers if paused (repeatable)")
	threadCreateCmd.Flags().String("status", "active", "Thread status (active, paused_waiting, paused_deprioritized, parked_long_term, blocked, closed)")

	threadNoteCmd.Flags().StringP("source", "s", "user", "Source of the note (user, system, agent)")
	threadNoteCmd.Flags().StringP("type", "t", "progress", "Note type (progress, insight, block, decision, meta)")

	// Thread list group-aware display
	threadListCmd.Flags().BoolP("group", "g", false, "Display threads grouped by category")
	threadListCmd.Flags().StringP("only", "o", "", "Show only a specific group (GROUP-EXECUTION, GROUP-SYSTEM-FOUNDATIONS, GROUP-INFRASTRUCTURE, GROUP-IDENTITY-STRATEGY, GROUP-EXPLORATION)")
	threadListCmd.Flags().StringP("status", "s", "", "Filter by status (active, paused_waiting, paused_deprioritized, parked_long_term, blocked, closed)")
}

func runThreadCreate(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	// Generate ID using max+1 strategy (handles gaps, no collisions)
	threadIDs, _ := threadStore.ListThreads()
	threadID := generateNextThreadID(threadIDs)

	// Check if interactive mode
	interactive, _ := cmd.Flags().GetBool("interactive")
	if interactive {
		creator := threads.NewInteractiveCreator(os.Stdin, os.Stdout)
		input, err := creator.PromptForThread()
		if err != nil {
			return err
		}

		thread, err := mgr.CreateThreadWithCategory(
			threadID,
			input.Name,
			input.Description,
			input.Category,
			input.Subcategory,
			input.IntentDescriptors,
			input.Notes,
		)
		if err != nil {
			return err
		}

		fmt.Printf("✓ Created thread %s\n", thread.ID)
		fmt.Printf("  Name: %s\n", thread.Name)
		fmt.Printf("  Category: %s\n", thread.Category)
		if thread.Subcategory != nil {
			fmt.Printf("  Subcategory: %s\n", *thread.Subcategory)
		}
		if len(thread.IntentDescriptors) > 0 {
			fmt.Printf("  Intent: ")
			for i, d := range thread.IntentDescriptors {
				if i > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%s", d)
			}
			fmt.Printf("\n")
		}
		return nil
	}

	// Non-interactive mode with flags
	name, _ := cmd.Flags().GetString("name")
	desc, _ := cmd.Flags().GetString("description")
	category, _ := cmd.Flags().GetString("category")

	// If category is provided, use new method
	if category != "" {
		cat := threads.Category(category)
		var sub *threads.Subcategory
		subStr, _ := cmd.Flags().GetString("subcategory")
		if subStr != "" {
			s := threads.Subcategory(subStr)
			sub = &s
		}

		descriptorStrs, _ := cmd.Flags().GetStringSlice("descriptors")
		var descriptors []threads.IntentDescriptor
		for _, d := range descriptorStrs {
			descriptors = append(descriptors, threads.IntentDescriptor(d))
		}

		thread, err := mgr.CreateThreadWithCategory(threadID, name, desc, cat, sub, descriptors, "")
		if err != nil {
			return err
		}

		fmt.Printf("✓ Created thread %s\n", thread.ID)
		fmt.Printf("  %s\n", thread.Name)
		return nil
	}

	// Get Thread Definition v0 fields
	intent, _ := cmd.Flags().GetString("intent")
	currentPosition, _ := cmd.Flags().GetString("current-position")
	openQuestionsSlice, _ := cmd.Flags().GetStringSlice("open-question")
	nextAction, _ := cmd.Flags().GetString("next-action")
	blockersSlice, _ := cmd.Flags().GetStringSlice("blocker")
	statusStr, _ := cmd.Flags().GetString("status")
	
	// Validate schema fields are provided if creating with full schema
	if intent != "" || currentPosition != "" || len(openQuestionsSlice) > 0 || nextAction != "" {
		// Schema fields provided - require all mandatory ones
		if name == "" || intent == "" || currentPosition == "" || len(openQuestionsSlice) == 0 || nextAction == "" {
			return fmt.Errorf("when using schema fields, name, intent, current-position, open-question (at least one), and next-action are required")
		}
		
		// Validate status
		status := threads.ThreadStatus(statusStr)
		switch status {
		case threads.ThreadActive, threads.ThreadClosed, threads.ThreadBlocked, 
			threads.ThreadPausedWaiting, threads.ThreadPausedDeprioritized, threads.ThreadParkedLongTerm:
			// valid
		default:
			return fmt.Errorf("invalid status: %s", statusStr)
		}
		
		// For paused statuses, blockers are required
		if (status == threads.ThreadPausedWaiting || status == threads.ThreadPausedDeprioritized || 
			status == threads.ThreadParkedLongTerm || status == threads.ThreadBlocked) && len(blockersSlice) == 0 {
			return fmt.Errorf("paused/blocked threads must have at least one blocker")
		}
		
		// Create thread with all category info if provided
		thread, err := mgr.CreateThreadWithCategory(threadID, name, desc, threads.Category(category), nil, nil, "")
		if err != nil {
			return err
		}
		
		// Update with schema fields
		thread.Intent = intent
		thread.CurrentPosition = currentPosition
		thread.OpenQuestions = openQuestionsSlice
		thread.NextAction = nextAction
		thread.Blockers = blockersSlice
		thread.Status = status
		
		// Persist the full thread
		err = mgr.UpdateThread(thread)
		if err != nil {
			return err
		}
		
		fmt.Printf("✓ Created thread %s\n", thread.ID)
		fmt.Printf("  Name: %s\n", thread.Name)
		fmt.Printf("  Intent: %s\n", thread.Intent)
		fmt.Printf("  Current Position: %s\n", thread.CurrentPosition)
		fmt.Printf("  Next Action: %s\n", thread.NextAction)
		fmt.Printf("  Status: %s\n", thread.Status)
		return nil
	}
	
	// Legacy mode - name and desc required
	if name == "" || desc == "" {
		return fmt.Errorf("name and description required (or use --interactive/-i)")
	}

	tags, _ := cmd.Flags().GetStringSlice("tags")
	thread, err := mgr.CreateThread(threadID, name, desc, tags)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Created thread %s\n", thread.ID)
	fmt.Printf("  %s\n", thread.Name)
	return nil
}

func runThreadList(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	// Seed if needed
	mgr.Seed()
	mgr.InitializeGroups()

	// Migrate existing threads to default groups if needed
	mgr.MigrateThreadsToDefaultGroups()

	// Check if group-aware listing is requested
	showGroups, _ := cmd.Flags().GetBool("group")
	onlyGroup, _ := cmd.Flags().GetString("only")

	allThreads, err := mgr.ListThreads()
	if err != nil {
		return err
	}

	if len(allThreads) == 0 {
		fmt.Println("No threads found")
		return nil
	}

	// Apply status filter if requested
	statusFilter, _ := cmd.Flags().GetString("status")
	if statusFilter != "" {
		var filtered []*threads.Thread
		for _, t := range allThreads {
			if string(t.Status) == statusFilter {
				filtered = append(filtered, t)
			}
		}
		allThreads = filtered
		if len(allThreads) == 0 {
			fmt.Printf("No threads with status: %s\n", statusFilter)
			return nil
		}
	}

	// If not group-aware, use simple listing
	if !showGroups && onlyGroup == "" {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tCATEGORY\tSTATUS")
		for _, t := range allThreads {
			category := string(t.Category)
			if category == "" {
				category = "-"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", t.ID, t.Name, category, t.Status)
		}
		w.Flush()
		return nil
	}

	// Group-aware listing
	groups, err := mgr.ListGroups()
	if err != nil {
		return fmt.Errorf("failed to list groups: %w", err)
	}

	// Build thread map by group
	threadsByGroup := make(map[string][]*threads.Thread)
	for _, t := range allThreads {
		threadsByGroup[t.GroupID] = append(threadsByGroup[t.GroupID], t)
	}

	// If filtering by single group
	if onlyGroup != "" {
		var filteredGroups []*threads.ThreadGroup
		for _, g := range groups {
			if g.ID == onlyGroup {
				filteredGroups = append(filteredGroups, g)
				break
			}
		}

		if len(filteredGroups) == 0 {
			fmt.Printf("Group not found: %s\n", onlyGroup)
			return nil
		}

		groups = filteredGroups
	}

	// Display groups with threads
	for _, g := range groups {
		groupThreads := threadsByGroup[g.ID]
		fmt.Printf("\n%s (%d threads)\n", g.Name, len(groupThreads))
		fmt.Println(strings.Repeat("-", 60))

		if len(groupThreads) == 0 {
			fmt.Println("  (no threads)")
			continue
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  ID\tNAME\tSTATUS")
		for _, t := range groupThreads {
			fmt.Fprintf(w, "  %s\t%s\t%s\n", t.ID, t.Name, t.Status)
		}
		w.Flush()
	}

	return nil
}

// renderSummaryView renders a read-only thread summary per PRD: Thread Show v1 (Orientation-First)
// Orientation-first ordering: Header (ID, Group, Status), Intent, Plan, Suggested Next Step, Metadata
func renderSummaryView(mgr *threads.Manager, thread *threads.Thread, threadID string) error {
	// 1. Top-Level Orientation (FIRST)
	// User knows context (where they are) before action (what to do)
	fmt.Printf("%s — %s", threadID, thread.Name)
	fmt.Println()
	fmt.Printf("Group: %s\n", thread.GroupID)
	fmt.Printf("Status: %s\n\n", thread.Status)

	// 2. Intent (reframed from "Thread:" for clarity)
	if thread.Intent != "" {
		fmt.Printf("Intent:\n%s\n\n", thread.Intent)
	}

	// 3. Plan Rendering (Critical Fix)
	// Show all plans (draft, active, obsolete), never show completion markers or ordering enforcement
	plans, err := mgr.ListPlans(threadID)
	if err != nil {
		return fmt.Errorf("failed to list plans: %w", err)
	}

	if len(plans) == 0 {
		fmt.Println("Plan: (none defined yet)")
	} else {
		// Show the first/primary plan with status indicator
		primaryPlan := plans[0]
		statusLabel := string(primaryPlan.Status)
		fmt.Printf("Plan (%s, non-binding):\n", statusLabel)

		steps, err := mgr.GetPlanSteps(threadID, primaryPlan.ID)
		if err != nil {
			return fmt.Errorf("failed to get plan steps: %w", err)
		}

		if len(steps) == 0 {
			fmt.Println("  (no steps yet)")
		} else {
			// Render steps without completion markers (just numbering)
			for i, step := range steps {
				fmt.Printf("  %d. %s\n", i+1, step.Description)
			}
		}
		fmt.Println()
	}

	// 4. Suggested Next Step (reframed from "Next Action")
	// Language: "suggests" not "demands"
	fmt.Printf("Suggested Next Step:\n")
	if thread.NextAction == "" {
		fmt.Printf("(none defined yet)\n\n")
	} else {
		fmt.Printf("→ %s\n\n", thread.NextAction)
	}

	// 5. Metadata Footer (collapsed but present)
	fmt.Printf("Metadata:\n")
	fmt.Printf("  Created: %s\n", thread.CreatedAt.Format("2006-01-02"))

	// Compute Last Touched: use most recent note, or closed_at, or created_at
	var lastTouched time.Time = thread.CreatedAt
	notes, err := mgr.GetNotes(threadID)
	if err == nil && len(notes) > 0 {
		// Find most recent note
		for _, note := range notes {
			if note.CreatedAt.After(lastTouched) {
				lastTouched = note.CreatedAt
			}
		}
	}
	if thread.ClosedAt != nil && thread.ClosedAt.After(lastTouched) {
		lastTouched = *thread.ClosedAt
	}

	fmt.Printf("  Last Touched: %s\n", lastTouched.Format("2006-01-02"))

	// 6. Optional Linked Objects (if any)
	linkedObjects, err := mgr.GetLinkedObjects(threadID)
	if err == nil && len(linkedObjects) > 0 {
		// Sort by type then by created_at
		sort.Slice(linkedObjects, func(i, j int) bool {
			if linkedObjects[i].Type != linkedObjects[j].Type {
				return linkedObjects[i].Type < linkedObjects[j].Type
			}
			return linkedObjects[i].CreatedAt.Before(linkedObjects[j].CreatedAt)
		})

		fmt.Println("\n  Linked Objects:")
		for _, obj := range linkedObjects {
			fmt.Printf("    %s: %s\n", obj.Type, obj.ObjectID)
		}
	}

	return nil
}

func runThreadShow(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	thread, err := mgr.GetThread(threadID)
	if err != nil {
		return fmt.Errorf("Error: thread %s not found", threadID)
	}

	return renderSummaryView(mgr, thread, threadID)
}

func runThreadNote(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	source, _ := cmd.Flags().GetString("source")
	noteTypeStr, _ := cmd.Flags().GetString("type")

	// Validate note type
	noteType := threads.ThreadNoteType(noteTypeStr)
	switch noteType {
	case threads.NoteProgress, threads.NoteInsight, threads.NoteBlock, threads.NoteDecision, threads.NoteMeta:
		// valid
	default:
		return fmt.Errorf("invalid note type: %s (expected: progress, insight, block, decision, meta)", noteTypeStr)
	}

	// Read note content from stdin if available
	fi, _ := os.Stdin.Stat()
	var content string
	if (fi.Mode() & os.ModeCharDevice) == 0 {
		// Data from pipe
		data := make([]byte, 4096)
		n, _ := os.Stdin.Read(data)
		content = string(data[:n])
	} else if len(args) > 1 {
		// From remaining args
		for i := 1; i < len(args); i++ {
			if i > 1 {
				content += " "
			}
			content += args[i]
		}
	} else {
		return fmt.Errorf("no note content provided")
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	_, err = mgr.AddNote(threadID, content, source, noteType)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Added %s note to %s\n", noteTypeStr, threadID)
	return nil
}

func runThreadStatus(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	statusStr := args[1]

	status := threads.ThreadStatus(statusStr)
	switch status {
	case threads.ThreadActive, threads.ThreadClosed, threads.ThreadBlocked, threads.ThreadPausedWaiting, threads.ThreadPausedDeprioritized, threads.ThreadParkedLongTerm:
		// valid
	default:
		return fmt.Errorf("invalid status: %s (expected: active, closed, blocked, paused_waiting, paused_deprioritized, parked_long_term)", statusStr)
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	thread, err := mgr.ChangeStatus(threadID, status)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Changed %s status to %s\n", thread.ID, thread.Status)
	return nil
}

// PLANS

var threadPlanCmd = &cobra.Command{
	Use:   "plan",
	Short: "Manage thread plans",
	Long:  `Manage plans - hypothesized steps to close a thread.`,
}

var threadPlanCreateCmd = &cobra.Command{
	Use:   "create THREAD_ID DESCRIPTION",
	Short: "Create a new plan for a thread",
	Args:  cobra.ExactArgs(2),
	RunE:  runThreadPlanCreate,
}

var threadPlanListCmd = &cobra.Command{
	Use:   "list THREAD_ID",
	Short: "List all plans for a thread",
	Args:  cobra.ExactArgs(1),
	RunE:  runThreadPlanList,
}

var threadPlanStatusCmd = &cobra.Command{
	Use:   "status THREAD_ID PLAN_ID STATUS",
	Short: "Update plan status (draft, active, obsolete)",
	Args:  cobra.ExactArgs(3),
	RunE:  runThreadPlanStatus,
}

var threadPlanStepCmd = &cobra.Command{
	Use:   "step",
	Short: "Manage plan steps",
}

var threadPlanStepAddCmd = &cobra.Command{
	Use:   "add THREAD_ID PLAN_ID DESCRIPTION",
	Short: "Add a step to a plan",
	Args:  cobra.ExactArgs(3),
	RunE:  runThreadPlanStepAdd,
}

var threadPlanStepListCmd = &cobra.Command{
	Use:   "list THREAD_ID PLAN_ID",
	Short: "List all steps in a plan",
	Args:  cobra.ExactArgs(2),
	RunE:  runThreadPlanStepList,
}

var threadPlanStepStatusCmd = &cobra.Command{
	Use:   "status THREAD_ID PLAN_ID STEP_ID STATUS",
	Short: "Update step status (pending, done, skipped)",
	Args:  cobra.ExactArgs(4),
	RunE:  runThreadPlanStepStatus,
}

// LINKED OBJECTS

var threadLinkCmd = &cobra.Command{
	Use:   "link",
	Short: "Manage linked objects",
	Long:  `Link external objects to threads - candidates, documents, repos, etc.`,
}

var threadLinkAddCmd = &cobra.Command{
	Use:   "add THREAD_ID OBJECT_TYPE OBJECT_ID",
	Short: "Link an object to a thread",
	Args:  cobra.ExactArgs(3),
	RunE:  runThreadLinkAdd,
}

var threadLinkListCmd = &cobra.Command{
	Use:   "list THREAD_ID",
	Short: "List all linked objects for a thread",
	Args:  cobra.ExactArgs(1),
	RunE:  runThreadLinkList,
}

// PLAN HANDLERS

func runThreadPlanCreate(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	description := args[1]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	plan, err := mgr.CreatePlan(threadID, description)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Created plan %s\n", plan.ID)
	fmt.Printf("  Thread: %s\n", plan.ThreadID)
	fmt.Printf("  Status: %s\n", plan.Status)
	return nil
}

func runThreadPlanList(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	plans, err := mgr.ListPlans(threadID)
	if err != nil {
		return err
	}

	if len(plans) == 0 {
		fmt.Printf("No plans for thread %s\n", threadID)
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "PLAN_ID\tDESCRIPTION\tSTATUS\tCREATED")
	for _, plan := range plans {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", plan.ID, plan.Description, plan.Status, plan.CreatedAt.Format("2006-01-02"))
	}
	w.Flush()
	return nil
}

func runThreadPlanStatus(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	planID := args[1]
	statusStr := args[2]

	status := threads.PlanStatus(statusStr)
	switch status {
	case threads.PlanDraft, threads.PlanActive, threads.PlanObsolete:
		// valid
	default:
		return fmt.Errorf("invalid status: %s (expected: draft, active, obsolete)", statusStr)
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	plan, err := mgr.UpdatePlanStatus(threadID, planID, status)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Changed plan %s status to %s\n", plan.ID, plan.Status)
	return nil
}

func runThreadPlanStepAdd(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	planID := args[1]
	description := args[2]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	step, err := mgr.AddPlanStep(threadID, planID, description)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Added step %s\n", step.ID)
	fmt.Printf("  Status: %s\n", step.Status)
	return nil
}

func runThreadPlanStepList(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	planID := args[1]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	steps, err := mgr.GetPlanSteps(threadID, planID)
	if err != nil {
		return err
	}

	if len(steps) == 0 {
		fmt.Printf("No steps in plan %s\n", planID)
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "STEP_ID\tDESCRIPTION\tSTATUS")
	for _, step := range steps {
		fmt.Fprintf(w, "%s\t%s\t%s\n", step.ID, step.Description, step.Status)
	}
	w.Flush()
	return nil
}

func runThreadPlanStepStatus(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	planID := args[1]
	stepID := args[2]
	statusStr := args[3]

	status := threads.PlanStepStatus(statusStr)
	switch status {
	case threads.PlanStepPending, threads.PlanStepDone, threads.PlanStepSkipped:
		// valid
	default:
		return fmt.Errorf("invalid status: %s (expected: pending, done, skipped)", statusStr)
	}

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	step, err := mgr.UpdatePlanStepStatus(threadID, planID, stepID, status)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Changed step %s status to %s\n", step.ID, step.Status)
	return nil
}

// LINKED OBJECT HANDLERS

func runThreadLinkAdd(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]
	objectType := args[1]
	objectID := args[2]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	metadata := make(map[string]string)
	obj, err := mgr.AddLinkedObject(threadID, objectType, objectID, metadata)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Linked %s %s to thread %s\n", objectType, objectID, threadID)
	fmt.Printf("  Link ID: %s\n", obj.ID)
	return nil
}

func runThreadLinkList(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return err
	}

	threadID := args[0]

	threadStore := threads.NewStore(store.BaseDir)
	mgr := threads.NewManager(threadStore)

	objects, err := mgr.GetLinkedObjects(threadID)
	if err != nil {
		return err
	}

	if len(objects) == 0 {
		fmt.Printf("No linked objects for thread %s\n", threadID)
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "TYPE\tOBJECT_ID\tCREATED")
	for _, obj := range objects {
		fmt.Fprintf(w, "%s\t%s\t%s\n", obj.Type, obj.ObjectID, obj.CreatedAt.Format("2006-01-02"))
	}
	w.Flush()
	return nil
}
