package diff

import "evault/src/models"

type Report struct {
	Pairs []models.ConfigurationPair
}

func BuildReport(pairs []models.ConfigurationPair) Report {
	return Report{Pairs: pairs}
}
