package engine

import (
	"sort"
	"strings"
	"time"

	"github.com/kamiquasi/tools/compass/internal/models"
)

// Engine is the constraint evaluation engine
type Engine struct {
	Policy          *models.Policy
	ConstraintsHash string
}

// NewEngine creates a new evaluation engine with the given policy
func NewEngine(policy *models.Policy, hash string) *Engine {
	return &Engine{
		Policy:          policy,
		ConstraintsHash: hash,
	}
}

// MatchResult represents a single constraint match
type MatchResult struct {
	ConstraintID string
	Weight       int
	Description  string
	MatchedTerm  string
	IsBlock      bool
}

// Evaluate evaluates a candidate against the policy
// Returns the evaluation block to be added to the candidate
func (e *Engine) Evaluate(c *models.Candidate) *models.Evaluation {
	// Combine searchable text
	searchText := buildSearchText(c)

	// Find all matches
	var matches []MatchResult

	// Check positive constraints
	for _, constraint := range e.Policy.Positive {
		if term := findMatch(searchText, constraint.Match); term != "" {
			matches = append(matches, MatchResult{
				ConstraintID: constraint.ID,
				Weight:       constraint.Weight,
				Description:  constraint.Description,
				MatchedTerm:  term,
				IsBlock:      false,
			})
		}
	}

	// Check negative constraints
	for _, constraint := range e.Policy.Negative {
		if term := findMatch(searchText, constraint.Match); term != "" {
			matches = append(matches, MatchResult{
				ConstraintID: constraint.ID,
				Weight:       constraint.Weight, // Already negative in policy
				Description:  constraint.Description,
				MatchedTerm:  term,
				IsBlock:      false,
			})
		}
	}

	// Check block constraints
	var blocked *MatchResult
	for _, constraint := range e.Policy.Block {
		if term := findMatch(searchText, constraint.Match); term != "" {
			blocked = &MatchResult{
				ConstraintID: constraint.ID,
				Weight:       0,
				Description:  constraint.Description,
				MatchedTerm:  term,
				IsBlock:      true,
			}
			break // First block match is enough
		}
	}

	// Calculate score (starts at 50, clamps to 0-100)
	score := 50
	for _, m := range matches {
		score += m.Weight
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	// If blocked, score is 0
	if blocked != nil {
		score = 0
	}

	// Build reasons (top 3 by magnitude)
	reasons := buildReasons(matches, blocked)

	// Build tags (matched constraint IDs)
	tags := buildTags(matches, blocked)

	return &models.Evaluation{
		Score:           score,
		Reasons:         reasons,
		Tags:            tags,
		ConstraintsHash: e.ConstraintsHash,
		EvaluatedAt:     time.Now(),
	}
}

// IsBlocked checks if a candidate would be blocked by the policy
func (e *Engine) IsBlocked(c *models.Candidate) bool {
	searchText := buildSearchText(c)

	for _, constraint := range e.Policy.Block {
		if findMatch(searchText, constraint.Match) != "" {
			return true
		}
	}
	return false
}

// buildSearchText combines candidate fields for matching
func buildSearchText(c *models.Candidate) string {
	parts := []string{
		strings.ToLower(c.Title),
		strings.ToLower(c.Body),
	}
	for _, e := range c.Evidence {
		parts = append(parts, strings.ToLower(e))
	}
	return strings.Join(parts, " ")
}

// findMatch checks if any match term exists in text (case-insensitive substring)
func findMatch(text string, matchTerms []string) string {
	for _, term := range matchTerms {
		if strings.Contains(text, strings.ToLower(term)) {
			return term
		}
	}
	return ""
}

// buildReasons creates reason strings from matches (top 3 by magnitude)
func buildReasons(matches []MatchResult, blocked *MatchResult) []string {
	if blocked != nil {
		return []string{"blocked: " + blocked.Description}
	}

	if len(matches) == 0 {
		return []string{"no constraints matched"}
	}

	// Sort by absolute weight (highest magnitude first)
	sorted := make([]MatchResult, len(matches))
	copy(sorted, matches)
	sort.Slice(sorted, func(i, j int) bool {
		return abs(sorted[i].Weight) > abs(sorted[j].Weight)
	})

	// Take top 3
	var reasons []string
	for i, m := range sorted {
		if i >= 3 {
			break
		}
		prefix := "+"
		if m.Weight < 0 {
			prefix = "-"
		}
		reasons = append(reasons, prefix+m.Description)
	}

	return reasons
}

// buildTags creates tag list from matched constraint IDs
func buildTags(matches []MatchResult, blocked *MatchResult) []string {
	seen := make(map[string]bool)
	var tags []string

	if blocked != nil {
		tags = append(tags, "blocked:"+blocked.ConstraintID)
		seen[blocked.ConstraintID] = true
	}

	for _, m := range matches {
		if !seen[m.ConstraintID] {
			tags = append(tags, m.ConstraintID)
			seen[m.ConstraintID] = true
		}
	}

	return tags
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
