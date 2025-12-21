package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/Azure/azure-sdk-for-go/sdk/security/keyvault/azsecrets"
)

func (p *AzureProvider) PutSecret(ctx context.Context, vault string, name string, value string) error {
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	cred, err := p.credential(ctx)
	if err != nil {
		return fmt.Errorf("put secret credential: %w", err)
	}
	client, err := azsecrets.NewClient(vaultBaseURL(vault), cred, nil)
	if err != nil {
		return fmt.Errorf("put secret client: %w", err)
	}
	_, err = client.SetSecret(ctx, name, azsecrets.SetSecretParameters{Value: &value}, nil)
	if err != nil {
		return fmt.Errorf("put secret: %w", err)
	}
	return nil
}

func (p *AzureProvider) DeleteSecret(ctx context.Context, vault string, name string) error {
	if vault == "" || name == "" {
		return errors.New("vault and name required")
	}
	cred, err := p.credential(ctx)
	if err != nil {
		return fmt.Errorf("delete secret credential: %w", err)
	}
	client, err := azsecrets.NewClient(vaultBaseURL(vault), cred, nil)
	if err != nil {
		return fmt.Errorf("delete secret client: %w", err)
	}
	_, err = client.DeleteSecret(ctx, name, nil)
	if err != nil {
		return fmt.Errorf("delete secret: %w", err)
	}
	return nil
}
