package screens

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// ConfigSubsection represents which subsection is active
type ConfigSubsection string

const (
	SubsectionNone        ConfigSubsection = ""
	SubsectionGeneral     ConfigSubsection = "general"
	SubsectionAccounts    ConfigSubsection = "accounts"
	SubsectionEvents      ConfigSubsection = "events"
	SubsectionIncome      ConfigSubsection = "income"
	SubsectionExpenses    ConfigSubsection = "expenses"
	SubsectionPurchases   ConfigSubsection = "purchases"
	SubsectionDebts       ConfigSubsection = "debts"
	SubsectionInvestments ConfigSubsection = "investments"
	SubsectionPlugins     ConfigSubsection = "plugins"
	SubsectionMeta        ConfigSubsection = "meta"
)

// ConfigScreen shows the configuration menu
type ConfigScreen struct {
	width      int
	height     int
	selected   int
	subsection ConfigSubsection
}

// MenuItem represents a menu item
type MenuItem struct {
	key         string
	label       string
	subsection  ConfigSubsection
	description string
}

var menuItems = []MenuItem{
	{"1", "General Settings", SubsectionGeneral, "User, currency, start month, horizon"},
	{"2", "Accounts", SubsectionAccounts, "Bank accounts and financial buckets"},
	{"3", "Events", SubsectionEvents, "Named points in time for triggers"},
	{"4", "Income Sources", SubsectionIncome, "Base and derived income"},
	{"5", "Expenses", SubsectionExpenses, "Recurring and one-time expenses"},
	{"6", "Purchases", SubsectionPurchases, "Priority-based purchase scheduling"},
	{"7", "Debts", SubsectionDebts, "Loans and debt repayment"},
	{"8", "Forced Investments", SubsectionInvestments, "Automated investment rules"},
	{"9", "Plugins", SubsectionPlugins, "External integrations"},
	{"0", "Meta", SubsectionMeta, "Custom metadata"},
}

// NewConfigScreen creates a new config screen
func NewConfigScreen(width, height int) *ConfigScreen {
	return &ConfigScreen{
		width:      width,
		height:     height,
		selected:   0,
		subsection: SubsectionNone,
	}
}

// Init initializes the config screen
func (s *ConfigScreen) Init() tea.Cmd {
	return nil
}

// Update handles config screen events
func (s *ConfigScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// If in a subsection, Esc goes back to menu
		if msg.String() == "esc" && s.subsection != SubsectionNone {
			s.subsection = SubsectionNone
			return s, nil
		}

		// Handle number keys for direct subsection access
		switch msg.String() {
		case "1":
			s.subsection = SubsectionGeneral
			return s, nil
		case "2":
			s.subsection = SubsectionAccounts
			return s, nil
		case "3":
			s.subsection = SubsectionEvents
			return s, nil
		case "4":
			s.subsection = SubsectionIncome
			return s, nil
		case "5":
			s.subsection = SubsectionExpenses
			return s, nil
		case "6":
			s.subsection = SubsectionPurchases
			return s, nil
		case "7":
			s.subsection = SubsectionDebts
			return s, nil
		case "8":
			s.subsection = SubsectionInvestments
			return s, nil
		case "9":
			s.subsection = SubsectionPlugins
			return s, nil
		case "0":
			s.subsection = SubsectionMeta
			return s, nil

		case "j", "down":
			s.selected++
			if s.selected >= len(menuItems) {
				s.selected = 0
			}
			return s, nil

		case "k", "up":
			s.selected--
			if s.selected < 0 {
				s.selected = len(menuItems) - 1
			}
			return s, nil

		case "enter":
			if s.selected >= 0 && s.selected < len(menuItems) {
				s.subsection = menuItems[s.selected].subsection
			}
			return s, nil
		}
	}

	return s, nil
}

// View renders the config screen
func (s *ConfigScreen) View() string {
	// Catppuccin colors
	catppuccinMauve := lipgloss.Color("#cba6f7")
	catppuccinText := lipgloss.Color("#cdd6f4")
	catppuccinSubtext0 := lipgloss.Color("#a6adc8")
	catppuccinOverlay1 := lipgloss.Color("#7f849c")
	catppuccinSapphire := lipgloss.Color("#74c7ec")

	// If a subsection is selected, show placeholder (subsections not implemented yet)
	if s.subsection != SubsectionNone {
		placeholderStyle := lipgloss.NewStyle().
			Foreground(catppuccinSubtext0).
			Padding(2)

		titleStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(catppuccinMauve).
			MarginBottom(1)

		hintsStyle := lipgloss.NewStyle().
			Foreground(catppuccinSubtext0).
			MarginTop(2).
			Italic(true)

		content := lipgloss.JoinVertical(
			lipgloss.Left,
			titleStyle.Render("Subsection: "+string(s.subsection)),
			"",
			placeholderStyle.Render("This subsection is not yet implemented."),
			placeholderStyle.Render("CRUD functionality will be added in Phase 2+."),
			"",
			hintsStyle.Render("Press Esc to return to config menu"),
		)

		return lipgloss.Place(
			s.width,
			s.height,
			lipgloss.Center,
			lipgloss.Center,
			content,
		)
	}

	// Show main menu with Catppuccin styling
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(catppuccinMauve).
		MarginBottom(2).
		MarginTop(1)

	keyStyle := lipgloss.NewStyle().
		Foreground(catppuccinSapphire).
		Bold(true)

	itemStyle := lipgloss.NewStyle().
		PaddingLeft(2).
		MarginBottom(0).
		Foreground(catppuccinText)

	selectedStyle := lipgloss.NewStyle().
		PaddingLeft(1).
		MarginBottom(0).
		Foreground(catppuccinText).
		Background(catppuccinOverlay1).
		Bold(true).
		Padding(0, 1)

	descStyle := lipgloss.NewStyle().
		Foreground(catppuccinSubtext0).
		PaddingLeft(4).
		Italic(true)

	hintsStyle := lipgloss.NewStyle().
		Foreground(catppuccinSubtext0).
		MarginTop(2).
		Italic(true)

	// Build menu
	var lines []string
	lines = append(lines, titleStyle.Render("⚙  Configuration"))
	lines = append(lines, "")
	lines = append(lines, lipgloss.NewStyle().Foreground(catppuccinText).Render("Select subsection to configure:"))
	lines = append(lines, "")

	for i, item := range menuItems {
		style := itemStyle
		if i == s.selected {
			style = selectedStyle
		}

		key := keyStyle.Render("[" + item.key + "]")
		label := style.Render(item.label)
		line := lipgloss.JoinHorizontal(lipgloss.Left, key, " ", label)
		lines = append(lines, line)
		lines = append(lines, descStyle.Render("  └─ "+item.description))
	}

	lines = append(lines, "")
	lines = append(lines, hintsStyle.Render("Press number to select | j/k: navigate | Enter: select | q: quit"))

	innerContent := lipgloss.JoinVertical(lipgloss.Left, lines...)

	// Wrap in a rounded purple border with padding
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(catppuccinMauve).
		Padding(1, 3)

	boxedContent := boxStyle.Render(innerContent)

	// Center content
	return lipgloss.Place(
		s.width,
		s.height,
		lipgloss.Center,
		lipgloss.Center,
		boxedContent,
	)
}

// SetSize updates screen dimensions
func (s *ConfigScreen) SetSize(width, height int) {
	s.width = width
	s.height = height
}

// GetSubsection returns the currently selected subsection
func (s *ConfigScreen) GetSubsection() ConfigSubsection {
	return s.subsection
}

// ClearSubsection returns to the main menu
func (s *ConfigScreen) ClearSubsection() {
	s.subsection = SubsectionNone
}

// IsInSubsection returns whether a subsection is active
func (s *ConfigScreen) IsInSubsection() bool {
	return s.subsection != SubsectionNone
}
