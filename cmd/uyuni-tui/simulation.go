package main

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/yfernandes/uyuni/internal/config"
	"github.com/yfernandes/uyuni/pkg/uyuni"
)

// runSimulation runs the full simulation pipeline asynchronously.
// Returns a tea.Cmd that sends ProjectionLoadedMsg or ErrorMsg.
func runSimulation(cfg *config.Config) tea.Cmd {
	eng := uyuni.NewEngine(uyuni.EngineOptions{})
	return func() tea.Msg {
		result, err := eng.RunFromConfig(context.Background(), cfg)
		if err != nil {
			return ErrorMsg{Err: fmt.Errorf("simulation failed: %w", err)}
		}
		return ProjectionLoadedMsg{Result: result}
	}
}
