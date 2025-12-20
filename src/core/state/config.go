package state

type Config struct {
	LogLevel           string
	RedactValues       bool
	DefaultDryRun      bool
	BackupEnabled      bool
	ConfirmationPrompt bool
}

func DefaultConfig() Config {
	return Config{
		LogLevel:           "info",
		RedactValues:       true,
		DefaultDryRun:      true,
		BackupEnabled:      true,
		ConfirmationPrompt: true,
	}
}
