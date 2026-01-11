package main

import "github.com/charmbracelet/lipgloss"

// Catppuccin Mocha color palette
var (
	// Base colors
	catppuccinBase     = lipgloss.Color("#1e1e2e")
	catppuccinMantle   = lipgloss.Color("#181825")
	catppuccinCrust    = lipgloss.Color("#11111b")
	catppuccinText     = lipgloss.Color("#cdd6f4")
	catppuccinSubtext1 = lipgloss.Color("#bac2de")
	catppuccinSubtext0 = lipgloss.Color("#a6adc8")
	catppuccinOverlay2 = lipgloss.Color("#6c7086")
	catppuccinOverlay1 = lipgloss.Color("#7f849c")
	catppuccinOverlay0 = lipgloss.Color("#9399b2")

	// Accent colors
	catppuccinRed     = lipgloss.Color("#f38ba8")
	catppuccinMaroon  = lipgloss.Color("#eba0ac")
	catppuccinPeach   = lipgloss.Color("#fab387")
	catppuccinYellow  = lipgloss.Color("#f9e2af")
	catppuccinGreen   = lipgloss.Color("#a6e3a1")
	catppuccinTeal    = lipgloss.Color("#94e2d5")
	catppuccinSky     = lipgloss.Color("#89dceb")
	catppuccinSapphire = lipgloss.Color("#74c7ec")
	catppuccinBlue    = lipgloss.Color("#89b4fa")
	catppuccinLavender = lipgloss.Color("#b4befe")
	catppuccinMauve   = lipgloss.Color("#cba6f7")
	catppuccinPink    = lipgloss.Color("#f5c2e7")

	// Semantic colors
	colorIncome       = catppuccinGreen   // Income
	colorExpense      = catppuccinRed     // Expense
	colorDebt         = catppuccinYellow  // Debt
	colorInvestment   = catppuccinBlue    // Investment
	colorAffordable   = catppuccinGreen   // Affordable
	colorUnaffordable = catppuccinRed     // Unaffordable
	colorNeutral      = catppuccinSubtext1 // Neutral text

	// UI colors
	colorBorder  = catppuccinOverlay1    // Subtle border
	colorFocused = catppuccinMauve       // Mauve for focus
	colorSubtle  = catppuccinOverlay0    // Subtle text

	// Priority levels (gradient from low to high)
	colorPriorityLow  = catppuccinSapphire // Low priority - cool
	colorPriorityMed  = catppuccinYellow   // Medium priority - warm
	colorPriorityHigh = catppuccinRed      // High priority - hot
)

// Styles
var (
	// Table styles
	tableStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Foreground(catppuccinText)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(catppuccinText).
			Background(catppuccinMantle).
			Padding(0, 1)

	rowStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(catppuccinSubtext1)

	focusedRowStyle = lipgloss.NewStyle().
			Padding(0, 1).
			Foreground(catppuccinText).
			Background(catppuccinOverlay2).
			Bold(true)

	// Status indicators
	affordableStyle = lipgloss.NewStyle().
			Foreground(colorAffordable).
			Bold(true)

	unaffordableStyle = lipgloss.NewStyle().
				Foreground(colorUnaffordable).
				Bold(true)

	// Text styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFocused).
			MarginBottom(1)

	sectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(catppuccinSky).
			MarginTop(1)

	// Component styles
	statusBarStyle = lipgloss.NewStyle().
			Foreground(catppuccinSubtext0).
			Background(catppuccinMantle).
			Padding(0, 1)

	headerBarStyle = lipgloss.NewStyle().
			Foreground(catppuccinText).
			Background(catppuccinMantle).
			Padding(0, 1).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorExpense).
			Bold(true)

	loadingStyle = lipgloss.NewStyle().
			Foreground(colorInvestment).
			Bold(true)

	// Icon styles
	iconStyle = lipgloss.NewStyle().
			Bold(true)

	priorityStyle = lipgloss.NewStyle().
			Foreground(colorPriorityMed).
			Bold(true)
)

// Helper functions for dynamic styling
func positiveNegativeStyle(value float64) lipgloss.Style {
	if value >= 0 {
		return lipgloss.NewStyle().Foreground(colorIncome)
	}
	return lipgloss.NewStyle().Foreground(colorExpense)
}

func priorityColor(priority int) lipgloss.Color {
	if priority < 5 {
		return colorPriorityLow
	} else if priority < 10 {
		return colorPriorityMed
	}
	return colorPriorityHigh
}

// RenderWithDimmedBackdrop renders a modal with a beautiful dimmed backdrop
func RenderWithDimmedBackdrop(width, height int, modalContent string) string {
	// Use a soft backdrop character and dark overlay color for elegant dimming
	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		modalContent,
		lipgloss.WithWhitespaceChars("·"),
		lipgloss.WithWhitespaceForeground(catppuccinOverlay0),
	)
}
