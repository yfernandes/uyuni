package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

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
		m.configScreen.ClearSubsection()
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

		// Close modal and return to config menu
		m.investmentModalOpen = false
		m.configScreen.ClearSubsection()
		m.err = nil

		// Re-simulate
		m.loading = true
		return m, runSimulation(m.config)
	}

	// Delegate to modal
	var cmd tea.Cmd
	m.investmentModal, cmd = m.investmentModal.Update(msg)
	return m, cmd
}
