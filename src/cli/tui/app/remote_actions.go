package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
	"evault/src/models"
)

type remoteInitMsg struct {
	vaults []models.VaultDescriptor
	err    error
}

type remoteSearchMsg struct {
	results []models.RemoteKey
	query   string
	err     error
}

func remoteInitCmd(ctx context.Context, rm remoteModel, prov provider.SecretProvider, state RemoteModeState) tea.Cmd {
	if state.Initialized {
		return nil
	}
	return func() tea.Msg {
		vaults, err := prov.ListVaults(ctx)
		return remoteInitMsg{vaults: vaults, err: err}
	}
}

func remoteSearchCmd(ctx context.Context, rm remoteModel, prov provider.SecretProvider, state RemoteModeState) tea.Cmd {
	query := state.Query
	if query == "" {
		// Providers require a query; treat empty query as a request
		// to show the last results instead of erroring.
		return nil
	}
	return func() tea.Msg {
		next, err := rm.Search(ctx, prov, state)
		return remoteSearchMsg{results: next.Results, query: query, err: err}
	}
}
