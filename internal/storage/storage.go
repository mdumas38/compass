package storage

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/mdumas38/compass/internal/models"
)

// Storage handles file-backed persistence for Compass
type Storage struct {
	BaseDir string
	mu      sync.RWMutex
}

var ErrDecisionImmutable = errors.New("decision is immutable")

// NewStorage creates a new storage instance, initializing directories
func NewStorage(baseDir string) (*Storage, error) {
	if baseDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		baseDir = filepath.Join(home, ".compass")
	}

	// Create required directories
	dirs := []string{"candidates", "constraints", "reports", "logs", "freeform/captures", "freeform/proposals"}
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(baseDir, d), 0755); err != nil {
			return nil, err
		}
	}

	return &Storage{BaseDir: baseDir}, nil
}

// INBOX (JSONL - Append-Only Ingest Events)

// AppendToInbox appends an ingest event to inbox.jsonl
func (s *Storage) AppendToInbox(e models.IngestEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(
		filepath.Join(s.BaseDir, "inbox.jsonl"),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = f.WriteString(string(data) + "\n")
	return err
}

// LoadInbox loads all ingest events from inbox.jsonl
func (s *Storage) LoadInbox() ([]models.IngestEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.BaseDir, "inbox.jsonl")
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return []models.IngestEvent{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var events []models.IngestEvent
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e models.IngestEvent
		if err := json.Unmarshal(scanner.Bytes(), &e); err == nil {
			events = append(events, e)
		}
	}
	return events, scanner.Err()
}

// CANDIDATES (JSON - Canonical State)

// SaveCandidate saves or updates a candidate file.
// Once recorded, a human decision cannot be replaced or removed.
func (s *Storage) SaveCandidate(c *models.Candidate) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := c.ID + ".json"
	path := filepath.Join(s.BaseDir, "candidates", filename)

	if data, err := os.ReadFile(path); err == nil {
		var existing models.Candidate
		if err := json.Unmarshal(data, &existing); err != nil {
			return err
		}
		if existing.Decision != nil && !decisionsEqual(existing.Decision, c.Decision) {
			return ErrDecisionImmutable
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func decisionsEqual(a, b *models.Decision) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Value != b.Value || a.Note != b.Note || !a.DecidedAt.Equal(b.DecidedAt) {
		return false
	}
	if a.ThreadID == nil || b.ThreadID == nil {
		return a.ThreadID == nil && b.ThreadID == nil
	}
	return *a.ThreadID == *b.ThreadID
}

// LoadCandidate loads a candidate by ID
func (s *Storage) LoadCandidate(id string) (*models.Candidate, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := id + ".json"
	path := filepath.Join(s.BaseDir, "candidates", filename)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c models.Candidate
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// ListCandidates returns all candidate IDs
func (s *Storage) ListCandidates() ([]string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dir := filepath.Join(s.BaseDir, "candidates")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var ids []string
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			id := e.Name()[:len(e.Name())-5] // Remove .json
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// LoadAllCandidates loads all candidate files
func (s *Storage) LoadAllCandidates() ([]*models.Candidate, error) {
	ids, err := s.ListCandidates()
	if err != nil {
		return nil, err
	}

	var candidates []*models.Candidate
	for _, id := range ids {
		c, err := s.LoadCandidate(id)
		if err != nil {
			continue // Skip corrupted files
		}
		candidates = append(candidates, c)
	}
	return candidates, nil
}

// CandidateExists checks if a candidate file exists
func (s *Storage) CandidateExists(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := id + ".json"
	path := filepath.Join(s.BaseDir, "candidates", filename)
	_, err := os.Stat(path)
	return err == nil
}

// POLICY (JSON - Constraint Configuration)

// LoadPolicy loads the active constraints from constraints/active.json
func (s *Storage) LoadPolicy() (*models.Policy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.BaseDir, "constraints", "active.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// Return default empty policy
		return &models.Policy{
			Positive: []models.Constraint{},
			Negative: []models.Constraint{},
			Block:    []models.Constraint{},
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var p models.Policy
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// SavePolicy saves policy to constraints/active.json
func (s *Storage) SavePolicy(p *models.Policy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.BaseDir, "constraints", "active.json")
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// GetPolicyHash returns sha256 hash of the active policy file
func (s *Storage) GetPolicyHash() (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.BaseDir, "constraints", "active.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		// No policy = empty hash
		return "no_policy", nil
	}
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])[:16], nil
}

// REPORTS (Markdown)

// SaveReport saves a daily report
func (s *Storage) SaveReport(date string, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.BaseDir, "reports", date+".md")
	return os.WriteFile(path, []byte(content), 0644)
}

// LoadReport loads a daily report
func (s *Storage) LoadReport(date string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	path := filepath.Join(s.BaseDir, "reports", date+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FREEFORM (JSON - Captures and Proposals)

// SaveFreeformCapture saves a freeform capture
func (s *Storage) SaveFreeformCapture(capture *models.FreeformCapture) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := capture.ID + ".json"
	path := filepath.Join(s.BaseDir, "freeform", "captures", filename)

	data, err := json.MarshalIndent(capture, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// LoadFreeformCapture loads a freeform capture by ID
func (s *Storage) LoadFreeformCapture(id string) (*models.FreeformCapture, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := id + ".json"
	path := filepath.Join(s.BaseDir, "freeform", "captures", filename)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var c models.FreeformCapture
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	return &c, nil
}

// SaveCandidateProposal saves a candidate proposal
func (s *Storage) SaveCandidateProposal(proposal *models.CandidateProposal) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	filename := proposal.ID + ".json"
	path := filepath.Join(s.BaseDir, "freeform", "proposals", filename)

	data, err := json.MarshalIndent(proposal, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// LoadCandidateProposal loads a candidate proposal by ID
func (s *Storage) LoadCandidateProposal(id string) (*models.CandidateProposal, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filename := id + ".json"
	path := filepath.Join(s.BaseDir, "freeform", "proposals", filename)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var p models.CandidateProposal
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListProposalsByCaptureID lists all proposals for a capture
func (s *Storage) ListProposalsByCaptureID(captureID string) ([]*models.CandidateProposal, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dir := filepath.Join(s.BaseDir, "freeform", "proposals")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []*models.CandidateProposal{}, nil
		}
		return nil, err
	}

	var proposals []*models.CandidateProposal
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".json" {
			path := filepath.Join(dir, e.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				continue
			}
			var p models.CandidateProposal
			if err := json.Unmarshal(data, &p); err == nil && p.CaptureID == captureID {
				proposals = append(proposals, &p)
			}
		}
	}
	return proposals, nil
}
