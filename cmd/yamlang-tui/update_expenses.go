package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

func (m Model) updateExpensesScreen(msg tea.KeyMsg) (Model, tea.Cmd) {
	// Handle add modal if open
	if m.expenseAddModalOpen {
		return m.updateExpenseAddModal(msg)
	}

	// Handle edit modal if open
	if m.expenseModalOpen {
		return m.updateExpenseModal(msg)
	}

	// Handle screen keys
	switch msg.String() {
	case "esc":
		m.configScreen.ClearSubsection()
		return m, nil

	case "a":
		// Open smart add modal for ITEM (typeIdx=1)
		selectedID := m.expensesScreen.GetSelectedID()
		var selectedNode *config.ExpenseNode
		if selectedID != "" {
			selectedNode = getExpenseFromConfig(m.config.Expenses, selectedID)
		}

		m.expenseAddModalOpen = true
		m.expenseAddModal = components.NewExpenseAddModal(
			selectedID,
			selectedNode,
			m.windowWidth,
			m.windowHeight,
			1, // Item mode
		)
		return m, m.expenseAddModal.Init()

	case "shift+a", "c":
		// Open smart add modal for CATEGORY (typeIdx=0)
		selectedID := m.expensesScreen.GetSelectedID()
		var selectedNode *config.ExpenseNode
		if selectedID != "" {
			selectedNode = getExpenseFromConfig(m.config.Expenses, selectedID)
		}

		m.expenseAddModalOpen = true
		m.expenseAddModal = components.NewExpenseAddModal(
			selectedID,
			selectedNode,
			m.windowWidth,
			m.windowHeight,
			0, // Category mode
		)
		return m, m.expenseAddModal.Init()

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

func (m Model) updateExpenseAddModal(msg tea.KeyMsg) (Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.expenseAddModalOpen = false
		m.err = nil
		return m, nil

	case "enter":
		// Validate
		if err := m.expenseAddModal.Validate(); err != nil {
			m.expenseAddModal.SetError(err)
			return m, nil
		}

		// Get values
		fullID, expense, err := m.expenseAddModal.GetValues()
		if err != nil {
			m.expenseAddModal.SetError(err)
			return m, nil
		}

		// Check for duplicate ID
		if getExpenseFromConfig(m.config.Expenses, fullID) != nil {
			m.expenseAddModal.SetError(fmt.Errorf("expense '%s' already exists", fullID))
			return m, nil
		}

		// Update config tree
		if m.config.Expenses == nil {
			m.config.Expenses = make(map[string]config.ExpenseNode)
		}
		setExpenseInConfig(m.config.Expenses, fullID, expense)

		// Save to YAML
		if err := config.Save(m.config, m.configPath); err != nil {
			m.expenseAddModal.SetError(fmt.Errorf("failed to save: %w", err))
			return m, nil
		}

		// Close modal
		m.expenseAddModalOpen = false
		m.err = nil

		// Update screen data
		m.expensesScreen.UpdateData(m.config)

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.expenseAddModal, cmd = m.expenseAddModal.Update(msg)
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
