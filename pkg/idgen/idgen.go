package idgen

import (
	"crypto/rand"
	"encoding/hex"
)

const (
	// FullIDLength is the length of a full container ID.
	FullIDLength = 64
	// ShortIDLength is the length of a short container ID.
	ShortIDLength = 12
)

// Generate creates a new random container ID (64 hex chars).
func Generate() string {
	b := make([]byte, FullIDLength/2)
	if _, err := rand.Read(b); err != nil {
		panic("failed to generate random ID: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// Truncate returns the short form of an ID.
func Truncate(id string) string {
	if len(id) > ShortIDLength {
		return id[:ShortIDLength]
	}
	return id
}
