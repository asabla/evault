package models

import "time"

// LocalConfigFile is a discovered configuration file under a root directory.
// It must never embed secret values.
type LocalConfigFile struct {
	Path   string
	Format string
	Scope  string
}

// LocalKey is a key/path discovered in a local config file.
// It must never include the key's actual value.
type LocalKey struct {
	Key        string
	Presence   string
	ValueState string
	FilePath   string
}

// RemoteKey is a remote secret/key identifier and safe metadata.
// It must never include secret values.
type RemoteKey struct {
	VaultName  string
	SecretName string
	Score      float64
	Reason     string
	Version    string
	CreatedAt  *time.Time
	UpdatedAt  *time.Time
}

// TUIConfig configures the interactive TUI.
type TUIConfig struct {
	Mode         string
	RootDir      string
	Provider     string
	VaultScope   string
	Threshold    float64
	Smoke        bool
	EnableWrites bool
}
