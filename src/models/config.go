package models

type ConfigurationPair struct {
	ExamplePath string
	RealPath    string
	Format      string
	Status      string
	Keys        []KeyEntry
	Issues      []Issue
}

type KeyEntry struct {
	Key               string
	Presence          string
	ExampleValueState string
	RealValueState    string
	HashPrefix        string
	Required          bool
	Annotations       []string
}

type Issue struct {
	Category                string
	KeyRefs                 []string
	Message                 string
	Severity                string
	DeterministicOrderIndex int
}

type SecretMapping struct {
	ConfigKey  string
	Provider   string
	VaultName  string
	SecretName string
	MatchScore float64
	Source     string
	HashPrefix string
	Notes      string
}

type VaultDescriptor struct {
	Name          string
	Subscription  string
	ResourceGroup string
	Location      string
	AuthState     string
	Accessible    bool
	Warnings      []string
}

type SecretSuggestion struct {
	ConfigKey  string
	Candidates []SuggestionCandidate
}

type SuggestionCandidate struct {
	SecretName        string
	VaultName         string
	Score             float64
	Reason            string
	DeterministicRank int
}

type ApplyPlan struct {
	TargetPath string
	Actions    []ApplyAction
	DryRun     bool
	BackupPath string
	Warnings   []string
}

type ApplyAction struct {
	Type                 string
	Key                  string
	TargetPath           string
	FromState            string
	ToState              string
	HashedComparison     string
	RequiresConfirmation bool
	BackupPath           string
}

type SessionCache struct {
	SecretNameListings map[string][]string
	Timestamp          int64
	TTLSeconds         int64
}

type LocalStateStore struct {
	Mappings      map[string]SecretMapping
	Vaults        []VaultDescriptor
	UpdatedAtUnix int64
	SchemaVersion string
}
