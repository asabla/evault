package scanner

import "evault/src/models"

type Formatter struct{}

func NewFormatter() *Formatter {
	return &Formatter{}
}

func (f *Formatter) ToJSON(pairs []models.ConfigurationPair) ([]byte, error) {
	return []byte("{}"), nil
}

func (f *Formatter) ToTable(pairs []models.ConfigurationPair) (string, error) {
	return "", nil
}
