package writer

import (
	"errors"
	"os"

	"evault/src/models"
)

// PlanRequest wraps ApplyPlan with options.
type PlanRequest struct {
	Plan   models.ApplyPlan
	DryRun bool
}

func Execute(req PlanRequest) error {
	if req.DryRun {
		return nil
	}
	for _, action := range req.Plan.Actions {
		switch action.Type {
		case "create_file":
			if action.TargetPath == "" {
				return errors.New("missing target path")
			}
			if err := os.WriteFile(action.TargetPath, []byte(""), 0o644); err != nil {
				return err
			}
		case "write_value":
			if action.TargetPath == "" {
				return errors.New("missing target path")
			}
			if err := os.WriteFile(action.TargetPath, []byte(action.ToState), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}
