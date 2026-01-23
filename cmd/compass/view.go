package main

import (
	"fmt"
	"strings"

	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

var viewCmd = &cobra.Command{
	Use:   "view <id>",
	Short: "View details of a candidate",
	Long: `View displays the full details of a candidate.

Examples:
  compass view abc123
  compass view abc12345  # More specific prefix
`,
	Args: cobra.ExactArgs(1),
	RunE: runView,
}

func init() {
	rootCmd.AddCommand(viewCmd)
}

func runView(cmd *cobra.Command, args []string) error {
	idPrefix := args[0]

	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	candidate, err := findCandidateByPrefix(store, idPrefix)
	if err != nil {
		return err
	}

	// Display candidate
	fmt.Printf("=== %s ===\n\n", candidate.Title)
	fmt.Printf("ID:      %s\n", candidate.ID)
	fmt.Printf("Kind:    %s\n", candidate.Kind)
	fmt.Printf("Status:  %s\n", candidate.Status)
	fmt.Printf("Created: %s\n", candidate.CreatedAt.Format("2006-01-02 15:04"))

	if candidate.Provenance != nil {
		fmt.Printf("\n--- Provenance ---\n")
		fmt.Printf("Source: %s (lines %d-%d)\n",
			candidate.Provenance.SourceFile,
			candidate.Provenance.StartLine,
			candidate.Provenance.EndLine)
	}

	if candidate.Body != "" {
		fmt.Printf("\n--- Body ---\n")
		fmt.Println(candidate.Body)
	}

	if len(candidate.Evidence) > 0 {
		fmt.Printf("\n--- Evidence ---\n")
		for _, e := range candidate.Evidence {
			fmt.Printf("  - %s\n", e)
		}
	}

	if candidate.Evaluation != nil {
		fmt.Printf("\n--- Evaluation ---\n")
		fmt.Printf("Score: %d/100\n", candidate.Evaluation.Score)
		fmt.Printf("Hash:  %s\n", candidate.Evaluation.ConstraintsHash)
		fmt.Printf("Date:  %s\n", candidate.Evaluation.EvaluatedAt.Format("2006-01-02 15:04"))

		if len(candidate.Evaluation.Reasons) > 0 {
			fmt.Println("Reasons:")
			for _, r := range candidate.Evaluation.Reasons {
				fmt.Printf("  %s\n", r)
			}
		}

		if len(candidate.Evaluation.Tags) > 0 {
			fmt.Printf("Tags: %s\n", strings.Join(candidate.Evaluation.Tags, ", "))
		}
	}

	if candidate.Decision != nil {
		fmt.Printf("\n--- Decision ---\n")
		fmt.Printf("Value: %s\n", candidate.Decision.Value)
		fmt.Printf("Date:  %s\n", candidate.Decision.DecidedAt.Format("2006-01-02 15:04"))
		if candidate.Decision.Note != "" {
			fmt.Printf("Note:  %s\n", candidate.Decision.Note)
		}
	}

	// Show next action hint
	fmt.Println()
	switch candidate.Status {
	case models.StatusNew:
		fmt.Println("Next: Run 'compass eval' to evaluate this candidate.")
	case models.StatusEvaluated:
		fmt.Printf("Next: Run 'compass decide %s <pass|keep|try|watch> \"note\"'\n", candidate.ID[:8])
	}

	return nil
}
