package scanner

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"evault/src/core/diff"
	"evault/src/core/parser"
)

// Scan walks for example configs under root and produces a diff report.
func Scan(root string) (diff.Report, error) {
	examples, err := findExamples(root)
	if err != nil {
		return diff.Report{}, err
	}

	sort.Strings(examples)
	pairs := NewPairer().Pair(examples)
	ldr := parser.NewLoader()
	for i := range pairs {
		pair := pairs[i]
		exampleData, _ := os.ReadFile(pair.ExamplePath)
		realData, _ := os.ReadFile(pair.RealPath)
		loaded, err := ldr.Load(pair, exampleData, realData)
		if err != nil {
			return diff.Report{}, err
		}
		pairs[i] = loaded
	}
	return diff.BuildReport(pairs), nil
}

func findExamples(root string) ([]string, error) {
	var examples []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		name := d.Name()
		if strings.Contains(name, ".example") {
			examples = append(examples, path)
		}
		return nil
	})
	return examples, err
}
