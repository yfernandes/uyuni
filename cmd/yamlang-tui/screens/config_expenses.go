package screens

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type ExpensesScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewExpensesScreen(cfg *config.Config, width, height int) *ExpensesScreen {
	columns := []table.Column{
		{Title: "ID (Path)", Width: 30},
		{Title: "Label", Width: 30},
		{Title: "Cost", Width: 15},
		{Title: "Account", Width: 15},
	}

	rows := buildExpenseRows(cfg)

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

	return &ExpensesScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildExpenseRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	flattenExpenses(cfg.Expenses, "", &rows)
	return rows
}

func flattenExpenses(nodes map[string]config.ExpenseNode, prefix string, rows *[]table.Row) {
	// Sort keys for stable output
	keys := make([]string, 0, len(nodes))
	for k := range nodes {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, id := range keys {
		node := nodes[id]
		fullID := id
		if prefix != "" {
			fullID = prefix + "." + id
		}

		// Only show leaf nodes (items) or nodes with cost?
		// Actually, show everything so we can edit structure.
		// If it's a category (has children), maybe style it differently or just show it.
		
		cost := ""
		if node.Cost > 0 {
			cost = fmt.Sprintf("%.2f", node.Cost)
		} else if len(node.Children) > 0 {
			cost = "(category)"
		}

		*rows = append(*rows, table.Row{
			fullID,
			node.Label,
			cost,
			node.Account,
		})

		// Recurse
		if len(node.Children) > 0 {
			flattenExpenses(node.Children, fullID, rows)
		}
	}
}

func (s *ExpensesScreen) Init() tea.Cmd {
	return nil
}

func (s *ExpensesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *ExpensesScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Expenses")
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

func (s *ExpensesScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *ExpensesScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0] // First column is ID
}

func (s *ExpensesScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildExpenseRows(cfg))
}
