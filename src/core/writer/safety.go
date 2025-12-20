package writer

type SafetyOptions struct {
	DryRun     bool
	BackupPath string
	Confirm    bool
}

func EnsureSafety(opts SafetyOptions) error {
	return nil
}
