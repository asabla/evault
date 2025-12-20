package diff

import "crypto/sha256"

func HashPlaceholder(value string) string {
	sum := sha256.Sum256([]byte(value))
	return string(sum[:8])
}
