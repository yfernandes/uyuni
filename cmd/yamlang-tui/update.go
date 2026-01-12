package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
)

// Update handles all events and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Edit mode handling
		if m.editMode {
			return m.updateEditMode(msg)
		}

		// Global keybindings (when not in edit mode or modal)
		// We must check IsAnyModalOpen to prevent global keys from stealing focus
		if !m.IsAnyModalOpen() {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit

			case "?":
				// TODO: Switch to help screen when implemented
				return m, nil
			}
		}

		// Delegate to current screen
		if m.ready {
			return m.updateCurrentScreen(msg)
		}

	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height

		// Initialize screens on first window size message
		if !m.ready {
			m.configScreen = screens.NewConfigScreen(msg.Width, msg.Height)

			// Add subsection screens
			m.generalScreen = screens.NewGeneralScreen(m.config, msg.Width, msg.Height)
			m.accountsScreen = screens.NewAccountsScreen(m.config, msg.Width, msg.Height)
			m.eventsScreen = screens.NewEventsScreen(m.config, msg.Width, msg.Height)
			m.incomeScreen = screens.NewIncomeScreen(m.config, msg.Width, msg.Height)
			m.expensesScreen = screens.NewExpensesScreen(m.config, msg.Width, msg.Height)
			m.configPurchasesScreen = screens.NewConfigPurchasesScreen(m.config, msg.Width, msg.Height)
			m.debtsScreen = screens.NewDebtsScreen(m.config, msg.Width, msg.Height)
			m.investmentsScreen = screens.NewInvestmentsScreen(m.config, msg.Width, msg.Height)
			m.pluginsScreen = screens.NewPluginsScreen(m.config, msg.Width, msg.Height)
			m.metaScreen = screens.NewMetaScreen(m.config, msg.Width, msg.Height)

			m.ready = true
		} else {
			// Update screen sizes
			if m.configScreen != nil {
				m.configScreen.SetSize(msg.Width, msg.Height)
			}
			// Update subsection screens
			if m.generalScreen != nil {
				m.generalScreen.SetSize(msg.Width, msg.Height)
			}
			if m.accountsScreen != nil {
				m.accountsScreen.SetSize(msg.Width, msg.Height)
			}
			if m.eventsScreen != nil {
				m.eventsScreen.SetSize(msg.Width, msg.Height)
			}
			if m.incomeScreen != nil {
				m.incomeScreen.SetSize(msg.Width, msg.Height)
			}
			if m.expensesScreen != nil {
				m.expensesScreen.SetSize(msg.Width, msg.Height)
			}
			if m.configPurchasesScreen != nil {
				m.configPurchasesScreen.SetSize(msg.Width, msg.Height)
			}
			if m.debtsScreen != nil {
				m.debtsScreen.SetSize(msg.Width, msg.Height)
			}
			if m.investmentsScreen != nil {
				m.investmentsScreen.SetSize(msg.Width, msg.Height)
			}
			if m.pluginsScreen != nil {
				m.pluginsScreen.SetSize(msg.Width, msg.Height)
			}
			if m.metaScreen != nil {
				m.metaScreen.SetSize(msg.Width, msg.Height)
			}
		}
		return m, nil

	case ProjectionLoadedMsg:
		// Re-simulation completed
		m.projection = msg.Result
		m.loading = false
		m.err = nil
		return m, nil

	case ErrorMsg:
		// Error occurred during re-simulation
		m.err = msg.Err
		m.loading = false
		return m, nil
	}

	return m, nil
}

// updateCurrentScreen delegates events to the active screen
func (m Model) updateCurrentScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Always on config screen
	if m.configScreen != nil {
		// Check which subsection is active
		subsection := m.configScreen.GetSubsection()

		// Special subsections that open modals directly (no table screen)
		switch subsection {
		case screens.SubsectionGeneral:
			// Modal should already be open from the default case
			return m.updateGeneralModal(msg)

		case screens.SubsectionEvents:
			return m.updateEventsScreen(msg)

		case screens.SubsectionInvestments:
			// Modal should already be open from the default case
			return m.updateInvestmentsScreen(msg)

		case screens.SubsectionPlugins:
			return m.updatePluginsScreen(msg)

		case screens.SubsectionMeta:
			return m.updateMetaScreen(msg)

		// Regular subsections with tables/lists
		case screens.SubsectionAccounts:
			return m.updateAccountsScreen(msg)
		case screens.SubsectionIncome:
			return m.updateIncomeScreen(msg)
		case screens.SubsectionExpenses:
			return m.updateExpensesScreen(msg)
		case screens.SubsectionPurchases:
			return m.updateConfigPurchasesScreen(msg)
		case screens.SubsectionDebts:
			return m.updateDebtsScreen(msg)

		default:
			var cmd tea.Cmd
			var configModel tea.Model
			configModel, cmd = m.configScreen.Update(msg)
			m.configScreen = configModel.(*screens.ConfigScreen)

			// After updating config screen, check if we entered a direct-modal subsection
			newSubsection := m.configScreen.GetSubsection()
			if newSubsection == screens.SubsectionGeneral && !m.generalModalOpen {
				m.generalModalOpen = true
				m.generalModal = components.NewGeneralModal(
					&m.config.General,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.generalModal.Init()
			}
			if newSubsection == screens.SubsectionInvestments && !m.investmentModalOpen {
				m.investmentModalOpen = true
				m.investmentModal = components.NewInvestmentsModal(
					m.config.ForcedInvestments,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.investmentModal.Init()
			}

			return m, cmd
		}
	}

	return m, nil
}
