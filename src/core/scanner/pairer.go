package scanner

import (
	"path/filepath"
	"strings"

	"evault/src/models"
)

type Pairer struct{}

func NewPairer() *Pairer {
	return &Pairer{}
}

// Pair pairs example and real files based on naming conventions within same directory.
func (p *Pairer) Pair(paths []string) []models.ConfigurationPair {
	pairs := []models.ConfigurationPair{}
	index := make(map[string]string)
	for _, path := range paths {
		base := filepath.Base(path)
		if strings.Contains(base, ".example") || strings.HasSuffix(base, ".example") || strings.HasSuffix(base, ".example.env") {
			key := strings.TrimSuffix(path, ".example")
			index[key] = path
		}
	}
	for realCandidate, example := range index {
		format := detectFormat(realCandidate)
		pairs = append(pairs, models.ConfigurationPair{
			ExamplePath: example,
			RealPath:    realCandidate,
			Format:      format,
		})
	}
	return pairs
}

func detectFormat(path string) string {
	switch {
	case strings.HasSuffix(path, ".env"):
		return "env"
	case strings.HasSuffix(path, ".json"):
		return "json"
	case strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml"):
		return "yaml"
	default:
		return "unknown"
	}
}
