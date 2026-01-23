package engine

import (
	"slices"
	"testing"

	"github.com/kamiquasi/tools/compass/internal/models"
)

func testPolicy() *models.Policy {
	return &models.Policy{
		Positive: []models.Constraint{
			{ID: "local_first", Weight: 10, Description: "Local-first", Match: []string{"local", "offline"}},
			{ID: "security", Weight: 8, Description: "Security-focused", Match: []string{"security", "sandbox"}},
		},
		Negative: []models.Constraint{
			{ID: "cloud", Weight: -6, Description: "Cloud dependency", Match: []string{"cloud", "saas"}},
		},
		Block: []models.Constraint{
			{ID: "ethics", Description: "Unethical", Match: []string{"surveillance", "exploit"}},
		},
	}
}

// Test 2: Deterministic scoring
func TestEvaluate_Deterministic(t *testing.T) {
	eng := NewEngine(testPolicy(), "test-hash")

	candidate := &models.Candidate{
		ID:    "test123",
		Kind:  models.KindIdea,
		Title: "Local sandbox tool",
		Body:  "A tool for local security testing",
	}

	// Run evaluation multiple times
	eval1 := eng.Evaluate(candidate)
	eval2 := eng.Evaluate(candidate)
	eval3 := eng.Evaluate(candidate)

	// Score should be identical each time
	if eval1.Score != eval2.Score || eval2.Score != eval3.Score {
		t.Errorf("Scores not deterministic: %d, %d, %d", eval1.Score, eval2.Score, eval3.Score)
	}

	// Expected: 50 (base) + 10 (local) + 8 (security/sandbox) = 68
	expected := 68
	if eval1.Score != expected {
		t.Errorf("Expected score %d, got %d", expected, eval1.Score)
	}
}

func TestEvaluate_NegativeConstraints(t *testing.T) {
	eng := NewEngine(testPolicy(), "test-hash")

	candidate := &models.Candidate{
		ID:    "cloud123",
		Kind:  models.KindIdea,
		Title: "Cloud monitoring SaaS",
		Body:  "A cloud-based SaaS platform",
	}

	eval := eng.Evaluate(candidate)

	// Expected: 50 (base) - 6 (cloud) = 44
	expected := 44
	if eval.Score != expected {
		t.Errorf("Expected score %d, got %d", expected, eval.Score)
	}
}

// Test 3: Block rule forces decision
func TestEvaluate_BlockRule(t *testing.T) {
	eng := NewEngine(testPolicy(), "test-hash")

	candidate := &models.Candidate{
		ID:    "blocked123",
		Kind:  models.KindIdea,
		Title: "Surveillance tool",
		Body:  "A tool for tracking users",
	}

	// Check blocked
	if !eng.IsBlocked(candidate) {
		t.Error("Expected candidate to be blocked")
	}

	// Evaluation should have score 0
	eval := eng.Evaluate(candidate)
	if eval.Score != 0 {
		t.Errorf("Blocked candidate should have score 0, got %d", eval.Score)
	}

	// Reasons should mention blocked
	if !slices.Contains(eval.Reasons, "blocked: Unethical") {
		t.Errorf("Expected blocked reason, got: %v", eval.Reasons)
	}
}

func TestEvaluate_ScoreClamping(t *testing.T) {
	// Test that score is clamped to 0-100
	policy := &models.Policy{
		Positive: []models.Constraint{
			{ID: "huge", Weight: 100, Description: "Huge bonus", Match: []string{"bonus"}},
		},
		Negative: []models.Constraint{
			{ID: "huge_neg", Weight: -100, Description: "Huge penalty", Match: []string{"penalty"}},
		},
	}

	eng := NewEngine(policy, "test-hash")

	// Test upper bound
	candidate := &models.Candidate{
		ID:    "max123",
		Kind:  models.KindIdea,
		Title: "Big bonus item",
		Body:  "This gets a huge bonus",
	}
	eval := eng.Evaluate(candidate)
	if eval.Score > 100 {
		t.Errorf("Score should be clamped to 100, got %d", eval.Score)
	}

	// Test lower bound
	candidate2 := &models.Candidate{
		ID:    "min123",
		Kind:  models.KindIdea,
		Title: "Big penalty item",
		Body:  "This gets a huge penalty",
	}
	eval2 := eng.Evaluate(candidate2)
	if eval2.Score < 0 {
		t.Errorf("Score should be clamped to 0, got %d", eval2.Score)
	}
}

func TestEvaluate_EmptyPolicy(t *testing.T) {
	eng := NewEngine(&models.Policy{}, "empty-hash")

	candidate := &models.Candidate{
		ID:    "test123",
		Kind:  models.KindIdea,
		Title: "Any idea",
		Body:  "Some content",
	}

	eval := eng.Evaluate(candidate)

	// Base score with no matches
	if eval.Score != 50 {
		t.Errorf("Expected base score 50 with empty policy, got %d", eval.Score)
	}
}
