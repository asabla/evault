package writer

import (
	"os"
)

func Execute(plan PlanRequest) error {
	if plan.DryRun {
		return nil
	}
	for _, action := range plan.Plan.Actions {
		switch action.Type {
		case "create_file":
			if err := os.WriteFile(action.TargetPath, []byte(""), 0o644); err != nil {
				return err
			}
		case "write_value":
			if err := os.WriteFile(action.TargetPath, []byte(action.ToState), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// PlanRequest wraps ApplyPlan with options.
type PlanRequest struct {
	Plan   models.ApplyPlan
	DryRun bool
}
