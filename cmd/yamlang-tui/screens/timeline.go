package screens

import (
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/formatting"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

// TimelineScreen displays the monthly projection timeline in a table
type TimelineScreen struct {
	table      table.Model
	months     []*yamlang.MonthResult
	accountIDs []string // Sorted for consistent column order
	width      int
	height     int
}

// NewTimelineScreen creates a new timeline screen
func NewTimelineScreen(projection *yamlang.ProjectionResult, width, height int) *TimelineScreen {
	// Extract and sort account IDs for consistent column ordering
	accountIDs := extractAccountIDs(projection)

	// Build columns
	columns := buildTimelineColumns(accountIDs)

	// Build rows
	rows := buildTimelineRows(projection.Months, accountIDs)

	// Create table
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height-4), // Leave room for header/footer
	)

	// Style the table
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("205")).
		Background(lipgloss.Color("238")).
		Bold(false)
	t.SetStyles(s)

	return &TimelineScreen{
		table:      t,
		months:     projection.Months,
		accountIDs: accountIDs,
		width:      width,
		height:     height,
	}
}

// Init initializes the timeline screen
func (s *TimelineScreen) Init() tea.Cmd {
	return nil
}

// Update handles timeline screen events
func (s *TimelineScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

// View renders the timeline screen
func (s *TimelineScreen) View() string {
	return s.table.View()
}

// SetSize updates the screen dimensions
func (s *TimelineScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 4)
	s.table.SetWidth(width)
}

// UpdateData refreshes the timeline with new projection data
func (s *TimelineScreen) UpdateData(projection *yamlang.ProjectionResult) {
	s.months = projection.Months
	s.accountIDs = extractAccountIDs(projection)

	// Rebuild columns and rows
	columns := buildTimelineColumns(s.accountIDs)
	rows := buildTimelineRows(s.months, s.accountIDs)

	s.table.SetColumns(columns)
	s.table.SetRows(rows)
}

// Helper functions

func extractAccountIDs(projection *yamlang.ProjectionResult) []string {
	if len(projection.Months) == 0 {
		return []string{}
	}

	// Get unique account IDs from the first month's balances
	accountMap := make(map[string]bool)
	for accountID := range projection.Months[0].Balances {
		accountMap[accountID] = true
	}

	// Convert to sorted slice for consistent ordering
	accountIDs := make([]string, 0, len(accountMap))
	for id := range accountMap {
		accountIDs = append(accountIDs, id)
	}
	sort.Strings(accountIDs)

	return accountIDs
}

func buildTimelineColumns(accountIDs []string) []table.Column {
	columns := []table.Column{
		{Title: "Month", Width: 10},
		{Title: "Income", Width: 12},
		{Title: "Expenses", Width: 12},
		{Title: "Debts", Width: 12},
		{Title: "Invest", Width: 12},
		{Title: "Net", Width: 12},
	}

	// Add dynamic account columns
	for _, accountID := range accountIDs {
		columns = append(columns, table.Column{
			Title: accountID,
			Width: 12,
		})
	}

	return columns
}

func buildTimelineRows(months []*yamlang.MonthResult, accountIDs []string) []table.Row {
	rows := make([]table.Row, len(months))

	for i, m := range months {
		row := table.Row{
			m.Month,
			formatting.FormatCurrency(m.Income),
			formatting.FormatCurrency(m.Expenses),
			formatting.FormatCurrency(m.Debts),
			formatting.FormatCurrency(m.Investments),
			formatting.FormatCurrency(m.NetCashflow),
		}

		// Append account balances in sorted order
		for _, accountID := range accountIDs {
			balance := m.Balances[accountID]
			row = append(row, formatting.FormatCurrency(balance))
		}

		rows[i] = row
	}

	return rows
}
