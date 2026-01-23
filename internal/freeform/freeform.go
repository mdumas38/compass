package freeform

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
)

// Capture creates an immutable record of raw input
func Capture(text, source, sourceRef string) *models.FreeformCapture {
	id := generateCaptureID(text, source)
	return &models.FreeformCapture{
		ID:        id,
		Text:      text,
		Source:    source,
		SourceRef: sourceRef,
		CapturedAt: time.Now(),
	}
}

// generateCaptureID creates a deterministic ID for a capture
// ID = sha256(source + text)[:16]
func generateCaptureID(text, source string) string {
	content := source + "\n" + text
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])[:16]
}

// ProposerConfig holds configuration for proposal generation
type ProposerConfig struct {
	MinConfidence float64
	MaxProposals  int
}

// DefaultProposerConfig returns sensible defaults
func DefaultProposerConfig() ProposerConfig {
	return ProposerConfig{
		MinConfidence: 0.5,
		MaxProposals:  20,
	}
}

// ProposalResult contains the proposals and structural suggestions
type ProposalResult struct {
	Capture      *models.FreeformCapture
	Proposals    []*models.CandidateProposal
	Suggestions  *StructuralSuggestions
}

// StructuralSuggestions contains optional metadata about text structure
type StructuralSuggestions struct {
	Paragraphs    []string
	RepeatedThemes []string
	PossibleMarkers []MarkerHint
}

// MarkerHint suggests a possible marker alignment
type MarkerHint struct {
	Kind       models.Kind
	Text       string
	Confidence float64
	StartChar  int
	EndChar    int
}

// Propose generates candidate proposals from a freeform capture
func Propose(capture *models.FreeformCapture, config ProposerConfig) *ProposalResult {
	result := &ProposalResult{
		Capture:     capture,
		Proposals:   []*models.CandidateProposal{},
		Suggestions: analyzeStructure(capture.Text),
	}

	// Try to extract markers (IDEA, TODO, TRY, KEEP) even from freeform text
	proposals := extractMarkers(capture.ID, capture.Text)

	// Filter by confidence
	var filtered []*models.CandidateProposal
	for _, p := range proposals {
		if p.Confidence >= config.MinConfidence {
			filtered = append(filtered, p)
		}
	}

	// Limit proposals
	if len(filtered) > config.MaxProposals {
		filtered = filtered[:config.MaxProposals]
	}

	result.Proposals = filtered
	return result
}

// extractMarkers finds explicit markers in freeform text
func extractMarkers(captureID, text string) []*models.CandidateProposal {
	var proposals []*models.CandidateProposal

	// Look for explicit markers (case-insensitive)
	markerPattern := regexp.MustCompile(`(?i)^(IDEA|TODO|TRY|KEEP):\s*(.+?)$`)
	
	lines := strings.Split(text, "\n")
	var currentProposal *models.CandidateProposal
	var bodyLines []string
	charPos := 0

	flushProposal := func(endPos int) {
		if currentProposal != nil {
			currentProposal.Body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
			currentProposal.TextSpan.EndChar = endPos
			currentProposal.ProposedAt = time.Now()
			proposals = append(proposals, currentProposal)
			currentProposal = nil
			bodyLines = nil
		}
	}

	for i, line := range lines {
		lineStart := charPos
		charPos += len(line) + 1 // +1 for newline

		// Check for marker
		if match := markerPattern.FindStringSubmatch(line); match != nil {
			// Flush previous proposal
			flushProposal(lineStart)

			// Start new proposal
			kind := parseKind(match[1])
			title := strings.TrimSpace(match[2])

			currentProposal = &models.CandidateProposal{
				ID:         generateProposalID(captureID, kind, title, i),
				CaptureID:  captureID,
				Kind:       kind,
				Title:      title,
				Confidence: 0.9, // High confidence for explicit markers
				TextSpan: &models.TextSpan{
					StartChar: lineStart,
					EndChar:   charPos,
				},
				Status: models.ProposalProposed,
			}
			bodyLines = []string{}
			continue
		}

		// Collect body lines
		if currentProposal != nil {
			// Blank line ends the proposal
			if strings.TrimSpace(line) == "" {
				flushProposal(charPos)
				continue
			}
			bodyLines = append(bodyLines, line)
		}
	}

	// Flush final proposal
	if currentProposal != nil {
		flushProposal(charPos)
	}

	return proposals
}

// analyzeStructure provides optional structural metadata
func analyzeStructure(text string) *StructuralSuggestions {
	suggestions := &StructuralSuggestions{
		Paragraphs:     []string{},
		RepeatedThemes: []string{},
		PossibleMarkers: []MarkerHint{},
	}

	// Split into paragraphs
	paras := strings.Split(text, "\n\n")
	for _, p := range paras {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			suggestions.Paragraphs = append(suggestions.Paragraphs, trimmed)
		}
	}

	// Find repeated themes (simple word frequency)
	words := extractWords(text)
	themes := findRepeatedWords(words, 3) // Words appearing 3+ times
	suggestions.RepeatedThemes = themes

	// Hint at possible marker alignment
	for kind, keywords := range markerKeywords {
		for _, para := range suggestions.Paragraphs {
			lower := strings.ToLower(para)
			for _, kw := range keywords {
				if strings.Contains(lower, kw) {
					suggestions.PossibleMarkers = append(suggestions.PossibleMarkers, MarkerHint{
						Kind:       kind,
						Text:       para[:minInt(50, len(para))],
						Confidence: 0.6,
						StartChar:  0,
						EndChar:    0,
					})
				}
			}
		}
	}

	return suggestions
}

// parseKind converts a marker string to models.Kind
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

// generateProposalID creates a deterministic ID for a proposal
func generateProposalID(captureID string, kind models.Kind, title string, lineIndex int) string {
	content := captureID + "\n" + string(kind) + "\n" + title
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])[:16]
}

// extractWords extracts meaningful words from text
func extractWords(text string) []string {
	// Simple word extraction: split on non-alphanumeric
	re := regexp.MustCompile(`\b\w+\b`)
	matches := re.FindAllString(strings.ToLower(text), -1)
	return matches
}

// findRepeatedWords finds words appearing at least minCount times
func findRepeatedWords(words []string, minCount int) []string {
	freq := make(map[string]int)
	for _, w := range words {
		if len(w) > 3 { // Filter out short words
			freq[w]++
		}
	}

	var repeated []string
	for word, count := range freq {
		if count >= minCount {
			repeated = append(repeated, word)
		}
	}
	return repeated
}

// markerKeywords maps kinds to suggestive keywords
var markerKeywords = map[models.Kind][]string{
	models.KindIdea: {"idea", "thought", "concept", "consider", "maybe"},
	models.KindTodo: {"todo", "do", "need to", "should", "implement"},
	models.KindTry:  {"try", "test", "experiment", "explore", "attempt"},
	models.KindKeep: {"keep", "important", "useful", "reuse", "preserve"},
}

// ProposalToCandidate converts an accepted proposal to a standard candidate
func ProposalToCandidate(proposal *models.CandidateProposal) *models.Candidate {
	id := models.GenerateID(proposal.Kind, proposal.Title, proposal.Body)
	return &models.Candidate{
		ID:        id,
		Kind:      proposal.Kind,
		Source:    "freeform",
		Title:     proposal.Title,
		Body:      proposal.Body,
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
	}
}

// minInt returns the minimum of two integers
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
