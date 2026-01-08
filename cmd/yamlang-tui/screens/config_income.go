package screens

import (
	"fmt"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type IncomeScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewIncomeScreen(cfg *config.Config, width, height int) *IncomeScreen {
	columns := []table.Column{
		{Title: "ID", Width: 20},
		{Title: "Label", Width: 30},
		{Title: "Kind", Width: 10},
		{Title: "Account", Width: 20},
		{Title: "Amount", Width: 15},
	}

	rows := buildIncomeRows(cfg)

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

	return &IncomeScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildIncomeRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	for id, income := range cfg.Income {
		amount := ""
		if income.Kind == "base" {
			amount = fmt.Sprintf("%.2f", income.Amount)
		} else {
			amount = "(derived)"
		}
		rows = append(rows, table.Row{
			id,
			income.Label,
			income.Kind,
			income.Account,
			amount,
		})
	}
	return rows
}

func (s *IncomeScreen) Init() tea.Cmd {
	return nil
}

func (s *IncomeScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *IncomeScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Income Sources")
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

func (s *IncomeScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *IncomeScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *IncomeScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildIncomeRows(cfg))
}
