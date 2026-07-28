package task

import (
	"crypto/rand"
	"fmt"
)

// newID returns a random, URL-safe identifier formatted as a UUIDv4-like
// string. It relies only on the standard library so the domain package
// carries no third-party dependency for something this small.
func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("generating task id: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
