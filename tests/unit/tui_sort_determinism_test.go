package unit

import (
	"reflect"
	"testing"

	"evault/src/cli/tui/app"
	"evault/src/models"
)

func TestTUISortHelpersDeterministic(t *testing.T) {
	files := []models.LocalConfigFile{{Path: "b", Format: "env", Scope: "real"}, {Path: "a", Format: "json", Scope: "real"}, {Path: "a", Format: "env", Scope: "example"}}
	keys := []models.LocalKey{{FilePath: "b", Key: "B"}, {FilePath: "a", Key: "z"}, {FilePath: "a", Key: "A"}}
	vaults := []models.VaultDescriptor{{Name: "b"}, {Name: "a"}}
	remote := []models.RemoteKey{{VaultName: "b", SecretName: "x", Score: 0.5}, {VaultName: "a", SecretName: "y", Score: 0.9}, {VaultName: "a", SecretName: "a", Score: 0.9}}

	sortedFiles := append([]models.LocalConfigFile(nil), files...)
	app.TestSortLocalConfigFiles(sortedFiles)
	wantFiles := []models.LocalConfigFile{{Path: "a", Format: "env", Scope: "example"}, {Path: "a", Format: "json", Scope: "real"}, {Path: "b", Format: "env", Scope: "real"}}
	if !reflect.DeepEqual(sortedFiles, wantFiles) {
		t.Fatalf("unexpected local file ordering")
	}

	sortedKeys := append([]models.LocalKey(nil), keys...)
	app.TestSortLocalKeys(sortedKeys)
	wantKeys := []models.LocalKey{{FilePath: "a", Key: "A"}, {FilePath: "a", Key: "z"}, {FilePath: "b", Key: "B"}}
	if !reflect.DeepEqual(sortedKeys, wantKeys) {
		t.Fatalf("unexpected local key ordering")
	}

	sortedVaults := append([]models.VaultDescriptor(nil), vaults...)
	app.TestSortVaultDescriptors(sortedVaults)
	wantVaults := []models.VaultDescriptor{{Name: "a"}, {Name: "b"}}
	if !reflect.DeepEqual(sortedVaults, wantVaults) {
		t.Fatalf("unexpected vault ordering")
	}

	sortedRemote := append([]models.RemoteKey(nil), remote...)
	app.TestSortRemoteKeys(sortedRemote)
	wantRemote := []models.RemoteKey{{VaultName: "a", SecretName: "a", Score: 0.9}, {VaultName: "a", SecretName: "y", Score: 0.9}, {VaultName: "b", SecretName: "x", Score: 0.5}}
	if !reflect.DeepEqual(sortedRemote, wantRemote) {
		t.Fatalf("unexpected remote key ordering")
	}
}
