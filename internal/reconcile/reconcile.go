package reconcile

import (
	"time"

	"github.com/kamiquasi/tools/compass/internal/engine"
	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
)

// Reconciler implements the controller pattern for Compass
// It ensures candidates move through states according to invariants:
// 1. All new candidates should become evaluated
// 2. Blocked candidates should be auto-decided as pass
type Reconciler struct {
	Store  *storage.Storage
	Engine *engine.Engine
}

// ReconcileResult tracks what happened during reconciliation
type ReconcileResult struct {
	Evaluated    []string // IDs of candidates that were evaluated
	AutoDecided  []string // IDs of candidates that were auto-decided (blocked)
	Skipped      []string // IDs of candidates that were skipped (already done)
	Errors       []error  // Any errors encountered
}

// NewReconciler creates a new reconciler
func NewReconciler(store *storage.Storage) (*Reconciler, error) {
	policy, err := store.LoadPolicy()
	if err != nil {
		return nil, err
	}

	hash, err := store.GetPolicyHash()
	if err != nil {
		return nil, err
	}

	eng := engine.NewEngine(policy, hash)

	return &Reconciler{
		Store:  store,
		Engine: eng,
	}, nil
}

// ReconcileAll runs reconciliation over all candidates
// This is the main controller loop
func (r *Reconciler) ReconcileAll() (*ReconcileResult, error) {
	candidates, err := r.Store.LoadAllCandidates()
	if err != nil {
		return nil, err
	}

	result := &ReconcileResult{}

	for _, c := range candidates {
		action := r.ReconcileOne(c)
		switch action {
		case ActionEvaluated:
			result.Evaluated = append(result.Evaluated, c.ID)
		case ActionAutoDecided:
			result.AutoDecided = append(result.AutoDecided, c.ID)
		case ActionSkipped:
			result.Skipped = append(result.Skipped, c.ID)
		case ActionError:
			// Error is already recorded in candidate, just track it
		}
	}

	return result, nil
}

// ReconcileAction represents what happened to a candidate
type ReconcileAction int

const (
	ActionSkipped     ReconcileAction = iota // Already in correct state
	ActionEvaluated                           // Was evaluated
	ActionAutoDecided                         // Was auto-decided (blocked)
	ActionError                               // Error occurred
)

// ReconcileOne reconciles a single candidate
// This is the core reconcile() function - idempotent
func (r *Reconciler) ReconcileOne(c *models.Candidate) ReconcileAction {
	// Already decided - nothing to do
	if c.Status == models.StatusDecided {
		return ActionSkipped
	}

	// If status is new, we need to evaluate
	if c.Status == models.StatusNew {
		return r.evaluate(c)
	}

	// If status is evaluated, check if policy changed
	if c.Status == models.StatusEvaluated {
		currentHash, _ := r.Store.GetPolicyHash()
		if c.Evaluation != nil && c.Evaluation.ConstraintsHash == currentHash {
			// Already evaluated with current policy
			return ActionSkipped
		}
		// Policy changed, re-evaluate
		return r.evaluate(c)
	}

	return ActionSkipped
}

// evaluate runs the constraint engine and updates the candidate
func (r *Reconciler) evaluate(c *models.Candidate) ReconcileAction {
	// Run evaluation
	evaluation := r.Engine.Evaluate(c)
	c.Evaluation = evaluation
	c.Status = models.StatusEvaluated

	// Check if blocked - auto-decide as pass
	if r.Engine.IsBlocked(c) {
		c.Decision = &models.Decision{
			Value:     models.DecisionPass,
			Note:      "auto-decided: blocked by policy",
			DecidedAt: time.Now(),
		}
		c.Status = models.StatusDecided

		if err := r.Store.SaveCandidate(c); err != nil {
			return ActionError
		}
		return ActionAutoDecided
	}

	// Save updated candidate
	if err := r.Store.SaveCandidate(c); err != nil {
		return ActionError
	}

	return ActionEvaluated
}

// NeedsEvaluation returns candidates that need evaluation
func (r *Reconciler) NeedsEvaluation() ([]*models.Candidate, error) {
	candidates, err := r.Store.LoadAllCandidates()
	if err != nil {
		return nil, err
	}

	currentHash, err := r.Store.GetPolicyHash()
	if err != nil {
		return nil, err
	}

	var needs []*models.Candidate
	for _, c := range candidates {
		// New candidates always need evaluation
		if c.Status == models.StatusNew {
			needs = append(needs, c)
			continue
		}

		// Evaluated candidates need re-eval if policy changed
		if c.Status == models.StatusEvaluated {
			if c.Evaluation == nil || c.Evaluation.ConstraintsHash != currentHash {
				needs = append(needs, c)
			}
		}
	}

	return needs, nil
}

// GetInboxCandidates returns candidates ready for human decision
// (evaluated but not decided)
func (r *Reconciler) GetInboxCandidates() ([]*models.Candidate, error) {
	candidates, err := r.Store.LoadAllCandidates()
	if err != nil {
		return nil, err
	}

	var inbox []*models.Candidate
	for _, c := range candidates {
		if c.Status == models.StatusEvaluated {
			inbox = append(inbox, c)
		}
	}

	return inbox, nil
}
