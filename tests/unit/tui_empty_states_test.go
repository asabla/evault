package unit

import (
	"strings"
	"testing"

	"evault/src/cli/tui/app"
)

func TestRemoteEmptyStateHintMentionsSetupWhenNoVaults(t *testing.T) {
	hint := app.TestRemoteEmptyStateHint(app.RemoteModeState{Initialized: true})
	if !strings.Contains(hint, "no vaults") {
		t.Fatalf("expected hint to mention no vaults, got %q", hint)
	}
}

func TestLocalEmptyStateHintMentionsRootWhenNoFiles(t *testing.T) {
	hint := app.TestLocalEmptyStateHint(app.LocalModeState{Initialized: true})
	if !strings.Contains(hint, "no config files") {
		t.Fatalf("expected hint to mention no config files, got %q", hint)
	}
}
