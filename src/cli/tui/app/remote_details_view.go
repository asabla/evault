package app

import (
	"fmt"
	"strings"
)

func renderRemoteDetailsView(state RemoteModeState) string {
	var b strings.Builder
	b.WriteString("details:\n")
	if state.SelectedResultIndex < 0 || state.SelectedResultIndex >= len(state.Results) {
		b.WriteString("  (no selection)\n")
		return b.String()
	}
	selected := state.Results[state.SelectedResultIndex]
	b.WriteString(fmt.Sprintf("  vault: %s\n", selected.VaultName))
	b.WriteString(fmt.Sprintf("  name: %s\n", selected.SecretName))
	if selected.Score != 0 {
		b.WriteString(fmt.Sprintf("  score: %.2f\n", selected.Score))
	}
	if selected.Reason != "" {
		b.WriteString(fmt.Sprintf("  reason: %s\n", selected.Reason))
	}
	if selected.Version != "" {
		b.WriteString(fmt.Sprintf("  version: %s\n", selected.Version))
	}

	configKey, mapping := mappingForSelected(state)
	if configKey != "" {
		if mapping == nil {
			b.WriteString(fmt.Sprintf("  mapping: (none) for %s\n", configKey))
		} else {
			b.WriteString(fmt.Sprintf("  mapping: %s\n", mappingKeyLabel(*mapping)))
		}
	}
	return b.String()
}
