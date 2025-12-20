package writer

import (
	"evault/src/models"
)

// BuildPlan derives actions from issues and current pairs.
func BuildPlan(pairs []models.ConfigurationPair) models.ApplyPlan {
	var actions []models.ApplyAction
	for _, pair := range pairs {
		target := pair.RealPath
		if target == "" {
			target = pair.ExamplePath[:len(pair.ExamplePath)-len(".example")]
		}
		for _, key := range pair.Keys {
			if key.Presence == "example-only" {
				actions = append(actions, models.ApplyAction{Type: "create_file", Key: key.Key, ToState: "", RequiresConfirmation: true, FromState: "missing", HashedComparison: key.HashPrefix, TargetPath: target})
			}
			if key.RealValueState == "empty" {
				actions = append(actions, models.ApplyAction{Type: "write_value", Key: key.Key, ToState: key.ExampleValueState, FromState: "empty", RequiresConfirmation: true, TargetPath: target})
			}
		}
	}
	return models.ApplyPlan{Actions: actions, DryRun: true}
}
