package main

import (
	"testing"
	"time"

	"github.com/mdumas38/compass/internal/models"
	"github.com/mdumas38/compass/internal/storage"
)

func TestInboxSaveDecisionSetsTimestamp(t *testing.T) {
	store, err := storage.NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	candidate := &models.Candidate{
		ID:        "inbox-new",
		Kind:      models.KindIdea,
		Title:     "Inbox decision",
		Status:    models.StatusEvaluated,
		CreatedAt: time.Now(),
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	msg := newInboxModel(store).saveDecision(candidate, models.DecisionKeep, "Useful")()
	if _, ok := msg.(decisionSavedMsg); !ok {
		t.Fatalf("saveDecision() message = %T, want decisionSavedMsg", msg)
	}

	saved, err := store.LoadCandidate(candidate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Decision == nil || saved.Decision.DecidedAt.IsZero() {
		t.Fatalf("saved decision timestamp = %#v, want non-zero", saved.Decision)
	}
}

func TestInboxSaveDecisionReportsImmutableFailure(t *testing.T) {
	store, err := storage.NewStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	candidate := &models.Candidate{
		ID:        "inbox-decided",
		Kind:      models.KindIdea,
		Title:     "Immutable inbox decision",
		Status:    models.StatusDecided,
		CreatedAt: time.Now(),
		Decision: &models.Decision{
			Value:     models.DecisionPass,
			Note:      "Original",
			DecidedAt: time.Now(),
		},
	}
	if err := store.SaveCandidate(candidate); err != nil {
		t.Fatal(err)
	}

	message := newInboxModel(store).saveDecision(candidate, models.DecisionKeep, "Replacement")()
	failure, ok := message.(decisionSaveFailedMsg)
	if !ok {
		t.Fatalf("saveDecision() message = %T, want decisionSaveFailedMsg", message)
	}
	if failure.err != storage.ErrDecisionImmutable {
		t.Fatalf("saveDecision() error = %v, want ErrDecisionImmutable", failure.err)
	}

	if candidate.Decision == nil || candidate.Decision.Value != models.DecisionPass || candidate.Decision.Note != "Original" {
		t.Errorf("candidate mutated after rejected save: %#v", candidate.Decision)
	}

	model, _ := newInboxModel(store).Update(failure)
	if model.(InboxModel).statusMsg != "Decision failed: decision is immutable" {
		t.Errorf("failure status = %q", model.(InboxModel).statusMsg)
	}
}
