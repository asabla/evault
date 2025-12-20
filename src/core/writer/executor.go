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

type appliedAction struct {
	target    string
	backup    string
	created   bool
	hadBackup bool
}

func Execute(req PlanRequest) error {
	if err := ValidateSafety(req.Safety); err != nil {
		return err
	}
	if req.Plan.DryRun || req.Safety.DryRun {
		return nil
	}

	var applied []appliedAction

	for _, action := range req.Plan.Actions {
		if err := EnsureWritable(action.TargetPath); err != nil {
			rollback(applied)
			return err
		}
		backupDir := filepath.Join(filepath.Dir(action.TargetPath), ".backup")
		if action.BackupPath != "" {
			backupDir = filepath.Dir(action.BackupPath)
		}

		switch action.Type {
		case "create_file":
			if err := PromptConfirmation("create file", req.Safety.Confirm); err != nil {
				rollback(applied)
				return err
			}
			if err := ensureParent(action.TargetPath); err != nil {
				rollback(applied)
				return err
			}
			hadBackup := false
			if _, err := BackupFile(action.TargetPath, backupDir); err == nil {
				hadBackup = true
			} else if !errors.Is(err, fs.ErrNotExist) {
				rollback(applied)
				return err
			}
			if err := os.WriteFile(action.TargetPath, []byte(""), 0o644); err != nil {
				rollback(applied)
				return err
			}
			applied = append(applied, appliedAction{target: action.TargetPath, backup: filepath.Join(backupDir, filepath.Base(action.TargetPath)), created: true, hadBackup: hadBackup})
		case "write_value":
			if err := PromptConfirmation("write value", req.Safety.Confirm); err != nil {
				rollback(applied)
				return err
			}
			if err := ensureParent(action.TargetPath); err != nil {
				rollback(applied)
				return err
			}
			hadBackup := false
			if _, err := BackupFile(action.TargetPath, backupDir); err == nil {
				hadBackup = true
			} else if !errors.Is(err, fs.ErrNotExist) {
				rollback(applied)
				return err
			}
			if err := os.WriteFile(action.TargetPath, []byte(action.ToState), 0o644); err != nil {
				rollback(applied)
				return err
			}
			applied = append(applied, appliedAction{target: action.TargetPath, backup: filepath.Join(backupDir, filepath.Base(action.TargetPath)), created: false, hadBackup: hadBackup})
		default:
			rollback(applied)
			return errors.New("unsupported action")
		}
	}
	return nil
}

func rollback(applied []appliedAction) {
	for i := len(applied) - 1; i >= 0; i-- {
		a := applied[i]
		if a.hadBackup {
			_ = RestoreFile(a.backup, a.target)
		} else if a.created {
			_ = os.Remove(a.target)
		}
	}
}

func ensureParent(path string) error {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
