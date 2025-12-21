package app

import (
	"sort"
	"strings"

	"evault/src/models"
)

func sortLocalConfigFiles(files []models.LocalConfigFile) {
	sort.SliceStable(files, func(i, j int) bool {
		left := files[i]
		right := files[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Format != right.Format {
			return left.Format < right.Format
		}
		return left.Scope < right.Scope
	})
}

func sortLocalKeys(keys []models.LocalKey) {
	sort.SliceStable(keys, func(i, j int) bool {
		left := keys[i]
		right := keys[j]
		if left.FilePath != right.FilePath {
			return left.FilePath < right.FilePath
		}
		lk := strings.ToLower(left.Key)
		rk := strings.ToLower(right.Key)
		if lk != rk {
			return lk < rk
		}
		if left.Key != right.Key {
			return left.Key < right.Key
		}
		if left.Presence != right.Presence {
			return left.Presence < right.Presence
		}
		return left.ValueState < right.ValueState
	})
}

func sortVaultDescriptors(vaults []models.VaultDescriptor) {
	sort.SliceStable(vaults, func(i, j int) bool {
		return vaults[i].Name < vaults[j].Name
	})
}

func sortRemoteKeys(keys []models.RemoteKey) {
	sort.SliceStable(keys, func(i, j int) bool {
		left := keys[i]
		right := keys[j]
		if left.Score != right.Score {
			return left.Score > right.Score
		}
		if left.VaultName != right.VaultName {
			return left.VaultName < right.VaultName
		}
		if left.SecretName != right.SecretName {
			return left.SecretName < right.SecretName
		}
		return left.Reason < right.Reason
	})
}
