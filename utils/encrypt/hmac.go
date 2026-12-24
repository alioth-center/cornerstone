package encrypt

import (
	"crypto/hmac"
	"crypto/sha256"
	"errors"
)

var ErrInvalidSignature = errors.New("invalid signature")

// HmacSha256 generates an HMAC-SHA256 signature for the given data.
// Note: HMAC is a message authentication code, not encryption.
func HmacSha256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)

	return h.Sum(nil)
}

// HmacSha256Verify verifies that the signature matches the expected HMAC for the given data.
// Returns nil on success, or an error if verification fails.
func HmacSha256Verify(key, data, signature []byte) error {
	if len(signature) == 0 {
		return ErrInvalidSignature
	}

	expected := HmacSha256(key, data)

	if !hmac.Equal(signature, expected) {
		return ErrInvalidSignature
	}

	return nil
}

// HmacSha256Equal is a convenience function that returns a boolean for signature verification.
// This is kept for backward compatibility.
func HmacSha256Equal(key, data, signature []byte) bool {
	return hmac.Equal(signature, HmacSha256(key, data))
}
