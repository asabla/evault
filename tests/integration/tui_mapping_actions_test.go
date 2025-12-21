package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/core/state"
	"evault/src/models"
)

func TestTUIMappingActionsPersistToDisk(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	statePath := filepath.Join(root, ".evault", "state.json")

	cfg := models.TUIConfig{Mode: "remote", RootDir: root, Provider: "mock", VaultScope: "example-vault", Threshold: 0.5, EnableWrites: true}
	m := app.TestNewModel(cfg, provider.NewMockProvider())

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(context.Background()); err != nil {
		t.Fatalf("search: %v", err)
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = updated.(app.TestModel)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(app.TestModel)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(app.TestModel)

	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("expected state file to exist after mapping: %v", err)
	}

	stored := state.NewStore().WithPath(statePath)
	if err := stored.LoadFromDisk(); err != nil {
		t.Fatalf("load state: %v", err)
	}
	if _, ok := stored.Mappings["API_KEY"]; !ok {
		t.Fatalf("expected mapping for API_KEY")
	}

	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	m = updated.(app.TestModel)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyRight})
	m = updated.(app.TestModel)
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(app.TestModel)

	stored = state.NewStore().WithPath(statePath)
	if err := stored.LoadFromDisk(); err != nil {
		t.Fatalf("reload state: %v", err)
	}
	if _, ok := stored.Mappings["API_KEY"]; ok {
		t.Fatalf("expected mapping removed")
	}
}
