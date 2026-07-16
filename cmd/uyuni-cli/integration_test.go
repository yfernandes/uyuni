package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yfernandes/uyuni/internal/config"
)

// TestRun_NoTaxPlugin verifies that running without any tax plugin and no plugin-mode
// income works without error.
func TestRun_NoTaxPlugin(t *testing.T) {
	projection, err := runProjectionFile(context.Background(), "../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	defer projection.Close(context.Background())

	if len(projection.Result.Months) == 0 {
		t.Error("expected at least one month in projection")
	}
}

// TestRun_TaxPlugin_Integration spins up the tax-br-pj binary as a subprocess,
// runs the full config→domain→engine pipeline with a plugin-mode income, and asserts
// that tax line items appear in the projection output.
func TestRun_TaxPlugin_Integration(t *testing.T) {
	// Resolve repo root (two levels up from cmd/yamlang-cli)
	repoRoot, err := filepath.Abs("../../")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}

	// Build the tax-br-pj binary
	binPath := filepath.Join(repoRoot, "plugins", "tax-br-pj", "tax-br-pj-bin")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Dir = filepath.Join(repoRoot, "plugins", "tax-br-pj")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		t.Fatalf("build tax-br-pj: %v", err)
	}
	defer os.Remove(binPath)

	cfg, err := config.LoadFile(filepath.Join(repoRoot, "examples", "configs", "tax-plugin-test.yaml"))
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	for i := range cfg.Plugins {
		if cfg.Plugins[i].ID == "tax-br-pj" {
			cfg.Plugins[i].Command = binPath
		}
	}

	ctx := context.Background()
	projection, err := runProjectionConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	defer projection.Close(ctx)

	if len(projection.Result.Months) == 0 {
		t.Fatal("expected months in projection")
	}

	// Assert that at least one month has tax line items in its cashflows
	foundTax := false
	for _, m := range projection.Result.Months {
		for _, cf := range m.Cashflows {
			if cf.Kind == "tax" {
				foundTax = true
			}
		}
	}
	if !foundTax {
		t.Error("expected tax line items in projection output, found none")
	}
}
