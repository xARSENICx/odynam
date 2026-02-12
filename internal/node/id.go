package node

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashString returns SHA256 hash of input string
func HashString(s string) [32]byte {
	return sha256.Sum256([]byte(s))
}

// HashToString converts hash to hex string
func HashToString(h [32]byte) string {
	return hex.EncodeToString(h[:])
}

// XOR distance
func Distance(a, b [32]byte) [32]byte {
	var out [32]byte
	for i := range a {
		out[i] = a[i] ^ b[i]
	}
	return out
}
