package screens

import (
	"fmt"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type DebtsScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewDebtsScreen(cfg *config.Config, width, height int) *DebtsScreen {
	columns := []table.Column{
		{Title: "ID", Width: 20},
		{Title: "Label", Width: 30},
		{Title: "Principal", Width: 15},
		{Title: "Account", Width: 20},
	}

	rows := buildDebtRows(cfg)

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(height-10),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	return &DebtsScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildDebtRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	for id, debt := range cfg.Debts {
		rows = append(rows, table.Row{
			id,
			debt.Label,
			fmt.Sprintf("%.2f", debt.Principal),
			debt.Account,
		})
	}
	return rows
}

func (s *DebtsScreen) Init() tea.Cmd {
	return nil
}

func (s *DebtsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *DebtsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Debts")
	hints := hintsStyle.Render("a: add | e: edit | d: delete | j/k: navigate | Esc: back")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		s.table.View(),
		"",
		hints,
	)

	return baseStyle.Render(content)
}

func (s *DebtsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *DebtsScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *DebtsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildDebtRows(cfg))
}
