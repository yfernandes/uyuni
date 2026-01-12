package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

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
