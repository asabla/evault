package app

import (
	"evault/src/core/provider"
	"evault/src/models"
)

// TestModel exposes selected model state for unit tests.
//
// It intentionally avoids exposing any secret values.
type TestModel struct {
	inner model
}

// TestNewModel constructs a model for unit tests.
func TestNewModel(cfg models.TUIConfig, prov provider.SecretProvider) TestModel {
	m := newModel(cfg, prov).(model)
	return TestModel{inner: m}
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

func (m *TestModel) TestSetLocalQuery(q string) {
	m.inner.state.Local.Query = q
}

func (m TestModel) TestLocalQuery() string {
	return m.inner.state.Local.Query
}
