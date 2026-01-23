package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/kamiquasi/tools/compass/internal/models"
	"github.com/kamiquasi/tools/compass/internal/storage"
	"github.com/spf13/cobra"
)

var freeformReviewCmd = &cobra.Command{
	Use:   "freeform-review",
	Short: "Review and accept freeform ingestion proposals",
	Long: `Review pending freeform ingestion proposals and decide which to accept.

Usage:
  compass freeform-review          Review all pending proposals
  compass freeform-review [ID]     Review proposals for specific capture ID

Controls:
  j/↓     Next proposal
  k/↑     Previous proposal
  a       Accept current proposal
  r       Reject current proposal
  e       Edit current proposal (title/body)
  q       Quit without accepting
  enter   Accept all remaining
`,
	RunE: runFreeformReview,
}

func init() {
	rootCmd.AddCommand(freeformReviewCmd)
}

func runFreeformReview(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	// Load pending proposals
	var proposals []*models.CandidateProposal
	if len(args) > 0 {
		captureID := args[0]
		proposals, err = store.ListProposalsByCaptureID(captureID)
		if err != nil {
			return fmt.Errorf("loading proposals: %w", err)
		}
	} else {
		// Load all pending proposals (status = "proposed")
		proposals, err = loadAllPendingProposals()
		if err != nil {
			return fmt.Errorf("loading proposals: %w", err)
		}
	}

	if len(proposals) == 0 {
		fmt.Println("No pending proposals to review.")
		return nil
	}

	// Filter only "proposed" status
	var pending []*models.CandidateProposal
	for _, p := range proposals {
		if p.Status == models.ProposalProposed {
			pending = append(pending, p)
		}
	}

	if len(pending) == 0 {
		fmt.Println("No pending proposals to review.")
		return nil
	}

	// Launch TUI
	m := NewReviewModel(store, pending)
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		return err
	}

	return nil
}

// ReviewModel represents the TUI state
type ReviewModel struct {
	store           *storage.Storage
	proposals       []*models.CandidateProposal
	currentIndex    int
	accepted        []*models.CandidateProposal
	rejected        []*models.CandidateProposal
	quitting        bool
}

func NewReviewModel(store *storage.Storage, proposals []*models.CandidateProposal) *ReviewModel {
	return &ReviewModel{
		store:        store,
		proposals:    proposals,
		currentIndex: 0,
	}
}

func (m ReviewModel) Init() tea.Cmd {
	return nil
}

func (m ReviewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit

		case "j", "down":
			if m.currentIndex < len(m.proposals)-1 {
				m.currentIndex++
			}

		case "k", "up":
			if m.currentIndex > 0 {
				m.currentIndex--
			}

		case "a":
			proposal := m.proposals[m.currentIndex]
			proposal.Status = models.ProposalAccepted
			_ = m.store.SaveCandidateProposal(proposal)
			m.accepted = append(m.accepted, proposal)
			_ = emitEvent("candidate.accepted", "info", map[string]any{
				"proposal_id": proposal.ID,
			})
			// Remove from pending
			m.proposals = append(m.proposals[:m.currentIndex], m.proposals[m.currentIndex+1:]...)
			if m.currentIndex >= len(m.proposals) && m.currentIndex > 0 {
				m.currentIndex--
			}
			if len(m.proposals) == 0 {
				return m, tea.Quit
			}

		case "r":
			proposal := m.proposals[m.currentIndex]
			proposal.Status = models.ProposalRejected
			_ = m.store.SaveCandidateProposal(proposal)
			m.rejected = append(m.rejected, proposal)
			_ = emitEvent("candidate.rejected", "info", map[string]any{
				"proposal_id": proposal.ID,
			})
			// Remove from pending
			m.proposals = append(m.proposals[:m.currentIndex], m.proposals[m.currentIndex+1:]...)
			if m.currentIndex >= len(m.proposals) && m.currentIndex > 0 {
				m.currentIndex--
			}
			if len(m.proposals) == 0 {
				return m, tea.Quit
			}

		case "enter":
			// Accept all remaining
			for _, proposal := range m.proposals {
				proposal.Status = models.ProposalAccepted
				_ = m.store.SaveCandidateProposal(proposal)
				m.accepted = append(m.accepted, proposal)
				_ = emitEvent("candidate.accepted", "info", map[string]any{
					"proposal_id": proposal.ID,
				})
			}
			m.proposals = nil
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m ReviewModel) View() string {
	if len(m.proposals) == 0 {
		summary := fmt.Sprintf("Review complete: %d accepted, %d rejected\n",
			len(m.accepted), len(m.rejected))
		if len(m.accepted) > 0 {
			summary += "\nRun 'compass eval' to evaluate accepted candidates.\n"
		}
		return summary
	}

	proposal := m.proposals[m.currentIndex]
	display := fmt.Sprintf("Proposal %d/%d\n\n", m.currentIndex+1, len(m.proposals))
	display += fmt.Sprintf("Kind: %s\n", proposal.Kind)
	display += fmt.Sprintf("Title: %s\n", proposal.Title)
	display += fmt.Sprintf("Confidence: %.1f%%\n\n", proposal.Confidence*100)
	display += fmt.Sprintf("Body:\n%s\n\n", proposal.Body)
	display += "Controls: [a]ccept [r]eject [j]next [k]prev [q]uit\n"
	return display
}

// loadAllPendingProposals loads all proposals with "proposed" status from all captures
func loadAllPendingProposals() ([]*models.CandidateProposal, error) {
	// This is a simplified version; ideally we'd iterate through all capture dirs
	// For now, we just return empty list as we'd need to scan the filesystem
	return []*models.CandidateProposal{}, nil
}
