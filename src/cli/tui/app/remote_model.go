package app

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/provider"
	"evault/src/models"
)

type remoteModel struct{}

func newRemoteState(providerID string, scope string, threshold float64, environments []string) RemoteModeState {
	st := RemoteModeState{
		Provider:               providerID,
		VaultScope:             scope,
		Threshold:              threshold,
		SelectedVaultIndex:     0,
		LastSelectedVaultIndex: 0,
		SelectedResultIndex:    0,
		Environments:           environments,
		SelectedEnvironmentIdx: -1,
		Mappings:               make(map[string]models.SecretMapping),
		Confirm:                NewConfirmModal(),
	}
	if st.VaultScope == "" {
		st.VaultScope = "all"
	}
	if st.VaultScope == "all" {
		st.SelectedVaultIndex = -1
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
		sortVaultDescriptors(state.Vaults)
		state.VaultsLoaded = true
		state.Status = ""

		if state.VaultScope == "all" {
			state.SelectedVaultIndex = -1
			return state, nil
		}

		for idx, v := range state.Vaults {
			if v.Name == state.VaultScope {
				state.SelectedVaultIndex = idx
				state.LastSelectedVaultIndex = idx
				return state, nil
			}
		}

		if len(state.Vaults) > 0 {
			state.SelectedVaultIndex = 0
			state.LastSelectedVaultIndex = 0
			state.VaultScope = state.Vaults[0].Name
		}
		return state, nil
	case remoteSearchMsg:
		if t.err != nil {
			state.Status = sanitizeStatus(t.err)
			return state, nil
		}
		state.LastSearchQuery = t.query
		state.LastResults = t.results
		sortRemoteKeys(state.LastResults)
		state.Results = append([]models.RemoteKey(nil), state.LastResults...)
		state.SelectedResultIndex = 0
		state.Status = ""
		return state, nil
	case tea.KeyMsg:
		if state.Confirm.Visible {
			updated, result := state.Confirm.Update(t)
			state.Confirm = updated
			if result == nil {
				return state, nil
			}
			if !result.Confirmed {
				state.PendingAction = remotePendingAction{}
				return state, nil
			}

			switch state.PendingAction.kind {
			case remoteActionKindMap:
				next, err := mapSelectedKey(state)
				if err != nil {
					state.Status = sanitizeStatus(err)
					state.PendingAction = remotePendingAction{}
					return state, nil
				}
				state = next
				if err := saveMappings(state.MappingsPath, state.Mappings); err != nil {
					state.Status = sanitizeStatus(err)
				} else {
					state.Status = "mapped"
				}
			case remoteActionKindUnmap:
				configKey, _ := mappingForSelected(state)
				next, err := deleteMappingByConfigKey(state, configKey)
				if err != nil {
					state.Status = sanitizeStatus(err)
					state.PendingAction = remotePendingAction{}
					return state, nil
				}
				state = next
				if err := saveMappings(state.MappingsPath, state.Mappings); err != nil {
					state.Status = sanitizeStatus(err)
				} else {
					state.Status = "unmapped"
				}
			case remoteActionKindPut:
				if err := putSelectedSecret(ctx, prov, state); err != nil {
					state.Status = sanitizeStatus(err)
					state.PendingAction = remotePendingAction{}
					return state, nil
				}
				state.Status = "updated secret"
			case remoteActionKindDelete:
				if err := deleteSelectedSecret(ctx, prov, state); err != nil {
					state.Status = sanitizeStatus(err)
					state.PendingAction = remotePendingAction{}
					return state, nil
				}
				state.Status = "deleted secret"
			}
			state.PendingAction = remotePendingAction{}
			return state, nil
		}

		switch t.String() {
		case "ctrl+n":
			state = nextScope(state)
			state.Status = ""
			return state, nil
		case "ctrl+p":
			state = prevScope(state)
			state.Status = ""
			return state, nil
		case "ctrl+e":
			state = nextEnvironment(state)
			state.Status = ""
			return state, nil
		case "enter":
			state.Status = "searching..."
			return state, remoteSearchCmd(ctx, rm, prov, state)
		case "r":
			state.Status = "refreshing vaults..."
			state.VaultsLoaded = false
			return state, remoteLoadVaultsCmd(ctx, prov, state, false)
		case "m":
			if !state.EnableWrites {
				state.Status = "write actions disabled (use --enable-writes)"
				return state, nil
			}

			selected, err := selectedRemoteKey(state)
			if err != nil {
				state.Status = sanitizeStatus(err)
				return state, nil
			}
			configKey, mapping := mappingForSelected(state)
			if configKey == "" {
				configKey = selected.SecretName
			}
			if mapping == nil {
				state.PendingAction = remotePendingAction{kind: remoteActionKindMap, key: selected}
				state.Confirm = state.Confirm.Open("map key", fmt.Sprintf("map %s -> %s/%s?", configKey, selected.VaultName, selected.SecretName))
				return state, nil
			}

			state.PendingAction = remotePendingAction{kind: remoteActionKindUnmap, key: selected}
			state.Confirm = state.Confirm.Open("unmap key", fmt.Sprintf("remove mapping for %s?", configKey))
			return state, nil
		case "p":
			if !state.EnableWrites {
				state.Status = "write actions disabled (use --enable-writes)"
				return state, nil
			}
			if !canWriteSecrets(prov) {
				state.Status = "provider does not support write actions"
				return state, nil
			}
			selected, err := selectedRemoteKey(state)
			if err != nil {
				state.Status = sanitizeStatus(err)
				return state, nil
			}
			state.PendingAction = remotePendingAction{kind: remoteActionKindPut, key: selected}
			state.Confirm = state.Confirm.Open("update secret", fmt.Sprintf("set %s/%s from EVAULT_TUI_PUT_VALUE?", selected.VaultName, selected.SecretName))
			return state, nil
		case "d":
			if !state.EnableWrites {
				state.Status = "write actions disabled (use --enable-writes)"
				return state, nil
			}
			if !canWriteSecrets(prov) {
				state.Status = "provider does not support write actions"
				return state, nil
			}
			selected, err := selectedRemoteKey(state)
			if err != nil {
				state.Status = sanitizeStatus(err)
				return state, nil
			}
			state.PendingAction = remotePendingAction{kind: remoteActionKindDelete, key: selected}
			state.Confirm = state.Confirm.Open("delete secret", fmt.Sprintf("delete %s/%s?", selected.VaultName, selected.SecretName))
			return state, nil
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
	// Environment filtering is currently a no-op until mappings introduce
	// environment-aware context; we still carry the selected environment so the UI
	// can include it and future features can apply it.
	if state.VaultScope == "all" && state.VaultsLoaded {
		results, err := aggregateSearchUsingCachedVaults(ctx, prov, state.Vaults, state.Query, state.Threshold)
		if err != nil {
			state.Status = err.Error()
			return state, err
		}
		state.Results = results
		state.Status = ""
		return state, nil
	}

	results, err := provider.AggregateSearch(ctx, prov, state.VaultScope, state.Query, state.Threshold)
	if err != nil {
		state.Status = err.Error()
		return state, err
	}
	sortRemoteKeys(results)
	state.Results = results
	state.Status = ""
	return state, nil
}

func (remoteModel) View(state RemoteModeState) string {
	return renderRemoteView(state)
}
