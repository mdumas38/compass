package main

import (
	"fmt"

	"github.com/kamiquasi/tools/compass/internal/reconcile"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

var evalCmd = &cobra.Command{
	Use:   "eval",
	Short: "Evaluate candidates against constraints",
	Long: `Eval runs the reconciliation loop to evaluate candidates.

This is the core "controller" operation:
  - Finds all candidates with status=new
  - Evaluates them against the active policy (constraints/active.json)
  - Stores evaluation results (score, reasons, tags)
  - Auto-decides blocked candidates as "pass"

The operation is idempotent - running it twice produces the same result.

Examples:
  compass eval              # Evaluate all new candidates
  compass eval --all        # Re-evaluate all (even if policy unchanged)
  compass eval --dry-run    # Show what would be evaluated
`,
	RunE: runEval,
}

var (
	evalAll    bool
	evalDryRun bool
)

func init() {
	evalCmd.Flags().BoolVar(&evalAll, "all", false, "Re-evaluate all candidates (even if already evaluated)")
	evalCmd.Flags().BoolVar(&evalDryRun, "dry-run", false, "Show what would be evaluated without making changes")
	rootCmd.AddCommand(evalCmd)
}

func runEval(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	rec, err := reconcile.NewReconciler(store)
	if err != nil {
		return fmt.Errorf("initializing reconciler: %w", err)
	}

	// Get current policy hash for display
	hash, _ := store.GetPolicyHash()
	fmt.Printf("Policy hash: %s\n", hash)

	if evalDryRun {
		candidates, err := rec.NeedsEvaluation()
		if err != nil {
			return fmt.Errorf("checking candidates: %w", err)
		}

		if len(candidates) == 0 {
			fmt.Println("No candidates need evaluation.")
			return nil
		}

		fmt.Printf("\nWould evaluate %d candidates:\n", len(candidates))
		for _, c := range candidates {
			fmt.Printf("  - [%s] %s (%s)\n", c.Kind, c.Title, c.ID[:8])
		}
		return nil
	}

	// Run reconciliation
	fmt.Println("Running reconciliation...")
	result, err := rec.ReconcileAll()
	if err != nil {
		return fmt.Errorf("reconciliation failed: %w", err)
	}

	// Report results
	fmt.Printf("\nReconciliation complete:\n")
	fmt.Printf("  Evaluated:    %d\n", len(result.Evaluated))
	fmt.Printf("  Auto-decided: %d (blocked)\n", len(result.AutoDecided))
	fmt.Printf("  Skipped:      %d (already done)\n", len(result.Skipped))

	if len(result.Evaluated) > 0 {
		fmt.Println("\nEvaluated candidates:")
		for _, id := range result.Evaluated {
			c, _ := store.LoadCandidate(id)
			if c != nil {
				fmt.Printf("  [%3d] %s\n", c.Evaluation.Score, c.Title)
			}
		}
	}

	if len(result.AutoDecided) > 0 {
		fmt.Println("\nAuto-decided (blocked):")
		for _, id := range result.AutoDecided {
			c, _ := store.LoadCandidate(id)
			if c != nil {
				fmt.Printf("  [PASS] %s\n", c.Title)
			}
		}
	}

	// Show next step
	inbox, _ := rec.GetInboxCandidates()
	if len(inbox) > 0 {
		fmt.Printf("\n%d candidates ready for review. Run 'compass inbox' to decide.\n", len(inbox))
	}

	return nil
}
