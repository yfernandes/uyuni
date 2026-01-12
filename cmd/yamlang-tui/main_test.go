package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/pkg/yamlang"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
)

func TestModel_Update_WindowSize(t *testing.T) {
	cfg := &config.Config{
		General: config.General{User: "Test"},
	}
	projection := &yamlang.ProjectionResult{}
	m := NewModel("test.yaml", cfg, projection)

	// First WindowSizeMsg should initialize screens and set ready=true
	msg := tea.WindowSizeMsg{Width: 100, Height: 50}
	newModel, cmd := m.Update(msg)
	
	m = newModel.(Model)
	if !m.ready {
		t.Error("Expected model to be ready after WindowSizeMsg")
	}
	if m.windowWidth != 100 || m.windowHeight != 50 {
		t.Errorf("Expected size 100x50, got %dx%d", m.windowWidth, m.windowHeight)
	}
	if m.configScreen == nil {
		t.Error("Expected configScreen to be initialized")
	}
	if cmd != nil {
		t.Error("Expected no cmd for initial WindowSizeMsg")
	}
}

func TestModel_Update_Navigation(t *testing.T) {
	cfg := &config.Config{
		General: config.General{User: "Test"},
	}
	projection := &yamlang.ProjectionResult{}
	m := NewModel("test.yaml", cfg, projection)

	// Initialize
	newModel, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	m = newModel.(Model)

	// Test entering General subsection (press '1')
	newModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	m = newModel.(Model)

	if m.configScreen.GetSubsection() != screens.SubsectionGeneral {
		t.Errorf("Expected subsection %s, got %s", screens.SubsectionGeneral, m.configScreen.GetSubsection())
	}
	if !m.generalModalOpen {
		t.Error("Expected general modal to be open after pressing '1'")
	}

	// Test Esc to close modal
	newModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = newModel.(Model)
	if m.generalModalOpen {
		t.Error("Expected general modal to be closed after Esc")
	}
	if m.configScreen.GetSubsection() != screens.SubsectionNone {
		t.Error("Expected subsection to be cleared after Esc")
	}
}

func TestModel_Update_Quit(t *testing.T) {
	m := NewModel("test.yaml", &config.Config{}, &yamlang.ProjectionResult{})
	m.ready = true

	msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")}
	_, cmd := m.Update(msg)

	if cmd == nil {
		t.Fatal("Expected a command")
	}
}

func TestModel_Update_DeleteAccount(t *testing.T) {
	cfg := &config.Config{
		Accounts: map[string]config.Account{
			"acc1": {Label: "Acc 1"},
			"acc2": {Label: "Acc 2"},
		},
	}
	m := NewModel("test.yaml", cfg, &yamlang.ProjectionResult{})
	
	// Initialize and enter accounts screen
	newModel, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	m = newModel.(Model)
	newModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("2")})
	m = newModel.(Model)
	
	if m.configScreen.GetSubsection() != screens.SubsectionAccounts {
		t.Fatalf("Expected subsection %s", screens.SubsectionAccounts)
	}
	
	// Select an account and press 'd' to delete
	// The table selection by default should be on one of the accounts
	newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	m = newModel.(Model)
	
	if len(m.config.Accounts) != 1 {
		t.Errorf("Expected 1 account left, got %d", len(m.config.Accounts))
	}
	if cmd == nil {
		t.Error("Expected a re-simulation command after deletion")
	}
}
