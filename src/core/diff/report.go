package diff

import "evault/src/models"

type Report struct {
	Pairs  []models.ConfigurationPair
	Issues []models.Issue
}

func BuildReport(pairs []models.ConfigurationPair) Report {
	issues := Classify(pairs)
	return Report{Pairs: pairs, Issues: issues}
}
