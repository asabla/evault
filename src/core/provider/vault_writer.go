package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func (p *VaultProvider) PutSecret(ctx context.Context, vault string, name string, value string) error {
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	mount := ensureTrailingSlash(vault)
	path := strings.TrimSuffix(mount, "/") + "/data/" + strings.TrimPrefix(name, "/")
	_, err := p.client.Logical().WriteWithContext(ctx, path, map[string]interface{}{
		"data": map[string]interface{}{
			"value": value,
		},
	})
	if err != nil {
		return fmt.Errorf("put secret: %w", err)
	}
	return nil
}

func (p *VaultProvider) DeleteSecret(ctx context.Context, vault string, name string) error {
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	mount := ensureTrailingSlash(vault)
	path := strings.TrimSuffix(mount, "/") + "/metadata/" + strings.TrimPrefix(name, "/")
	_, err := p.client.Logical().DeleteWithContext(ctx, path)
	if err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	return nil
}
