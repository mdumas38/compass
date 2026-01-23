package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
)

func TestValidateEvaluatorOutput_Valid(t *testing.T) {
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Timestamp: time.Now(),
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "abc123", Decision: "pass"},
			{CandidateID: "def456", Decision: "block"},
			{CandidateID: "ghi789", Decision: "defer"},
		},
	}

	err := validateEvaluatorOutput(output)
	if err != nil {
		t.Errorf("expected valid output, got error: %v", err)
	}
}

func TestValidateEvaluatorOutput_MissingEvaluator(t *testing.T) {
	output := &models.EvaluatorOutput{
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "abc123", Decision: "pass"},
		},
	}

	err := validateEvaluatorOutput(output)
	if err == nil {
		t.Error("expected error for missing evaluator")
	}
}

func TestValidateEvaluatorOutput_MissingCandidateID(t *testing.T) {
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{Decision: "pass"},
		},
	}

	err := validateEvaluatorOutput(output)
	if err == nil {
		t.Error("expected error for missing candidate_id")
	}
}

func TestValidateEvaluatorOutput_InvalidDecision(t *testing.T) {
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "abc123", Decision: "invalid"},
		},
	}

	err := validateEvaluatorOutput(output)
	if err == nil {
		t.Error("expected error for invalid decision")
	}
}

func TestSortDecisionsByTimestamp(t *testing.T) {
	now := time.Now()
	decisions := []models.EvaluatorDecisionRecord{
		{CandidateID: "c", Timestamp: now.Add(2 * time.Hour)},
		{CandidateID: "a", Timestamp: now},
		{CandidateID: "b", Timestamp: now.Add(1 * time.Hour)},
	}

	sortDecisionsByTimestamp(decisions)

	expected := []string{"a", "b", "c"}
	for i, d := range decisions {
		if d.CandidateID != expected[i] {
			t.Errorf("position %d: expected %s, got %s", i, expected[i], d.CandidateID)
		}
	}
}

func TestReconcileDecisions_Pass(t *testing.T) {
	// Setup temp storage
	tmpDir := t.TempDir()
	store, err := storage.NewStorage(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	// Create a candidate
	candidate := &models.Candidate{
		ID:        "abc123def456",
		Kind:      models.KindIdea,
		Title:     "Test idea",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	// Create evaluator output
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Timestamp: time.Now(),
		Decisions: []models.EvaluatorDecisionRecord{
			{
				CandidateID: "abc123def456",
				Decision:    "pass",
				Confidence:  0.9,
				Reasons:     []string{"matches criteria"},
				Evaluator:   "test@v0",
				Timestamp:   time.Now(),
			},
		},
	}

	// Reconcile (not dry-run)
	report := reconcileDecisions(store, output, false)

	if report.Applied != 1 {
		t.Errorf("expected 1 applied, got %d", report.Applied)
	}
	if report.Errors != 0 {
		t.Errorf("expected 0 errors, got %d", report.Errors)
	}

	// Verify candidate was updated
	updated, err := store.LoadCandidate("abc123def456")
	if err != nil {
		t.Fatal(err)
	}
	if updated.EvaluatorRecord == nil {
		t.Error("expected evaluator record to be set")
	}
	if updated.EvaluatorRecord.Gate != models.GatePass {
		t.Errorf("expected gate pass, got %s", updated.EvaluatorRecord.Gate)
	}
}

func TestReconcileDecisions_Block(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	candidate := &models.Candidate{
		ID:        "block123",
		Kind:      models.KindTodo,
		Title:     "Blocked todo",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	store.SaveCandidate(candidate)

	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "block123", Decision: "block", Reasons: []string{"too vague"}},
		},
	}

	report := reconcileDecisions(store, output, false)

	if report.Applied != 1 {
		t.Errorf("expected 1 applied, got %d", report.Applied)
	}

	updated, _ := store.LoadCandidate("block123")
	if !updated.IsBlocked() {
		t.Error("expected candidate to be blocked")
	}
}

func TestReconcileDecisions_Defer(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	candidate := &models.Candidate{
		ID:        "defer123",
		Kind:      models.KindTry,
		Title:     "Deferred try",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	store.SaveCandidate(candidate)

	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "defer123", Decision: "defer"},
		},
	}

	report := reconcileDecisions(store, output, false)

	// Defer should be skipped (no state change)
	if report.Skipped != 1 {
		t.Errorf("expected 1 skipped, got %d", report.Skipped)
	}
	if report.Applied != 0 {
		t.Errorf("expected 0 applied, got %d", report.Applied)
	}

	// Candidate should not have evaluator record
	updated, _ := store.LoadCandidate("defer123")
	if updated.EvaluatorRecord != nil {
		t.Error("expected no evaluator record for deferred candidate")
	}
}

func TestReconcileDecisions_DryRun(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	candidate := &models.Candidate{
		ID:        "dryrun123",
		Kind:      models.KindIdea,
		Title:     "Dry run test",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	store.SaveCandidate(candidate)

	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "dryrun123", Decision: "pass"},
		},
	}

	// Dry run - should report but not modify
	report := reconcileDecisions(store, output, true)

	if report.Applied != 1 {
		t.Errorf("expected 1 applied in report, got %d", report.Applied)
	}
	if !report.DryRun {
		t.Error("expected dry run flag to be set")
	}

	// Verify candidate was NOT updated
	updated, _ := store.LoadCandidate("dryrun123")
	if updated.EvaluatorRecord != nil {
		t.Error("expected no changes in dry run mode")
	}
}

func TestReconcileDecisions_CandidateNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "nonexistent", Decision: "pass"},
		},
	}

	report := reconcileDecisions(store, output, false)

	if report.Errors != 1 {
		t.Errorf("expected 1 error, got %d", report.Errors)
	}
}

func TestReconcileDecisions_LatestWins(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	candidate := &models.Candidate{
		ID:        "latest123",
		Kind:      models.KindIdea,
		Title:     "Latest wins test",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	store.SaveCandidate(candidate)

	now := time.Now()
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "latest123", Decision: "block", Timestamp: now},
			{CandidateID: "latest123", Decision: "pass", Timestamp: now.Add(1 * time.Hour)}, // Later
		},
	}

	report := reconcileDecisions(store, output, false)

	// Should only apply once (deduped by ID, latest wins)
	if report.Applied != 1 {
		t.Errorf("expected 1 applied, got %d", report.Applied)
	}

	updated, _ := store.LoadCandidate("latest123")
	if updated.EvaluatorRecord.Gate != models.GatePass {
		t.Errorf("expected latest decision (pass) to win, got %s", updated.EvaluatorRecord.Gate)
	}
}

func TestReconcileDecisions_PrefixMatch(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	candidate := &models.Candidate{
		ID:        "abc123def456ghi789",
		Kind:      models.KindIdea,
		Title:     "Prefix match test",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	store.SaveCandidate(candidate)

	// Use prefix in decision
	output := &models.EvaluatorOutput{
		Evaluator: "test@v0",
		Decisions: []models.EvaluatorDecisionRecord{
			{CandidateID: "abc123", Decision: "pass"},
		},
	}

	report := reconcileDecisions(store, output, false)

	if report.Applied != 1 {
		t.Errorf("expected 1 applied via prefix match, got %d", report.Applied)
	}
}

func TestCandidateHelpers(t *testing.T) {
	c := &models.Candidate{
		ID:    "test",
		Title: "Test",
	}

	// No evaluator record
	if c.IsBlocked() {
		t.Error("should not be blocked without evaluator record")
	}
	if c.IsGatePassed() {
		t.Error("should not be passed without evaluator record")
	}
	if c.IsDeferred() {
		t.Error("should not be deferred without evaluator record")
	}

	// Set blocked
	c.EvaluatorRecord = &models.EvaluatorRecord{Gate: models.GateBlock}
	if !c.IsBlocked() {
		t.Error("should be blocked")
	}

	// Set passed
	c.EvaluatorRecord = &models.EvaluatorRecord{Gate: models.GatePass}
	if !c.IsGatePassed() {
		t.Error("should be passed")
	}

	// Set deferred
	c.EvaluatorRecord = &models.EvaluatorRecord{Gate: models.GateDefer}
	if !c.IsDeferred() {
		t.Error("should be deferred")
	}
}

// Integration test with actual file
func TestDecideFile_Integration(t *testing.T) {
	tmpDir := t.TempDir()
	store, _ := storage.NewStorage(tmpDir)

	// Create candidates
	for _, id := range []string{"pass001", "block002", "defer003"} {
		c := &models.Candidate{
			ID:        id,
			Kind:      models.KindIdea,
			Title:     "Test " + id,
			Status:    models.StatusEvaluated,
			CreatedAt: time.Now(),
		}
		store.SaveCandidate(c)
	}

	// Create decisions JSON file
	decisionsJSON := `{
		"evaluator": "integration-test@v0",
		"timestamp": "2026-01-01T00:00:00Z",
		"total": 3,
		"passed": 1,
		"blocked": 1,
		"deferred": 1,
		"decisions": [
			{"candidate_id": "pass001", "decision": "pass", "confidence": 0.95, "reasons": ["good"]},
			{"candidate_id": "block002", "decision": "block", "confidence": 0.8, "reasons": ["bad"]},
			{"candidate_id": "defer003", "decision": "defer", "confidence": 0.5, "reasons": ["unclear"]}
		]
	}`

	jsonFile := filepath.Join(tmpDir, "decisions.json")
	if err := os.WriteFile(jsonFile, []byte(decisionsJSON), 0644); err != nil {
		t.Fatal(err)
	}

	// Manually parse and reconcile (simulating runDecideFile without os.Exit)
	var output models.EvaluatorOutput
	data, _ := os.ReadFile(jsonFile)
	if err := json.Unmarshal(data, &output); err != nil {
		t.Fatal(err)
	}

	report := reconcileDecisions(store, &output, false)

	if report.Applied != 2 { // pass + block
		t.Errorf("expected 2 applied, got %d", report.Applied)
	}
	if report.Skipped != 1 { // defer
		t.Errorf("expected 1 skipped, got %d", report.Skipped)
	}
	if report.Errors != 0 {
		t.Errorf("expected 0 errors, got %d", report.Errors)
	}

	// Verify final states
	pass001, _ := store.LoadCandidate("pass001")
	if !pass001.IsGatePassed() {
		t.Error("pass001 should be gate passed")
	}

	block002, _ := store.LoadCandidate("block002")
	if !block002.IsBlocked() {
		t.Error("block002 should be blocked")
	}

	defer003, _ := store.LoadCandidate("defer003")
	if defer003.EvaluatorRecord != nil {
		t.Error("defer003 should have no evaluator record")
	}
}
