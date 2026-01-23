package models

import (
	"testing"
)

// Test 4: Ingest produces stable IDs (deterministic ID generation)
func TestGenerateID_Stable(t *testing.T) {
	// Same content should always produce same ID
	id1 := GenerateID(KindIdea, "Test idea", "This is the body")
	id2 := GenerateID(KindIdea, "Test idea", "This is the body")

	if id1 != id2 {
		t.Errorf("ID generation not stable: got %s and %s", id1, id2)
	}

	// Different content should produce different IDs
	id3 := GenerateID(KindIdea, "Different idea", "This is the body")
	if id1 == id3 {
		t.Error("Different content produced same ID")
	}

	// Different kind should produce different ID
	id4 := GenerateID(KindTodo, "Test idea", "This is the body")
	if id1 == id4 {
		t.Error("Different kind produced same ID")
	}
}

func TestGenerateID_Normalization(t *testing.T) {
	// Whitespace variations should produce same ID
	id1 := GenerateID(KindIdea, "Test idea", "This is the body")
	id2 := GenerateID(KindIdea, "  Test idea  ", "  This is the body  ")
	id3 := GenerateID(KindIdea, "Test  idea", "This  is  the  body")

	if id1 != id2 {
		t.Errorf("Trimming didn't normalize: got %s and %s", id1, id2)
	}
	if id1 != id3 {
		t.Errorf("Whitespace collapse didn't normalize: got %s and %s", id1, id3)
	}
}

func TestValidDecisions(t *testing.T) {
	valid := []string{"pass", "keep", "try", "watch"}
	invalid := []string{"skip", "done", "maybe", ""}

	for _, v := range valid {
		if !IsValidDecision(v) {
			t.Errorf("Expected %s to be valid", v)
		}
	}

	for _, v := range invalid {
		if IsValidDecision(v) {
			t.Errorf("Expected %s to be invalid", v)
		}
	}
}
