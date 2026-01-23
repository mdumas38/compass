package extract

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
)

// Marker patterns (case-insensitive)
// Format: MARKER: title
// Body: everything until blank line or next marker
var markerPattern = regexp.MustCompile(`(?i)^(IDEA|TODO|TRY|KEEP):\s*(.+)$`)

// ExtractedCandidate represents a candidate extracted from a transcript
type ExtractedCandidate struct {
	Kind       models.Kind
	Title      string
	Body       string
	Evidence   []string
	SourceFile string
	StartLine  int
	EndLine    int
}

// ExtractFromFile extracts candidates from a single transcript file
func ExtractFromFile(path string) ([]ExtractedCandidate, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	filename := filepath.Base(path)
	scanner := bufio.NewScanner(f)

	var candidates []ExtractedCandidate
	var current *ExtractedCandidate
	var bodyLines []string
	lineNum := 0

	flushCurrent := func() {
		if current != nil {
			current.Body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
			current.EndLine = lineNum
			// Evidence includes the marker line and first few body lines
			current.Evidence = buildEvidence(current.Title, bodyLines)
			candidates = append(candidates, *current)
			current = nil
			bodyLines = nil
		}
	}

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check for marker
		if match := markerPattern.FindStringSubmatch(line); match != nil {
			// Flush previous candidate if any
			flushCurrent()

			// Start new candidate
			kind := parseKind(match[1])
			title := strings.TrimSpace(match[2])

			current = &ExtractedCandidate{
				Kind:       kind,
				Title:      title,
				SourceFile: filename,
				StartLine:  lineNum,
			}
			bodyLines = []string{}
			continue
		}

		// If we're in a candidate, collect body
		if current != nil {
			// Blank line ends the candidate
			if strings.TrimSpace(line) == "" {
				flushCurrent()
				continue
			}
			bodyLines = append(bodyLines, line)
		}
	}

	// Flush any remaining candidate
	flushCurrent()

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return candidates, nil
}

// ExtractFromDirectory extracts candidates from all .txt files in a directory
func ExtractFromDirectory(dir string) ([]ExtractedCandidate, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var all []ExtractedCandidate
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}

		path := filepath.Join(dir, e.Name())
		candidates, err := ExtractFromFile(path)
		if err != nil {
			// Log error but continue with other files
			continue
		}
		all = append(all, candidates...)
	}

	return all, nil
}

// ToCandidate converts an ExtractedCandidate to a models.Candidate
func (e *ExtractedCandidate) ToCandidate() *models.Candidate {
	id := models.GenerateID(e.Kind, e.Title, e.Body)

	return &models.Candidate{
		ID:        id,
		Kind:      e.Kind,
		Source:    "transcript",
		Title:     e.Title,
		Body:      e.Body,
		Evidence:  e.Evidence,
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
		Provenance: &models.Provenance{
			SourceFile: e.SourceFile,
			StartLine:  e.StartLine,
			EndLine:    e.EndLine,
		},
	}
}

// ToIngestEvent creates an IngestEvent for the inbox
func (e *ExtractedCandidate) ToIngestEvent() models.IngestEvent {
	id := models.GenerateID(e.Kind, e.Title, e.Body)
	return models.IngestEvent{
		ID:         id,
		Kind:       e.Kind,
		Title:      e.Title,
		SourceFile: e.SourceFile,
		IngestedAt: time.Now(),
	}
}

// parseKind converts marker string to Kind
func parseKind(marker string) models.Kind {
	switch strings.ToUpper(marker) {
	case "IDEA":
		return models.KindIdea
	case "TODO":
		return models.KindTodo
	case "TRY":
		return models.KindTry
	case "KEEP":
		return models.KindKeep
	default:
		return models.KindIdea
	}
}

// buildEvidence creates evidence snippets from extracted content
func buildEvidence(title string, bodyLines []string) []string {
	evidence := []string{title}

	// Add first 2 body lines as evidence (if they exist)
	for i, line := range bodyLines {
		if i >= 2 {
			break
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			evidence = append(evidence, trimmed)
		}
	}

	return evidence
}
