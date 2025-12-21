package provider

import "context"

// SecretWriter is an optional interface implemented by providers that support
// write/destructive operations.
//
// Callers must treat secret values as sensitive and avoid logging them.
// Implementations should respect ctx for I/O.
//
// Note: This interface is intentionally small; consumers should type-assert.
//
// It is separate from SecretProvider to keep read-only browsing safe by default.
//
// Errors should be user-friendly and lowercased without punctuation.
type SecretWriter interface {
	PutSecret(ctx context.Context, vault string, name string, value string) error
	DeleteSecret(ctx context.Context, vault string, name string) error
}
