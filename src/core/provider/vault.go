package provider

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hashicorp/vault/api"

	"evault/src/core/matching"
	"evault/src/models"
)

type VaultAuthConfig struct {
	Addr      string
	Token     string
	RoleID    string
	SecretID  string
	Namespace string
}

// VaultProvider implements SecretProvider using HashiCorp Vault.
type VaultProvider struct {
	client    *api.Client
	authState string
	matcher   *matching.Matcher
}

func NewVaultProviderFromEnv(ctx context.Context) (*VaultProvider, error) {
	cfg, err := vaultAuthConfigFromEnv()
	if err != nil {
		return nil, err
	}
	client, authState, err := vaultClient(ctx, cfg)
	if err != nil {
		return nil, err
	}

	return &VaultProvider{client: client, authState: authState, matcher: matching.NewMatcher(0.7)}, nil
}

func vaultAuthConfigFromEnv() (VaultAuthConfig, error) {
	addr := strings.TrimSpace(os.Getenv("VAULT_ADDR"))
	if addr == "" {
		return VaultAuthConfig{}, errors.New("vault address missing: set VAULT_ADDR")
	}

	cfg := VaultAuthConfig{
		Addr:      addr,
		Token:     strings.TrimSpace(os.Getenv("VAULT_TOKEN")),
		RoleID:    strings.TrimSpace(os.Getenv("VAULT_ROLE_ID")),
		SecretID:  strings.TrimSpace(os.Getenv("VAULT_SECRET_ID")),
		Namespace: strings.TrimSpace(os.Getenv("VAULT_NAMESPACE")),
	}
	if cfg.Token == "" {
		if token, err := vaultTokenHelper(); err == nil {
			cfg.Token = token
		}
	}

	return cfg, nil
}

func vaultTokenHelper() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(home, ".vault-token"))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func vaultClient(ctx context.Context, auth VaultAuthConfig) (*api.Client, string, error) {
	config := api.DefaultConfig()
	config.Address = auth.Addr
	config.Timeout = 5 * time.Second

	client, err := api.NewClient(config)
	if err != nil {
		return nil, "", fmt.Errorf("create vault client: %w", err)
	}
	if auth.Namespace != "" {
		client.SetNamespace(auth.Namespace)
	}

	switch {
	case auth.Token != "":
		client.SetToken(auth.Token)
		return client, "token", nil
	case auth.RoleID != "" && auth.SecretID != "":
		login := map[string]any{"role_id": auth.RoleID, "secret_id": auth.SecretID}
		secret, err := client.Logical().WriteWithContext(ctx, "auth/approle/login", login)
		if err != nil {
			return nil, "", fmt.Errorf("vault approle login failed: %w", err)
		}
		if secret == nil || secret.Auth == nil || secret.Auth.ClientToken == "" {
			return nil, "", errors.New("vault approle login token missing")
		}
		client.SetToken(secret.Auth.ClientToken)
		return client, "approle", nil
	default:
		return nil, "", errors.New("vault token missing: set VAULT_TOKEN or VAULT_ROLE_ID and VAULT_SECRET_ID")
	}
}

// VaultAvailability checks if Vault appears usable in the current environment.
// It never reads secrets.
func VaultAvailability(ctx context.Context) (available bool, reason string, warnings []string, err error) {
	auth, err := vaultAuthConfigFromEnv()
	if err != nil {
		return false, err.Error(), nil, nil
	}

	client, _, err := vaultClient(ctx, auth)
	if err != nil {
		return false, err.Error(), nil, nil
	}

	health, err := client.Sys().HealthWithContext(ctx)
	if err != nil {
		return false, "vault unreachable", nil, err
	}
	if health.Sealed {
		return false, "vault is sealed", nil, nil
	}
	return true, "", nil, nil
}

func (p *VaultProvider) ListVaults(ctx context.Context) ([]models.VaultDescriptor, error) {
	mounts, err := p.client.Sys().ListMountsWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list vault mounts: %w", err)
	}

	paths := make([]string, 0, len(mounts))
	for mountPath, mount := range mounts {
		if mount == nil {
			continue
		}
		if mount.Type != "kv" {
			continue
		}
		paths = append(paths, ensureTrailingSlash(mountPath))
	}
	sort.Strings(paths)

	out := make([]models.VaultDescriptor, 0, len(paths))
	for _, mountPath := range paths {
		out = append(out, models.VaultDescriptor{
			Name:       mountPath,
			AuthState:  p.authState,
			Accessible: true,
		})
	}
	return out, nil
}

func (p *VaultProvider) SearchSecrets(ctx context.Context, vault string, query string, threshold float64) ([]models.SecretSuggestion, error) {
	if vault == "" {
		return nil, errors.New("vault required")
	}
	if query == "" {
		return nil, errors.New("query required")
	}

	keys, err := p.listKVKeys(ctx, vault)
	if err != nil {
		return nil, fmt.Errorf("list vault secrets: %w", err)
	}

	cands := make([]models.SuggestionCandidate, 0, len(keys)+1)
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		cands = append(cands, models.SuggestionCandidate{
			SecretName: key,
			VaultName:  vault,
			Score:      p.matcher.Score(query, key),
			Reason:     "list",
		})
	}
	cands = append(cands, models.SuggestionCandidate{SecretName: query, VaultName: vault, Score: 1.0, Reason: "fallback"})

	filtered := Suggest(cands, threshold)
	return []models.SecretSuggestion{{ConfigKey: query, Candidates: filtered}}, nil
}

func (p *VaultProvider) FetchSecret(ctx context.Context, vault string, name string) (string, error) {
	if vault == "" || name == "" {
		return "", errors.New("vault and name required")
	}

	path := strings.TrimSuffix(vault, "/") + "/data/" + strings.TrimPrefix(name, "/")
	secret, err := p.client.Logical().ReadWithContext(ctx, path)
	if err != nil {
		return "", fmt.Errorf("read vault secret: %w", err)
	}
	if secret == nil {
		return "", errors.New("secret not found")
	}

	dataObj, ok := secret.Data["data"].(map[string]any)
	if !ok || len(dataObj) == 0 {
		return "", errors.New("secret has no data")
	}
	if val, ok := dataObj["value"].(string); ok {
		return val, nil
	}
	if len(dataObj) == 1 {
		for _, v := range dataObj {
			if s, ok := v.(string); ok {
				return s, nil
			}
		}
	}
	return "", errors.New("secret value not a string")
}

func (p *VaultProvider) listKVKeys(ctx context.Context, mount string) ([]string, error) {
	mount = ensureTrailingSlash(mount)

	info, err := p.client.Sys().ListMountsWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("list vault mounts: %w", err)
	}
	mountInfo, ok := info[mount]
	if !ok {
		mountInfo, ok = info[strings.TrimSuffix(mount, "/")]
	}
	if !ok || mountInfo == nil {
		return nil, errors.New("unknown mount")
	}
	if mountInfo.Type != "kv" {
		return nil, errors.New("mount is not kv")
	}

	version := ""
	if mountInfo.Options != nil {
		version = mountInfo.Options["version"]
	}
	if version != "2" {
		return []string{}, nil
	}

	secret, err := p.client.Logical().ListWithContext(ctx, strings.TrimSuffix(mount, "/")+"/metadata")
	if err != nil {
		return nil, err
	}
	if secret == nil {
		return []string{}, nil
	}
	keysRaw, ok := secret.Data["keys"].([]any)
	if !ok {
		return []string{}, nil
	}
	keys := make([]string, 0, len(keysRaw))
	for _, k := range keysRaw {
		if s, ok := k.(string); ok {
			keys = append(keys, s)
		}
	}
	sort.Strings(keys)
	return keys, nil
}

func ensureTrailingSlash(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasSuffix(path, "/") {
		return path
	}
	return path + "/"
}
