package tui

import (
	"context"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

// RunScanTUI launches the real TUI (local mode).
func RunScanTUI() error {
	cfg := models.TUIConfig{Mode: "local", RootDir: ".", VaultScope: "all", Threshold: 0.5}
	return app.Run(context.Background(), cfg, provider.NewMockProvider())
}
