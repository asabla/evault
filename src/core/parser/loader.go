package parser

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"evault/src/models"
	"gopkg.in/yaml.v3"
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
		return l.loadYAML(pair, exampleData, realData)
	default:
		return pair, errors.New("unsupported format")
	}
}

func (l *Loader) loadEnv(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	example := parseEnv(exampleData)
	real := parseEnv(realData)
	return l.buildEntries(pair, example, real), nil
}

func (l *Loader) loadJSON(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	example := parseJSONFlat(exampleData)
	real := parseJSONFlat(realData)
	return l.buildEntries(pair, example, real), nil
}

func (l *Loader) loadYAML(pair models.ConfigurationPair, exampleData, realData []byte) (models.ConfigurationPair, error) {
	example := parseYAMLFlat(exampleData)
	real := parseYAMLFlat(realData)
	return l.buildEntries(pair, example, real), nil
}

func (l *Loader) buildEntries(pair models.ConfigurationPair, example, real map[string]string) models.ConfigurationPair {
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
	return pair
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
	var raw interface{}
	_ = json.Unmarshal(data, &raw)
	return flattenGeneric(raw)
}

func parseYAMLFlat(data []byte) map[string]string {
	var raw interface{}
	_ = yaml.Unmarshal(data, &raw)
	return flattenGeneric(raw)
}

func flattenGeneric(v interface{}) map[string]string {
	out := make(map[string]string)
	flattenInto(out, "", v)
	return out
}

func flattenInto(out map[string]string, prefix string, v interface{}) {
	switch t := v.(type) {
	case map[string]interface{}:
		for k, val := range t {
			next := k
			if prefix != "" {
				next = prefix + "." + k
			}
			flattenInto(out, next, val)
		}
	case map[interface{}]interface{}:
		for k, val := range t {
			keyStr := fmt.Sprintf("%v", k)
			next := keyStr
			if prefix != "" {
				next = prefix + "." + keyStr
			}
			flattenInto(out, next, val)
		}
	case []interface{}:
		for idx, val := range t {
			childPrefix := prefix
			if childPrefix == "" {
				childPrefix = fmt.Sprintf("[%d]", idx)
			} else {
				childPrefix = fmt.Sprintf("%s[%d]", prefix, idx)
			}
			flattenInto(out, childPrefix, val)
		}
	default:
		if prefix == "" {
			return
		}
		out[prefix] = toString(t)
	}
}

func toString(v interface{}) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%f", t), "0"), ".")
	case int:
		return fmt.Sprintf("%d", t)
	case int64:
		return fmt.Sprintf("%d", t)
	case bool:
		if t {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", t)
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
	sort.Strings(out)
	return out
}
