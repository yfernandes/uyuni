package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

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
