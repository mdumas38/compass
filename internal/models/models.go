package models

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
)

// Status represents the lifecycle state of a Candidate
type Status string

const (
	StatusNew       Status = "new"
	StatusEvaluated Status = "evaluated"
	StatusDecided   Status = "decided"
)

// DecisionValue represents the possible human decision outcomes
type DecisionValue string

const (
	DecisionPass  DecisionValue = "pass"
	DecisionKeep  DecisionValue = "keep"
	DecisionTry   DecisionValue = "try"
	DecisionWatch DecisionValue = "watch"
)

// ProposalStatus represents the lifecycle of a freeform candidate proposal
type ProposalStatus string

const (
	ProposalProposed  ProposalStatus = "proposed"
	ProposalAccepted  ProposalStatus = "accepted"
	ProposalRejected  ProposalStatus = "rejected"
	ProposalMerged    ProposalStatus = "merged"
)

// EvaluatorGate represents the evaluator's verdict (pass/block/defer)
// This is separate from human DecisionValue
type EvaluatorGate string

const (
	GatePass  EvaluatorGate = "pass"  // Eligible for ingestion/active state
	GateBlock EvaluatorGate = "block" // Excluded from ingestion
	GateDefer EvaluatorGate = "defer" // Pending, no state transition
)

// Kind represents the type of candidate (from marker)
type Kind string

const (
	KindIdea Kind = "idea"
	KindTodo Kind = "todo"
	KindTry  Kind = "try"
	KindKeep Kind = "keep"
)

// Candidate is the canonical object representing one extracted unit of potential action
type Candidate struct {
	ID        string    `json:"id"`
	Kind      Kind      `json:"kind"`
	Source    string    `json:"source"` // e.g., "transcript"
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Evidence  []string  `json:"evidence"`
	CreatedAt time.Time `json:"created_at"`
	ThreadID  *string   `json:"thread_id,omitempty"` // optional: thread context

	Status Status `json:"status"`

	Provenance      *Provenance      `json:"provenance,omitempty"`
	Evaluation      *Evaluation      `json:"evaluation,omitempty"`
	EvaluatorRecord *EvaluatorRecord `json:"evaluator_record,omitempty"` // Gate decision from evaluator
	Decision        *Decision        `json:"decision,omitempty"`
}

// Provenance tracks where a candidate came from
type Provenance struct {
	SourceFile string `json:"source_file"`
	StartLine  int    `json:"start_line"`
	EndLine    int    `json:"end_line"`
}

// Evaluation contains the constraint engine output
type Evaluation struct {
	Score           int       `json:"score"`
	Reasons         []string  `json:"reasons"`
	Tags            []string  `json:"tags"`
	ConstraintsHash string    `json:"constraints_hash"`
	EvaluatedAt     time.Time `json:"evaluated_at"`
}

// Decision records the human decision
type Decision struct {
	Value     DecisionValue `json:"value"`
	Note      string        `json:"note"`
	DecidedAt time.Time     `json:"decided_at"`
	ThreadID  *string       `json:"thread_id,omitempty"` // optional: thread context
}

// EvaluatorRecord records an evaluator's gate decision
type EvaluatorRecord struct {
	Gate       EvaluatorGate `json:"gate"`
	Confidence float64       `json:"confidence"`
	Reasons    []string      `json:"reasons"`
	Evaluator  string        `json:"evaluator"`
	AppliedAt  time.Time     `json:"applied_at"`
}

// EvaluatorDecisionRecord is the input format from evaluator output
type EvaluatorDecisionRecord struct {
	CandidateID string    `json:"candidate_id"`
	Decision    string    `json:"decision"` // pass, block, defer
	Confidence  float64   `json:"confidence"`
	Reasons     []string  `json:"reasons"`
	Evaluator   string    `json:"evaluator"`
	Timestamp   time.Time `json:"timestamp"`
}

// EvaluatorOutput is the complete input format from evaluator
type EvaluatorOutput struct {
	Evaluator string                    `json:"evaluator"`
	Timestamp time.Time                 `json:"timestamp"`
	Total     int                       `json:"total"`
	Passed    int                       `json:"passed"`
	Blocked   int                       `json:"blocked"`
	Deferred  int                       `json:"deferred"`
	Decisions []EvaluatorDecisionRecord `json:"decisions"`
}

// IngestEvent is an append-only record of raw extraction
type IngestEvent struct {
	ID         string    `json:"id"`
	Kind       Kind      `json:"kind"`
	Title      string    `json:"title"`
	SourceFile string    `json:"source_file"`
	IngestedAt time.Time `json:"ingested_at"`
}

// FreeformCapture represents an immutable verbatim capture of freeform input
type FreeformCapture struct {
	ID        string    `json:"id"`
	Text      string    `json:"text"`
	Source    string    `json:"source"` // "stdin", "file", etc.
	SourceRef string    `json:"source_ref,omitempty"`
	CapturedAt time.Time `json:"captured_at"`
}

// CandidateProposal represents a suggested candidate extracted from freeform text
type CandidateProposal struct {
	ID           string         `json:"id"`
	CaptureID    string         `json:"capture_id"` // Reference to FreeformCapture
	Kind         Kind           `json:"kind"`
	Title        string         `json:"title"`
	Body         string         `json:"body"`
	Confidence   float64        `json:"confidence"` // 0.0 to 1.0
	TextSpan     *TextSpan      `json:"text_span"`
	Status       ProposalStatus `json:"status"`
	ProposedAt   time.Time      `json:"proposed_at"`
	ReviewedAt   *time.Time     `json:"reviewed_at,omitempty"`
	UserNote     string         `json:"user_note,omitempty"`
}

// TextSpan marks a range in the original text
type TextSpan struct {
	StartChar int `json:"start_char"`
	EndChar   int `json:"end_char"`
}

// Constraint represents a single evaluation rule
type Constraint struct {
	ID          string   `json:"id"`
	Weight      int      `json:"weight"`
	Description string   `json:"description"`
	Match       []string `json:"match"`
}

// Policy holds the constraint configuration
type Policy struct {
	Positive []Constraint `json:"positive"`
	Negative []Constraint `json:"negative"`
	Block    []Constraint `json:"block"`
}

// GenerateID creates a content-addressed ID for a candidate
// ID = sha256(kind + "\n" + title + "\n" + body)
func GenerateID(kind Kind, title, body string) string {
	// Normalize: trim whitespace, collapse multiple spaces
	normalizedTitle := normalizeText(title)
	normalizedBody := normalizeText(body)

	content := string(kind) + "\n" + normalizedTitle + "\n" + normalizedBody
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])[:16] // Use first 16 chars for readability
}

// normalizeText trims and collapses whitespace
func normalizeText(s string) string {
	s = strings.TrimSpace(s)
	// Collapse multiple whitespace to single space
	re := regexp.MustCompile(`\s+`)
	return re.ReplaceAllString(s, " ")
}

// ValidDecisions returns the valid decision values
func ValidDecisions() []DecisionValue {
	return []DecisionValue{DecisionPass, DecisionKeep, DecisionTry, DecisionWatch}
}

// IsValidDecision checks if a decision value is valid
func IsValidDecision(v string) bool {
	for _, d := range ValidDecisions() {
		if string(d) == v {
			return true
		}
	}
	return false
}

// ValidGates returns the valid evaluator gate values
func ValidGates() []EvaluatorGate {
	return []EvaluatorGate{GatePass, GateBlock, GateDefer}
}

// IsValidGate checks if an evaluator gate value is valid
func IsValidGate(v string) bool {
	for _, g := range ValidGates() {
		if string(g) == v {
			return true
		}
	}
	return false
}

// IsBlocked returns true if the candidate has been blocked by an evaluator
func (c *Candidate) IsBlocked() bool {
	return c.EvaluatorRecord != nil && c.EvaluatorRecord.Gate == GateBlock
}

// IsGatePassed returns true if the candidate has passed the evaluator gate
func (c *Candidate) IsGatePassed() bool {
	return c.EvaluatorRecord != nil && c.EvaluatorRecord.Gate == GatePass
}

// IsDeferred returns true if the candidate is deferred by the evaluator
func (c *Candidate) IsDeferred() bool {
	return c.EvaluatorRecord != nil && c.EvaluatorRecord.Gate == GateDefer
}
