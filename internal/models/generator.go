package models

import (
	"encoding/json"
	"time"
)

// GeneratorOutput mirrors the generator's output structure
type GeneratorOutput struct {
	GeneratorID  string              `json:"generator_id"`
	InvocationID string              `json:"invocation_id"`
	InputRef     string              `json:"input_ref"`
	Candidates   []GeneratorCandidate `json:"candidates"`
}

// GeneratorCandidate represents a proposal from the generator
type GeneratorCandidate struct {
	Content    string `json:"content"`
	Kind       string `json:"kind"`
	Confidence string `json:"confidence"`
	Origin     string `json:"origin"`
	Notes      string `json:"notes,omitempty"`
}

// ParseGeneratorOutput parses JSON from generator
func ParseGeneratorOutput(data []byte) (*GeneratorOutput, error) {
	var output GeneratorOutput
	if err := json.Unmarshal(data, &output); err != nil {
		return nil, err
	}
	return &output, nil
}

// ToCandidate converts a GeneratorCandidate to a Compass Candidate pointer
// Generator proposals become standard candidates at the "new" stage
func (gc GeneratorCandidate) ToCandidate(generatorRef string) *Candidate {
	// Map generator kinds to compass kinds (they happen to align)
	var kind Kind
	switch gc.Kind {
	case "idea":
		kind = KindIdea
	case "todo":
		kind = KindTodo
	case "try":
		kind = KindTry
	case "keep":
		kind = KindKeep
	default:
		kind = KindIdea // Default to idea for unknown or "proposal"
	}

	id := GenerateID(kind, gc.Content, "")

	return &Candidate{
		ID:         id,
		Kind:       kind,
		Source:     "generator",
		Title:      gc.Content,
		Body:       gc.Notes,
		CreatedAt:  time.Now().UTC(),
		Status:     StatusNew,
		Provenance: &Provenance{
			SourceFile: generatorRef,
			StartLine:  0,
			EndLine:    0,
		},
	}
}

// ToIngestEvent creates an IngestEvent for the inbox
func (gc GeneratorCandidate) ToIngestEvent(generatorRef string) IngestEvent {
	// Map generator kinds to compass kinds
	var kind Kind
	switch gc.Kind {
	case "idea":
		kind = KindIdea
	case "todo":
		kind = KindTodo
	case "try":
		kind = KindTry
	case "keep":
		kind = KindKeep
	default:
		kind = KindIdea
	}

	id := GenerateID(kind, gc.Content, "")

	return IngestEvent{
		ID:         id,
		Kind:       kind,
		Title:      gc.Content,
		SourceFile: generatorRef,
		IngestedAt: time.Now().UTC(),
	}
}
