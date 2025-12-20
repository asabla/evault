# Quickstart: Vault Provider Selection + HashiCorp Vault

This feature adds HashiCorp Vault as a supported secrets provider, and introduces provider selection behavior:

- Default selection mode is **auto**.
- In **auto** mode the tool detects which providers are usable and:
  - auto-selects if exactly one is usable
  - prompts the user if multiple are usable
  - fails with an actionable message if none are usable
- Users can explicitly select a provider for deterministic automation.

## Prerequisites

### HashiCorp Vault

- You have access to a running HashiCorp Vault server.
- You have credentials that allow reading the secrets you intend to sync.

Common environment configuration:

- `VAULT_ADDR`: Vault server address.
- `VAULT_TOKEN`: Token used for authentication.

Optional automation configuration (AppRole):

- `VAULT_ROLE_ID`
- `VAULT_SECRET_ID`

## Example workflows

### 1) Auto-detect provider (interactive when needed)

- Run a command that requires secrets without specifying a provider.
- If both Azure Key Vault and HashiCorp Vault are usable, you are prompted to pick one.

### 2) Explicitly select HashiCorp Vault

- Run the same command but explicitly select the provider.
- Expected behavior: no provider selection prompt.

### 3) Verify provider detection

- Use the provider discovery output to see:
  - which providers are detected as usable
  - which providers are not usable, and why

## Troubleshooting

- If Vault is unreachable: verify `VAULT_ADDR` and network connectivity.
- If authentication fails: verify `VAULT_TOKEN` (or AppRole configuration).
- If listing/search is denied: your Vault policy may allow direct reads but not listing; suggestions may be limited even though direct secret sync can still work when the secret names are known.
