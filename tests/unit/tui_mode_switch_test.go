package unit

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

func TestTUIModeSwitchPersistsState(t *testing.T) {
	m := app.TestNewModel(models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "all", Threshold: 0.5}, provider.NewMockProvider())

	m.TestSetRemoteQuery("hello")
	m.TestSetLocalQuery("world")

	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(app.TestModel)
	if m.TestActiveMode() != string(app.ModeLocal) {
		t.Fatalf("expected local mode, got %s", m.TestActiveMode())
	}
	if m.TestLocalQuery() != "world" {
		t.Fatalf("expected local query preserved")
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = next.(app.TestModel)
	if m.TestActiveMode() != string(app.ModeRemote) {
		t.Fatalf("expected remote mode, got %s", m.TestActiveMode())
	}
	if m.TestRemoteQuery() != "hello" {
		t.Fatalf("expected remote query preserved")
	}
}
