package app

import (
	"fmt"
	"strings"

	"evault/src/models"
)

func renderLocalView(state LocalModeState) string {
	var b strings.Builder
	b.WriteString("local mode\n")
	b.WriteString(fmt.Sprintf("root: %s\n", state.RootDir))
	b.WriteString(fmt.Sprintf("query: %s\n", state.Query))
	if state.Status != "" {
		b.WriteString(fmt.Sprintf("status: %s\n", state.Status))
	}

	b.WriteString("\nfiles:\n")
	if len(state.Files) == 0 {
		b.WriteString("  (")
		b.WriteString(localEmptyStateHint(state))
		b.WriteString(")\n")
	} else {
		for i, f := range state.Files {
			cursor := " "
			if i == state.SelectedFileIndex {
				cursor = ">"
			}
			b.WriteString(fmt.Sprintf("%s %s (%s %s)\n", cursor, f.Path, f.Format, f.Scope))
		}
	}

	b.WriteString("\nkeys:\n")
	keys := filterLocalKeys(state.Keys, state.Query)
	if len(keys) == 0 {
		b.WriteString("  (")
		b.WriteString(localEmptyStateHint(state))
		b.WriteString(")\n")
	} else {
		for _, k := range keys {
			b.WriteString(fmt.Sprintf("  %s presence=%s state=%s\n", k.Key, k.Presence, k.ValueState))
		}
	}

	b.WriteString("\nup/down: select file  tab: switch mode  q: quit\n")
	return b.String()
}

func filterLocalKeys(keys []models.LocalKey, query string) []models.LocalKey {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return keys
	}
	out := make([]models.LocalKey, 0, len(keys))
	for _, k := range keys {
		if strings.Contains(strings.ToLower(k.Key), query) {
			out = append(out, k)
		}
	}
	return out
}
