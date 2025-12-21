package app

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
	"evault/src/models"
)

type model struct {
	cfg      models.TUIConfig
	keys     KeyMap
	styles   Styles
	provider provider.SecretProvider

	state  ViewState
	local  localModel
	remote remoteModel
}

func newModel(cfg models.TUIConfig, prov provider.SecretProvider) tea.Model {
	normalized := cfg
	if normalized.Mode == "" {
		normalized.Mode = "remote"
	}
	if normalized.RootDir == "" {
		normalized.RootDir = "."
	}
	if normalized.VaultScope == "" {
		normalized.VaultScope = "all"
	}
	if normalized.Threshold == 0 {
		normalized.Threshold = 0.5
	}

	active := Mode(normalized.Mode)
	switch active {
	case ModeLocal, ModeRemote:
	default:
		active = ModeRemote
	}

	return model{
		cfg:      normalized,
		keys:     DefaultKeyMap(),
		styles:   DefaultStyles(),
		provider: prov,
		state: ViewState{
			ActiveMode: active,
			Local:      newLocalState(normalized.RootDir),
			Remote:     newRemoteState(normalized.Provider, normalized.VaultScope, normalized.Threshold),
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch t := msg.(type) {
	case tea.KeyMsg:
		if keyMatches(t, m.keys.Quit) {
			return m, tea.Quit
		}
		if t.String() == "tab" {
			if m.state.ActiveMode == ModeRemote {
				m.state.ActiveMode = ModeLocal
			} else {
				m.state.ActiveMode = ModeRemote
			}
			return m, nil
		}
	}

	switch m.state.ActiveMode {
	case ModeLocal:
		st, cmd := m.local.Update(msg, m.state.Local)
		m.state.Local = st
		return m, cmd
	case ModeRemote:
		st, cmd := m.remote.Update(msg, m.state.Remote)
		m.state.Remote = st
		return m, cmd
	default:
		return m, nil
	}
}

func (m model) View() string {
	return fmt.Sprintf("%s\n\n%s\n", m.styles.Title.Render("evault TUI"), m.viewBody())
}

func (m model) viewBody() string {
	switch m.state.ActiveMode {
	case ModeLocal:
		return m.local.View(m.state.Local)
	case ModeRemote:
		return m.remote.View(m.state.Remote)
	default:
		return "unknown mode"
	}
}

func keyMatches(msg tea.KeyMsg, b binding) bool {
	for _, k := range b.Keys() {
		if msg.String() == k {
			return true
		}
	}
	return false
}

type binding interface {
	Keys() []string
}
