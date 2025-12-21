package app

import (
	"fmt"
	"strings"
)

func renderRemoteView(state RemoteModeState) string {
	var b strings.Builder
	b.WriteString("remote mode\n")
	b.WriteString(renderRemoteScopeLine(state))
	b.WriteString(fmt.Sprintf(" threshold: %.2f\n", state.Threshold))
	envLine := renderEnvironmentLine(state)
	if envLine != "" {
		b.WriteString(envLine)
		b.WriteString("\n")
	}
	b.WriteString(fmt.Sprintf("query: %s\n", state.Query))
	if state.Status != "" {
		b.WriteString(fmt.Sprintf("status: %s\n", state.Status))
	}
	b.WriteString("\nresults:\n")
	if len(state.Results) == 0 {
		b.WriteString("  (")
		b.WriteString(remoteEmptyStateHint(state))
		b.WriteString(")\n")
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
	if state.Confirm.Visible {
		b.WriteString(state.Confirm.View())
		b.WriteString("\n")
	}
	b.WriteString("enter: search  r: refresh vaults  ctrl+n/p: scope  ctrl+e: env  m: map/unmap  p: put(EVAULT_TUI_PUT_VALUE)  d: delete  tab: switch mode  q: quit\n")
	return b.String()
}
