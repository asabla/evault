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
		m := TestNewModel(cfg, prov)
		if cfg.Mode == "remote" {
			m.TestSetRemoteQuery("API_KEY")
			if err := m.TestRunRemoteSearch(ctx); err != nil {
				return err
			}
			if cfg.EnableWrites {
				_, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
			}
		}
		// Print a small, safe summary for CI/E2E.
		println(m.View())
		return nil
	}

	program := tea.NewProgram(newModel(ctx, cfg, prov), tea.WithContext(ctx), tea.WithAltScreen())
	_, err := program.Run()
	return err
}
