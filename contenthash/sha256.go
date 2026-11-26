// Package contenthash calculates SHA-256 digests without interpreting business identities.
package contenthash

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
)

const (
	// Size is the full SHA-256 digest length in bytes.
	Size = sha256.Size
	// HexSize is the full SHA-256 digest length in hexadecimal characters.
	HexSize              = Size * 2
	invalidLengthMessage = "contenthash: supply at most one hexadecimal length between 1 and 64"
)

// ErrInvalidLength reports an invalid length or multiple length arguments.
var ErrInvalidLength = errors.New(invalidLengthMessage)

// Sum256 returns the complete binary digest without shortening it.
func Sum256(data []byte) [Size]byte { return sha256.Sum256(data) }

// New returns an independent streaming SHA-256 calculator.
func New() hash.Hash { return sha256.New() }

// FullHex returns the complete lowercase hexadecimal digest without length validation.
func FullHex(data []byte) string {
	digest := Sum256(data)
	return hex.EncodeToString(digest[:])
}

// FullID prepends prefix verbatim to the complete hexadecimal digest.
func FullID(prefix string, data []byte) string { return prefix + FullHex(data) }

// Hex returns a lowercase hexadecimal digest, optionally truncated to 1-64 characters.
// Omitting length returns the full digest. An explicit zero is invalid.
func Hex(data []byte, length ...int) (string, error) {
	if len(length) > 1 {
		return "", ErrInvalidLength
	}
	characters := HexSize
	if len(length) == 1 {
		characters = length[0]
	}
	if characters < 1 || characters > HexSize {
		return "", ErrInvalidLength
	}
	return FullHex(data)[:characters], nil
}

// ID prepends prefix verbatim to a digest; length excludes the prefix and its separator.
// Callers choose separators explicitly, and invalid lengths never return a partial ID.
func ID(prefix string, data []byte, length ...int) (string, error) {
	digest, err := Hex(data, length...)
	if err != nil {
		return "", err
	}
	return prefix + digest, nil
}
