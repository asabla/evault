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
	Initialized        bool
	RootDir            string
	Files              []models.LocalConfigFile
	SelectedFileIndex  int
	Keys               []models.LocalKey
	SelectedKeyIndex   int
	Query              string
	Status             string
	LastLoadedFilePath string
}

type RemoteModeState struct {
	Initialized bool
	Provider    string

	VaultScope             string
	Vaults                 []models.VaultDescriptor
	SelectedVaultIndex     int
	LastSelectedVaultIndex int
	Query                  string
	VaultsLoaded           bool
	Results                []models.RemoteKey
	LastResults            []models.RemoteKey
	LastSearchQuery        string
	SelectedResultIndex    int
	Threshold              float64
	Status                 string
	Environments           []string
	SelectedEnvironmentIdx int

	EnableWrites bool
	MappingsPath string
	Mappings     map[string]models.SecretMapping

	Confirm       ConfirmModal
	PendingAction remotePendingAction
}
