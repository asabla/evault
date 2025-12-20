package diff

import (
	"sort"

	"evault/src/models"
)

type Classification struct {
	Category string
	Message  string
}

func Classify(pairs []models.ConfigurationPair) []models.Issue {
	var issues []models.Issue
	index := 0
	for _, pair := range pairs {
		for i := range pair.Keys {
			entry := pair.Keys[i]
			if entry.Presence == "example-only" {
				issues = append(issues, models.Issue{Category: "missing_file", KeyRefs: []string{entry.Key}, Message: "real missing", DeterministicOrderIndex: index})
				index++
			}
			if entry.RealValueState == "empty" {
				issues = append(issues, models.Issue{Category: "empty_values", KeyRefs: []string{entry.Key}, Message: "empty value", DeterministicOrderIndex: index})
				index++
			}
			if entry.ExampleValueState == "placeholder" && entry.RealValueState == "placeholder" {
				issues = append(issues, models.Issue{Category: "unchanged_placeholder", KeyRefs: []string{entry.Key}, Message: "placeholder unchanged", DeterministicOrderIndex: index})
				index++
			}
		}
	}
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].Category == issues[j].Category {
			return issues[i].DeterministicOrderIndex < issues[j].DeterministicOrderIndex
		}
		return issues[i].Category < issues[j].Category
	})
	return issues
}
