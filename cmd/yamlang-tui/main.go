package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/yamlang/internal/config"
	"github.com/yfernandes/yamlang/internal/domain"
	"github.com/yfernandes/yamlang/internal/engine"
)

// Version information (set via ldflags during build)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	// Parse flags
	debug := flag.String("debug", "", "path to log file (enables debug logging)")
	flag.Parse()

	// Check arguments
	args := flag.Args()
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "YAMLANG TUI - Terminal User Interface")
		fmt.Fprintf(os.Stderr, "Version: %s (commit: %s, built: %s)\n\n", Version, GitCommit, BuildTime)
		fmt.Fprintln(os.Stderr, "Usage: yamlang-tui [flags] <config.yaml>")
		fmt.Fprintln(os.Stderr, "\nFlags:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "\nExample:")
		fmt.Fprintln(os.Stderr, "  yamlang-tui examples/configs/minimal.yaml")
		fmt.Fprintln(os.Stderr, "  yamlang-tui -debug=debug.log examples/configs/minimal.yaml")
		os.Exit(1)
	}

	configPath := args[0]

	// Setup logging if enabled
	if *debug != "" {
		f, err := tea.LogToFile(*debug, "debug")
		if err != nil {
			fmt.Fprintf(os.Stderr, "fatal: could not open log file: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
	}

	// Load config
	cfg, err := config.LoadFile(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Compile domain model
	compiler := domain.NewCompiler()
	model, err := compiler.Compile(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling model: %v\n", err)
		os.Exit(1)
	}

	// Run simulation
	eng := engine.NewEngine(engine.Dependencies{})
	result, err := eng.Run(context.Background(), model)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running simulation: %v\n", err)
		os.Exit(1)
	}

	// Transform result
	projection := transformResult(result)

	// Create and run the TUI
	tuiModel := NewModel(configPath, cfg, projection)
	p := tea.NewProgram(tuiModel, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}
