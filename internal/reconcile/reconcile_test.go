package reconcile

import (
	"os"
	"testing"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
)

func setupTestStorage(t *testing.T) (*storage.Storage, func()) {
	t.Helper()

	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "compass-test-*")
	if err != nil {
		t.Fatal(err)
	}

	store, err := storage.NewStorage(tmpDir)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatal(err)
	}

	// Create test policy
	policy := &models.Policy{
		Positive: []models.Constraint{
			{ID: "local", Weight: 10, Description: "Local-first", Match: []string{"local"}},
		},
		Negative: []models.Constraint{
			{ID: "cloud", Weight: -5, Description: "Cloud", Match: []string{"cloud"}},
		},
		Block: []models.Constraint{
			{ID: "bad", Description: "Bad stuff", Match: []string{"evil"}},
		},
	}
	if err := store.SavePolicy(policy); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatal(err)
	}

	cleanup := func() {
		os.RemoveAll(tmpDir)
	}

	return store, cleanup
}

// Test 1: Idempotent evaluation (running twice doesn't change results)
func TestReconcile_Idempotent(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Create a new candidate
	candidate := &models.Candidate{
		ID:        "test-idempotent",
		Kind:      models.KindIdea,
		Title:     "Local testing tool",
		Body:      "A tool for local development",
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	// Run reconciliation first time
	rec1, err := NewReconciler(store)
	if err != nil {
		t.Fatal(err)
	}
	result1, err := rec1.ReconcileAll()
	if err != nil {
		t.Fatal(err)
	}

	// Should have evaluated 1 candidate
	if len(result1.Evaluated) != 1 {
		t.Errorf("Expected 1 evaluated, got %d", len(result1.Evaluated))
	}

	// Load candidate after first reconcile
	c1, _ := store.LoadCandidate("test-idempotent")
	score1 := c1.Evaluation.Score
	evalTime1 := c1.Evaluation.EvaluatedAt

	// Run reconciliation second time
	rec2, _ := NewReconciler(store)
	result2, _ := rec2.ReconcileAll()

	// Should skip (already evaluated)
	if len(result2.Evaluated) != 0 {
		t.Errorf("Expected 0 evaluated on second run, got %d", len(result2.Evaluated))
	}
	if len(result2.Skipped) != 1 {
		t.Errorf("Expected 1 skipped on second run, got %d", len(result2.Skipped))
	}

	// Load candidate after second reconcile
	c2, _ := store.LoadCandidate("test-idempotent")

	// Score should be identical
	if c2.Evaluation.Score != score1 {
		t.Errorf("Score changed: %d -> %d", score1, c2.Evaluation.Score)
	}

	// Timestamp should be unchanged (idempotent)
	if !c2.Evaluation.EvaluatedAt.Equal(evalTime1) {
		t.Error("Evaluation timestamp changed on idempotent run")
	}
}

// Test 5: Decide preserves evaluation
func TestDecide_PreservesEvaluation(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Create and evaluate a candidate
	candidate := &models.Candidate{
		ID:        "test-preserve",
		Kind:      models.KindIdea,
		Title:     "Local testing tool",
		Body:      "A tool for local development",
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	// Run evaluation
	rec, _ := NewReconciler(store)
	rec.ReconcileAll()

	// Load evaluated candidate
	evaluated, _ := store.LoadCandidate("test-preserve")

	// Store evaluation data
	originalScore := evaluated.Evaluation.Score
	originalReasons := evaluated.Evaluation.Reasons
	originalHash := evaluated.Evaluation.ConstraintsHash

	// Add decision (simulating compass decide)
	evaluated.Decision = &models.Decision{
		Value:     models.DecisionKeep,
		Note:      "Good tool",
		DecidedAt: time.Now(),
	}
	evaluated.Status = models.StatusDecided

	if err := store.SaveCandidate(evaluated); err != nil {
		t.Fatal(err)
	}

	// Load decided candidate
	decided, _ := store.LoadCandidate("test-preserve")

	// Verify evaluation is preserved
	if decided.Evaluation == nil {
		t.Fatal("Evaluation was lost after decision")
	}
	if decided.Evaluation.Score != originalScore {
		t.Errorf("Score changed: %d -> %d", originalScore, decided.Evaluation.Score)
	}
	if len(decided.Evaluation.Reasons) != len(originalReasons) {
		t.Error("Reasons were modified")
	}
	if decided.Evaluation.ConstraintsHash != originalHash {
		t.Error("Constraints hash was modified")
	}

	// Verify decision is recorded
	if decided.Decision == nil {
		t.Fatal("Decision was not saved")
	}
	if decided.Decision.Value != models.DecisionKeep {
		t.Errorf("Decision value wrong: %s", decided.Decision.Value)
	}
	if decided.Decision.Note != "Good tool" {
		t.Errorf("Decision note wrong: %s", decided.Decision.Note)
	}
}

// Test: Block auto-decides
func TestReconcile_BlockAutoDecides(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Create a candidate that matches block rule
	candidate := &models.Candidate{
		ID:        "test-blocked",
		Kind:      models.KindIdea,
		Title:     "Evil tool",
		Body:      "Something bad",
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	// Run reconciliation
	rec, _ := NewReconciler(store)
	result, _ := rec.ReconcileAll()

	// Should be auto-decided
	if len(result.AutoDecided) != 1 {
		t.Errorf("Expected 1 auto-decided, got %d", len(result.AutoDecided))
	}

	// Load and verify
	blocked, _ := store.LoadCandidate("test-blocked")
	if blocked.Status != models.StatusDecided {
		t.Errorf("Expected status=decided, got %s", blocked.Status)
	}
	if blocked.Decision == nil {
		t.Fatal("Decision should be set for blocked candidate")
	}
	if blocked.Decision.Value != models.DecisionPass {
		t.Errorf("Blocked candidates should be auto-passed, got %s", blocked.Decision.Value)
	}
}

// Test: Policy change triggers re-evaluation
func TestReconcile_PolicyChange(t *testing.T) {
	store, cleanup := setupTestStorage(t)
	defer cleanup()

	// Create and evaluate a candidate
	candidate := &models.Candidate{
		ID:        "test-reeval",
		Kind:      models.KindIdea,
		Title:     "Local tool",
		Body:      "Development helper",
		CreatedAt: time.Now(),
		Status:    models.StatusNew,
	}
	store.SaveCandidate(candidate)

	rec1, _ := NewReconciler(store)
	rec1.ReconcileAll()

	// Get original hash
	c1, _ := store.LoadCandidate("test-reeval")
	originalHash := c1.Evaluation.ConstraintsHash

	// Change policy
	newPolicy := &models.Policy{
		Positive: []models.Constraint{
			{ID: "different", Weight: 20, Description: "Different rule", Match: []string{"helper"}},
		},
	}
	store.SavePolicy(newPolicy)

	// Create new reconciler (picks up new policy hash)
	rec2, _ := NewReconciler(store)

	// Check what needs evaluation
	needs, _ := rec2.NeedsEvaluation()
	if len(needs) != 1 {
		t.Errorf("Expected 1 candidate needing re-evaluation, got %d", len(needs))
	}

	// Re-run reconciliation
	rec2.ReconcileAll()

	// Verify hash changed
	c2, _ := store.LoadCandidate("test-reeval")
	if c2.Evaluation.ConstraintsHash == originalHash {
		t.Error("Constraints hash should have changed after policy update")
	}
}
