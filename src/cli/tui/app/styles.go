package app

import "github.com/charmbracelet/lipgloss"

type Styles struct {
	Title lipgloss.Style
	Hint  lipgloss.Style
}

func DefaultStyles() Styles {
	return Styles{
		Title: lipgloss.NewStyle().Bold(true),
		Hint:  lipgloss.NewStyle().Faint(true),
	}
}
