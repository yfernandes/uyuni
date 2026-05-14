package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/yfernandes/uyuni/internal/config"
	"github.com/yfernandes/uyuni/internal/domain"
	"github.com/yfernandes/uyuni/internal/engine"
	"github.com/yfernandes/uyuni/internal/plugins"
)

// TestRun_NoTaxPlugin verifies that running without any tax plugin and no plugin-mode
// income works without error.
func TestRun_NoTaxPlugin(t *testing.T) {
	cfg, err := config.LoadFile("../../examples/configs/minimal.yaml")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	model, err := domain.NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	eng := engine.NewEngine(engine.Dependencies{
		FXProvider:   plugins.NewFXProvider(cfg.General.FX, nil),
		TaxProviders: map[string]engine.TaxProvider{},
	})
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(result.Months) == 0 {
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
	model, err := domain.NewCompiler().Compile(cfg)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	ctx := context.Background()

	registry := plugins.NewRegistry()
	for _, pc := range cfg.Plugins {
		cmd := pc.Command
		// Resolve plugin command relative to repo root so tests work from any cwd
		if !filepath.IsAbs(cmd) {
			cmd = filepath.Join(repoRoot, cmd)
		}
		client := plugins.NewClient(plugins.PluginConfig{
			ID:           pc.ID,
			Command:      cmd,
			Args:         pc.Args,
			Capabilities: pc.Capabilities,
		})
		if err := registry.Register(client); err != nil {
			t.Fatalf("register plugin %s: %v", pc.ID, err)
		}
	}
	if err := registry.StartAll(ctx); err != nil {
		t.Fatalf("start plugins: %v", err)
	}
	defer registry.StopAll(ctx)

	taxProviders := make(map[string]engine.TaxProvider)
	for _, client := range registry.GetByCapability("tax_calculation") {
		taxProviders[client.ID()] = plugins.NewTaxPluginProvider(client)
	}

	if len(taxProviders) == 0 {
		t.Fatal("expected at least one tax provider to be loaded")
	}

	eng := engine.NewEngine(engine.Dependencies{
		FXProvider:   plugins.NewFXProvider(cfg.General.FX, nil),
		TaxProviders: taxProviders,
	})
	result, err := eng.Run(ctx, model)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(result.Months) == 0 {
		t.Fatal("expected months in projection")
	}

	// Assert that at least one month has tax line items in its cashflows
	foundTax := false
	for _, m := range result.Months {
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
