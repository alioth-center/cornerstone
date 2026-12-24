package generate

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
)

type StringEncoding int8

const (
	HexEncoding     StringEncoding = 0
	Base64Encoding  StringEncoding = 1
	NumericEncoding StringEncoding = 2
)

// RandomString generates length characters using cryptographically secure random bytes.
// Non-positive lengths return an empty string; unknown encodings use hexadecimal.
// Callers must choose a sufficient length and enforce any required uniqueness
// and replay protection; the generated string itself provides neither guarantee.
//
// NumericEncoding uses byte % 10 and has a small modulo bias: each digit 0-5
// has probability 26/256, while each digit 6-9 has probability 25/256.
// The numeric output is therefore not uniformly distributed.
func RandomString(length int, encodingType StringEncoding) string {
	if length <= 0 {
		return ""
	}

	// Generate cryptographically secure random bytes
	randomBytes := make([]byte, length)

	// Since Go 1.24, rand.Read fills the buffer and returns a nil error on return.
	// A random-source failure terminates the process inside crypto/rand.
	// See https://go.dev/doc/go1.24#crypto/rand.
	_, _ = rand.Read(randomBytes)

	return encode(randomBytes, length, encodingType)
}

// encode encodes the random bytes according to the specified encoding type.
func encode(data []byte, length int, encodingType StringEncoding) string {
	switch encodingType {
	case HexEncoding:
		return hex.EncodeToString(data)[:length]
	case Base64Encoding:
		return base64.URLEncoding.EncodeToString(data)[:length]
	case NumericEncoding:
		// Generate digits with the modulo bias documented in RandomString.
		result := make([]byte, length)
		for i := range length {
			result[i] = '0' + (data[i] % 10)
		}

		return string(result)
	default:
		return hex.EncodeToString(data)[:length]
	}
}
