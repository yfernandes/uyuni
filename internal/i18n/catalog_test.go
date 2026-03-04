package i18n

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogLoad(t *testing.T) {
	// Setup temporary catalog directory
	tmpDir := t.TempDir()
	content := `
balance.summary: "Balance Summary"
total.income: "Total Income"
`
	if err := os.WriteFile(filepath.Join(tmpDir, "en-US.yaml"), []byte(content), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	loader := NewCatalogLoader(tmpDir)
	catalog, err := loader.Load("en-US")
	if err != nil {
		t.Fatalf("failed to load catalog: %v", err)
	}

	if catalog[MsgBalanceSummary] != "Balance Summary" {
		t.Errorf("expected 'Balance Summary', got '%s'", catalog[MsgBalanceSummary])
	}
	if catalog[MsgTotalIncome] != "Total Income" {
		t.Errorf("expected 'Total Income', got '%s'", catalog[MsgTotalIncome])
	}
}

func TestCatalogLoadAll(t *testing.T) {
	// Setup temporary catalog directory
	tmpDir := t.TempDir()
	enContent := `balance.summary: "Balance Summary"`
	ptContent := `balance.summary: "Resumo de Saldo"`

	if err := os.WriteFile(filepath.Join(tmpDir, "en-US.yaml"), []byte(enContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "pt-BR.yaml"), []byte(ptContent), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	loader := NewCatalogLoader(tmpDir)
	catalogs, err := loader.LoadAll()
	if err != nil {
		t.Fatalf("failed to load all catalogs: %v", err)
	}

	if len(catalogs) != 2 {
		t.Errorf("expected 2 catalogs, got %d", len(catalogs))
	}

	if catalogs["en-US"][MsgBalanceSummary] != "Balance Summary" {
		t.Errorf("expected 'Balance Summary', got '%s'", catalogs["en-US"][MsgBalanceSummary])
	}
	if catalogs["pt-BR"][MsgBalanceSummary] != "Resumo de Saldo" {
		t.Errorf("expected 'Resumo de Saldo', got '%s'", catalogs["pt-BR"][MsgBalanceSummary])
	}
}

func TestCatalogMissingFile(t *testing.T) {
	loader := NewCatalogLoader("/non-existent-path")
	_, err := loader.Load("en-US")
	if err == nil {
		t.Error("expected error for missing file, got nil")
	}
}
