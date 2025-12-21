package app

import (
	"context"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
	"evault/src/core/state"
	"evault/src/models"
)

type model struct {
	ctx      context.Context
	cfg      models.TUIConfig
	keys     KeyMap
	styles   Styles
	provider provider.SecretProvider

	state  ViewState
	local  localModel
	remote remoteModel
}

func newModel(ctx context.Context, cfg models.TUIConfig, prov provider.SecretProvider) tea.Model {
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

	envs, envErr := state.LoadEnvironments(normalized.RootDir)
	m := model{
		ctx:      ctx,
		cfg:      normalized,
		keys:     DefaultKeyMap(),
		styles:   DefaultStyles(),
		provider: prov,
		state: ViewState{
			ActiveMode: active,
			Local:      newLocalState(normalized.RootDir),
			Remote:     withRemoteDefaults(normalized, newRemoteState(normalized.Provider, normalized.VaultScope, normalized.Threshold, envs)),
		},
	}
	if envErr != nil {
		m.state.Remote.Status = sanitizeStatus(envErr)
	}
	return m
}

func (m model) Init() tea.Cmd {
	switch m.state.ActiveMode {
	case ModeLocal:
		return localInitCmd(m.ctx, m.local, m.state.Local)
	case ModeRemote:
		return remoteInitCmd(m.ctx, m.remote, m.provider, m.state.Remote)
	default:
		return nil
	}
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
				if !m.state.Local.Initialized {
					return m, localInitCmd(m.ctx, m.local, m.state.Local)
				}
				return m, localLoadKeysCmd(m.ctx, m.local, m.state.Local)
			}
			m.state.ActiveMode = ModeRemote
			if !m.state.Remote.Initialized {
				return m, remoteInitCmd(m.ctx, m.remote, m.provider, m.state.Remote)
			}
			return m, nil
		}
	}

	switch m.state.ActiveMode {
	case ModeLocal:
		st, cmd := m.local.Update(m.ctx, msg, m.state.Local)
		m.state.Local = st
		return m, cmd
	case ModeRemote:
		st, cmd := m.remote.Update(m.ctx, m.provider, msg, m.state.Remote)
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
