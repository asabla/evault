package models

// ProviderDescriptor represents a supported secrets provider and its availability.
type ProviderDescriptor struct {
	ProviderID  string   `json:"providerId"`
	DisplayName string   `json:"displayName"`
	Available   bool     `json:"available"`
	Reason      string   `json:"reason,omitempty"`
	Warnings    []string `json:"warnings,omitempty"`
}
