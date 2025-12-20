package writer

import "evault/src/models"

// BuildPlan derives actions from issues and current pairs.
func BuildPlan(pairs []models.ConfigurationPair) models.ApplyPlan {
	var actions []models.ApplyAction
	for _, pair := range pairs {
		for _, key := range pair.Keys {
			if key.Presence == "example-only" {
				actions = append(actions, models.ApplyAction{Type: "create_file", Key: key.Key})
			}
			if key.RealValueState == "empty" {
				actions = append(actions, models.ApplyAction{Type: "write_value", Key: key.Key, RequiresConfirmation: true})
			}
		}
	}
	return models.ApplyPlan{Actions: actions}
}
