package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
	"evault/src/models"
)

// Run launches the TUI application.
func Run(ctx context.Context, cfg models.TUIConfig, prov provider.SecretProvider) error {
	if cfg.Smoke {
		// CI-friendly no-op for now; Phase 2+ will add test hooks.
		return nil
	}

	program := tea.NewProgram(newModel(cfg, prov), tea.WithContext(ctx), tea.WithAltScreen())
	_, err := program.Run()
	return err
}
