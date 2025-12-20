package matching

import "strings"

type Matcher struct {
	Threshold float64
}

func NewMatcher(threshold float64) *Matcher {
	return &Matcher{Threshold: threshold}
}

// Score returns a simple similarity score based on case-insensitive equality and prefix/contains matches.
func (m *Matcher) Score(candidate string, target string) float64 {
	c := strings.ToLower(candidate)
	t := strings.ToLower(target)
	switch {
	case c == t:
		return 1.0
	case strings.HasPrefix(c, t) || strings.HasPrefix(t, c):
		return 0.8
	case strings.Contains(c, t) || strings.Contains(t, c):
		return 0.6
	default:
		return 0.0
	}
}
