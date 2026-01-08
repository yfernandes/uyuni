package screens

import (
	"strings"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type PluginsScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewPluginsScreen(cfg *config.Config, width, height int) *PluginsScreen {
	columns := []table.Column{
		{Title: "ID", Width: 20},
		{Title: "Command", Width: 30},
		{Title: "Capabilities", Width: 30},
	}

	rows := buildPluginRows(cfg)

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

	return &PluginsScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildPluginRows(cfg *config.Config) []table.Row {
	var rows []table.Row
	for _, plugin := range cfg.Plugins {
		rows = append(rows, table.Row{
			plugin.ID,
			plugin.Command,
			strings.Join(plugin.Capabilities, ", "),
		})
	}
	return rows
}

func (s *PluginsScreen) Init() tea.Cmd {
	return nil
}

func (s *PluginsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *PluginsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Plugins")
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

func (s *PluginsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *PluginsScreen) GetSelectedID() string {
	cursor := s.table.Cursor()
	rows := s.table.Rows()
	if cursor < 0 || cursor >= len(rows) {
		return ""
	}
	return rows[cursor][0]
}

func (s *PluginsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildPluginRows(cfg))
}
