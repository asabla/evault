package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type environmentsFile struct {
	Environments []string `json:"environments"`
}

// LoadEnvironments loads optional environment names from `.evault/environments.json`
// under the provided root directory.
//
// If the file does not exist, it returns an empty slice and nil error.
func LoadEnvironments(rootDir string) ([]string, error) {
	if rootDir == "" {
		rootDir = "."
	}
	path := filepath.Join(rootDir, ".evault", "environments.json")

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read environments file: %w", err)
	}

	var cfg environmentsFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse environments file: %w", err)
	}

	envs := make([]string, 0, len(cfg.Environments))
	seen := make(map[string]struct{}, len(cfg.Environments))
	for _, raw := range cfg.Environments {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		envs = append(envs, name)
	}
	if len(envs) == 0 {
		return nil, nil
	}

	sort.Strings(envs)
	return envs, nil
}
