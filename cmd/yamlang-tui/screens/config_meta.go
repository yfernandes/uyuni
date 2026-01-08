package screens

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type MetaScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewMetaScreen(cfg *config.Config, width, height int) *MetaScreen {
	columns := []table.Column{
		{Title: "Key", Width: 20},
		{Title: "Value", Width: 40},
	}

	rows := buildMetaRows(cfg)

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

	return &MetaScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildMetaRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	if cfg.Meta == nil {
		return rows
	}

	keys := make([]string, 0, len(cfg.Meta))
	for k := range cfg.Meta {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		v := cfg.Meta[k]
		rows = append(rows, table.Row{
			k,
			fmt.Sprintf("%v", v),
		})
	}
	return rows
}

func (s *MetaScreen) Init() tea.Cmd {
	return nil
}

func (s *MetaScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *MetaScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Custom Metadata")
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

func (s *MetaScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *MetaScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *MetaScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildMetaRows(cfg))
}
