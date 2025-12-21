package app

import (
	"context"

	"evault/src/core/provider"
	"evault/src/models"
)

func TestSortLocalConfigFiles(files []models.LocalConfigFile) {
	sortLocalConfigFiles(files)
}

func TestSortLocalKeys(keys []models.LocalKey) {
	sortLocalKeys(keys)
}

func TestSortVaultDescriptors(vaults []models.VaultDescriptor) {
	sortVaultDescriptors(vaults)
}

func TestSortRemoteKeys(keys []models.RemoteKey) {
	sortRemoteKeys(keys)
}

func TestRemoteEmptyStateHint(state RemoteModeState) string {
	return remoteEmptyStateHint(state)
}

func TestLocalEmptyStateHint(state LocalModeState) string {
	return localEmptyStateHint(state)
}

// TestModel exposes selected model state for unit tests.
//
// It intentionally avoids exposing any secret values.
//
// Note: Test helpers may be used outside of tests (e.g. smoke mode), but should
// remain safe and deterministic.
type TestModel struct {
	inner model
}

// TestNewModel constructs a model for unit tests.
func TestNewModel(cfg models.TUIConfig, prov provider.SecretProvider) TestModel {
	m := newModel(context.Background(), cfg, prov).(model)
	return TestModel{inner: m}
}

func (m TestModel) TestRemoteStatus() string {
	return m.inner.state.Remote.Status
}

// Init proxies to the inner model.
func (m TestModel) Init() func() any {
	cmd := m.inner.Init()
	if cmd == nil {
		return nil
	}
	return func() any { return cmd() }
}

// Update proxies to the inner model.
func (m TestModel) Update(msg any) (any, func() any) {
	updated, cmd := m.inner.Update(msg)
	inner := updated.(model)
	wrapped := TestModel{inner: inner}
	if cmd == nil {
		return wrapped, nil
	}
	return wrapped, func() any { return cmd() }
}

func (m TestModel) View() string {
	return m.inner.View()
}

func (m TestModel) TestActiveMode() string {
	return string(m.inner.state.ActiveMode)
}

func (m *TestModel) TestSetRemoteQuery(q string) {
	m.inner.state.Remote.Query = q
}

func (m TestModel) TestRemoteQuery() string {
	return m.inner.state.Remote.Query
}

func (m *TestModel) TestSetRemoteThreshold(threshold float64) {
	m.inner.state.Remote.Threshold = threshold
}

func (m *TestModel) TestSetRemoteVaultScope(scope string) {
	m.inner.state.Remote.VaultScope = scope
}

func (m TestModel) TestRemoteVaultScope() string {
	return m.inner.state.Remote.VaultScope
}

func (m *TestModel) TestSetRemoteVaults(vaults []models.VaultDescriptor) {
	m.inner.state.Remote.Vaults = vaults
}

func (m TestModel) TestRemoteSelectedVaultIndex() int {
	return m.inner.state.Remote.SelectedVaultIndex
}

func (m TestModel) TestRemoteResults() []models.RemoteKey {
	out := make([]models.RemoteKey, len(m.inner.state.Remote.Results))
	copy(out, m.inner.state.Remote.Results)
	return out
}

func (m *TestModel) TestRunRemoteSearch(ctx context.Context) error {
	st, err := m.inner.remote.Search(ctx, m.inner.provider, m.inner.state.Remote)
	m.inner.state.Remote = st
	return err
}

func (m *TestModel) TestSetLocalQuery(q string) {
	m.inner.state.Local.Query = q
}

func (m TestModel) TestLocalQuery() string {
	return m.inner.state.Local.Query
}
