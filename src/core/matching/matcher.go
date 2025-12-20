package matching

import (
	"strings"
)

type Matcher struct {
	Threshold float64
}

func NewMatcher(threshold float64) *Matcher {
	return &Matcher{Threshold: threshold}
}

// Score returns a similarity score using token overlap and simple prefix/contains heuristics.
func (m *Matcher) Score(candidate string, target string) float64 {
	c := normalize(candidate)
	t := normalize(target)
	if c == "" || t == "" {
		return 0.0
	}

	if c == t {
		return 1.0
	}

	tokenScore := jaccard(tokens(c), tokens(t))
	prefixScore := 0.0
	if strings.HasPrefix(c, t) || strings.HasPrefix(t, c) {
		prefixScore = 0.9
	}
	containScore := 0.0
	if strings.Contains(c, t) || strings.Contains(t, c) {
		containScore = 0.75
	}

	// Blend scores, preferring strong prefix matches, then token overlap.
	score := max(prefixScore, containScore)
	if score < tokenScore {
		score = tokenScore
	}
	return score
}

func tokens(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == ' ' || r == ':' || r == '/'
	})
	if len(parts) == 0 {
		return []string{s}
	}
	return parts
}

func jaccard(a, b []string) float64 {
	setA := make(map[string]struct{}, len(a))
	for _, x := range a {
		setA[x] = struct{}{}
	}
	setB := make(map[string]struct{}, len(b))
	for _, x := range b {
		setB[x] = struct{}{}
	}
	inter := 0
	for k := range setA {
		if _, ok := setB[k]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
