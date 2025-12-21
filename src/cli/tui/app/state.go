package app

import "evault/src/models"

type Mode string

const (
	ModeLocal  Mode = "local"
	ModeRemote Mode = "remote"
)

// ViewState aggregates all mode state and persists across mode switching.
type ViewState struct {
	ActiveMode Mode
	Local      LocalModeState
	Remote     RemoteModeState
}

type LocalModeState struct {
	RootDir           string
	Files             []models.LocalConfigFile
	SelectedFileIndex int
	Keys              []models.LocalKey
	Query             string
	Status            string
}

type RemoteModeState struct {
	Provider           string
	VaultScope         string
	Vaults             []models.VaultDescriptor
	SelectedVaultIndex int
	Query              string
	Results            []models.RemoteKey
	Threshold          float64
	Status             string
}
