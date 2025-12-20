package scanner

import (
	"encoding/json"
	"strings"

	"evault/src/models"
)

type Formatter struct{}

func NewFormatter() *Formatter {
	return &Formatter{}
}

func (f *Formatter) ToJSON(pairs []models.ConfigurationPair) ([]byte, error) {
	return json.MarshalIndent(pairs, "", "  ")
}

func (f *Formatter) ToTable(pairs []models.ConfigurationPair) (string, error) {
	var b strings.Builder
	b.WriteString("KEY\tSTATUS\n")
	for _, p := range pairs {
		for _, k := range p.Keys {
			b.WriteString(k.Key)
			b.WriteString("\t")
			b.WriteString(k.RealValueState)
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}
