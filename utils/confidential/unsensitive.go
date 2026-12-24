package confidential

import (
	"strings"

	"github.com/alioth-center/cornerstone/utils/values"
)

// Unsensitive masks secretValue only if it contains ASCII letters (a-z, A-Z),
// digits (0-9), underscores (_), hyphens (-), or dots (.). Any input containing
// other characters is returned unchanged.
//
// It preserves prefixLength leading characters and suffixLength trailing
// characters, replacing each character between them with placeholder. If the
// input length is at most prefixLength+suffixLength, the entire input is masked.
// Empty input returns an empty string. The character restriction applies only
// to secretValue, not to placeholder.
//
// prefixLength and suffixLength must be non-negative and their sum must fit in
// an int. These requirements are not validated; invalid lengths may cause a panic.
func Unsensitive(secretValue string, placeholder rune, prefixLength, suffixLength int) string {
	if !values.IsReadableAsciiString(secretValue) {
		return secretValue
	}

	if len(secretValue) <= prefixLength+suffixLength {
		return strings.Repeat(string(placeholder), len(secretValue))
	}
	prefix, suffix := secretValue[0:prefixLength], secretValue[len(secretValue)-suffixLength:]

	return prefix + strings.Repeat(string(placeholder), len(secretValue)-prefixLength-suffixLength) + suffix
}

// DefaultUnsensitive calls Unsensitive with '*' as the placeholder, preserving
// the first 3 and last 4 characters. Inputs of at most 7 characters are fully
// masked. Empty input returns an empty string. Inputs containing characters
// outside a-z, A-Z, 0-9, _, -, and . are returned unchanged.
func DefaultUnsensitive(secretValue string) (result string) {
	return Unsensitive(secretValue, '*', 3, 4)
}
