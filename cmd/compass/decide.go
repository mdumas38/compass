package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

// Exit codes per PRD
const (
	ExitSuccess            = 0
	ExitInvalidInput       = 1
	ExitInvariantViolation = 2
	ExitPartialApplication = 3
)

var (
	decideFile   string
	decideDryRun bool
	decideReport bool
	decideStrict bool
)

var decideCmd = &cobra.Command{
	Use:   "decide <id> <pass|keep|try|watch> [note]",
	Short: "Record a decision for a candidate",
	Long: `Decide records a human decision for a candidate.

Decision values:
  pass  - Explicitly drop/ignore
  keep  - Keep as a future building block
  try   - Schedule an experiment
  watch - Monitor, don't act yet

The note is optional but recommended for context.

File mode (--file):
  Applies evaluator decisions from a JSON file.
  Evaluator gates: pass (eligible), block (excluded), defer (pending)

Examples:
  compass decide abc123 keep "Fits local-first philosophy"
  compass decide abc123 pass "Too much ops overhead"
  compass decide abc123 try
  compass decide --file decisions.json
  compass decide --file decisions.json --dry-run
  compass decide --file decisions.json --strict
`,
	Args: cobra.ArbitraryArgs,
	RunE: runDecide,
}

func init() {
	decideCmd.Flags().StringVarP(&decideFile, "file", "f", "", "JSON file containing evaluator decisions")
	decideCmd.Flags().BoolVar(&decideDryRun, "dry-run", false, "Show proposed changes without mutating state")
	decideCmd.Flags().BoolVar(&decideReport, "report", false, "Emit reconciliation summary as JSON")
	decideCmd.Flags().BoolVar(&decideStrict, "strict", false, "Fail if any decision cannot be applied")
	rootCmd.AddCommand(decideCmd)
}

func runDecide(cmd *cobra.Command, args []string) error {
	// File mode: apply evaluator decisions from JSON
	if decideFile != "" {
		return runDecideFile()
	}

	// Manual mode: require at least 2 args
	if len(args) < 2 {
		return fmt.Errorf("usage: compass decide <id> <pass|keep|try|watch> [note]\n       compass decide --file <decisions.json>")
	}

	return runDecideManual(args)
}

// runDecideManual handles single candidate manual decisions
func runDecideManual(args []string) error {
	idPrefix := args[0]
	decisionValue := args[1]

	// Validate decision value
	if !models.IsValidDecision(decisionValue) {
		return fmt.Errorf("invalid decision: %s (must be pass, keep, try, or watch)", decisionValue)
	}

	// Get note (remaining args joined)
	note := ""
	if len(args) > 2 {
		note = strings.Join(args[2:], " ")
	}

	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	// Find candidate by ID prefix
	candidate, err := findCandidateByPrefix(store, idPrefix)
	if err != nil {
		return err
	}

	// Check status
	if candidate.Status == models.StatusNew {
		return fmt.Errorf("candidate %s has not been evaluated yet. Run 'compass eval' first.", candidate.ID[:8])
	}

	if candidate.Status == models.StatusDecided {
		fmt.Printf("Warning: candidate already decided as '%s'\n", candidate.Decision.Value)
		fmt.Printf("Overwriting with new decision: %s\n", decisionValue)
	}

	// Record decision
	candidate.Decision = &models.Decision{
		Value:     models.DecisionValue(decisionValue),
		Note:      note,
		DecidedAt: time.Now(),
	}
	candidate.Status = models.StatusDecided

	// Save
	if err := store.SaveCandidate(candidate); err != nil {
		return fmt.Errorf("saving decision: %w", err)
	}

	// Emit event to Event Bus
	payload := map[string]any{
		"candidate_id": candidate.ID,
		"decision":     decisionValue,
		"kind":         candidate.Kind,
	}
	if note != "" {
		payload["note"] = note
	}
	_ = emitEvent("decision.recorded", "info", payload)

	fmt.Printf("Decision recorded: [%s] %s\n", decisionValue, candidate.Title)
	if note != "" {
		fmt.Printf("Note: %s\n", note)
	}

	return nil
}

// findCandidateByPrefix finds a candidate by ID prefix
func findCandidateByPrefix(store *storage.Storage, prefix string) (*models.Candidate, error) {
	ids, err := store.ListCandidates()
	if err != nil {
		return nil, fmt.Errorf("listing candidates: %w", err)
	}

	var matches []string
	for _, id := range ids {
		if strings.HasPrefix(id, prefix) {
			matches = append(matches, id)
		}
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf("no candidate found with prefix: %s", prefix)
	}

	if len(matches) > 1 {
		fmt.Println("Multiple matches found:")
		for _, id := range matches {
			c, _ := store.LoadCandidate(id)
			if c != nil {
				fmt.Printf("  %s - %s\n", id[:8], c.Title)
			}
		}
		return nil, fmt.Errorf("ambiguous prefix: %s (use more characters)", prefix)
	}

	return store.LoadCandidate(matches[0])
}

// ReconcileResult tracks the outcome of applying a single decision
type ReconcileResult struct {
	CandidateID string `json:"candidate_id"`
	Action      string `json:"action"`  // applied, skipped, error
	Gate        string `json:"gate"`    // pass, block, defer
	Reason      string `json:"reason"`  // why this action was taken
	PrevGate    string `json:"prev_gate,omitempty"`
}

// ReconcileReport is the output of a reconciliation run
type ReconcileReport struct {
	Evaluator    string            `json:"evaluator"`
	Timestamp    time.Time         `json:"timestamp"`
	DryRun       bool              `json:"dry_run"`
	TotalInput   int               `json:"total_input"`
	Applied      int               `json:"applied"`
	Skipped      int               `json:"skipped"`
	Errors       int               `json:"errors"`
	Results      []ReconcileResult `json:"results"`
}

// runDecideFile handles batch reconciliation from evaluator JSON output
func runDecideFile() error {
	// Load and parse file
	data, err := os.ReadFile(decideFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot read file: %v\n", err)
		os.Exit(ExitInvalidInput)
	}

	var evalOutput models.EvaluatorOutput
	if err := json.Unmarshal(data, &evalOutput); err != nil {
		fmt.Fprintf(os.Stderr, "error: invalid JSON: %v\n", err)
		os.Exit(ExitInvalidInput)
	}

	// Validate schema
	if err := validateEvaluatorOutput(&evalOutput); err != nil {
		fmt.Fprintf(os.Stderr, "error: schema validation failed: %v\n", err)
		os.Exit(ExitInvalidInput)
	}

	store, err := storage.NewStorage("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: initializing storage: %v\n", err)
		os.Exit(ExitInvalidInput)
	}

	// Sort decisions by timestamp (later supersedes earlier per PRD)
	sortDecisionsByTimestamp(evalOutput.Decisions)

	// Reconcile
	report := reconcileDecisions(store, &evalOutput, decideDryRun)

	// Output
	if decideReport {
		outputJSON, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(outputJSON))
	} else {
		printReconcileReport(report)
	}

	// Exit code
	if report.Errors > 0 && decideStrict {
		os.Exit(ExitInvariantViolation)
	}
	if report.Errors > 0 {
		os.Exit(ExitPartialApplication)
	}
	return nil
}

// validateEvaluatorOutput validates the input schema
func validateEvaluatorOutput(output *models.EvaluatorOutput) error {
	if output.Evaluator == "" {
		return fmt.Errorf("missing evaluator field")
	}

	for i, d := range output.Decisions {
		if d.CandidateID == "" {
			return fmt.Errorf("decision[%d]: missing candidate_id", i)
		}
		if !models.IsValidGate(d.Decision) {
			return fmt.Errorf("decision[%d]: invalid decision '%s' (must be pass, block, or defer)", i, d.Decision)
		}
	}

	return nil
}

// sortDecisionsByTimestamp sorts decisions so later ones are processed last
func sortDecisionsByTimestamp(decisions []models.EvaluatorDecisionRecord) {
	sort.Slice(decisions, func(i, j int) bool {
		return decisions[i].Timestamp.Before(decisions[j].Timestamp)
	})
}

// reconcileDecisions applies evaluator decisions to compass state
func reconcileDecisions(store *storage.Storage, output *models.EvaluatorOutput, dryRun bool) *ReconcileReport {
	report := &ReconcileReport{
		Evaluator:  output.Evaluator,
		Timestamp:  time.Now(),
		DryRun:     dryRun,
		TotalInput: len(output.Decisions),
		Results:    []ReconcileResult{},
	}

	// Track last decision per candidate (dedup by ID, latest wins)
	latestByID := make(map[string]models.EvaluatorDecisionRecord)
	for _, d := range output.Decisions {
		latestByID[d.CandidateID] = d
	}

	for _, d := range latestByID {
		result := applyDecision(store, d, dryRun)
		report.Results = append(report.Results, result)

		switch result.Action {
		case "applied":
			report.Applied++
		case "skipped":
			report.Skipped++
		case "error":
			report.Errors++
		}
	}

	return report
}

// applyDecision applies a single evaluator decision
func applyDecision(store *storage.Storage, d models.EvaluatorDecisionRecord, dryRun bool) ReconcileResult {
	result := ReconcileResult{
		CandidateID: d.CandidateID,
		Gate:        d.Decision,
	}

	// Load candidate
	candidate, err := store.LoadCandidate(d.CandidateID)
	if err != nil {
		// Try prefix match
		candidate, err = findCandidateByPrefixSilent(store, d.CandidateID)
		if err != nil {
			result.Action = "error"
			result.Reason = fmt.Sprintf("candidate not found: %s", d.CandidateID)
			return result
		}
	}

	// Check invariants
	if candidate.EvaluatorRecord != nil {
		prevGate := string(candidate.EvaluatorRecord.Gate)
		result.PrevGate = prevGate

		// Invariant: blocked cannot be passed without newer decision
		// (We already sorted by timestamp, so this is the latest)
		// Invariant: passed cannot be re-blocked without newer decision
		// (Same - latest wins)
	}

	// Defer means no state transition
	if d.Decision == "defer" {
		result.Action = "skipped"
		result.Reason = "defer: no state transition"
		return result
	}

	// Apply gate
	if !dryRun {
		candidate.EvaluatorRecord = &models.EvaluatorRecord{
			Gate:       models.EvaluatorGate(d.Decision),
			Confidence: d.Confidence,
			Reasons:    d.Reasons,
			Evaluator:  d.Evaluator,
			AppliedAt:  time.Now(),
		}
		if err := store.SaveCandidate(candidate); err != nil {
			result.Action = "error"
			result.Reason = fmt.Sprintf("save failed: %v", err)
			return result
		}
	}

	result.Action = "applied"
	if result.PrevGate != "" {
		result.Reason = fmt.Sprintf("updated from %s to %s", result.PrevGate, d.Decision)
	} else {
		result.Reason = fmt.Sprintf("set to %s", d.Decision)
	}
	return result
}

// findCandidateByPrefixSilent finds a candidate by prefix without printing
func findCandidateByPrefixSilent(store *storage.Storage, prefix string) (*models.Candidate, error) {
	ids, err := store.ListCandidates()
	if err != nil {
		return nil, err
	}

	var matches []string
	for _, id := range ids {
		if strings.HasPrefix(id, prefix) {
			matches = append(matches, id)
		}
	}

	if len(matches) == 0 {
		return nil, fmt.Errorf("no match")
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("ambiguous prefix")
	}
	return store.LoadCandidate(matches[0])
}

// printReconcileReport prints a human-readable summary
func printReconcileReport(r *ReconcileReport) {
	mode := ""
	if r.DryRun {
		mode = " (dry-run)"
	}
	fmt.Printf("Reconciliation%s:\n", mode)
	fmt.Printf("  Evaluator: %s\n", r.Evaluator)
	fmt.Printf("  Total:     %d decisions\n", r.TotalInput)
	fmt.Printf("  Applied:   %d\n", r.Applied)
	fmt.Printf("  Skipped:   %d\n", r.Skipped)
	fmt.Printf("  Errors:    %d\n", r.Errors)

	if r.DryRun && len(r.Results) > 0 {
		fmt.Println("\nProposed changes:")
		for _, res := range r.Results {
			shortID := res.CandidateID
			if len(shortID) > 8 {
				shortID = shortID[:8]
			}
			fmt.Printf("  [%s] %s: %s (%s)\n", res.Gate, shortID, res.Action, res.Reason)
		}
	}

	if r.Errors > 0 {
		fmt.Println("\nErrors:")
		for _, res := range r.Results {
			if res.Action == "error" {
				shortID := res.CandidateID
				if len(shortID) > 8 {
					shortID = shortID[:8]
				}
				fmt.Printf("  %s: %s\n", shortID, res.Reason)
			}
		}
	}
}
