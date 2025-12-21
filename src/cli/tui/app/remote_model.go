package app

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
)

type remoteModel struct{}

func newRemoteState(providerID string, scope string, threshold float64) RemoteModeState {
	st := RemoteModeState{Provider: providerID, VaultScope: scope, Threshold: threshold, SelectedVaultIndex: 0, SelectedResultIndex: 0}
	if st.VaultScope == "" {
		st.VaultScope = "all"
	}
	if st.Threshold <= 0 {
		st.Threshold = 0.5
	}
	return st
}

func (rm remoteModel) Update(ctx context.Context, prov provider.SecretProvider, msg tea.Msg, state RemoteModeState) (RemoteModeState, tea.Cmd) {
	switch t := msg.(type) {
	case remoteInitMsg:
		state.Initialized = true
		if t.err != nil {
			state.Status = sanitizeStatus(t.err)
			return state, nil
		}
		state.Vaults = t.vaults
		state.Status = ""
		return state, nil
	case remoteSearchMsg:
		if t.err != nil {
			state.Status = sanitizeStatus(t.err)
			return state, nil
		}
		state.LastSearchQuery = t.query
		state.LastResults = t.results
		state.Results = t.results
		state.SelectedResultIndex = 0
		state.Status = ""
		return state, nil
	case tea.KeyMsg:
		switch t.String() {
		case "enter":
			state.Status = "searching..."
			return state, remoteSearchCmd(ctx, rm, prov, state)
		case "up", "k":
			if state.SelectedResultIndex > 0 {
				state.SelectedResultIndex--
			}
			return state, nil
		case "down", "j":
			if state.SelectedResultIndex < len(state.Results)-1 {
				state.SelectedResultIndex++
			}
			return state, nil
		case "backspace":
			if len(state.Query) > 0 {
				state.Query = state.Query[:len(state.Query)-1]
				if state.Query == "" {
					state.Results = state.LastResults
				}
			}
			return state, nil
		}

		if t.Type == tea.KeyRunes {
			state.Query += string(t.Runes)
			state.Query = strings.TrimSpace(state.Query)
			return state, nil
		}
	}
	return state, nil
}

func (remoteModel) Search(ctx context.Context, prov provider.SecretProvider, state RemoteModeState) (RemoteModeState, error) {
	results, err := provider.AggregateSearch(ctx, prov, state.VaultScope, state.Query, state.Threshold)
	if err != nil {
		state.Status = err.Error()
		return state, err
	}
	state.Results = results
	state.Status = ""
	return state, nil
}

func (remoteModel) View(state RemoteModeState) string {
	return renderRemoteView(state)
}
