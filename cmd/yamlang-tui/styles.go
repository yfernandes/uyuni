package main

import "github.com/charmbracelet/lipgloss"

// Color palette
var (
	// Semantic colors
	colorIncome       = lipgloss.Color("10")  // Green
	colorExpense      = lipgloss.Color("9")   // Red
	colorDebt         = lipgloss.Color("11")  // Yellow
	colorInvestment   = lipgloss.Color("12")  // Blue
	colorAffordable   = lipgloss.Color("10")  // Green
	colorUnaffordable = lipgloss.Color("9")   // Red
	colorNeutral      = lipgloss.Color("7")   // White/Gray

	// UI colors
	colorBorder  = lipgloss.Color("240") // Dark gray
	colorFocused = lipgloss.Color("205") // Pink/magenta
	colorSubtle  = lipgloss.Color("241") // Subtle gray

	// Priority levels (gradient from low to high)
	colorPriorityLow  = lipgloss.Color("12") // Blue
	colorPriorityMed  = lipgloss.Color("11") // Yellow
	colorPriorityHigh = lipgloss.Color("9")  // Red
)

// Styles
var (
	// Table styles
	tableStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorBorder)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorFocused).
			Background(lipgloss.Color("235"))

	rowStyle = lipgloss.NewStyle().
			Padding(0, 1)

	focusedRowStyle = rowStyle.Copy().
			Foreground(colorFocused).
			Background(lipgloss.Color("238"))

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
			Foreground(lipgloss.Color("14")). // Cyan
			MarginTop(1)

	// Component styles
	statusBarStyle = lipgloss.NewStyle().
			Foreground(colorSubtle).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	headerBarStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")). // White
			Background(lipgloss.Color("235")).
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
