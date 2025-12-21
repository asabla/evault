package app

import (
	"errors"
	"fmt"
	"strings"

	"evault/src/models"
)

type remoteActionKind string

type remotePendingAction struct {
	kind remoteActionKind
	key  models.RemoteKey
}

const (
	remoteActionKindNone remoteActionKind = ""

	remoteActionKindMap   remoteActionKind = "map"
	remoteActionKindUnmap remoteActionKind = "unmap"
)

func selectedRemoteKey(state RemoteModeState) (models.RemoteKey, error) {
	if state.SelectedResultIndex < 0 || state.SelectedResultIndex >= len(state.Results) {
		return models.RemoteKey{}, errors.New("no secret selected")
	}
	selected := state.Results[state.SelectedResultIndex]
	if selected.VaultName == "" || selected.SecretName == "" {
		return models.RemoteKey{}, errors.New("selected secret missing vault or name")
	}
	return selected, nil
}

func mapSelectedKey(state RemoteModeState) (RemoteModeState, error) {
	selected, err := selectedRemoteKey(state)
	if err != nil {
		return state, err
	}
	if state.Mappings == nil {
		state.Mappings = make(map[string]models.SecretMapping)
	}
	configKey := state.LastSearchQuery
	if configKey == "" {
		configKey = state.Query
	}
	if configKey == "" {
		configKey = selected.SecretName
	}

	state.Mappings[configKey] = models.SecretMapping{
		ConfigKey:  configKey,
		Provider:   state.Provider,
		VaultName:  selected.VaultName,
		SecretName: selected.SecretName,
		MatchScore: selected.Score,
		Source:     "tui",
	}
	return state, nil
}

func unmapConfigKey(state RemoteModeState, configKey string) (RemoteModeState, error) {
	configKey = stringsTrim(configKey)
	if configKey == "" {
		return state, errors.New("config key required")
	}
	if len(state.Mappings) == 0 {
		return state, nil
	}
	delete(state.Mappings, configKey)
	return state, nil
}

func mappingForSelected(state RemoteModeState) (string, *models.SecretMapping) {
	configKey := state.LastSearchQuery
	if configKey == "" {
		configKey = state.Query
	}
	configKey = stringsTrim(configKey)
	if configKey == "" {
		return "", nil
	}

	m, ok := state.Mappings[configKey]
	if !ok {
		return configKey, nil
	}
	return configKey, &m
}

func stringsTrim(s string) string {
	return strings.TrimSpace(s)
}

func deleteMappingByConfigKey(state RemoteModeState, configKey string) (RemoteModeState, error) {
	return unmapConfigKey(state, configKey)
}

func mappingKeyLabel(m models.SecretMapping) string {
	return fmt.Sprintf("%s -> %s/%s", m.ConfigKey, m.VaultName, m.SecretName)
}
