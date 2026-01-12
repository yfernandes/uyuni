package main

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/internal/config"
)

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
