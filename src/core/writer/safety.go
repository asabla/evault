package writer

import (
	"errors"
	"fmt"
	"os"
)

type SafetyOptions struct {
	DryRun     bool
	BackupPath string
	Confirm    bool
}

// ValidateSafety ensures flags are coherent (e.g., confirmations required if not dry-run).
func ValidateSafety(opts SafetyOptions) error {
	if !opts.DryRun && !opts.Confirm {
		return errors.New("confirmation required when not in dry-run")
	}
	return nil
}

func PromptConfirmation(message string, confirm bool) error {
	if confirm {
		return nil
	}
	return fmt.Errorf("confirmation declined: %s", message)
}

func EnsureWritable(path string) error {
	if path == "" {
		return errors.New("target path required")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	if info.IsDir() {
		return fmt.Errorf("target path %s is a directory", path)
	}
	return nil
}
