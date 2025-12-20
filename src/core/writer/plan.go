package writer

import (
	"evault/src/models"
)

// BuildPlan derives actions from pairs and detected states.
func BuildPlan(pairs []models.ConfigurationPair) models.ApplyPlan {
	var actions []models.ApplyAction
	for _, pair := range pairs {
		target := pair.RealPath
		if target == "" {
			target = pair.ExamplePath
			if len(pair.ExamplePath) > len(".example") {
				target = pair.ExamplePath[:len(pair.ExamplePath)-len(".example")]
			}
		}
		for _, key := range pair.Keys {
			switch {
			case key.Presence == "example-only":
				actions = append(actions, models.ApplyAction{
					Type:                 "create_file",
					Key:                  key.Key,
					ToState:              "missing",
					FromState:            "missing",
					RequiresConfirmation: true,
					HashedComparison:     key.HashPrefix,
					TargetPath:           target,
				})
			case key.RealValueState == "placeholder" && key.ExampleValueState == "value":
				actions = append(actions, models.ApplyAction{
					Type:                 "write_value",
					Key:                  key.Key,
					FromState:            "placeholder",
					ToState:              "value",
					RequiresConfirmation: true,
					HashedComparison:     key.HashPrefix,
					TargetPath:           target,
				})
			case key.RealValueState == "empty" && key.ExampleValueState != "empty":
				actions = append(actions, models.ApplyAction{
					Type:                 "write_value",
					Key:                  key.Key,
					FromState:            "empty",
					ToState:              key.ExampleValueState,
					RequiresConfirmation: true,
					HashedComparison:     key.HashPrefix,
					TargetPath:           target,
				})
			}
		}
	}

	return models.ApplyPlan{Actions: actions, DryRun: true}
}
