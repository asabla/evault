package diff

import "evault/src/models"

type Classification struct {
	Category string
	Message  string
}

func Classify(pairs []models.ConfigurationPair) []models.Issue {
	var issues []models.Issue
	for _, pair := range pairs {
		for i := range pair.Keys {
			entry := pair.Keys[i]
			if entry.Presence == "example-only" {
				issues = append(issues, models.Issue{Category: "missing_file", KeyRefs: []string{entry.Key}, Message: "real missing"})
			}
			if entry.RealValueState == "empty" {
				issues = append(issues, models.Issue{Category: "empty_values", KeyRefs: []string{entry.Key}, Message: "empty value"})
			}
			if entry.ExampleValueState == "placeholder" && entry.RealValueState == "placeholder" {
				issues = append(issues, models.Issue{Category: "unchanged_placeholder", KeyRefs: []string{entry.Key}, Message: "placeholder unchanged"})
			}
		}
	}
	return issues
}
