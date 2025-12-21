package unit

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

func TestTUIWriteActionsDisabledDoNotPersistMappings(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	statePath := filepath.Join(root, ".evault", "state.json")

	cfg := models.TUIConfig{Mode: "remote", RootDir: root, Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: false}
	m := app.TestNewModel(cfg, provider.NewMockProvider())

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(context.Background()); err != nil {
		t.Fatalf("search: %v", err)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = updated.(app.TestModel)

	if _, err := os.Stat(statePath); err == nil {
		t.Fatalf("expected no state file")
	}

	if want := "write actions disabled"; !strings.Contains(m.TestRemoteStatus(), want) {
		t.Fatalf("expected status to mention %q, got %q", want, m.TestRemoteStatus())
	}
}
