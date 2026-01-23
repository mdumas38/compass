package extract

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kamiquasi/tools/compass/internal/models"
)

func TestExtractFromFile_Markers(t *testing.T) {
	// Create temp file
	tmpDir, err := os.MkdirTemp("", "compass-extract-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	content := `IDEA: Test idea one
This is the body of the first idea.
It spans multiple lines.

TODO: Test todo item
A simple todo.

TRY: Experiment with something
Body of try.

KEEP: Important note
Something to remember.
`

	path := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Extract
	candidates, err := ExtractFromFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 4 {
		t.Errorf("Expected 4 candidates, got %d", len(candidates))
	}

	// Verify kinds
	expectedKinds := []models.Kind{models.KindIdea, models.KindTodo, models.KindTry, models.KindKeep}
	for i, c := range candidates {
		if c.Kind != expectedKinds[i] {
			t.Errorf("Candidate %d: expected kind %s, got %s", i, expectedKinds[i], c.Kind)
		}
	}

	// Verify first candidate in detail
	first := candidates[0]
	if first.Title != "Test idea one" {
		t.Errorf("Expected title 'Test idea one', got '%s'", first.Title)
	}
	if first.StartLine != 1 {
		t.Errorf("Expected start line 1, got %d", first.StartLine)
	}
	if first.SourceFile != "test.txt" {
		t.Errorf("Expected source file 'test.txt', got '%s'", first.SourceFile)
	}
}

func TestExtractFromFile_CaseInsensitive(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "compass-extract-*")
	defer os.RemoveAll(tmpDir)

	content := `idea: lowercase marker
Body one.

IDEA: uppercase marker
Body two.

Idea: mixed case marker
Body three.
`

	path := filepath.Join(tmpDir, "case.txt")
	os.WriteFile(path, []byte(content), 0644)

	candidates, err := ExtractFromFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 3 {
		t.Errorf("Expected 3 candidates (case insensitive), got %d", len(candidates))
	}

	for _, c := range candidates {
		if c.Kind != models.KindIdea {
			t.Errorf("Expected kind 'idea', got '%s'", c.Kind)
		}
	}
}

func TestExtractFromFile_NoBody(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "compass-extract-*")
	defer os.RemoveAll(tmpDir)

	content := `IDEA: Just a title

TODO: Another title only
`

	path := filepath.Join(tmpDir, "nobody.txt")
	os.WriteFile(path, []byte(content), 0644)

	candidates, _ := ExtractFromFile(path)

	if len(candidates) != 2 {
		t.Errorf("Expected 2 candidates, got %d", len(candidates))
	}

	for _, c := range candidates {
		if c.Body != "" {
			t.Errorf("Expected empty body, got '%s'", c.Body)
		}
	}
}

func TestExtractFromFile_ConsecutiveMarkers(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "compass-extract-*")
	defer os.RemoveAll(tmpDir)

	// Markers without blank lines between them
	content := `IDEA: First
IDEA: Second
IDEA: Third
`

	path := filepath.Join(tmpDir, "consecutive.txt")
	os.WriteFile(path, []byte(content), 0644)

	candidates, _ := ExtractFromFile(path)

	if len(candidates) != 3 {
		t.Errorf("Expected 3 candidates, got %d", len(candidates))
	}

	// All should have empty bodies
	for i, c := range candidates {
		if c.Body != "" {
			t.Errorf("Candidate %d should have empty body", i)
		}
	}
}

// Test 4: Stable ID generation for same content
func TestToCandidate_StableID(t *testing.T) {
	extracted := ExtractedCandidate{
		Kind:       models.KindIdea,
		Title:      "Test idea",
		Body:       "Test body content",
		SourceFile: "file1.txt",
		StartLine:  1,
		EndLine:    2,
	}

	c1 := extracted.ToCandidate()

	// Same content from different file should produce same ID
	extracted.SourceFile = "file2.txt"
	extracted.StartLine = 100
	extracted.EndLine = 101

	c2 := extracted.ToCandidate()

	if c1.ID != c2.ID {
		t.Errorf("Same content should produce same ID: %s vs %s", c1.ID, c2.ID)
	}

	// Different content should produce different ID
	extracted.Body = "Different body"
	c3 := extracted.ToCandidate()

	if c1.ID == c3.ID {
		t.Error("Different content should produce different ID")
	}
}

func TestBuildEvidence(t *testing.T) {
	evidence := buildEvidence("Test Title", []string{
		"First line of body",
		"Second line of body",
		"Third line of body",
		"Fourth line of body",
	})

	// Should include title + first 2 body lines
	if len(evidence) != 3 {
		t.Errorf("Expected 3 evidence items, got %d", len(evidence))
	}

	if evidence[0] != "Test Title" {
		t.Errorf("First evidence should be title")
	}
	if evidence[1] != "First line of body" {
		t.Errorf("Second evidence should be first body line")
	}
	if evidence[2] != "Second line of body" {
		t.Errorf("Third evidence should be second body line")
	}
}

func TestExtractFromFile_NonExistent(t *testing.T) {
	_, err := ExtractFromFile("/nonexistent/path/file.txt")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestExtractFromFile_Empty(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "compass-extract-*")
	defer os.RemoveAll(tmpDir)

	path := filepath.Join(tmpDir, "empty.txt")
	os.WriteFile(path, []byte(""), 0644)

	candidates, err := ExtractFromFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates from empty file, got %d", len(candidates))
	}
}

func TestExtractFromFile_NoMarkers(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "compass-extract-*")
	defer os.RemoveAll(tmpDir)

	content := `This is just regular text.
No markers here.
Nothing to extract.
`

	path := filepath.Join(tmpDir, "nomarkers.txt")
	os.WriteFile(path, []byte(content), 0644)

	candidates, err := ExtractFromFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates from file without markers, got %d", len(candidates))
	}
}
