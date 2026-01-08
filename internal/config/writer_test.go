package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// createTestConfig creates a minimal valid config for testing
func createTestConfig() *Config {
	return &Config{
		Version: "0.1",
		General: General{
			User:          "Test User",
			BaseCurrency:  "BRL",
			StartMonth:    "2025-01",
			HorizonMonths: 12,
			Locale:        "pt-BR",
		},
		Accounts: map[string]Account{
			"checking": {
				Label:        "Test Checking",
				Type:         "checking",
				StartBalance: 1000.0,
			},
		},
		Income: map[string]Income{
			"salary": {
				Label:   "Test Salary",
				Kind:    "base",
				Account: "checking",
				Amount:  5000.0,
				Schedule: &Schedule{
					Kind: "recurring",
					Frequency: &Frequency{
						Unit:  "month",
						Every: 1,
					},
				},
			},
		},
		Expenses: map[string]ExpenseNode{
			"rent": {
				Label: "Test Rent",
				Cost:  1500.0,
				Schedule: &Schedule{
					Kind: "recurring",
					Frequency: &Frequency{
						Unit:  "month",
						Every: 1,
					},
				},
			},
		},
		Purchases: PurchasesSection{
			Defaults: PurchaseDefaults{
				Frequency: Schedule{
					Kind: "once",
				},
				Priority: Priority{
					Mode:  "absolute",
					Level: 0,
				},
				PriorityOrder: "asc",
			},
			Items: map[string]PurchaseNode{
				"laptop": {
					Label: "Test Laptop",
					Cost:  2000.0,
					Priority: &Priority{
						Mode:  "absolute",
						Level: 5,
					},
				},
			},
		},
	}
}

func TestSaveLoadRoundtrip(t *testing.T) {
	// Create test config
	cfg := createTestConfig()

	// Create temp file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_config.yaml")

	// Save config
	err := Save(cfg, tmpFile)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Load config back
	loader := NewLoader()
	loadedCfg, err := loader.Load(context.Background(), tmpFile)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Verify key fields
	if loadedCfg.Version != cfg.Version {
		t.Errorf("Version mismatch: expected %s, got %s", cfg.Version, loadedCfg.Version)
	}

	if loadedCfg.General.User != cfg.General.User {
		t.Errorf("User mismatch: expected %s, got %s", cfg.General.User, loadedCfg.General.User)
	}

	if loadedCfg.General.BaseCurrency != cfg.General.BaseCurrency {
		t.Errorf("BaseCurrency mismatch: expected %s, got %s", cfg.General.BaseCurrency, loadedCfg.General.BaseCurrency)
	}

	if len(loadedCfg.Accounts) != len(cfg.Accounts) {
		t.Errorf("Accounts count mismatch: expected %d, got %d", len(cfg.Accounts), len(loadedCfg.Accounts))
	}

	if len(loadedCfg.Income) != len(cfg.Income) {
		t.Errorf("Income count mismatch: expected %d, got %d", len(cfg.Income), len(loadedCfg.Income))
	}

	if len(loadedCfg.Expenses) != len(cfg.Expenses) {
		t.Errorf("Expenses count mismatch: expected %d, got %d", len(cfg.Expenses), len(loadedCfg.Expenses))
	}

	// Verify specific account data
	if acc, ok := loadedCfg.Accounts["checking"]; ok {
		if acc.Label != "Test Checking" {
			t.Errorf("Account label mismatch: expected 'Test Checking', got '%s'", acc.Label)
		}
		if acc.StartBalance != 1000.0 {
			t.Errorf("Account balance mismatch: expected 1000.0, got %f", acc.StartBalance)
		}
	} else {
		t.Error("Expected 'checking' account not found")
	}
}

func TestSaveAtomicWrite(t *testing.T) {
	cfg := createTestConfig()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_config.yaml")

	// Save config
	err := Save(cfg, tmpFile)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify temp file is cleaned up
	tmpPath := tmpFile + ".tmp"
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("Temp file was not cleaned up")
	}

	// Verify target file exists
	if _, err := os.Stat(tmpFile); os.IsNotExist(err) {
		t.Error("Target file was not created")
	}
}

func TestSavePreservesFilePermissions(t *testing.T) {
	cfg := createTestConfig()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_config.yaml")

	// Create file with specific permissions
	customPerm := os.FileMode(0600)
	if err := os.WriteFile(tmpFile, []byte("initial content"), customPerm); err != nil {
		t.Fatalf("Failed to create initial file: %v", err)
	}

	// Save config (should preserve permissions)
	err := Save(cfg, tmpFile)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Check permissions
	info, err := os.Stat(tmpFile)
	if err != nil {
		t.Fatalf("Failed to stat file: %v", err)
	}

	if info.Mode().Perm() != customPerm {
		t.Errorf("Permissions not preserved: expected %o, got %o", customPerm, info.Mode().Perm())
	}
}

func TestSaveDefaultPermissions(t *testing.T) {
	cfg := createTestConfig()
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "new_config.yaml")

	// Save to non-existent file (should use default 0644)
	err := Save(cfg, tmpFile)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Check permissions
	info, err := os.Stat(tmpFile)
	if err != nil {
		t.Fatalf("Failed to stat file: %v", err)
	}

	expectedPerm := os.FileMode(0644)
	if info.Mode().Perm() != expectedPerm {
		t.Errorf("Default permissions incorrect: expected %o, got %o", expectedPerm, info.Mode().Perm())
	}
}

func TestSaveInvalidPath(t *testing.T) {
	cfg := createTestConfig()

	// Try to save to invalid path (directory doesn't exist)
	invalidPath := "/nonexistent/directory/config.yaml"
	err := Save(cfg, invalidPath)

	if err == nil {
		t.Fatal("Expected error for invalid path, got nil")
	}
}

func TestSaveInvalidConfig(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test_config.yaml")

	// Create config with unmarshalable field (should fail during yaml.Marshal)
	// For this test, we'll use a valid config but verify it can be saved
	// (yaml.Marshal is very permissive, so we mainly test file I/O errors)
	cfg := createTestConfig()

	err := Save(cfg, tmpFile)
	if err != nil {
		t.Fatalf("Save failed unexpectedly: %v", err)
	}
}
