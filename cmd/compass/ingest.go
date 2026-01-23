package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kamiquasi/tools/compass/internal/extract"
	"github.com/kamiquasi/tools/compass/internal/freeform"
	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

var ingestCmd = &cobra.Command{
	Use:   "ingest",
	Short: "Extract candidates from transcripts or generator output",
	Long: `Ingest extracts candidates from transcript files using markers.

Supported markers:
  IDEA: <title>  - An idea to evaluate
  TODO: <title>  - A task to consider
  TRY: <title>   - Something to experiment with
  KEEP: <title>  - A building block to preserve

Everything after the marker until a blank line becomes the body.

Freeform ingestion:
  compass ingest --freeform <file>    Ingest unstructured text (requires review)
  compass ingest --freeform -         Ingest from stdin

Generator ingestion:
  compass ingest --generator <file>   Ingest generator output JSON (direct to candidates)
  compass ingest --generator -        Ingest from stdin

Examples:
  compass ingest --transcripts ~/notes/
  compass ingest --file ~/notes/2025-12-29.txt
  compass ingest --freeform ~/notes/thoughts.txt
  compass ingest --generator proposals.json
  generator generate notes.txt | compass ingest --generator -
`,
	RunE: runIngest,
}

var (
	transcriptsDir string
	transcriptFile string
	freeformFile   string
	generatorFile  string
	threadID       string
)

func init() {
	ingestCmd.Flags().StringVar(&transcriptsDir, "transcripts", "", "Directory containing transcript .txt files")
	ingestCmd.Flags().StringVar(&transcriptFile, "file", "", "Single transcript file to ingest")
	ingestCmd.Flags().StringVar(&freeformFile, "freeform", "", "Freeform text file or - for stdin (requires review)")
	ingestCmd.Flags().StringVar(&generatorFile, "generator", "", "Generator output JSON file or - for stdin (direct candidates)")
	ingestCmd.Flags().StringVar(&threadID, "thread", "", "Optional thread context (THREAD-XX)")
	rootCmd.AddCommand(ingestCmd)
}

func runIngest(cmd *cobra.Command, args []string) error {
	if transcriptsDir == "" && transcriptFile == "" && freeformFile == "" && generatorFile == "" {
		return fmt.Errorf("either --transcripts, --file, --freeform, or --generator is required")
	}

	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	// Handle generator ingestion
	if generatorFile != "" {
		return runGeneratorIngest(store, generatorFile)
	}

	// Handle freeform ingestion
	if freeformFile != "" {
		return runFreeformIngest(store, freeformFile)
	}

	// Existing structured ingestion flow
	var extracted []extract.ExtractedCandidate

	if transcriptFile != "" {
		// Single file mode
		absPath, err := filepath.Abs(transcriptFile)
		if err != nil {
			return fmt.Errorf("resolving path: %w", err)
		}

		candidates, err := extract.ExtractFromFile(absPath)
		if err != nil {
			return fmt.Errorf("extracting from file: %w", err)
		}
		extracted = candidates
		fmt.Printf("Extracted %d candidates from %s\n", len(candidates), transcriptFile)
	} else {
		// Directory mode
		absDir, err := filepath.Abs(transcriptsDir)
		if err != nil {
			return fmt.Errorf("resolving path: %w", err)
		}

		if _, err := os.Stat(absDir); os.IsNotExist(err) {
			return fmt.Errorf("directory does not exist: %s", absDir)
		}

		candidates, err := extract.ExtractFromDirectory(absDir)
		if err != nil {
			return fmt.Errorf("extracting from directory: %w", err)
		}
		extracted = candidates
		fmt.Printf("Extracted %d candidates from %s\n", len(candidates), transcriptsDir)
	}

	// Process extracted candidates
	var newCount, dupCount int
	for _, e := range extracted {
		candidate := e.ToCandidate()

		// Set thread context if provided
		if threadID != "" {
			candidate.ThreadID = &threadID
		}

		// Check if already exists (deduplication)
		if store.CandidateExists(candidate.ID) {
			dupCount++
			continue
		}

		// Append to inbox (audit trail)
		event := e.ToIngestEvent()
		if err := store.AppendToInbox(event); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to append to inbox: %v\n", err)
		}

		// Save canonical candidate
		if err := store.SaveCandidate(candidate); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving candidate %s: %v\n", candidate.ID, err)
			continue
		}

		newCount++
		fmt.Printf("  + [%s] %s\n", candidate.Kind, candidate.Title)
	}

	fmt.Printf("\nResults: %d new, %d duplicates skipped\n", newCount, dupCount)

	if newCount > 0 {
		// Emit event to Event Bus
		payload := map[string]interface{}{
			"count":      newCount,
			"duplicates": dupCount,
			"source":     "ingest",
		}
		if transcriptFile != "" {
			payload["file"] = transcriptFile
		} else if transcriptsDir != "" {
			payload["directory"] = transcriptsDir
		}
		if threadID != "" {
			payload["thread_id"] = threadID
		}
		_ = emitEvent("candidate.ingested", "info", payload)
		fmt.Println("\nRun 'compass eval' to evaluate new candidates.")
	}

	return nil
}

// runFreeformIngest handles freeform text ingestion with review workflow
func runFreeformIngest(store *storage.Storage, fileArg string) error {
	// Read input
	var text string
	var source, sourceRef string

	if fileArg == "-" {
		// stdin
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("reading from stdin: %w", err)
		}
		text = string(data)
		source = "stdin"
		sourceRef = ""
	} else {
		// file
		absPath, err := filepath.Abs(fileArg)
		if err != nil {
			return fmt.Errorf("resolving path: %w", err)
		}

		data, err := os.ReadFile(absPath)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}
		text = string(data)
		source = "file"
		sourceRef = absPath
	}

	if text == "" {
		return fmt.Errorf("input is empty")
	}

	// Stage 0: Capture verbatim
	capture := freeform.Capture(text, source, sourceRef)
	if err := store.SaveFreeformCapture(capture); err != nil {
		return fmt.Errorf("saving capture: %w", err)
	}
	fmt.Printf("Captured %d bytes (ID: %s)\n", len(text), capture.ID)
	_ = emitEvent("freeform.captured", "info", map[string]interface{}{
		"capture_id": capture.ID,
		"source":     source,
		"chars":      len(text),
	})

	// Stage 1-2: Analyze and propose
	config := freeform.DefaultProposerConfig()
	result := freeform.Propose(capture, config)

	fmt.Printf("\nStructural analysis:\n")
	if result.Suggestions != nil {
		fmt.Printf("  Paragraphs: %d\n", len(result.Suggestions.Paragraphs))
		fmt.Printf("  Repeated themes: %d\n", len(result.Suggestions.RepeatedThemes))
		fmt.Printf("  Possible markers: %d\n", len(result.Suggestions.PossibleMarkers))
	}

	// Emit structural suggestion event
	_ = emitEvent("freeform.structure.suggested", "info", map[string]interface{}{
		"capture_id": capture.ID,
		"paragraphs": len(result.Suggestions.Paragraphs),
		"themes":     len(result.Suggestions.RepeatedThemes),
		"hints":      len(result.Suggestions.PossibleMarkers),
	})

	// Save and display proposals
	fmt.Printf("\nFound %d candidate proposals:\n\n", len(result.Proposals))
	if len(result.Proposals) == 0 {
		fmt.Println("No proposals generated. Review the raw text to extract manually.")
		_ = emitEvent("candidate.proposal.empty", "info", map[string]interface{}{
			"capture_id": capture.ID,
		})
		return nil
	}

	for i, proposal := range result.Proposals {
		if err := store.SaveCandidateProposal(proposal); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to save proposal: %v\n", err)
		}
		_ = emitEvent("candidate.proposed", "info", map[string]interface{}{
			"proposal_id": proposal.ID,
			"capture_id":  capture.ID,
			"kind":        proposal.Kind,
			"confidence":  proposal.Confidence,
		})

		// Display proposal
		fmt.Printf("%d. [%s] %s (confidence: %.1f%%)\n", i+1, proposal.Kind, proposal.Title, proposal.Confidence*100)
		if proposal.Body != "" {
			// Show first 100 chars of body
			bodyPreview := proposal.Body
			if len(bodyPreview) > 100 {
				bodyPreview = bodyPreview[:100] + "..."
			}
			fmt.Printf("   %s\n", bodyPreview)
		}
		fmt.Println()
	}

	fmt.Println("Review these proposals in 'compass freeform-review' to accept/reject them.")
	return nil
}

// runGeneratorIngest handles generator JSON output ingestion
// Generator output flows directly to candidates (no intermediate proposal stage)
func runGeneratorIngest(store *storage.Storage, fileArg string) error {
	// Read input
	var data []byte
	var inputRef string
	var err error

	if fileArg == "-" {
		// stdin
		data, err = io.ReadAll(os.Stdin)
		if err != nil {
			return fmt.Errorf("reading from stdin: %w", err)
		}
		inputRef = "stdin"
	} else {
		// file
		absPath, err := filepath.Abs(fileArg)
		if err != nil {
			return fmt.Errorf("resolving path: %w", err)
		}

		data, err = os.ReadFile(absPath)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}
		inputRef = absPath
	}

	// Parse generator output
	genOutput, err := models.ParseGeneratorOutput(data)
	if err != nil {
		return fmt.Errorf("parsing generator output: %w", err)
	}

	if len(genOutput.Candidates) == 0 {
		fmt.Println("Generator produced no candidates.")
		return nil
	}

	// Process candidates
	var newCount, dupCount int
	for _, genCand := range genOutput.Candidates {
		candidate := genCand.ToCandidate(inputRef)

		// Set thread context if provided
		if threadID != "" {
			candidate.ThreadID = &threadID
		}

		// Check if already exists (deduplication)
		if store.CandidateExists(candidate.ID) {
			dupCount++
			continue
		}

		// Append to inbox (audit trail)
		event := genCand.ToIngestEvent(inputRef)
		if err := store.AppendToInbox(event); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to append to inbox: %v\n", err)
		}

		// Save canonical candidate
		if err := store.SaveCandidate(candidate); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving candidate %s: %v\n", candidate.ID, err)
			continue
		}

		newCount++
		fmt.Printf("  + [%s] %s\n", candidate.Kind, candidate.Title)
	}

	fmt.Printf("\nResults: %d new, %d duplicates skipped\n", newCount, dupCount)

	if newCount > 0 {
		// Emit event to Event Bus
		payload := map[string]interface{}{
			"count":       newCount,
			"duplicates":  dupCount,
			"source":      "generator",
			"generator":   genOutput.GeneratorID,
			"invocation":  genOutput.InvocationID,
			"input":       genOutput.InputRef,
		}
		if threadID != "" {
			payload["thread_id"] = threadID
		}
		_ = emitEvent("candidate.ingested", "info", payload)
		fmt.Println("\nRun 'compass eval' to evaluate new candidates.")
	}

	return nil
}
