package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Generate a daily report",
	Long: `Report generates a markdown summary of decisions.

The report includes:
  - Counts by decision type
  - Top 10 keep/try items by score
  - List of blocked items
  - Oldest unevaluated candidates (if any)

Examples:
  compass report --today     # Today's report
  compass report --all       # All-time report
  compass report --save      # Save to reports/YYYY-MM-DD.md
`,
	RunE: runReport,
}

var (
	reportToday bool
	reportAll   bool
	reportSave  bool
)

func init() {
	reportCmd.Flags().BoolVar(&reportToday, "today", true, "Generate report for today")
	reportCmd.Flags().BoolVar(&reportAll, "all", false, "Generate all-time report")
	reportCmd.Flags().BoolVar(&reportSave, "save", false, "Save report to file")
	rootCmd.AddCommand(reportCmd)
}

func runReport(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	candidates, err := store.LoadAllCandidates()
	if err != nil {
		return fmt.Errorf("loading candidates: %w", err)
	}

	// Filter by date if --today
	today := time.Now().Format("2006-01-02")
	if reportToday && !reportAll {
		var filtered []*models.Candidate
		for _, c := range candidates {
			if c.Decision != nil {
				decidedDate := c.Decision.DecidedAt.Format("2006-01-02")
				if decidedDate == today {
					filtered = append(filtered, c)
				}
			}
		}
		candidates = filtered
	}

	// Build report
	report := generateReport(candidates, today, reportAll)

	// Output
	fmt.Println(report)

	// Save if requested
	if reportSave {
		if err := store.SaveReport(today, report); err != nil {
			return fmt.Errorf("saving report: %w", err)
		}
		fmt.Printf("\nSaved to ~/.compass/reports/%s.md\n", today)
	}

	return nil
}

func generateReport(candidates []*models.Candidate, date string, allTime bool) string {
	var sb strings.Builder

	title := fmt.Sprintf("# Compass Report: %s", date)
	if allTime {
		title = "# Compass Report: All Time"
	}
	sb.WriteString(title + "\n\n")

	// Count by decision
	counts := map[models.DecisionValue]int{
		models.DecisionPass:  0,
		models.DecisionKeep:  0,
		models.DecisionTry:   0,
		models.DecisionWatch: 0,
	}
	var undecided, blocked []*models.Candidate

	for _, c := range candidates {
		if c.Decision != nil {
			counts[c.Decision.Value]++
			if c.Decision.Note == "auto-decided: blocked by policy" {
				blocked = append(blocked, c)
			}
		} else {
			undecided = append(undecided, c)
		}
	}

	// Summary
	sb.WriteString("## Summary\n\n")
	fmt.Fprintf(&sb, "| Decision | Count |\n")
	fmt.Fprintf(&sb, "|----------|-------|\n")
	fmt.Fprintf(&sb, "| Pass     | %d     |\n", counts[models.DecisionPass])
	fmt.Fprintf(&sb, "| Keep     | %d     |\n", counts[models.DecisionKeep])
	fmt.Fprintf(&sb, "| Try      | %d     |\n", counts[models.DecisionTry])
	fmt.Fprintf(&sb, "| Watch    | %d     |\n", counts[models.DecisionWatch])
	sb.WriteString("\n")

	// Top keep/try items
	var keepTry []*models.Candidate
	for _, c := range candidates {
		if c.Decision != nil && (c.Decision.Value == models.DecisionKeep || c.Decision.Value == models.DecisionTry) {
			keepTry = append(keepTry, c)
		}
	}

	if len(keepTry) > 0 {
		// Sort by score descending
		sort.Slice(keepTry, func(i, j int) bool {
			scoreI := 0
			scoreJ := 0
			if keepTry[i].Evaluation != nil {
				scoreI = keepTry[i].Evaluation.Score
			}
			if keepTry[j].Evaluation != nil {
				scoreJ = keepTry[j].Evaluation.Score
			}
			return scoreI > scoreJ
		})

		sb.WriteString("## Top Keep/Try Items\n\n")
		limit := min(10, len(keepTry))
		for i := range limit {
			c := keepTry[i]
			score := "—"
			if c.Evaluation != nil {
				score = fmt.Sprintf("%d", c.Evaluation.Score)
			}
			note := ""
			if c.Decision != nil && c.Decision.Note != "" {
				note = fmt.Sprintf(" — %s", c.Decision.Note)
			}
			fmt.Fprintf(&sb, "- [%s] **%s** (score: %s)%s\n", c.Decision.Value, c.Title, score, note)
		}
		sb.WriteString("\n")
	}

	// Blocked items
	if len(blocked) > 0 {
		sb.WriteString("## Blocked Items\n\n")
		for _, c := range blocked {
			reasons := ""
			if c.Evaluation != nil && len(c.Evaluation.Reasons) > 0 {
				reasons = fmt.Sprintf(" — %s", c.Evaluation.Reasons[0])
			}
			fmt.Fprintf(&sb, "- **%s**%s\n", c.Title, reasons)
		}
		sb.WriteString("\n")
	}

	// Undecided (shame list)
	if len(undecided) > 0 {
		sb.WriteString("## Pending Decisions\n\n")
		fmt.Fprintf(&sb, "*%d candidates awaiting decision*\n\n", len(undecided))

		// Sort by age (oldest first)
		sort.Slice(undecided, func(i, j int) bool {
			return undecided[i].CreatedAt.Before(undecided[j].CreatedAt)
		})

		for i, c := range undecided {
			if i >= 5 {
				fmt.Fprintf(&sb, "- ... and %d more\n", len(undecided)-5)
				break
			}
			age := time.Since(c.CreatedAt).Hours() / 24
			fmt.Fprintf(&sb, "- **%s** (%.0f days old)\n", c.Title, age)
		}
		sb.WriteString("\n")
	}

	// Footer
	sb.WriteString("---\n")
	fmt.Fprintf(&sb, "*Generated by Compass at %s*\n", time.Now().Format("2006-01-02 15:04"))

	return sb.String()
}
