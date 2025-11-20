package main

import (
	"fmt"
	"os"
)

// Version information (set via ldflags during build)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	fmt.Println("YAMLANG TUI - Terminal UI")
	fmt.Printf("Version: %s (commit: %s, built: %s)\n", Version, GitCommit, BuildTime)
	fmt.Println()

	// TODO: Implement Bubble Tea TUI
	// This will be a beautiful interactive terminal interface for:
	// - Navigating through monthly projections
	// - Viewing purchase priority lists
	// - Exploring "what if" scenarios
	// - Visualizing account balances over time

	fmt.Println("🚧 TUI not yet implemented...")
	fmt.Println()
	fmt.Println("The TUI will provide:")
	fmt.Println("  📊 Monthly projection timeline")
	fmt.Println("  🎯 Priority-sorted purchase list")
	fmt.Println("  💰 Account balance charts")
	fmt.Println("  🔮 What-if scenario explorer")
	fmt.Println()
	fmt.Println("For now, use yamlang-cli")

	os.Exit(0)
}
