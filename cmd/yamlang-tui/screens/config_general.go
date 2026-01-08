package screens

import (
	"strconv"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type GeneralScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewGeneralScreen(cfg *config.Config, width, height int) *GeneralScreen {
	columns := []table.Column{
		{Title: "Setting", Width: 20},
		{Title: "Value", Width: 40},
	}

	rows := buildGeneralRows(cfg)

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

	return &GeneralScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildGeneralRows(cfg *config.Config) []table.Row {
	return []table.Row{
		{"User", cfg.General.User},
		{"Base Currency", cfg.General.BaseCurrency},
		{"Start Month", cfg.General.StartMonth},
		{"Horizon Months", strconv.Itoa(cfg.General.HorizonMonths)},
		{"Locale", cfg.General.Locale},
	}
}

func (s *GeneralScreen) Init() tea.Cmd {
	return nil
}

func (s *GeneralScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *GeneralScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("General Settings")
	hints := hintsStyle.Render("e: edit | Esc: back")

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		s.table.View(),
		"",
		hints,
	)

	return baseStyle.Render(content)
}

func (s *GeneralScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

// GetSelectedID is not relevant for General screen as it's a single form,
// but we implement it to satisfy potential interfaces or patterns.
// It returns "general" to indicate the general settings object.
func (s *GeneralScreen) GetSelectedID() string {
	return "general"
}

func (s *GeneralScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildGeneralRows(cfg))
}
