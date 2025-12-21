package unit

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

func TestTUIRemoteScopeSwitchingPreservesLastVaultSelection(t *testing.T) {
	m := app.TestNewModel(models.TUIConfig{Mode: "remote", RootDir: ".", VaultScope: "alpha", Threshold: 0.5}, provider.NewMockProvider())

	m.TestSetRemoteVaults([]models.VaultDescriptor{{Name: "alpha"}, {Name: "beta"}})
	m.TestSetRemoteVaultScope("alpha")
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = next.(app.TestModel)
	// Ensure our test starts from a consistent selection.
	if m.TestRemoteVaultScope() != "beta" {
		t.Fatalf("expected to move to beta, got %s", m.TestRemoteVaultScope())
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlP})
	m = next.(app.TestModel)
	if m.TestRemoteVaultScope() != "alpha" {
		t.Fatalf("expected to move back to alpha, got %s", m.TestRemoteVaultScope())
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = next.(app.TestModel)
	if m.TestRemoteVaultScope() != "beta" {
		t.Fatalf("expected to move to beta, got %s", m.TestRemoteVaultScope())
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = next.(app.TestModel)
	if m.TestRemoteVaultScope() != "all" {
		t.Fatalf("expected to move to all, got %s", m.TestRemoteVaultScope())
	}

	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = next.(app.TestModel)
	if m.TestRemoteVaultScope() != "beta" {
		t.Fatalf("expected to restore last vault beta, got %s", m.TestRemoteVaultScope())
	}
}
