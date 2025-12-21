package parser

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"evault/src/models"
)

// ExtractLocalKeys extracts safe key metadata from the given config file.
//
// It may read an inferred example/real counterpart if present, but never
// returns secret values.
func ExtractLocalKeys(path string, format string) ([]models.LocalKey, error) {
	path = filepath.Clean(path)
	format = strings.ToLower(strings.TrimSpace(format))
	if format == "" || format == "unknown" {
		format = detectPathFormat(path)
	}
	if format == "unknown" {
		return nil, errors.New("unsupported format")
	}

	examplePath, realPath := inferExampleAndRealPaths(path)
	exampleData, _ := os.ReadFile(examplePath)
	realData, _ := os.ReadFile(realPath)

	pair := models.ConfigurationPair{ExamplePath: examplePath, RealPath: realPath, Format: format}
	loaded, err := NewLoader().Load(pair, exampleData, realData)
	if err != nil {
		return nil, err
	}

	selectedIsExample := strings.Contains(strings.ToLower(filepath.Base(path)), ".example")
	keys := make([]models.LocalKey, 0, len(loaded.Keys))
	for _, entry := range loaded.Keys {
		valueState := entry.RealValueState
		if selectedIsExample {
			valueState = entry.ExampleValueState
		}
		keys = append(keys, models.LocalKey{
			Key:        entry.Key,
			Presence:   entry.Presence,
			ValueState: valueState,
			FilePath:   path,
		})
	}
	return keys, nil
}

func detectPathFormat(path string) string {
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".env"), strings.HasSuffix(lower, ".env.example"), strings.HasSuffix(lower, ".example.env"):
		return "env"
	case strings.HasSuffix(lower, ".json"), strings.HasSuffix(lower, ".json.example"), strings.HasSuffix(lower, ".example.json"):
		return "json"
	case strings.HasSuffix(lower, ".yaml"), strings.HasSuffix(lower, ".yml"), strings.HasSuffix(lower, ".yaml.example"), strings.HasSuffix(lower, ".yml.example"), strings.HasSuffix(lower, ".example.yaml"), strings.HasSuffix(lower, ".example.yml"):
		return "yaml"
	default:
		return "unknown"
	}
}

func inferExampleAndRealPaths(path string) (string, string) {
	base := filepath.Base(path)
	dir := filepath.Dir(path)
	lower := strings.ToLower(base)

	// File is an example; infer the real file.
	switch {
	case strings.HasSuffix(lower, ".example.env"):
		real := strings.TrimSuffix(base, ".example.env") + ".env"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".env.example"):
		real := strings.TrimSuffix(base, ".env.example") + ".env"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".example.json"):
		real := strings.TrimSuffix(base, ".example.json") + ".json"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".json.example"):
		real := strings.TrimSuffix(base, ".json.example") + ".json"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".example.yaml"):
		real := strings.TrimSuffix(base, ".example.yaml") + ".yaml"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".yaml.example"):
		real := strings.TrimSuffix(base, ".yaml.example") + ".yaml"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".example.yml"):
		real := strings.TrimSuffix(base, ".example.yml") + ".yml"
		return path, filepath.Join(dir, real)
	case strings.HasSuffix(lower, ".yml.example"):
		real := strings.TrimSuffix(base, ".yml.example") + ".yml"
		return path, filepath.Join(dir, real)
	}

	// File is real; infer the example file if present (pick the first existing one).
	candidates := []string{
		base + ".example",
		strings.TrimSuffix(base, filepath.Ext(base)) + ".example" + filepath.Ext(base),
		strings.TrimSuffix(base, filepath.Ext(base)) + filepath.Ext(base) + ".example",
	}
	for _, cand := range candidates {
		candidatePath := filepath.Join(dir, cand)
		if _, err := os.Stat(candidatePath); err == nil {
			return candidatePath, path
		}
	}

	// No example found; treat as single real file.
	return "", path
}
