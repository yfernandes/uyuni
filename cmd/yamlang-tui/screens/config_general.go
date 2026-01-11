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

	// Apply Catppuccin theme to table
	s := table.DefaultStyles()

	// Catppuccin colors
	catppuccinMauve := lipgloss.Color("#cba6f7")
	catppuccinBase := lipgloss.Color("#1e1e2e")
	catppuccinText := lipgloss.Color("#cdd6f4")
	catppuccinOverlay1 := lipgloss.Color("#7f849c")

	s.Header = s.Header.
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(catppuccinMauve).
		BorderBottom(true).
		Bold(true).
		Foreground(catppuccinText).
		Background(catppuccinBase).
		Padding(0, 1)

	s.Selected = s.Selected.
		Foreground(catppuccinText).
		Background(catppuccinOverlay1).
		Bold(true)

	s.Cell = s.Cell.
		Foreground(catppuccinText).
		Padding(0, 1)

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
	// Catppuccin colors
	catppuccinMauve := lipgloss.Color("#cba6f7")
	catppuccinSubtext0 := lipgloss.Color("#a6adc8")

	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(catppuccinMauve).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(catppuccinSubtext0).
		MarginTop(1).
		Italic(true)

	title := titleStyle.Render("⚙ General Settings")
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
