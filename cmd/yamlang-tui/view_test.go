package main

import (
	"strings"
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/pkg/yamlang"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/screens"
	"github.com/yfernandes/yamlang/cmd/yamlang-tui/components"
)

func TestModel_View_Initial(t *testing.T) {
	m := NewModel("test.yaml", &config.Config{}, &yamlang.ProjectionResult{})
	view := m.View()

	if view != "Initializing..." {
		t.Errorf("Expected 'Initializing...', got %q", view)
	}
}

func TestModel_View_Ready(t *testing.T) {
	cfg := &config.Config{
		General: config.General{User: "Tester"},
	}
	projection := &yamlang.ProjectionResult{
		Summary: yamlang.Summary{},
	}
	m := NewModel("test.yaml", cfg, projection)
	m.ready = true
	m.windowWidth = 80
	m.windowHeight = 24

	// Initialize screens (normally done in Update WindowSizeMsg)
	m.configScreen = screens.NewConfigScreen(80, 24)

	view := m.View()

	if !strings.Contains(view, "Configuration") {
		t.Error("Expected view to contain 'Configuration'")
	}
	if !strings.Contains(view, "YAMLANG TUI") {
		t.Error("Expected view to contain header 'YAMLANG TUI'")
	}
}

func TestModel_View_Modal(t *testing.T) {
	cfg := &config.Config{}
	m := NewModel("test.yaml", cfg, &yamlang.ProjectionResult{})
	m.ready = true
	m.generalModalOpen = true
	m.windowWidth = 80
	m.windowHeight = 24
	
	// Create modal
	m.generalModal = components.NewGeneralModal(&cfg.General, 80, 24)

	view := m.View()

	if !strings.Contains(view, "General Settings") {
		t.Error("Expected view to contain modal title 'General Settings'")
	}
}