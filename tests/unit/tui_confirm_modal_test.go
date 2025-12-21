package unit

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/cli/tui/app"
)

func TestConfirmModalDefaultIsHidden(t *testing.T) {
	m := app.NewConfirmModal()
	if m.Visible {
		t.Fatalf("expected modal to be hidden")
	}
	if got := m.Selected(); got != app.ConfirmChoiceNo {
		t.Fatalf("expected default selection no, got %s", got)
	}
	if view := m.View(); view != "" {
		t.Fatalf("expected empty view when hidden")
	}
}

func TestConfirmModalOpenResetsSelectionToNo(t *testing.T) {
	m := app.NewConfirmModal().Open("delete", "are you sure?")
	if !m.Visible {
		t.Fatalf("expected visible")
	}
	if got := m.Selected(); got != app.ConfirmChoiceNo {
		t.Fatalf("expected selection no, got %s", got)
	}
}

func TestConfirmModalToggleAndConfirmYes(t *testing.T) {
	m := app.NewConfirmModal().Open("delete", "are you sure?")

	m, res := m.Update(tea.KeyMsg{Type: tea.KeyRight})
	if res != nil {
		t.Fatalf("expected no result when toggling")
	}
	if got := m.Selected(); got != app.ConfirmChoiceYes {
		t.Fatalf("expected selection yes, got %s", got)
	}

	m, res = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if res == nil {
		t.Fatalf("expected result")
	}
	if !res.Confirmed {
		t.Fatalf("expected confirmed")
	}
	if m.Visible {
		t.Fatalf("expected modal to close")
	}
}

func TestConfirmModalCancelIsNotConfirmed(t *testing.T) {
	m := app.NewConfirmModal().Open("delete", "are you sure?")

	m, res := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if res == nil {
		t.Fatalf("expected result")
	}
	if res.Confirmed {
		t.Fatalf("expected not confirmed")
	}
	if m.Visible {
		t.Fatalf("expected modal to close")
	}
}

func TestConfirmModalWhenHiddenIgnoresMessages(t *testing.T) {
	m := app.NewConfirmModal()
	m, res := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if res != nil {
		t.Fatalf("expected nil result")
	}
	if m.Visible {
		t.Fatalf("expected hidden")
	}
}
