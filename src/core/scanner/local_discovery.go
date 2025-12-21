package scanner

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"

	"evault/src/models"
)

// DiscoverLocalConfigFiles walks root and returns deterministically sorted
// supported config files.
//
// It ignores `.git/` and `.backup/` directories.
func DiscoverLocalConfigFiles(root string) ([]models.LocalConfigFile, error) {
	var files []models.LocalConfigFile
	root = filepath.Clean(root)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			switch d.Name() {
			case ".git", ".backup":
				return filepath.SkipDir
			default:
				return nil
			}
		}

		format := detectLocalFormat(d.Name())
		if format == "unknown" {
			return nil
		}

		scope := "other"
		nameLower := strings.ToLower(d.Name())
		switch {
		case strings.Contains(nameLower, ".example"):
			scope = "example"
		case strings.HasSuffix(nameLower, ".env") || strings.HasSuffix(nameLower, ".json") || strings.HasSuffix(nameLower, ".yaml") || strings.HasSuffix(nameLower, ".yml"):
			scope = "real"
		}

		files = append(files, models.LocalConfigFile{Path: filepath.Clean(path), Format: format, Scope: scope})
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.SliceStable(files, func(i, j int) bool {
		if files[i].Path == files[j].Path {
			return files[i].Format < files[j].Format
		}
		return files[i].Path < files[j].Path
	})

	return files, nil
}

func detectLocalFormat(fileName string) string {
	nameLower := strings.ToLower(fileName)
	switch {
	case strings.HasSuffix(nameLower, ".env"):
		return "env"
	case strings.HasSuffix(nameLower, ".json"):
		return "json"
	case strings.HasSuffix(nameLower, ".yaml"), strings.HasSuffix(nameLower, ".yml"):
		return "yaml"
	case strings.HasSuffix(nameLower, ".env.example"), strings.HasSuffix(nameLower, ".example.env"):
		return "env"
	case strings.HasSuffix(nameLower, ".json.example"), strings.HasSuffix(nameLower, ".example.json"):
		return "json"
	case strings.HasSuffix(nameLower, ".yaml.example"), strings.HasSuffix(nameLower, ".yml.example"), strings.HasSuffix(nameLower, ".example.yaml"), strings.HasSuffix(nameLower, ".example.yml"):
		return "yaml"
	default:
		return "unknown"
	}
}
