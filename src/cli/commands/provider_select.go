package commands

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"evault/src/core/provider"
)

// ProviderSelectionConfig controls provider selection behavior.
// If ForceInteractive is set, it overrides interactive detection.
type ProviderSelectionConfig struct {
	RequireAzureSubscription bool
	Stdin                    io.Reader
	Stdout                   io.Writer
	ForceInteractive         *bool
}

func defaultProviderSelectionConfig() ProviderSelectionConfig {
	return ProviderSelectionConfig{Stdin: os.Stdin, Stdout: os.Stdout}
}

func isInteractive(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

type providerStatus struct {
	available bool
	reason    string
}

func selectProviderID(mode string, available []string, cfg ProviderSelectionConfig) (string, error) {
	stdin := cfg.Stdin
	stdout := cfg.Stdout
	if len(available) == 0 {
		return "", errors.New("no secret providers available")
	}

	if mode != providerAuto {
		return mode, nil
	}
	if len(available) == 1 {
		return available[0], nil
	}

	interactive := isInteractive(stdin)
	if cfg.ForceInteractive != nil {
		interactive = *cfg.ForceInteractive
	}
	if os.Getenv("EVAULT_TEST_FORCE_INTERACTIVE") == "1" {
		interactive = true
	}
	if !interactive {
		return "", errors.New("multiple secret providers available: re-run with --provider to choose")
	}

	fmt.Fprintln(stdout, "Multiple secret providers are available:")
	for i, id := range available {
		fmt.Fprintf(stdout, "%d) %s\n", i+1, provider.ProviderDisplayName(id))
	}
	fmt.Fprint(stdout, "Select provider: ")

	reader := bufio.NewReader(stdin)
	line, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read provider selection: %w", err)
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return "", errors.New("provider selection cancelled")
	}
	idx := -1
	_, _ = fmt.Sscanf(line, "%d", &idx)
	if idx <= 0 || idx > len(available) {
		return "", errors.New("invalid selection")
	}
	return available[idx-1], nil
}

// SelectSecretProvider resolves the provider ID (auto or explicit) and returns
// an instantiated provider.
func SelectSecretProvider(ctx context.Context, mode string, auth provider.AuthConfig, cfg ProviderSelectionConfig) (provider.SecretProvider, string, string, error) {
	if cfg.Stdin == nil || cfg.Stdout == nil {
		defaults := defaultProviderSelectionConfig()
		if cfg.Stdin == nil {
			cfg.Stdin = defaults.Stdin
		}
		if cfg.Stdout == nil {
			cfg.Stdout = defaults.Stdout
		}
	}

	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = providerAuto
	}

	if mode != providerAuto && mode != provider.ProviderIDAzure && mode != provider.ProviderIDVault && mode != provider.ProviderIDMock {
		return nil, "", "", errors.New("unknown provider")
	}

	descriptors := provider.DiscoverProviders(ctx, auth, cfg.RequireAzureSubscription)
	descriptorByID := make(map[string]providerStatus, len(descriptors))
	available := make([]string, 0, len(descriptors))
	for _, d := range descriptors {
		descriptorByID[d.ProviderID] = providerStatus{available: d.Available, reason: d.Reason}
		if d.Available {
			available = append(available, d.ProviderID)
		}
	}

	if mode != providerAuto {
		d, ok := descriptorByID[mode]
		if !ok {
			return nil, "", "", errors.New("unknown provider")
		}
		if !d.available {
			reason := strings.TrimSpace(d.reason)
			if reason == "" {
				reason = "not available"
			}
			return nil, "", "", fmt.Errorf("selected provider %s is unavailable: %s", mode, reason)
		}
	}

	if mode == providerAuto && len(available) == 0 {
		return nil, "", "", errors.New("no secret providers available: configure azure or vault, or select mock")
	}

	selectedID, err := selectProviderID(mode, available, cfg)
	if err != nil {
		return nil, "", "", err
	}

	switch selectedID {
	case provider.ProviderIDAzure:
		return provider.NewAzureProvider(auth), selectedID, "", nil
	case provider.ProviderIDVault:
		vp, err := provider.NewVaultProviderFromEnv(ctx)
		if err != nil {
			return nil, "", "", err
		}
		return vp, selectedID, "", nil
	case provider.ProviderIDMock:
		return provider.NewMockProvider(), selectedID, "", nil
	default:
		return nil, "", "", errors.New("unknown provider")
	}
}
