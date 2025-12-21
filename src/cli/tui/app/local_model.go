package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/parser"
	"evault/src/core/scanner"
	"evault/src/models"
)

type localModel struct{}

func newLocalState(root string) LocalModeState {
	st := LocalModeState{RootDir: root, SelectedFileIndex: 0}
	if st.RootDir == "" {
		st.RootDir = "."
	}
	return st
}

func (localModel) refreshFiles(ctx context.Context, state LocalModeState) (LocalModeState, error) {
	files, err := scanner.DiscoverLocalConfigFiles(state.RootDir)
	if err != nil {
		state.Status = err.Error()
		return state, err
	}
	state.Files = files
	state.Status = ""
	return state, nil
}

func (localModel) loadKeys(ctx context.Context, file models.LocalConfigFile, state LocalModeState) (LocalModeState, error) {
	keys, err := parser.ExtractLocalKeys(file.Path, file.Format)
	if err != nil {
		state.Status = err.Error()
		return state, err
	}
	state.Keys = keys
	state.Status = ""
	return state, nil
}

func (localModel) Update(msg tea.Msg, state LocalModeState) (LocalModeState, tea.Cmd) {
	_ = msg
	return state, nil
}

func (localModel) View(state LocalModeState) string {
	return renderLocalScaffold(state)
}
