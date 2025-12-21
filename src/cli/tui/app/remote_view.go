package app

import (
	"fmt"
	"strings"
)

func renderRemoteView(state RemoteModeState) string {
	var b strings.Builder
	b.WriteString("remote mode\n")
	b.WriteString(fmt.Sprintf("scope: %s threshold: %.2f\n", state.VaultScope, state.Threshold))
	b.WriteString(fmt.Sprintf("query: %s\n", state.Query))
	if state.Status != "" {
		b.WriteString(fmt.Sprintf("status: %s\n", state.Status))
	}
	b.WriteString("\nresults:\n")
	if len(state.Results) == 0 {
		b.WriteString("  (no results)\n")
	} else {
		for i, r := range state.Results {
			cursor := " "
			if i == state.SelectedResultIndex {
				cursor = ">"
			}
			b.WriteString(fmt.Sprintf("%s %s/%s score=%.2f\n", cursor, r.VaultName, r.SecretName, r.Score))
		}
	}

	b.WriteString("\n")
	b.WriteString(renderRemoteDetailsView(state))
	b.WriteString("\n")
	b.WriteString("enter: search  tab: switch mode  q: quit\n")
	return b.String()
}
