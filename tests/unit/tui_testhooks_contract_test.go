package unit

import (
	"context"
	"testing"

	"evault/src/cli/tui/app"
	"evault/src/core/provider"
	"evault/src/models"
)

func TestTestModelInitAndUpdateCommandsAreRunnable(t *testing.T) {
	m := app.TestNewModel(models.TUIConfig{Mode: "remote", RootDir: ".", Provider: "mock", VaultScope: "all", Threshold: 0.5}, provider.NewMockProvider())

	cmd := m.Init()
	if cmd == nil {
		t.Fatalf("expected init cmd")
	}
	msg := cmd()
	updated, nextCmd := m.Update(msg)
	m = updated.(app.TestModel)
	_ = nextCmd

	m.TestSetRemoteQuery("API_KEY")
	if err := m.TestRunRemoteSearch(context.Background()); err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(m.TestRemoteResults()) == 0 {
		t.Fatalf("expected results")
	}
}
