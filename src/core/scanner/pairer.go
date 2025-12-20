package scanner

import (
	"os"
	"path/filepath"
	"strings"

	"evault/src/models"
)

type Pairer struct{}

func NewPairer() *Pairer {
	return &Pairer{}
}

// Pair pairs example and real files based on naming conventions within the same directory.
func (p *Pairer) Pair(examplePaths []string) []models.ConfigurationPair {
	pairs := []models.ConfigurationPair{}
	seen := make(map[string]struct{})
	for _, example := range examplePaths {
		if _, err := os.Stat(example); err != nil {
			continue
		}
		real := realPathFromExample(example)
		format := detectFormat(real)
		if format == "unknown" {
			continue
		}
		if _, ok := seen[example]; ok {
			continue
		}
		pair := models.ConfigurationPair{ExamplePath: example, RealPath: real, Format: format}
		seen[example] = struct{}{}
		pairs = append(pairs, pair)
	}
	return pairs
}

func realPathFromExample(example string) string {
	base := filepath.Base(example)
	dir := filepath.Dir(example)
	switch {
	case strings.HasSuffix(base, ".example.env"):
		return filepath.Join(dir, strings.TrimSuffix(base, ".example.env")+".env")
	case strings.HasSuffix(base, ".env.example"):
		return filepath.Join(dir, strings.TrimSuffix(base, ".env.example")+".env")
	case strings.HasSuffix(base, ".example"):
		return filepath.Join(dir, strings.TrimSuffix(base, ".example"))
	default:
		return example
	}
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
