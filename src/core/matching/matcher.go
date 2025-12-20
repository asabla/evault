package matching

type Matcher struct {
	Threshold float64
}

func NewMatcher(threshold float64) *Matcher {
	return &Matcher{Threshold: threshold}
}

func (m *Matcher) Score(candidate string, target string) float64 {
	return 0.0
}
