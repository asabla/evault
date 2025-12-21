package tui

import (
	"context"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

// RunApplyTUI launches the real TUI.
//
// For now, apply actions are not exposed; this keeps parity by launching the
// explorer without enabling any write behavior.
func RunApplyTUI() error {
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "all", Threshold: 0.5}
	return app.Run(context.Background(), cfg, provider.NewMockProvider())
}
