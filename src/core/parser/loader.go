package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"evault/src/models"
)

// Loader reads config files and normalizes into ConfigurationPair with keyed entries.
type Loader struct{}

func NewLoader() *Loader {
	return &Loader{}
}

// Load processes a pair by format and fills KeyEntry slices with placeholder/empty detection.
func (l *Loader) Load(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	switch pair.Format {
	case "env":
		return l.loadEnv(pair, exampleData, realData)
	case "json":
		return l.loadJSON(pair, exampleData, realData)
	case "yaml":
		return pair, errors.New("yaml not implemented")
	default:
		return pair, errors.New("unsupported format")
	}
}

func (l *Loader) loadEnv(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	example := parseEnv(exampleData)
	real := parseEnv(realData)
	keys := unionKeys(example, real)
	for _, k := range keys {
		exVal, exOK := example[k]
		reVal, reOK := real[k]
		entry := models.KeyEntry{Key: k}
		setPresence(&entry, exOK, reOK)
		entry.ExampleValueState = valueState(exVal)
		entry.RealValueState = valueState(reVal)
		pair.Keys = append(pair.Keys, entry)
	}
	sort.Slice(pair.Keys, func(i, j int) bool { return pair.Keys[i].Key < pair.Keys[j].Key })
	return pair, nil
}

func (l *Loader) loadJSON(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	example := parseJSONFlat(exampleData)
	real := parseJSONFlat(realData)
	keys := unionKeys(example, real)
	for _, k := range keys {
		exVal, exOK := example[k]
		reVal, reOK := real[k]
		entry := models.KeyEntry{Key: k}
		setPresence(&entry, exOK, reOK)
		entry.ExampleValueState = valueState(exVal)
		entry.RealValueState = valueState(reVal)
		pair.Keys = append(pair.Keys, entry)
	}
	sort.Slice(pair.Keys, func(i, j int) bool { return pair.Keys[i].Key < pair.Keys[j].Key })
	return pair, nil
}

func setPresence(entry *models.KeyEntry, exOK, reOK bool) {
	switch {
	case exOK && !reOK:
		entry.Presence = "example-only"
	case !exOK && reOK:
		entry.Presence = "real-only"
	default:
		entry.Presence = "both"
	}
}

func parseEnv(data []byte) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		result[strings.TrimSpace(parts[0])] = parts[1]
	}
	return result
}

func parseJSONFlat(data []byte) map[string]string {
	result := make(map[string]string)
	var m map[string]interface{}
	_ = json.Unmarshal(data, &m)
	for k, v := range m {
		result[k] = toString(v)
	}
	return result
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%f", t), "0"), ".")
	default:
		return ""
	}
}

func valueState(val string) string {
	trimmed := strings.TrimSpace(val)
	switch {
	case trimmed == "":
		return "empty"
	case strings.EqualFold(trimmed, "changeme"):
		return "placeholder"
	default:
		return "value"
	}
}

func unionKeys(a, b map[string]string) []string {
	keys := make(map[string]struct{})
	for k := range a {
		keys[k] = struct{}{}
	}
	for k := range b {
		keys[k] = struct{}{}
	}
	out := make([]string, 0, len(keys))
	for k := range keys {
		out = append(out, k)
	}
	return out
}
