package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
)

const (
	keyPrefixLen = 8
	keySecretLen = 32 // bytes → 43 base64url chars
)

// GenerateAPIKey returns the raw key (shown once to the caller), its prefix
// (stored in DB for O(1) lookup), and the SHA-256 hash (stored in DB for comparison).
// SHA-256 is used instead of bcrypt because the prefix already narrows candidates
// to a tiny set, so the full constant-time compare over that set is fast enough.
// Format: usop_{8-char-prefix}_{base64-secret}
func GenerateAPIKey() (rawKey, prefix, hash string, err error) {
	secret := make([]byte, keySecretLen)
	if _, err = rand.Read(secret); err != nil {
		return
	}
	prefixBytes := make([]byte, keyPrefixLen)
	if _, err = rand.Read(prefixBytes); err != nil {
		return
	}

	prefix = base64.RawURLEncoding.EncodeToString(prefixBytes)[:keyPrefixLen]
	secretStr := base64.RawURLEncoding.EncodeToString(secret)
	rawKey = fmt.Sprintf("usop_%s_%s", prefix, secretStr)

	h := sha256.Sum256([]byte(rawKey))
	hash = base64.StdEncoding.EncodeToString(h[:])
	return
}

// HashAPIKey returns the SHA-256 hash of a raw key (for lookup comparison).
func HashAPIKey(rawKey string) string {
	h := sha256.Sum256([]byte(rawKey))
	return base64.StdEncoding.EncodeToString(h[:])
}

// ExtractPrefix returns the prefix portion of a raw API key for fast DB lookup.
// Returns empty string if the format is invalid.
func ExtractPrefix(rawKey string) string {
	// Format: usop_{8-char-prefix}_{secret}
	const pfxOffset = len("usop_")
	if len(rawKey) < pfxOffset+keyPrefixLen+1 {
		return ""
	}
	if rawKey[:pfxOffset] != "usop_" {
		return ""
	}
	return rawKey[pfxOffset : pfxOffset+keyPrefixLen]
}

// ConstantTimeEqual compares two hash strings in constant time to prevent
// timing attacks.
func ConstantTimeEqual(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
