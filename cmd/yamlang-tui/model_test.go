package main

import (
	"testing"

	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/pkg/yamlang"
)

func TestNewModel(t *testing.T) {
	cfg := &config.Config{}
	projection := &yamlang.ProjectionResult{}
	configPath := "test.yaml"

	m := NewModel(configPath, cfg, projection)

	if m.configPath != configPath {
		t.Errorf("Expected configPath %s, got %s", configPath, m.configPath)
	}
	if m.config != cfg {
		t.Error("Expected config to be set")
	}
	if m.projection != projection {
		t.Error("Expected projection to be set")
	}
	if m.currentScreen != ScreenConfig {
		t.Errorf("Expected initial screen %s, got %s", ScreenConfig, m.currentScreen)
	}
	if m.ready {
		t.Error("Model should not be ready initially")
	}
}

func TestIsAnyModalOpen(t *testing.T) {
	m := Model{}

	if m.IsAnyModalOpen() {
		t.Error("Expected no modal to be open initially")
	}

	m.generalModalOpen = true
	if !m.IsAnyModalOpen() {
		t.Error("Expected modal to be open when generalModalOpen is true")
	}

	m.generalModalOpen = false
	m.accountModalOpen = true
	if !m.IsAnyModalOpen() {
		t.Error("Expected modal to be open when accountModalOpen is true")
	}

	m.accountModalOpen = false
	m.expenseAddModalOpen = true
	if !m.IsAnyModalOpen() {
		t.Error("Expected modal to be open when expenseAddModalOpen is true")
	}
}
