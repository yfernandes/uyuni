package screens

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/internal/config"
)

type InvestmentsScreen struct {
	config *config.Config
	table  table.Model
	width  int
	height int
}

func NewInvestmentsScreen(cfg *config.Config, width, height int) *InvestmentsScreen {
	columns := []table.Column{
		{Title: "Setting", Width: 30},
		{Title: "Value", Width: 40},
	}

	rows := buildInvestmentRows(cfg)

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

	return &InvestmentsScreen{
		config: cfg,
		table:  t,
		width:  width,
		height: height,
	}
}

func buildInvestmentRows(cfg *config.Config) []table.Row {
	if cfg.ForcedInvestments == nil {
		return []table.Row{
			{"Status", "Not Configured"},
		}
	}

	fi := cfg.ForcedInvestments
	rows := []table.Row{
		{"Enabled", fmt.Sprintf("%v", fi.Enabled)},
		{"Frequency", fmt.Sprintf("Every %d %s(s)", fi.Frequency.Every, fi.Frequency.Unit)},
		{"Amount Mode", fi.Amount.Mode},
	}

	if fi.Amount.Mode == "fixed" {
		rows = append(rows, table.Row{"Amount Value", fmt.Sprintf("%.2f", fi.Amount.Value)})
	} else {
		rows = append(rows, table.Row{"Amount %", fmt.Sprintf("%.2f%%", fi.Amount.Value)})
		rows = append(rows, table.Row{"Percent Of", fi.Amount.PercentOf})
	}

	if fi.Trigger != nil {
		rows = append(rows, table.Row{"Trigger Account", fi.Trigger.Condition.Account})
		rows = append(rows, table.Row{"Trigger Condition", fmt.Sprintf("%s %.2f", fi.Trigger.Condition.Op, fi.Trigger.Condition.Value)})
		rows = append(rows, table.Row{"Target Account", fi.Trigger.TargetAccount})
	} else {
		rows = append(rows, table.Row{"Trigger", "None"})
	}

	return rows
}

func (s *InvestmentsScreen) Init() tea.Cmd {
	return nil
}

func (s *InvestmentsScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.table, cmd = s.table.Update(msg)
	return s, cmd
}

func (s *InvestmentsScreen) View() string {
	baseStyle := lipgloss.NewStyle().
		Padding(1, 2)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		MarginBottom(1)

	hintsStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		MarginTop(1)

	title := titleStyle.Render("Forced Investments")
	
	var hints string
	if s.config.ForcedInvestments == nil {
		hints = "a: add configuration | Esc: back"
	} else {
		hints = "e: edit | d: delete (remove config) | Esc: back"
	}
	hintsRendered := hintsStyle.Render(hints)

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		s.table.View(),
		"",
		hintsRendered,
	)

	return baseStyle.Render(content)
}

func (s *InvestmentsScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
	s.table.SetHeight(height - 10)
}

func (s *InvestmentsScreen) GetSelectedID() string {
	return "investments"
}

func (s *InvestmentsScreen) UpdateData(cfg *config.Config) {
	s.config = cfg
	s.table.SetRows(buildInvestmentRows(cfg))
}
