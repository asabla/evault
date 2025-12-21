package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"evault/src/models"
)

type localFilesMsg struct {
	files []models.LocalConfigFile
	err   error
}

type localKeysMsg struct {
	keys     []models.LocalKey
	filePath string
	err      error
}

func localInitCmd(ctx context.Context, lm localModel, state LocalModeState) tea.Cmd {
	if state.Initialized {
		return nil
	}
	return func() tea.Msg {
		st, err := lm.refreshFiles(ctx, state)
		if err != nil {
			return localFilesMsg{err: err}
		}
		return localFilesMsg{files: st.Files, err: nil}
	}
}

func localLoadKeysCmd(ctx context.Context, lm localModel, state LocalModeState) tea.Cmd {
	if len(state.Files) == 0 {
		return nil
	}
	if state.SelectedFileIndex < 0 || state.SelectedFileIndex >= len(state.Files) {
		return nil
	}
	selected := state.Files[state.SelectedFileIndex]
	if selected.Path == "" || selected.Path == state.LastLoadedFilePath {
		return nil
	}
	return func() tea.Msg {
		st, err := lm.loadKeys(ctx, selected, state)
		if err != nil {
			return localKeysMsg{filePath: selected.Path, err: err}
		}
		return localKeysMsg{keys: st.Keys, filePath: selected.Path, err: nil}
	}
}
