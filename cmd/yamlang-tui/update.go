package main

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

// Update handles all events and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Purchase modal handling (highest priority)
		if m.purchaseModalOpen {
			return m.updatePurchaseModal(msg)
		}

		// Edit mode handling
		if m.editMode {
			return m.updateEditMode(msg)
		}

		// Global keybindings (when not in edit mode or modal)
		// We must check IsAnyModalOpen to prevent global keys (like Tab) from
		// stealing focus/navigation from open modals.
		if !m.IsAnyModalOpen() {
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit

			case "tab":
				// Cycle through screens: Timeline → Purchases → Config → Help → Timeline
				switch m.currentScreen {
				case ScreenTimeline:
					m.currentScreen = ScreenPurchases
				case ScreenPurchases:
					m.currentScreen = ScreenConfig
				case ScreenConfig:
					m.currentScreen = ScreenHelp
				case ScreenHelp:
					m.currentScreen = ScreenTimeline
				}
				return m, nil

			case "e":
				// Enter edit mode for horizon (only on timeline screen for now)
				if m.currentScreen == ScreenTimeline && m.ready {
					m.editMode = true
					m.editField = FieldHorizon
					m.editor = components.NewEditor(
						"horizon",
						strconv.Itoa(m.config.General.HorizonMonths),
						components.ValidateHorizon,
					)
					return m, m.editor.Init()
				}

				// Open purchase modal on purchases screen
				if m.currentScreen == ScreenPurchases && m.ready && m.purchases != nil {
					selectedPurchase := m.purchases.GetSelectedPurchase()
					if selectedPurchase != nil {
						m.purchaseModalOpen = true
						m.purchaseModal = components.NewPurchaseModal(
							selectedPurchase,
							m.windowWidth,
							m.windowHeight,
						)
						return m, m.purchaseModal.Init()
					}
				}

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
			m.timeline = screens.NewTimelineScreen(m.projection, msg.Width, msg.Height)
			m.purchases = screens.NewPurchasesScreen(m.projection, msg.Width, msg.Height)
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
			if m.timeline != nil {
				m.timeline.SetSize(msg.Width, msg.Height)
			}
			if m.purchases != nil {
				m.purchases.SetSize(msg.Width, msg.Height)
			}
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

			// Update modal size if open
			if m.purchaseModalOpen {
				m.purchaseModal.SetSize(msg.Width, msg.Height)
			}
		}
		return m, nil

	case ProjectionLoadedMsg:
		// Re-simulation completed, update all screens
		m.projection = msg.Result
		m.loading = false
		m.err = nil

		// Update all screens with new data
		if m.timeline != nil {
			m.timeline.UpdateData(m.projection)
		}
		if m.purchases != nil {
			m.purchases.UpdateData(m.projection)
		}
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
	var cmd tea.Cmd

	switch m.currentScreen {
	case ScreenTimeline:
		if m.timeline != nil {
			var timelineModel tea.Model
			timelineModel, cmd = m.timeline.Update(msg)
			m.timeline = timelineModel.(*screens.TimelineScreen)
		}

	case ScreenPurchases:
		if m.purchases != nil {
			var purchasesModel tea.Model
			purchasesModel, cmd = m.purchases.Update(msg)
			m.purchases = purchasesModel.(*screens.PurchasesScreen)
		}

	case ScreenConfig:
		if m.configScreen != nil {
			// Check which subsection is active
			subsection := m.configScreen.GetSubsection()

			switch subsection {
			case screens.SubsectionGeneral:
				return m.updateGeneralScreen(msg)
			case screens.SubsectionAccounts:
				return m.updateAccountsScreen(msg)
			case screens.SubsectionEvents:
				return m.updateEventsScreen(msg)
			case screens.SubsectionIncome:
				return m.updateIncomeScreen(msg)
			case screens.SubsectionExpenses:
				return m.updateExpensesScreen(msg)
			case screens.SubsectionPurchases:
				return m.updateConfigPurchasesScreen(msg)
			case screens.SubsectionDebts:
				return m.updateDebtsScreen(msg)
			case screens.SubsectionInvestments:
				return m.updateInvestmentsScreen(msg)
			case screens.SubsectionPlugins:
				return m.updatePluginsScreen(msg)
			case screens.SubsectionMeta:
				return m.updateMetaScreen(msg)
			default:
				var configModel tea.Model
				configModel, cmd = m.configScreen.Update(msg)
				m.configScreen = configModel.(*screens.ConfigScreen)
			}
		}

	case ScreenHelp:
		// TODO: Implement help screen in Phase 4
	}

	return m, cmd
}

// updateEditMode handles events when in edit mode
func (m Model) updateEditMode(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Cancel edit mode
		m.editMode = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate and save
		if err := m.editor.Validate(); err != nil {
			m.editor.SetError(err)
			return m, nil
		}

		// Update config based on field
		value := m.editor.Value()
		switch m.editField {
		case FieldHorizon:
			horizon, err := strconv.Atoi(value)
			if err != nil {
				m.editor.SetError(fmt.Errorf("invalid number: %w", err))
				return m, nil
			}
			m.config.General.HorizonMonths = horizon

		case FieldStartMonth:
			m.config.General.StartMonth = value
		}

		// Exit edit mode
		m.editMode = false
		m.err = nil

		// Trigger re-simulation asynchronously
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to editor
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	return m, cmd
}

// updatePurchaseModal handles events when purchase modal is open
func (m Model) updatePurchaseModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		// Close modal without saving
		m.purchaseModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate and save
		if err := m.purchaseModal.Validate(); err != nil {
			m.purchaseModal.SetError(err)
			return m, nil
		}

		// Get the edited values
		label, cost, priority, err := m.purchaseModal.GetValues()
		if err != nil {
			m.purchaseModal.SetError(err)
			return m, nil
		}

		// Update the purchase in the config
		selectedPurchase := m.purchases.GetSelectedPurchase()
		if selectedPurchase != nil {
			// Find and update the purchase in the config tree
			purchaseID := selectedPurchase.ID
			if updatePurchaseInConfig(m.config.Purchases.Items, purchaseID, label, cost, priority) {
				// Save config to YAML
				if err := config.Save(m.config, m.configPath); err != nil {
					m.purchaseModal.SetError(fmt.Errorf("failed to save config: %w", err))
					return m, nil
				}

				// Close modal
				m.purchaseModalOpen = false
				m.err = nil

				// Trigger re-simulation with updated config
				m.loading = true
				return m, runSimulation(m.config)
			} else {
				m.purchaseModal.SetError(fmt.Errorf("purchase '%s' not found in config", purchaseID))
				return m, nil
			}
		}

		// If we couldn't find the purchase, just close
		m.purchaseModalOpen = false
		return m, nil
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.purchaseModal, cmd = m.purchaseModal.Update(msg)
	return m, cmd
}

func (m Model) updateGeneralScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.generalModalOpen {
		return m.updateGeneralModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "e":
		// Open edit modal
		m.generalModalOpen = true
		m.generalModal = components.NewGeneralModal(
			&m.config.General,
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.generalModal.Init()
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.generalScreen.Update(msg)
	m.generalScreen = screenModel.(*screens.GeneralScreen)
	return m, cmd
}

func (m Model) updateGeneralModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.generalModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.generalModal.Validate(); err != nil {
			m.generalModal.SetError(err)
			return m, nil
		}

		// Get values
		general, err := m.generalModal.GetValues()
		if err != nil {
			m.generalModal.SetError(err)
			return m, nil
		}

		// Update config
		m.config.General = general

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.generalModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.generalModalOpen = false
		m.err = nil

		// Update screen data
		m.generalScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.generalModal, cmd = m.generalModal.Update(msg)
	return m, cmd
}

func (m Model) updateAccountsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.accountModalOpen {
		return m.updateAccountModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.accountModalOpen = true
		m.accountModal = components.NewAccountModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.accountModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.accountsScreen.GetSelectedID()
		if selectedID != "" {
			if account, exists := m.config.Accounts[selectedID]; exists {
				m.accountModalOpen = true
				m.accountModal = components.NewAccountModal(
					components.ModalEdit,
					&account,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.accountModal.Init()
			}
		}

	case "d":
		// Delete with validation
		selectedID := m.accountsScreen.GetSelectedID()
		if selectedID != "" {
			// Check if can delete
			if can, reason := CanDeleteAccount(m.config, selectedID); !can {
				m.err = fmt.Errorf("cannot delete: %s", reason)
				return m, nil
			}

			// Delete from config
			delete(m.config.Accounts, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.accountsScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.accountsScreen.Update(msg)
	m.accountsScreen = screenModel.(*screens.AccountsScreen)
	return m, cmd
}

func (m Model) updateAccountModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.accountModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.accountModal.Validate(); err != nil {
			m.accountModal.SetError(err)
			return m, nil
		}

		// Get values
		accountID, account, err := m.accountModal.GetValues()
		if err != nil {
			m.accountModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.accountModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Accounts[accountID]; exists {
				m.accountModal.SetError(fmt.Errorf("account '%s' already exists", accountID))
				return m, nil
			}
		}

		// Update config
		if m.config.Accounts == nil {
			m.config.Accounts = make(map[string]config.Account)
		}
		m.config.Accounts[accountID] = account

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.accountModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.accountModalOpen = false
		m.err = nil

		// Update screen data
		m.accountsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.accountModal, cmd = m.accountModal.Update(msg)
	return m, cmd
}

func (m Model) updateEventsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.eventModalOpen {
		return m.updateEventModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.eventModalOpen = true
		m.eventModal = components.NewEventModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.eventModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.eventsScreen.GetSelectedID()
		if selectedID != "" {
			if event, exists := m.config.Events[selectedID]; exists {
				m.eventModalOpen = true
				m.eventModal = components.NewEventModal(
					components.ModalEdit,
					&event,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.eventModal.Init()
			}
		}

	case "d":
		// Delete with validation
		selectedID := m.eventsScreen.GetSelectedID()
		if selectedID != "" {
			// Check if can delete
			if can, reason := CanDeleteEvent(m.config, selectedID); !can {
				m.err = fmt.Errorf("cannot delete: %s", reason)
				return m, nil
			}

			// Delete from config
			delete(m.config.Events, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.eventsScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.eventsScreen.Update(msg)
	m.eventsScreen = screenModel.(*screens.EventsScreen)
	return m, cmd
}

func (m Model) updateEventModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.eventModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.eventModal.Validate(); err != nil {
			m.eventModal.SetError(err)
			return m, nil
		}

		// Get values
		eventID, event, err := m.eventModal.GetValues()
		if err != nil {
			m.eventModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.eventModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Events[eventID]; exists {
				m.eventModal.SetError(fmt.Errorf("event '%s' already exists", eventID))
				return m, nil
			}
		}

		// Update config
		if m.config.Events == nil {
			m.config.Events = make(map[string]config.Event)
		}
		m.config.Events[eventID] = event

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.eventModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.eventModalOpen = false
		m.err = nil

		// Update screen data
		m.eventsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.eventModal, cmd = m.eventModal.Update(msg)
	return m, cmd
}

func (m Model) updateIncomeScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.incomeModalOpen {
		return m.updateIncomeModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.incomeModalOpen = true
		m.incomeModal = components.NewIncomeModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.incomeModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.incomeScreen.GetSelectedID()
		if selectedID != "" {
			if income, exists := m.config.Income[selectedID]; exists {
				m.incomeModalOpen = true
				m.incomeModal = components.NewIncomeModal(
					components.ModalEdit,
					&income,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.incomeModal.Init()
			}
		}

	case "d":
		// Delete with validation
		selectedID := m.incomeScreen.GetSelectedID()
		if selectedID != "" {
			// Check if can delete
			if can, reason := CanDeleteIncome(m.config, selectedID); !can {
				m.err = fmt.Errorf("cannot delete: %s", reason)
				return m, nil
			}

			// Delete from config
			delete(m.config.Income, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.incomeScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.incomeScreen.Update(msg)
	m.incomeScreen = screenModel.(*screens.IncomeScreen)
	return m, cmd
}

func (m Model) updateIncomeModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.incomeModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.incomeModal.Validate(); err != nil {
			m.incomeModal.SetError(err)
			return m, nil
		}

		// Get values
		incomeID, income, err := m.incomeModal.GetValues()
		if err != nil {
			m.incomeModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.incomeModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Income[incomeID]; exists {
				m.incomeModal.SetError(fmt.Errorf("income '%s' already exists", incomeID))
				return m, nil
			}
		}

		// Update config
		if m.config.Income == nil {
			m.config.Income = make(map[string]config.Income)
		}
		m.config.Income[incomeID] = income

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.incomeModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.incomeModalOpen = false
		m.err = nil

		// Update screen data
		m.incomeScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.incomeModal, cmd = m.incomeModal.Update(msg)
	return m, cmd
}

func (m Model) updateExpensesScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.expenseModalOpen {
		return m.updateExpenseModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.expenseModalOpen = true
		m.expenseModal = components.NewExpenseModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.expenseModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.expensesScreen.GetSelectedID()
		if selectedID != "" {
			if expense := getExpenseFromConfig(m.config.Expenses, selectedID); expense != nil {
				m.expenseModalOpen = true
				m.expenseModal = components.NewExpenseModal(
					components.ModalEdit,
					expense,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.expenseModal.Init()
			}
		}

	case "d":
		// Delete
		selectedID := m.expensesScreen.GetSelectedID()
		if selectedID != "" {
			deleteExpenseFromConfig(m.config.Expenses, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.expensesScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.expensesScreen.Update(msg)
	m.expensesScreen = screenModel.(*screens.ExpensesScreen)
	return m, cmd
}

func (m Model) updateExpenseModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.expenseModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.expenseModal.Validate(); err != nil {
			m.expenseModal.SetError(err)
			return m, nil
		}

		// Get values
		expenseID, expense, err := m.expenseModal.GetValues()
		if err != nil {
			m.expenseModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID if creating?
		// Since we can create paths, "duplicate" means overwriting existing node.
		// For now, let's allow overwriting or check existence.
		if m.expenseModal.GetMode() == components.ModalCreate {
			if getExpenseFromConfig(m.config.Expenses, expenseID) != nil {
				m.expenseModal.SetError(fmt.Errorf("expense '%s' already exists", expenseID))
				return m, nil
			}
		} else {
			// If renaming (ID changed), delete old one first
			originalID := m.expenseModal.GetItemID()
			if originalID != expenseID {
				if getExpenseFromConfig(m.config.Expenses, expenseID) != nil {
					m.expenseModal.SetError(fmt.Errorf("expense '%s' already exists", expenseID))
					return m, nil
				}
				deleteExpenseFromConfig(m.config.Expenses, originalID)
			}
		}

		// Update config
		if m.config.Expenses == nil {
			m.config.Expenses = make(map[string]config.ExpenseNode)
		}
		setExpenseInConfig(m.config.Expenses, expenseID, expense)

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.expenseModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.expenseModalOpen = false
		m.err = nil

		// Update screen data
		m.expensesScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.expenseModal, cmd = m.expenseModal.Update(msg)
	return m, cmd
}

func (m Model) updateConfigPurchasesScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.configPurchaseModalOpen {
		return m.updateConfigPurchaseModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.configPurchaseModalOpen = true
		m.configPurchaseModal = components.NewPurchaseConfigModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.configPurchaseModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.configPurchasesScreen.GetSelectedID()
		if selectedID != "" {
			if purchase := getPurchaseFromConfig(m.config.Purchases.Items, selectedID); purchase != nil {
				m.configPurchaseModalOpen = true
				m.configPurchaseModal = components.NewPurchaseConfigModal(
					components.ModalEdit,
					purchase,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.configPurchaseModal.Init()
			}
		}

	case "d":
		// Delete
		selectedID := m.configPurchasesScreen.GetSelectedID()
		if selectedID != "" {
			deletePurchaseFromConfig(m.config.Purchases.Items, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.configPurchasesScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.configPurchasesScreen.Update(msg)
	m.configPurchasesScreen = screenModel.(*screens.ConfigPurchasesScreen)
	return m, cmd
}

func (m Model) updateConfigPurchaseModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.configPurchaseModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.configPurchaseModal.Validate(); err != nil {
			m.configPurchaseModal.SetError(err)
			return m, nil
		}

		// Get values
		purchaseID, purchase, err := m.configPurchaseModal.GetValues()
		if err != nil {
			m.configPurchaseModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID if creating
		if m.configPurchaseModal.GetMode() == components.ModalCreate {
			if getPurchaseFromConfig(m.config.Purchases.Items, purchaseID) != nil {
				m.configPurchaseModal.SetError(fmt.Errorf("purchase '%s' already exists", purchaseID))
				return m, nil
			}
		} else {
			// If renaming (ID changed), delete old one first
			originalID := m.configPurchaseModal.GetItemID()
			if originalID != purchaseID {
				if getPurchaseFromConfig(m.config.Purchases.Items, purchaseID) != nil {
					m.configPurchaseModal.SetError(fmt.Errorf("purchase '%s' already exists", purchaseID))
					return m, nil
				}
				deletePurchaseFromConfig(m.config.Purchases.Items, originalID)
			}
		}

		// Update config
		if m.config.Purchases.Items == nil {
			m.config.Purchases.Items = make(map[string]config.PurchaseNode)
		}
		setPurchaseInConfig(m.config.Purchases.Items, purchaseID, purchase)

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.configPurchaseModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.configPurchaseModalOpen = false
		m.err = nil

		// Update screen data
		m.configPurchasesScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.configPurchaseModal, cmd = m.configPurchaseModal.Update(msg)
	return m, cmd
}

// Helpers for Purchase Tree Traversal

func getPurchaseFromConfig(items map[string]config.PurchaseNode, id string) *config.PurchaseNode {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return nil
		}
	}
	if node, ok := current[parts[len(parts)-1]]; ok {
		return &node
	}
	return nil
}

func setPurchaseInConfig(items map[string]config.PurchaseNode, id string, purchase config.PurchaseNode) {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		node, exists := current[part]
		if !exists {
			node = config.PurchaseNode{Children: make(map[string]config.PurchaseNode)}
		}
		if node.Children == nil {
			node.Children = make(map[string]config.PurchaseNode)
		}
		current[part] = node
		current = node.Children
	}
	
	finalKey := parts[len(parts)-1]
	if existing, exists := current[finalKey]; exists {
		purchase.Children = existing.Children
	}
	current[finalKey] = purchase
}

func deletePurchaseFromConfig(items map[string]config.PurchaseNode, id string) {
	parts := strings.Split(id, ".")
	current := items
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return
		}
	}
	delete(current, parts[len(parts)-1])
}

// Helpers for Expense Tree Traversal

func getExpenseFromConfig(expenses map[string]config.ExpenseNode, id string) *config.ExpenseNode {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return nil
		}
	}
	if node, ok := current[parts[len(parts)-1]]; ok {
		return &node
	}
	return nil
}

func setExpenseInConfig(expenses map[string]config.ExpenseNode, id string, expense config.ExpenseNode) {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		part := parts[i]
		node, exists := current[part]
		if !exists {
			node = config.ExpenseNode{Children: make(map[string]config.ExpenseNode)}
		}
		if node.Children == nil {
			node.Children = make(map[string]config.ExpenseNode)
		}
		current[part] = node // Update the node in current map (crucial if it was a value copy)
		current = node.Children
	}
	
	// Set the final node
	finalKey := parts[len(parts)-1]
	// Preserve children if updating existing node
	if existing, exists := current[finalKey]; exists {
		expense.Children = existing.Children
	}
	current[finalKey] = expense
}

func deleteExpenseFromConfig(expenses map[string]config.ExpenseNode, id string) {
	parts := strings.Split(id, ".")
	current := expenses
	for i := 0; i < len(parts)-1; i++ {
		if node, ok := current[parts[i]]; ok {
			current = node.Children
		} else {
			return // Path not found
		}
	}
	delete(current, parts[len(parts)-1])
}

func (m Model) updateDebtsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.debtModalOpen {
		return m.updateDebtModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.debtModalOpen = true
		m.debtModal = components.NewDebtModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.debtModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.debtsScreen.GetSelectedID()
		if selectedID != "" {
			if debt, exists := m.config.Debts[selectedID]; exists {
				m.debtModalOpen = true
				m.debtModal = components.NewDebtModal(
					components.ModalEdit,
					&debt,
					selectedID,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.debtModal.Init()
			}
		}

	case "d":
		// Delete (no validation needed for debts per instructions)
		selectedID := m.debtsScreen.GetSelectedID()
		if selectedID != "" {
			// Delete from config
			delete(m.config.Debts, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.debtsScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.debtsScreen.Update(msg)
	m.debtsScreen = screenModel.(*screens.DebtsScreen)
	return m, cmd
}

func (m Model) updateDebtModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.debtModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.debtModal.Validate(); err != nil {
			m.debtModal.SetError(err)
			return m, nil
		}

		// Get values
		debtID, debt, err := m.debtModal.GetValues()
		if err != nil {
			m.debtModal.SetError(err)
			return m, nil
		}

		// For create mode, check if ID already exists
		if m.debtModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Debts[debtID]; exists {
				m.debtModal.SetError(fmt.Errorf("debt '%s' already exists", debtID))
				return m, nil
			}
		}

		// If editing, preserve the existing Repayment/Interest if we didn't edit them
		if m.debtModal.GetMode() == components.ModalEdit {
			if existing, exists := m.config.Debts[debtID]; exists {
				debt.Repayment = existing.Repayment
				debt.Interest = existing.Interest
			}
		}

		// Update config
		if m.config.Debts == nil {
			m.config.Debts = make(map[string]config.Debt)
		}
		m.config.Debts[debtID] = debt

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.debtModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.debtModalOpen = false
		m.err = nil

		// Update screen data
		m.debtsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.debtModal, cmd = m.debtModal.Update(msg)
	return m, cmd
}

func (m Model) updateInvestmentsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.investmentModalOpen {
		return m.updateInvestmentModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a", "e":
		// Open create/edit modal
		m.investmentModalOpen = true
		m.investmentModal = components.NewInvestmentsModal(
			m.config.ForcedInvestments,
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.investmentModal.Init()

	case "d":
		// Delete (remove config)
		if m.config.ForcedInvestments != nil {
			m.config.ForcedInvestments = nil

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.investmentsScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.investmentsScreen.Update(msg)
	m.investmentsScreen = screenModel.(*screens.InvestmentsScreen)
	return m, cmd
}

func (m Model) updateInvestmentModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.investmentModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.investmentModal.Validate(); err != nil {
			m.investmentModal.SetError(err)
			return m, nil
		}

		// Get values
		fi, err := m.investmentModal.GetValues()
		if err != nil {
			m.investmentModal.SetError(err)
			return m, nil
		}

		// Update config
		m.config.ForcedInvestments = fi

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.investmentModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.investmentModalOpen = false
		m.err = nil

		// Update screen data
		m.investmentsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.investmentModal, cmd = m.investmentModal.Update(msg)
	return m, cmd
}

func (m Model) updatePluginsScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.pluginModalOpen {
		return m.updatePluginModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.pluginModalOpen = true
		m.pluginModal = components.NewPluginModal(
			components.ModalCreate,
			nil,
			"",
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.pluginModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.pluginsScreen.GetSelectedID()
		if selectedID != "" {
			// Find plugin by ID
			for _, p := range m.config.Plugins {
				if p.ID == selectedID {
					m.pluginModalOpen = true
					m.pluginModal = components.NewPluginModal(
						components.ModalEdit,
						&p,
						selectedID,
						m.windowWidth,
						m.windowHeight,
					)
					return m, m.pluginModal.Init()
				}
			}
		}

	case "d":
		// Delete
		selectedID := m.pluginsScreen.GetSelectedID()
		if selectedID != "" {
			// Find index
			index := -1
			for i, p := range m.config.Plugins {
				if p.ID == selectedID {
					index = i
					break
				}
			}

			if index != -1 {
				// Remove from slice
				m.config.Plugins = append(m.config.Plugins[:index], m.config.Plugins[index+1:]...)

				// Save and re-simulate
				if err := config.Save(m.config, m.configPath); err != nil {
					m.err = fmt.Errorf("failed to save: %w", err)
					return m, nil
				}

				// Update screen data
				m.pluginsScreen.UpdateData(m.config)

				m.loading = true
				return m, runSimulation(m.config)
			}
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.pluginsScreen.Update(msg)
	m.pluginsScreen = screenModel.(*screens.PluginsScreen)
	return m, cmd
}

func (m Model) updatePluginModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.pluginModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.pluginModal.Validate(); err != nil {
			m.pluginModal.SetError(err)
			return m, nil
		}

		// Get values
		pluginID, plugin, err := m.pluginModal.GetValues()
		if err != nil {
			m.pluginModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID if creating
		if m.pluginModal.GetMode() == components.ModalCreate {
			for _, p := range m.config.Plugins {
				if p.ID == pluginID {
					m.pluginModal.SetError(fmt.Errorf("plugin '%s' already exists", pluginID))
					return m, nil
				}
			}
			// Add new plugin
			m.config.Plugins = append(m.config.Plugins, plugin)
		} else {
			// Update existing plugin
			// If ID changed, we need to handle that, but GetValues returns new ID and updated struct
			// We find the original item by the ID passed to modal (GetItemID)
			originalID := m.pluginModal.GetItemID()
			found := false
			for i, p := range m.config.Plugins {
				if p.ID == originalID {
					m.config.Plugins[i] = plugin
					found = true
					break
				}
			}
			if !found {
				// Should not happen, but safe fallback: append
				m.config.Plugins = append(m.config.Plugins, plugin)
			}
		}

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.pluginModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.pluginModalOpen = false
		m.err = nil

		// Update screen data
		m.pluginsScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.pluginModal, cmd = m.pluginModal.Update(msg)
	return m, cmd
}

func (m Model) updateMetaScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle modal if open
	if m.metaModalOpen {
		return m.updateMetaModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open create modal
		m.metaModalOpen = true
		m.metaModal = components.NewMetaModal(
			components.ModalCreate,
			"",
			nil,
			m.windowWidth,
			m.windowHeight,
		)
		return m, m.metaModal.Init()

	case "e":
		// Open edit modal
		selectedID := m.metaScreen.GetSelectedID()
		if selectedID != "" {
			if value, exists := m.config.Meta[selectedID]; exists {
				m.metaModalOpen = true
				m.metaModal = components.NewMetaModal(
					components.ModalEdit,
					selectedID,
					value,
					m.windowWidth,
					m.windowHeight,
				)
				return m, m.metaModal.Init()
			}
		}

	case "d":
		// Delete
		selectedID := m.metaScreen.GetSelectedID()
		if selectedID != "" {
			delete(m.config.Meta, selectedID)

			// Save and re-simulate
			if err := config.Save(m.config, m.configPath); err != nil {
				m.err = fmt.Errorf("failed to save: %w", err)
				return m, nil
			}

			// Update screen data
			m.metaScreen.UpdateData(m.config)

			m.loading = true
			return m, runSimulation(m.config)
		}
	}

	// Delegate to screen
	var cmd tea.Cmd
	var screenModel tea.Model
	screenModel, cmd = m.metaScreen.Update(msg)
	m.metaScreen = screenModel.(*screens.MetaScreen)
	return m, cmd
}

func (m Model) updateMetaModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.metaModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.metaModal.Validate(); err != nil {
			m.metaModal.SetError(err)
			return m, nil
		}

		// Get values
		key, value := m.metaModal.GetValues()

		// For create mode, check if ID already exists
		if m.metaModal.GetMode() == components.ModalCreate {
			if _, exists := m.config.Meta[key]; exists {
				m.metaModal.SetError(fmt.Errorf("key '%s' already exists", key))
				return m, nil
			}
		} else {
			// If renaming (key changed), delete old one first
			originalID := m.metaModal.GetItemID()
			if originalID != key {
				if _, exists := m.config.Meta[key]; exists {
					m.metaModal.SetError(fmt.Errorf("key '%s' already exists", key))
					return m, nil
				}
				delete(m.config.Meta, originalID)
			}
		}

		// Update config
		if m.config.Meta == nil {
			m.config.Meta = make(map[string]interface{})
		}
		m.config.Meta[key] = value

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.metaModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.metaModalOpen = false
		m.err = nil

		// Update screen data
		m.metaScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.metaModal, cmd = m.metaModal.Update(msg)
	return m, cmd
}

// updatePurchaseInConfig recursively searches for a purchase by ID and updates it
// The ID is a dot-separated path like "purchases.gadgets.laptop"
func updatePurchaseInConfig(items map[string]config.PurchaseNode, id string, label string, cost float64, priority int) bool {
	// Strip "purchases." prefix if present (since we're already in Purchases.Items)
	// Also strip "purchases.purchases." if it's duplicated
	id = strings.TrimPrefix(id, "purchases.purchases.")
	id = strings.TrimPrefix(id, "purchases.")

	// Split the ID into path components
	parts := strings.Split(id, ".")
	if len(parts) == 0 {
		return false
	}

	// Navigate to the target node
	currentItems := items
	for i := 0; i < len(parts)-1; i++ {
		node, exists := currentItems[parts[i]]
		if !exists {
			return false
		}
		if len(node.Children) == 0 {
			return false // Path leads to a leaf node, can't continue
		}
		currentItems = node.Children
	}

	// Update the final node
	finalKey := parts[len(parts)-1]
	if node, exists := currentItems[finalKey]; exists {
		node.Label = label
		node.Cost = cost
		if node.Priority == nil {
			node.Priority = &config.Priority{}
		}
		node.Priority.Level = priority
		node.Priority.Mode = "absolute" // Keep as absolute for simplicity
		currentItems[finalKey] = node
		return true
	}

	return false
}
