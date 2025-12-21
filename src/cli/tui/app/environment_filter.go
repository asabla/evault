package app

import (
	"fmt"
	"strings"
)

func renderEnvironmentLine(state RemoteModeState) string {
	if len(state.Environments) == 0 {
		return ""
	}
	label := "(all)"
	if state.SelectedEnvironmentIdx >= 0 && state.SelectedEnvironmentIdx < len(state.Environments) {
		label = state.Environments[state.SelectedEnvironmentIdx]
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("env: %s", label))
	b.WriteString(" (ctrl+e to cycle)")
	return b.String()
}

func nextEnvironment(state RemoteModeState) RemoteModeState {
	if len(state.Environments) == 0 {
		state.SelectedEnvironmentIdx = -1
		return state
	}
	if state.SelectedEnvironmentIdx == -1 {
		state.SelectedEnvironmentIdx = 0
		return state
	}
	idx := state.SelectedEnvironmentIdx + 1
	if idx >= len(state.Environments) {
		state.SelectedEnvironmentIdx = -1
		return state
	}
	state.SelectedEnvironmentIdx = idx
	return state
}
