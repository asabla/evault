package app

import (
	"context"
	"errors"
	"fmt"
	"os"

	"evault/src/core/provider"
)

const (
	remoteActionKindPut    remoteActionKind = "put"
	remoteActionKindDelete remoteActionKind = "delete"
)

func canWriteSecrets(p provider.SecretProvider) bool {
	_, ok := p.(provider.SecretWriter)
	return ok
}

func putValueFromEnv() (string, error) {
	value := os.Getenv("EVAULT_TUI_PUT_VALUE")
	if value == "" {
		return "", errors.New("secret value missing (set EVAULT_TUI_PUT_VALUE)")
	}
	return value, nil
}

func putSelectedSecret(ctx context.Context, prov provider.SecretProvider, state RemoteModeState) error {
	writer, ok := prov.(provider.SecretWriter)
	if !ok {
		return errors.New("provider does not support write actions")
	}
	selected, err := selectedRemoteKey(state)
	if err != nil {
		return err
	}
	value, err := putValueFromEnv()
	if err != nil {
		return err
	}
	if err := writer.PutSecret(ctx, selected.VaultName, selected.SecretName, value); err != nil {
		return fmt.Errorf("put secret: %w", err)
	}
	return nil
}

func deleteSelectedSecret(ctx context.Context, prov provider.SecretProvider, state RemoteModeState) error {
	writer, ok := prov.(provider.SecretWriter)
	if !ok {
		return errors.New("provider does not support write actions")
	}
	selected, err := selectedRemoteKey(state)
	if err != nil {
		return err
	}
	if err := writer.DeleteSecret(ctx, selected.VaultName, selected.SecretName); err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	return nil
}
