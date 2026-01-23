package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "compass",
	Short: "A daily-use control loop that turns raw signal into explicit decisions",
	Long: `Compass is a local-first reconciliation engine for ideas and tasks.

It implements a controller pattern:
  - Ingest: Extract candidates from transcripts
  - Evaluate: Score candidates against constraints
  - Decide: Record human decisions with reasoning
  - Report: Generate daily summaries

Storage: ~/.compass/
`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	Execute()
}
