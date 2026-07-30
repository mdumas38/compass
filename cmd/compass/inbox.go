package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mdumas38/compass/internal/models"
	"github.com/mdumas38/compass/internal/storage"
	"github.com/spf13/cobra"
)

var inboxCmd = &cobra.Command{
	Use:   "inbox",
	Short: "Review evaluated candidates (TUI)",
	Long: `Inbox launches a minimal TUI for reviewing evaluated candidates.

Controls:
  j/k       - Move up/down
  p         - Decision: pass
  k         - Decision: keep  
  t         - Decision: try
  w         - Decision: watch
  enter     - View details
  q         - Quit

Only candidates with status=evaluated are shown.
`,
	RunE: runInbox,
}

func init() {
	rootCmd.AddCommand(inboxCmd)
}

func runInbox(cmd *cobra.Command, args []string) error {
	store, err := storage.NewStorage("")
	if err != nil {
		return fmt.Errorf("initializing storage: %w", err)
	}

	p := tea.NewProgram(newInboxModel(store), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running TUI: %w", err)
	}

	return nil
}

// InboxModel is the TUI model for the inbox
type InboxModel struct {
	store      *storage.Storage
	candidates []*models.Candidate
	table      table.Model
	selected   int
	width      int
	height     int
	ready      bool

	// Decision input
	deciding    bool
	decisionVal models.DecisionValue
	noteInput   textarea.Model

	// Status message
	statusMsg string
}

func newInboxModel(store *storage.Storage) InboxModel {
	ta := textarea.New()
	ta.Placeholder = "Note (optional)..."
	ta.CharLimit = 200
	ta.MaxHeight = 2
	ta.ShowLineNumbers = false

	return InboxModel{
		store:     store,
		noteInput: ta,
	}
}

func (m InboxModel) Init() tea.Cmd {
	return m.loadCandidates
}

func (m InboxModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle decision input mode
	if m.deciding {
		return m.handleDecisionInput(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateTable()
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "j", "down":
			if len(m.candidates) > 0 {
				m.selected = min(m.selected+1, len(m.candidates)-1)
				m.table.SetCursor(m.selected)
			}
			return m, nil

		case "k", "up":
			if len(m.candidates) > 0 {
				m.selected = max(m.selected-1, 0)
				m.table.SetCursor(m.selected)
			}
			return m, nil

		case "p":
			return m.startDecision(models.DecisionPass)
		case "K": // Shift+K for keep (k is up)
			return m.startDecision(models.DecisionKeep)
		case "t":
			return m.startDecision(models.DecisionTry)
		case "w":
			return m.startDecision(models.DecisionWatch)

		case "r":
			return m, m.loadCandidates
		}

	case candidatesLoadedMsg:
		m.candidates = msg.candidates
		m.updateTable()
		m.ready = true
		return m, nil

	case decisionSavedMsg:
		m.statusMsg = fmt.Sprintf("Decided: %s", msg.value)
		return m, m.loadCandidates

	case decisionSaveFailedMsg:
		m.statusMsg = fmt.Sprintf("Decision failed: %v", msg.err)
		return m, nil
	}

	return m, nil
}

func (m InboxModel) View() string {
	if !m.ready {
		return "Loading..."
	}

	if m.deciding {
		return m.renderDecisionInput()
	}

	// Header
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	header := headerStyle.Render(fmt.Sprintf("Compass Inbox (%d candidates)", len(m.candidates)))

	// Help
	helpStyle := lipgloss.NewStyle().Faint(true)
	help := helpStyle.Render("j/k: navigate | p: pass | K: keep | t: try | w: watch | r: refresh | q: quit")

	// Status
	status := ""
	if m.statusMsg != "" {
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("#04B575")).Render(m.statusMsg)
	}

	// Table
	tableView := m.table.View()

	// Detail preview (if selected)
	detail := ""
	if m.selected < len(m.candidates) {
		c := m.candidates[m.selected]
		detailStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3C3C3C")).
			Padding(0, 1).
			Width(m.width - 4)

		score := "N/A"
		if c.Evaluation != nil {
			score = fmt.Sprintf("%d", c.Evaluation.Score)
		}

		var reasons strings.Builder
		if c.Evaluation != nil && len(c.Evaluation.Reasons) > 0 {
			for _, r := range c.Evaluation.Reasons {
				fmt.Fprintf(&reasons, "\n  %s", r)
			}
		}

		body := c.Body
		if len(body) > 200 {
			body = body[:197] + "..."
		}

		detailContent := fmt.Sprintf("Score: %s%s\n\n%s", score, reasons.String(), body)
		detail = detailStyle.Render(detailContent)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		tableView,
		"",
		detail,
		"",
		status,
		help,
	)
}

func (m *InboxModel) updateTable() {
	columns := []table.Column{
		{Title: "ID", Width: 10},
		{Title: "Kind", Width: 6},
		{Title: "Score", Width: 5},
		{Title: "Title", Width: m.width - 30},
	}

	var rows []table.Row
	for _, c := range m.candidates {
		score := "—"
		if c.Evaluation != nil {
			score = fmt.Sprintf("%d", c.Evaluation.Score)
		}

		title := c.Title
		maxTitle := m.width - 35
		if maxTitle > 0 && len(title) > maxTitle {
			title = title[:maxTitle-3] + "..."
		}

		rows = append(rows, table.Row{
			c.ID[:8],
			string(c.Kind),
			score,
			title,
		})
	}

	tableHeight := max(5, m.height-20)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(tableHeight),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#3C3C3C")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Bold(true)
	t.SetStyles(s)

	if m.selected < len(rows) {
		t.SetCursor(m.selected)
	}

	m.table = t
}

func (m *InboxModel) startDecision(value models.DecisionValue) (tea.Model, tea.Cmd) {
	if len(m.candidates) == 0 || m.selected >= len(m.candidates) {
		return m, nil
	}

	m.deciding = true
	m.decisionVal = value
	m.noteInput.Focus()
	m.noteInput.SetValue("")

	return m, textarea.Blink
}

func (m *InboxModel) handleDecisionInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc:
			m.deciding = false
			return m, nil

		case tea.KeyEnter:
			note := m.noteInput.Value()
			m.deciding = false

			c := m.candidates[m.selected]
			return m, m.saveDecision(c, m.decisionVal, note)
		}
	}

	m.noteInput, cmd = m.noteInput.Update(msg)
	return m, cmd
}

func (m InboxModel) renderDecisionInput() string {
	c := m.candidates[m.selected]

	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FAFAFA")).Background(lipgloss.Color("#7D56F4")).Padding(0, 1)
	title := titleStyle.Render(fmt.Sprintf("Decision: %s for %s", m.decisionVal, c.Title))

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1, 2).
		Width(m.width - 4)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		"Enter a note (optional):",
		"",
		m.noteInput.View(),
		"",
		lipgloss.NewStyle().Faint(true).Render("[Enter] submit  [Esc] cancel"),
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		"",
		boxStyle.Render(content),
	)
}

// Commands

type candidatesLoadedMsg struct {
	candidates []*models.Candidate
}

type decisionSavedMsg struct {
	value models.DecisionValue
}

type decisionSaveFailedMsg struct {
	err error
}

func (m InboxModel) loadCandidates() tea.Msg {
	candidates, err := m.store.LoadAllCandidates()
	if err != nil {
		return candidatesLoadedMsg{candidates: []*models.Candidate{}}
	}

	// Filter to evaluated only
	var inbox []*models.Candidate
	for _, c := range candidates {
		if c.Status == models.StatusEvaluated {
			inbox = append(inbox, c)
		}
	}

	// Sort by score descending
	sort.Slice(inbox, func(i, j int) bool {
		scoreI := 0
		scoreJ := 0
		if inbox[i].Evaluation != nil {
			scoreI = inbox[i].Evaluation.Score
		}
		if inbox[j].Evaluation != nil {
			scoreJ = inbox[j].Evaluation.Score
		}
		return scoreI > scoreJ
	})

	return candidatesLoadedMsg{candidates: inbox}
}

func (m InboxModel) saveDecision(c *models.Candidate, value models.DecisionValue, note string) tea.Cmd {
	return func() tea.Msg {
		candidate := *c
		candidate.Decision = &models.Decision{
			Value:     value,
			Note:      note,
			DecidedAt: time.Now(),
		}
		candidate.Status = models.StatusDecided

		if err := m.store.SaveCandidate(&candidate); err != nil {
			return decisionSaveFailedMsg{err: err}
		}

		return decisionSavedMsg{value: value}
	}
}
