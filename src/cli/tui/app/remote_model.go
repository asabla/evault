package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
)

type remoteModel struct{}

func newRemoteState(providerID string, scope string, threshold float64) RemoteModeState {
	st := RemoteModeState{Provider: providerID, VaultScope: scope, Threshold: threshold, SelectedVaultIndex: 0}
	if st.VaultScope == "" {
		st.VaultScope = "all"
	}
	if st.Threshold <= 0 {
		st.Threshold = 0.5
	}
	return st
}

func (remoteModel) Update(msg tea.Msg, state RemoteModeState) (RemoteModeState, tea.Cmd) {
	_ = msg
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
	return renderRemoteScaffold(state)
}
