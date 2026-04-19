// Package capture provides capture session and storage management.
package capture

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

// ComputeSHA256 computes SHA256 hash of the given data.
func ComputeSHA256(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// ComputeSHA256Reader computes SHA256 hash from a reader.
func ComputeSHA256Reader(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifySHA256 verifies that data matches the expected checksum.
func VerifySHA256(data []byte, expected string) bool {
	return ComputeSHA256(data) == expected
}
