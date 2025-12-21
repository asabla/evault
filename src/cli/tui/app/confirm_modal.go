package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type ConfirmChoice string

const (
	ConfirmChoiceYes ConfirmChoice = "yes"
	ConfirmChoiceNo  ConfirmChoice = "no"
)

type ConfirmModal struct {
	Visible bool
	Title   string
	Prompt  string

	selected ConfirmChoice
}

func NewConfirmModal() ConfirmModal {
	return ConfirmModal{selected: ConfirmChoiceNo}
}

func (m ConfirmModal) Open(title, prompt string) ConfirmModal {
	next := m
	next.Visible = true
	next.Title = strings.TrimSpace(title)
	next.Prompt = strings.TrimSpace(prompt)
	next.selected = ConfirmChoiceNo
	return next
}

func (m ConfirmModal) Close() ConfirmModal {
	next := m
	next.Visible = false
	return next
}

func (m ConfirmModal) Selected() ConfirmChoice {
	if m.selected == "" {
		return ConfirmChoiceNo
	}
	return m.selected
}

type ConfirmResult struct {
	Confirmed bool
}

func (m ConfirmModal) Update(msg tea.Msg) (ConfirmModal, *ConfirmResult) {
	if !m.Visible {
		return m, nil
	}

	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "left", "h":
		m.selected = ConfirmChoiceNo
		return m, nil
	case "right", "l":
		m.selected = ConfirmChoiceYes
		return m, nil
	case "esc":
		m.Visible = false
		return m, &ConfirmResult{Confirmed: false}
	case "enter":
		confirmed := m.Selected() == ConfirmChoiceYes
		m.Visible = false
		return m, &ConfirmResult{Confirmed: confirmed}
	default:
		return m, nil
	}
}

func (m ConfirmModal) View() string {
	if !m.Visible {
		return ""
	}

	var b strings.Builder
	b.WriteString("confirm:\n")
	if m.Title != "" {
		b.WriteString("  ")
		b.WriteString(m.Title)
		b.WriteString("\n")
	}
	if m.Prompt != "" {
		b.WriteString("  ")
		b.WriteString(m.Prompt)
		b.WriteString("\n")
	}
	b.WriteString("\n")

	yes := " yes "
	no := " no "
	if m.Selected() == ConfirmChoiceYes {
		yes = "[yes]"
		no = " no "
	} else {
		no = "[no]"
		yes = " yes "
	}
	b.WriteString("  ")
	b.WriteString(no)
	b.WriteString("   ")
	b.WriteString(yes)
	b.WriteString("\n")
	b.WriteString("  left/right to choose, enter to confirm, esc to cancel\n")
	return b.String()
}
