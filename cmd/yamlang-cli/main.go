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
	fmt.Println("YAMLANG CLI - Yago's Auxiliary Money Language")
	fmt.Printf("Version: %s (commit: %s, built: %s)\n", Version, GitCommit, BuildTime)
	fmt.Println()

	// TODO: Implement CLI command structure
	// - yamlang-cli run <config.yaml>
	// - yamlang-cli validate <config.yaml>
	// - yamlang-cli version
	// - yamlang-cli help

	fmt.Println("🚧 Under construction...")
	fmt.Println()
	fmt.Println("Planned commands:")
	fmt.Println("  run <config>      Run financial projection")
	fmt.Println("  validate <config> Validate configuration file")
	fmt.Println("  version           Show version information")
	fmt.Println("  help              Show this help message")

	os.Exit(0)
}
