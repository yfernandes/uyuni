package screens

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type ConfigPurchasesScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewConfigPurchasesScreen(cfg *config.Config, width, height int) *ConfigPurchasesScreen {
	columns := []table.Column{
		{Title: "ID (Path)", Width: 30},
		{Title: "Label", Width: 25},
		{Title: "Cost", Width: 12},
		{Title: "Priority", Width: 10},
		{Title: "Account", Width: 15},
	}

	rows := buildConfigPurchaseRows(cfg)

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

	return &ConfigPurchasesScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildConfigPurchaseRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	flattenPurchases(cfg.Purchases.Items, "", &rows)
	return rows
}

func flattenPurchases(nodes map[string]config.PurchaseNode, prefix string, rows *[]table.Row) {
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

		cost := ""
		if node.Cost > 0 {
			cost = fmt.Sprintf("%.2f", node.Cost)
		} else if len(node.Children) > 0 {
			cost = "(group)"
		}

		priority := ""
		if node.Priority != nil {
			priority = fmt.Sprintf("%d", node.Priority.Level)
		} else if node.P != nil {
			priority = fmt.Sprintf("%d", *node.P)
		}

		*rows = append(*rows, table.Row{
			fullID,
			node.Label,
			cost,
			priority,
			node.Account,
		})

		if len(node.Children) > 0 {
			flattenPurchases(node.Children, fullID, rows)
		}
	}
}

func (s *ConfigPurchasesScreen) Init() tea.Cmd {
	return nil
}

func (s *ConfigPurchasesScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *ConfigPurchasesScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Purchases Configuration")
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

func (s *ConfigPurchasesScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *ConfigPurchasesScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *ConfigPurchasesScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildConfigPurchaseRows(cfg))
}
