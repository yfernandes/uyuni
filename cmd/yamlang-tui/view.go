package main

import (
	"fmt"
	"strings"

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

	// Content (always config screen)
	if m.configScreen != nil {
		subsection := m.configScreen.GetSubsection()

		switch subsection {
		case screens.SubsectionGeneral:
			// Don't show table if modal is open
			if !m.generalModalOpen && m.generalScreen != nil {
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
			// Don't show table if modal is open
			if !m.investmentModalOpen && m.investmentsScreen != nil {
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

	// Footer
	footer := m.renderFooter()

	// Combine header and content
	mainContent := lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		content,
	)

	// Build final view with main content at top and footer pinned at bottom
	view := m.buildLayoutWithPinnedFooter(mainContent, footer)

	// Show edit overlay if in edit mode
	if m.editMode {
		return m.renderEditOverlay()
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

	// Show expense add modal if open
	if m.expenseAddModalOpen {
		return m.renderExpenseAddModal(view)
	}

	// Show expense modal if open
	if m.expenseModalOpen {
		return m.renderExpenseModal(view)
	}

	// Show purchase add modal if open
	if m.purchaseAddModalOpen {
		return m.renderPurchaseAddModal(view)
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
	currency := m.config.General.BaseCurrency
	title := fmt.Sprintf("YAMLANG TUI | Total Balance: %s", formatting.FormatCurrency(totalBalance, currency))
	return headerBarStyle.Width(m.windowWidth).Render(title)
}

// renderFooter renders the bottom status bar
func (m Model) renderFooter() string {
	screenName := "Configuration"
	var hints string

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
			// For expenses and purchases, show additional hints for category creation
			if subsection == screens.SubsectionExpenses || subsection == screens.SubsectionPurchases {
				hints = "a: add item | c: add category | e: edit | d: delete | j/k: navigate | Esc: back"
			} else {
				hints = "a: add | e: edit | d: delete | j/k: navigate | Esc: back"
			}
		} else {
			hints = "1-0: select subsection | j/k: navigate | Enter: select | q: quit"
		}
	} else {
		hints = "1-0: select subsection | j/k: navigate | Enter: select | q: quit"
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
func (m Model) renderEditOverlay() string {
	// Create a centered box for the editor with Catppuccin theme
	catppuccinMauve := lipgloss.Color("#cba6f7")
	catppuccinBase := lipgloss.Color("#1e1e2e")

	dialog := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(catppuccinMauve).
		Background(catppuccinBase).
		Padding(1, 2).
		Width(40).
		Foreground(lipgloss.Color("#cdd6f4")).
		Render(m.editor.View())

	// Place the dialog in the center of the screen with dimmed backdrop
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, dialog)
}

// renderGeneralModal renders the general settings modal as an overlay
func (m Model) renderGeneralModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.generalModal.View())
}

// renderAccountModal renders the account modal as an overlay
func (m Model) renderAccountModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.accountModal.View())
}

// renderEventModal renders the event modal as an overlay
func (m Model) renderEventModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.eventModal.View())
}

// renderIncomeModal renders the income modal as an overlay
func (m Model) renderIncomeModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.incomeModal.View())
}

// renderExpenseModal renders the expense modal as an overlay
func (m Model) renderExpenseModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.expenseModal.View())
}

// renderExpenseAddModal renders the expense add modal as an overlay
func (m Model) renderExpenseAddModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.expenseAddModal.View())
}

// renderPurchaseAddModal renders the purchase add modal as an overlay
func (m Model) renderPurchaseAddModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.purchaseAddModal.View())
}

// renderConfigPurchaseModal renders the purchase config modal as an overlay
func (m Model) renderConfigPurchaseModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.configPurchaseModal.View())
}

// renderDebtModal renders the debt modal as an overlay
func (m Model) renderDebtModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.debtModal.View())
}

// renderInvestmentModal renders the investment modal as an overlay
func (m Model) renderInvestmentModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.investmentModal.View())
}

// renderPluginModal renders the plugin modal as an overlay
func (m Model) renderPluginModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.pluginModal.View())
}

// renderMetaModal renders the meta modal as an overlay
func (m Model) renderMetaModal(background string) string {
	return RenderWithDimmedBackdrop(m.windowWidth, m.windowHeight, m.metaModal.View())
}

// buildLayoutWithPinnedFooter creates a layout with main content at top and footer pinned at bottom
func (m Model) buildLayoutWithPinnedFooter(mainContent string, footer string) string {
	// Split mainContent into lines to count them
	lines := strings.Split(mainContent, "\n")
	contentHeight := len(lines)

	// Calculate the padding needed between content and footer
	footerHeight := 1
	availableHeight := m.windowHeight - contentHeight - footerHeight
	padding := ""
	if availableHeight > 0 {
		padding = strings.Repeat("\n", availableHeight)
	}

	// Combine: content + padding + footer
	return mainContent + padding + footer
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
