package models

import (
	"testing"
)

func TestParseGeneratorOutput_Valid(t *testing.T) {
	json := []byte(`{
  "generator_id": "generator/v1",
  "invocation_id": "20260104215621-01f388",
  "input_ref": "test.txt",
  "candidates": [
    {
      "content": "Logic pattern detected",
      "kind": "proposal",
      "confidence": "unknown",
      "origin": "generator"
    }
  ]
}`)

	output, err := ParseGeneratorOutput(json)
	if err != nil {
		t.Fatalf("ParseGeneratorOutput failed: %v", err)
	}

	if output.GeneratorID != "generator/v1" {
		t.Errorf("GeneratorID: want 'generator/v1', got %q", output.GeneratorID)
	}

	if len(output.Candidates) != 1 {
		t.Fatalf("Expected 1 candidate, got %d", len(output.Candidates))
	}

	if output.Candidates[0].Content != "Logic pattern detected" {
		t.Errorf("Content mismatch")
	}
}

func TestParseGeneratorOutput_InvalidJSON(t *testing.T) {
	json := []byte(`not json`)

	_, err := ParseGeneratorOutput(json)
	if err == nil {
		t.Errorf("Expected error for invalid JSON")
	}
}

func TestGeneratorCandidateToCandidate(t *testing.T) {
	genCand := GeneratorCandidate{
		Content:    "Duplicate logic detected",
		Kind:       "proposal",
		Confidence: "unknown",
		Origin:     "generator",
		Notes:      "Found in 3 locations",
	}

	cand := genCand.ToCandidate("generator-output.json")

	if cand.Title != "Duplicate logic detected" {
		t.Errorf("Title: want 'Duplicate logic detected', got %q", cand.Title)
	}

	if cand.Body != "Found in 3 locations" {
		t.Errorf("Body: want 'Found in 3 locations', got %q", cand.Body)
	}

	if cand.Source != "generator" {
		t.Errorf("Source: want 'generator', got %q", cand.Source)
	}

	if cand.Status != StatusNew {
		t.Errorf("Status: want 'new', got %q", cand.Status)
	}

	if cand.Provenance == nil {
		t.Fatalf("Provenance should not be nil")
	}

	if cand.Provenance.SourceFile != "generator-output.json" {
		t.Errorf("Provenance.SourceFile: want 'generator-output.json', got %q", cand.Provenance.SourceFile)
	}
}

func TestGeneratorCandidateToCandidate_UnknownKind(t *testing.T) {
	genCand := GeneratorCandidate{
		Content:    "Some observation",
		Kind:       "unknown",
		Confidence: "unknown",
		Origin:     "generator",
	}

	cand := genCand.ToCandidate("test.json")

	if cand.Kind != KindIdea {
		t.Errorf("Unknown kind should default to 'idea', got %q", cand.Kind)
	}
}

func TestGeneratorCandidateToCandidate_Deduplication(t *testing.T) {
	// Same content should produce same ID
	genCand1 := GeneratorCandidate{
		Content: "Duplicate logic",
		Kind:    "proposal",
	}

	genCand2 := GeneratorCandidate{
		Content: "Duplicate logic",
		Kind:    "proposal",
	}

	cand1 := genCand1.ToCandidate("file1.json")
	cand2 := genCand2.ToCandidate("file2.json")

	if cand1.ID != cand2.ID {
		t.Errorf("Same content should produce same ID: %q vs %q", cand1.ID, cand2.ID)
	}
}
