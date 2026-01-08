package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/formatting"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
)

// View renders the TUI
func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Show loading overlay during re-simulation
	if m.loading {
		return m.renderLoading()
	}

	// Build the view
	var content string

	// Header
	header := m.renderHeader()

	// Content based on current screen
	switch m.currentScreen {
	case ScreenTimeline:
		if m.timeline != nil {
			content = m.timeline.View()
		} else {
			content = "Timeline not initialized"
		}

	case ScreenPurchases:
		if m.purchases != nil {
			content = m.purchases.View()
		} else {
			content = "Purchases not initialized"
		}

	case ScreenConfig:
		if m.configScreen != nil {
			subsection := m.configScreen.GetSubsection()

			switch subsection {
			case screens.SubsectionGeneral:
				if m.generalScreen != nil {
					content = m.generalScreen.View()
				}
			case screens.SubsectionAccounts:
				if m.accountsScreen != nil {
					content = m.accountsScreen.View()
				}
			case screens.SubsectionEvents:
				if m.eventsScreen != nil {
					content = m.eventsScreen.View()
				}
			case screens.SubsectionIncome:
				if m.incomeScreen != nil {
					content = m.incomeScreen.View()
				}
			case screens.SubsectionExpenses:
				if m.expensesScreen != nil {
					content = m.expensesScreen.View()
				}
			case screens.SubsectionPurchases:
				if m.configPurchasesScreen != nil {
					content = m.configPurchasesScreen.View()
				}
			case screens.SubsectionDebts:
				if m.debtsScreen != nil {
					content = m.debtsScreen.View()
				}
			case screens.SubsectionInvestments:
				if m.investmentsScreen != nil {
					content = m.investmentsScreen.View()
				}
			case screens.SubsectionPlugins:
				if m.pluginsScreen != nil {
					content = m.pluginsScreen.View()
				}
			case screens.SubsectionMeta:
				if m.metaScreen != nil {
					content = m.metaScreen.View()
				}
			default:
				content = m.configScreen.View()
			}
		} else {
			content = "Config screen not initialized"
		}

	case ScreenHelp:
		content = "Help screen - TODO: Phase 4"
	}

	// Footer
	footer := m.renderFooter()

	// Combine all sections
	view := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
		footer,
	)

	// Show edit overlay if in edit mode
	if m.editMode {
		return m.renderEditOverlay(view)
	}

	// Show purchase modal if open
	if m.purchaseModalOpen {
		return m.renderPurchaseModal(view)
	}

	// Show general modal if open
	if m.generalModalOpen {
		return m.renderGeneralModal(view)
	}

	// Show account modal if open
	if m.accountModalOpen {
		return m.renderAccountModal(view)
	}

	// Show event modal if open
	if m.eventModalOpen {
		return m.renderEventModal(view)
	}

	// Show income modal if open
	if m.incomeModalOpen {
		return m.renderIncomeModal(view)
	}

	// Show expense modal if open
	if m.expenseModalOpen {
		return m.renderExpenseModal(view)
	}

	// Show purchase config modal if open
	if m.configPurchaseModalOpen {
		return m.renderConfigPurchaseModal(view)
	}

	// Show debt modal if open
	if m.debtModalOpen {
		return m.renderDebtModal(view)
	}

	// Show investment modal if open
	if m.investmentModalOpen {
		return m.renderInvestmentModal(view)
	}

	// Show plugin modal if open
	if m.pluginModalOpen {
		return m.renderPluginModal(view)
	}

	// Show meta modal if open
	if m.metaModalOpen {
		return m.renderMetaModal(view)
	}

	return view
}

// renderHeader renders the top header bar
func (m Model) renderHeader() string {
	totalBalance := m.projection.GetTotalBalance()
	title := fmt.Sprintf("YAMLANG TUI | Total Balance: %s", formatting.FormatCurrency(totalBalance))
	return headerBarStyle.Width(m.windowWidth).Render(title)
}

// renderFooter renders the bottom status bar
func (m Model) renderFooter() string {
	var screenName string
	var hints string

	switch m.currentScreen {
	case ScreenTimeline:
		screenName = "Timeline"
		hints = "j/k: navigate | e: edit horizon | Tab: switch view | q: quit"
	case ScreenPurchases:
		screenName = "Purchases"
		hints = "j/k: navigate | h/l: collapse/expand | e: edit | g/G: top/bottom | Tab: switch view | q: quit"
	case ScreenConfig:
		screenName = "Configuration"
		
		if m.configScreen != nil {
			subsection := m.configScreen.GetSubsection()
			if subsection == screens.SubsectionGeneral {
				hints = "e: edit | Esc: back"
			} else if subsection == screens.SubsectionInvestments {
				if m.config.ForcedInvestments == nil {
					hints = "a: add config | Esc: back"
				} else {
					hints = "e: edit | d: delete | Esc: back"
				}
			} else if subsection == screens.SubsectionAccounts || subsection == screens.SubsectionEvents || subsection == screens.SubsectionIncome || subsection == screens.SubsectionExpenses || subsection == screens.SubsectionPurchases || subsection == screens.SubsectionDebts || subsection == screens.SubsectionPlugins || subsection == screens.SubsectionMeta {
				hints = "a: add | e: edit | d: delete | j/k: navigate | Esc: back"
			} else {
				hints = "1-0: select subsection | j/k: navigate | Enter: select | Tab: switch view | q: quit"
			}
		} else {
			hints = "1-0: select subsection | j/k: navigate | Enter: select | Tab: switch view | q: quit"
		}
	case ScreenHelp:
		screenName = "Help"
		hints = "Tab: back | q: quit"
	}

	months := len(m.projection.Months)
	status := fmt.Sprintf("%s | %d months | %s", screenName, months, hints)

	// Show error if present
	if m.err != nil {
		status = errorStyle.Render(fmt.Sprintf("Error: %v", m.err))
	}

	return statusBarStyle.Width(m.windowWidth).Render(status)
}

// renderEditOverlay renders the edit dialog as an overlay
func (m Model) renderEditOverlay(background string) string {
	// Create a centered box for the editor
	dialog := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(1, 2).
		Width(40).
		Render(m.editor.View())

	// Place the dialog in the center of the screen
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		dialog,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderPurchaseModal renders the purchase modal as an overlay
func (m Model) renderPurchaseModal(background string) string {
	// The modal already handles its own centering and styling
	modalView := m.purchaseModal.View()

	// Add a dimmed background
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderGeneralModal renders the general settings modal as an overlay
func (m Model) renderGeneralModal(background string) string {
	modalView := m.generalModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderAccountModal renders the account modal as an overlay
func (m Model) renderAccountModal(background string) string {
	modalView := m.accountModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderEventModal renders the event modal as an overlay
func (m Model) renderEventModal(background string) string {
	modalView := m.eventModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderIncomeModal renders the income modal as an overlay
func (m Model) renderIncomeModal(background string) string {
	modalView := m.incomeModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderExpenseModal renders the expense modal as an overlay
func (m Model) renderExpenseModal(background string) string {
	modalView := m.expenseModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderConfigPurchaseModal renders the purchase config modal as an overlay
func (m Model) renderConfigPurchaseModal(background string) string {
	modalView := m.configPurchaseModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderDebtModal renders the debt modal as an overlay
func (m Model) renderDebtModal(background string) string {
	modalView := m.debtModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderInvestmentModal renders the investment modal as an overlay
func (m Model) renderInvestmentModal(background string) string {
	modalView := m.investmentModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderPluginModal renders the plugin modal as an overlay
func (m Model) renderPluginModal(background string) string {
	modalView := m.pluginModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderMetaModal renders the meta modal as an overlay
func (m Model) renderMetaModal(background string) string {
	modalView := m.metaModal.View()
	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		modalView,
		lipgloss.WithWhitespaceChars("░"),
		lipgloss.WithWhitespaceForeground(lipgloss.Color("240")),
	)
}

// renderLoading renders a loading indicator during re-simulation
func (m Model) renderLoading() string {
	loading := loadingStyle.Render("⏳ Re-simulating...")
	hint := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Render("Please wait...")

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		loading,
		"",
		hint,
	)

	return lipgloss.Place(
		m.windowWidth,
		m.windowHeight,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
