package unit

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"evault/src/core/provider"
)

type providerDescriptorJSON struct {
	ProviderID  string `json:"providerId"`
	DisplayName string `json:"displayName"`
	Available   bool   `json:"available"`
	Reason      string `json:"reason"`
}

func TestProviderDiscoveryOrderingAndFields(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	descriptors := provider.DiscoverProviders(ctx, provider.AuthConfig{}, false)
	if len(descriptors) != 3 {
		t.Fatalf("expected 3 providers, got %d", len(descriptors))
	}
	if descriptors[0].ProviderID != provider.ProviderIDAzure {
		t.Fatalf("expected azure first")
	}
	if descriptors[1].ProviderID != provider.ProviderIDVault {
		t.Fatalf("expected vault second")
	}
	if descriptors[2].ProviderID != provider.ProviderIDMock {
		t.Fatalf("expected mock third")
	}

	buf, err := json.Marshal(descriptors)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded []providerDescriptorJSON
	if err := json.NewDecoder(bytes.NewReader(buf)).Decode(&decoded); err != nil {
		t.Fatalf("decode: %v", err)
	}
	for _, d := range decoded {
		if d.ProviderID == "" || d.DisplayName == "" {
			t.Fatalf("missing required fields")
		}
	}

	for _, d := range descriptors {
		if d.ProviderID == provider.ProviderIDAzure && d.DisplayName != "Azure Key Vault" {
			t.Fatalf("expected azure display name")
		}
		if d.ProviderID == provider.ProviderIDVault && d.DisplayName != "HashiCorp Vault" {
			t.Fatalf("expected vault display name")
		}
		if d.ProviderID == provider.ProviderIDMock && d.DisplayName != "Mock" {
			t.Fatalf("expected mock display name")
		}
	}
}
