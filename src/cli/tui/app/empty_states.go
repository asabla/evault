package app

import "strings"

func remoteEmptyStateHint(state RemoteModeState) string {
	if !state.Initialized {
		return "loading vaults..."
	}
	if len(state.Vaults) == 0 {
		return "no vaults available; check provider configuration and auth"
	}
	if strings.TrimSpace(state.Query) == "" {
		return "type a query and press enter to search"
	}
	return "no matches; try a different query or lower threshold"
}

func localEmptyStateHint(state LocalModeState) string {
	if !state.Initialized {
		return "loading local config files..."
	}
	if len(state.Files) == 0 {
		return "no config files found under root; add a .env/.json/.yaml or adjust --root"
	}
	return "no keys found"
}
