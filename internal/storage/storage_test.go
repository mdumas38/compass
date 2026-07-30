package storage

import (
	"errors"
	"testing"
	"time"

	"github.com/mdumas38/compass/internal/models"
)

func TestSaveCandidatePreservesHumanDecision(t *testing.T) {
	store, err := NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	decidedAt := time.Date(2026, time.July, 29, 12, 0, 0, 0, time.UTC)
	candidate := &models.Candidate{
		ID:        "candidate-1",
		Kind:      models.KindIdea,
		Title:     "Immutable decision",
		Status:    models.StatusDecided,
		CreatedAt: decidedAt,
		Decision: &models.Decision{
			Value:     models.DecisionKeep,
			Note:      "Original note",
			DecidedAt: decidedAt,
		},
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	unchangedDecision := &models.Decision{
		Value:     models.DecisionKeep,
		Note:      "Original note",
		DecidedAt: decidedAt,
	}
	if err := store.SaveCandidate(&models.Candidate{
		ID:        candidate.ID,
		Kind:      candidate.Kind,
		Title:     candidate.Title,
		Status:    candidate.Status,
		CreatedAt: candidate.CreatedAt,
		Decision:  unchangedDecision,
		EvaluatorRecord: &models.EvaluatorRecord{
			Gate:      models.GatePass,
			Evaluator: "test@v0",
		},
	}); err != nil {
		t.Fatalf("saving an evaluator update with the same human decision: %v", err)
	}

	reloaded, err := store.LoadCandidate(candidate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.EvaluatorRecord == nil || reloaded.EvaluatorRecord.Gate != models.GatePass {
		t.Errorf("evaluator update was not persisted: %#v", reloaded.EvaluatorRecord)
	}

	attempts := []struct {
		name     string
		decision *models.Decision
	}{
		{
			name: "changed value",
			decision: &models.Decision{
				Value:     models.DecisionPass,
				Note:      "Original note",
				DecidedAt: decidedAt,
			},
		},
		{
			name: "changed note",
			decision: &models.Decision{
				Value:     models.DecisionKeep,
				Note:      "Replacement note",
				DecidedAt: decidedAt,
			},
		},
		{
			name: "changed timestamp",
			decision: &models.Decision{
				Value:     models.DecisionKeep,
				Note:      "Original note",
				DecidedAt: decidedAt.Add(time.Minute),
			},
		},
		{name: "removed decision"},
	}

	for _, attempt := range attempts {
		t.Run(attempt.name, func(t *testing.T) {
			err := store.SaveCandidate(&models.Candidate{
				ID:        candidate.ID,
				Kind:      candidate.Kind,
				Title:     candidate.Title,
				Status:    candidate.Status,
				CreatedAt: candidate.CreatedAt,
				Decision:  attempt.decision,
			})
			if !errors.Is(err, ErrDecisionImmutable) {
				t.Fatalf("SaveCandidate() error = %v, want ErrDecisionImmutable", err)
			}

			reloaded, err := store.LoadCandidate(candidate.ID)
			if err != nil {
				t.Fatal(err)
			}
			if reloaded.Decision == nil {
				t.Fatal("human decision was removed")
			}
			if reloaded.Decision.Value != models.DecisionKeep || reloaded.Decision.Note != "Original note" || !reloaded.Decision.DecidedAt.Equal(decidedAt) {
				t.Errorf("human decision changed: %#v", reloaded.Decision)
			}
		})
	}

	undecided := &models.Candidate{
		ID:        "candidate-2",
		Kind:      models.KindTodo,
		Title:     "Still writable",
		Status:    models.StatusNew,
		CreatedAt: decidedAt,
	}
	if err := store.SaveCandidate(undecided); err != nil {
		t.Fatalf("saving an undecided candidate: %v", err)
	}
}
