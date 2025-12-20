package writer

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"evault/src/models"
)

// PlanRequest wraps ApplyPlan with options.
type PlanRequest struct {
	Plan   models.ApplyPlan
	Safety SafetyOptions
}

func Execute(req PlanRequest) error {
	if err := ValidateSafety(req.Safety); err != nil {
		return err
	}
	if req.Plan.DryRun || req.Safety.DryRun {
		return nil
	}
	for _, action := range req.Plan.Actions {
		if err := EnsureWritable(action.TargetPath); err != nil {
			return err
		}
		switch action.Type {
		case "create_file":
			if err := PromptConfirmation("create file", req.Safety.Confirm); err != nil {
				return err
			}
			if err := ensureParent(action.TargetPath); err != nil {
				return err
			}
			if action.BackupPath != "" {
				if _, err := BackupFile(action.TargetPath, filepath.Dir(action.BackupPath)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			if err := os.WriteFile(action.TargetPath, []byte(""), 0o644); err != nil {
				return err
			}
		case "write_value":
			if err := PromptConfirmation("write value", req.Safety.Confirm); err != nil {
				return err
			}
			if err := ensureParent(action.TargetPath); err != nil {
				return err
			}
			if action.BackupPath != "" {
				if _, err := BackupFile(action.TargetPath, filepath.Dir(action.BackupPath)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
			}
			if err := os.WriteFile(action.TargetPath, []byte(action.ToState), 0o644); err != nil {
				return err
			}
		default:
			return errors.New("unsupported action")
		}
	}
	return nil
}

func ensureParent(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
