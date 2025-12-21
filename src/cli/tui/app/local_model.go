package app

import (
	"context"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/core/parser"
	"evault/src/core/scanner"
	"evault/src/models"
)

type localModel struct{}

func newLocalState(root string) LocalModeState {
	st := LocalModeState{RootDir: root, SelectedFileIndex: 0, SelectedKeyIndex: 0}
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

func (lm localModel) Update(ctx context.Context, msg tea.Msg, state LocalModeState) (LocalModeState, tea.Cmd) {
	switch t := msg.(type) {
	case localFilesMsg:
		state.Initialized = true
		if t.err != nil {
			state.Status = sanitizeStatus(t.err)
			return state, nil
		}
		state.Files = t.files
		sortLocalConfigFiles(state.Files)
		if state.SelectedFileIndex >= len(state.Files) {
			state.SelectedFileIndex = 0
		}
		state.Status = ""
		return state, localLoadKeysCmd(ctx, lm, state)
	case localKeysMsg:
		if t.err != nil {
			state.Status = sanitizeStatus(t.err)
			return state, nil
		}
		state.Keys = t.keys
		sortLocalKeys(state.Keys)
		state.LastLoadedFilePath = t.filePath
		state.SelectedKeyIndex = 0
		state.Status = ""
		return state, nil
	case tea.KeyMsg:
		switch t.String() {
		case "up", "k":
			if state.SelectedFileIndex > 0 {
				state.SelectedFileIndex--
				return state, localLoadKeysCmd(ctx, lm, state)
			}
			return state, nil
		case "down", "j":
			if state.SelectedFileIndex < len(state.Files)-1 {
				state.SelectedFileIndex++
				return state, localLoadKeysCmd(ctx, lm, state)
			}
			return state, nil
		case "backspace":
			if len(state.Query) > 0 {
				state.Query = state.Query[:len(state.Query)-1]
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

func (localModel) View(state LocalModeState) string {
	return renderLocalView(state)
}
