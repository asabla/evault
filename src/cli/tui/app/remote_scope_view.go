package app

import (
	"fmt"
	"strings"
)

func scopeLabel(state RemoteModeState) string {
	if state.VaultScope == "all" {
		return "all"
	}
	return state.VaultScope
}

func renderRemoteScopeLine(state RemoteModeState) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("scope: %s", scopeLabel(state)))
	if len(state.Vaults) > 0 {
		b.WriteString(" (ctrl+n/ctrl+p to change)")
	}
	return b.String()
}

func vaultNameAt(state RemoteModeState, idx int) string {
	if idx < 0 || idx >= len(state.Vaults) {
		return ""
	}
	return state.Vaults[idx].Name
}

func setScopeAll(state RemoteModeState) RemoteModeState {
	if state.SelectedVaultIndex >= 0 {
		state.LastSelectedVaultIndex = state.SelectedVaultIndex
	}
	state.SelectedVaultIndex = -1
	state.VaultScope = "all"
	return state
}

func setScopeVaultIndex(state RemoteModeState, idx int) RemoteModeState {
	if len(state.Vaults) == 0 {
		return state
	}
	if idx < 0 {
		idx = 0
	}
	if idx >= len(state.Vaults) {
		idx = len(state.Vaults) - 1
	}
	state.SelectedVaultIndex = idx
	state.LastSelectedVaultIndex = idx
	state.VaultScope = vaultNameAt(state, idx)
	return state
}

func nextScope(state RemoteModeState) RemoteModeState {
	if len(state.Vaults) == 0 {
		return state
	}
	// When currently in all-scope, restore the last vault index.
	if state.SelectedVaultIndex == -1 {
		return setScopeVaultIndex(state, state.LastSelectedVaultIndex)
	}
	idx := state.SelectedVaultIndex + 1
	if idx >= len(state.Vaults) {
		return setScopeAll(state)
	}
	return setScopeVaultIndex(state, idx)
}

func prevScope(state RemoteModeState) RemoteModeState {
	if len(state.Vaults) == 0 {
		return state
	}
	if state.SelectedVaultIndex == -1 {
		return setScopeVaultIndex(state, len(state.Vaults)-1)
	}
	idx := state.SelectedVaultIndex - 1
	if idx < 0 {
		return setScopeAll(state)
	}
	return setScopeVaultIndex(state, idx)
}
