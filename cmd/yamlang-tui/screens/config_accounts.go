package screens

import (
	"fmt"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type AccountsScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewAccountsScreen(cfg *config.Config, width, height int) *AccountsScreen {
	columns := []table.Column{
		{Title: "ID", Width: 20},
		{Title: "Label", Width: 30},
		{Title: "Type", Width: 15},
		{Title: "Balance", Width: 15},
	}

	rows := buildAccountRows(cfg)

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

	return &AccountsScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildAccountRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	for id, account := range cfg.Accounts {
		rows = append(rows, table.Row{
			id,
			account.Label,
			account.Type,
			fmt.Sprintf("%.2f", account.StartBalance),
		})
	}
	return rows
}

func (s *AccountsScreen) Init() tea.Cmd {
	return nil
}

func (s *AccountsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *AccountsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Accounts")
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

func (s *AccountsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *AccountsScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *AccountsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildAccountRows(cfg))
}
