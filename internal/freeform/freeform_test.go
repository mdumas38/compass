package freeform

import (
	"testing"

	"github.com/kamiquasi/tools/compass/internal/models"
)

func TestCapture_Deterministic(t *testing.T) {
	text := "Hello world"
	capture1 := Capture(text, "test", "")
	capture2 := Capture(text, "test", "")

	if capture1.ID != capture2.ID {
		t.Errorf("Capture IDs should be deterministic, got %s and %s", capture1.ID, capture2.ID)
	}
}

func TestCapture_PreservesVerbatim(t *testing.T) {
	text := "  Some messy   input  \nwith weird spacing  "
	capture := Capture(text, "test", "")

	if capture.Text != text {
		t.Errorf("Capture should preserve exact text verbatim")
	}
}

func TestPropose_ExplicitMarkers(t *testing.T) {
	text := `IDEA: Build a better storage system
Could use SQLite instead of files.

TODO: Fix the UI
Terminal resizing doesn't work on macOS.`

	capture := Capture(text, "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Proposals) != 2 {
		t.Errorf("Expected 2 proposals from explicit markers, got %d", len(result.Proposals))
	}

	// Check first proposal
	if result.Proposals[0].Kind != models.KindIdea {
		t.Errorf("First proposal should be IDEA, got %s", result.Proposals[0].Kind)
	}
	if result.Proposals[0].Title != "Build a better storage system" {
		t.Errorf("Title mismatch: %s", result.Proposals[0].Title)
	}
	if result.Proposals[0].Confidence < 0.85 {
		t.Errorf("Explicit markers should have high confidence")
	}

	// Check second proposal
	if result.Proposals[1].Kind != models.KindTodo {
		t.Errorf("Second proposal should be TODO, got %s", result.Proposals[1].Kind)
	}
}

func TestPropose_EmptyText(t *testing.T) {
	capture := Capture("", "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Proposals) != 0 {
		t.Errorf("Empty text should produce no proposals")
	}
}

func TestPropose_NoMarkers(t *testing.T) {
	text := "Just some random thoughts without any markers."
	capture := Capture(text, "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Proposals) != 0 {
		t.Errorf("Unmarked text should produce no proposals")
	}
}

func TestPropose_CaseInsensitive(t *testing.T) {
	text := `idea: Test lowercase
todo: Another test
TRY: Mixed case
KEEP: Uppercase`

	capture := Capture(text, "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Proposals) != 4 {
		t.Errorf("Expected 4 proposals from case-insensitive markers, got %d", len(result.Proposals))
	}
}

func TestPropose_ConfidenceFilter(t *testing.T) {
	text := `IDEA: High confidence
Some body here.`

	capture := Capture(text, "test", "")
	config := ProposerConfig{MinConfidence: 0.95, MaxProposals: 10}
	result := Propose(capture, config)

	// Explicit markers have ~0.9 confidence, so should be filtered out
	if len(result.Proposals) != 0 {
		t.Errorf("Expected 0 proposals with high confidence threshold, got %d", len(result.Proposals))
	}
}

func TestProposalToCandidate(t *testing.T) {
	proposal := &models.CandidateProposal{
		ID:         "test",
		Kind:       models.KindIdea,
		Title:      "Test idea",
		Body:       "Test body",
		Confidence: 0.9,
		Status:     models.ProposalAccepted,
	}

	candidate := ProposalToCandidate(proposal)

	if candidate.Kind != models.KindIdea {
		t.Errorf("Kind mismatch")
	}
	if candidate.Title != "Test idea" {
		t.Errorf("Title mismatch")
	}
	if candidate.Source != "freeform" {
		t.Errorf("Source should be freeform")
	}
	if candidate.Status != models.StatusNew {
		t.Errorf("Status should be StatusNew")
	}
}

func TestStructuralAnalysis_Paragraphs(t *testing.T) {
	text := `First paragraph
with multiple lines.

Second paragraph
also with multiple lines.

Third paragraph alone.`

	capture := Capture(text, "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Suggestions.Paragraphs) != 3 {
		t.Errorf("Expected 3 paragraphs, got %d", len(result.Suggestions.Paragraphs))
	}
}

func TestTextSpan_Validity(t *testing.T) {
	text := `IDEA: Test span tracking
This is the body.`

	capture := Capture(text, "test", "")
	config := DefaultProposerConfig()
	result := Propose(capture, config)

	if len(result.Proposals) == 0 {
		t.Fatalf("No proposals generated")
	}

	proposal := result.Proposals[0]
	if proposal.TextSpan == nil {
		t.Errorf("TextSpan should not be nil")
	}
	if proposal.TextSpan.StartChar < 0 || proposal.TextSpan.EndChar <= proposal.TextSpan.StartChar {
		t.Errorf("Invalid text span: %d-%d", proposal.TextSpan.StartChar, proposal.TextSpan.EndChar)
	}
}
