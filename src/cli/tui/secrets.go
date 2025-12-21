package tui

import (
	"context"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

// RunSecretsTUI launches the real TUI (remote mode).
func RunSecretsTUI() error {
	cfg := models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "all", Threshold: 0.5}
	return app.Run(context.Background(), cfg, provider.NewMockProvider())
}
