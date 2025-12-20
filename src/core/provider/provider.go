package provider

type SecretProvider interface {
	ListVaults() ([]VaultDescriptor, error)
	SearchSecrets(vault string, query string, threshold float64) ([]SecretSuggestion, error)
	FetchSecret(vault string, name string) (string, error)
}

type VaultDescriptor struct {
	Name       string
	AuthState  string
	Accessible bool
	Warnings   []string
}

type SecretSuggestion struct {
	ConfigKey  string
	Candidates []SecretCandidate
}

type SecretCandidate struct {
	SecretName string
	VaultName  string
	Score      float64
	Reason     string
}
