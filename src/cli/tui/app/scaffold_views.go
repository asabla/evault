package app

import (
	"fmt"
	"strings"
)

func renderLocalScaffold(state LocalModeState) string {
	var b strings.Builder
	b.WriteString("local mode (scaffold)\n")
	b.WriteString(fmt.Sprintf("root: %s\n", state.RootDir))
	if state.Status != "" {
		b.WriteString(fmt.Sprintf("status: %s\n", state.Status))
	}
	b.WriteString(fmt.Sprintf("files: %d\n", len(state.Files)))
	b.WriteString(fmt.Sprintf("keys: %d\n", len(state.Keys)))
	b.WriteString("\npress tab to switch modes, q to quit\n")
	return b.String()
}

func renderRemoteScaffold(state RemoteModeState) string {
	var b strings.Builder
	b.WriteString("remote mode (scaffold)\n")
	b.WriteString(fmt.Sprintf("scope: %s threshold: %.2f\n", state.VaultScope, state.Threshold))
	if state.Status != "" {
		b.WriteString(fmt.Sprintf("status: %s\n", state.Status))
	}
	b.WriteString(fmt.Sprintf("results: %d\n", len(state.Results)))
	b.WriteString("\npress tab to switch modes, q to quit\n")
	return b.String()
}
