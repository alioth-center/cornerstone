package values

import "strings"

func TrimStringPrefixes(str string, trimPrefixes ...string) string {
	for _, prefix := range trimPrefixes {
		str = strings.TrimPrefix(str, prefix)
	}

	return str
}

func TrimStringSuffixes(str string, trimSuffixes ...string) string {
	for _, suffix := range trimSuffixes {
		str = strings.TrimSuffix(str, suffix)
	}

	return str
}

func IsReadableAsciiString(str string) bool {
	for _, ch := range str {
		if !IsReadableAsciiRune(ch) {
			return false
		}
	}

	return true
}

func IsReadableAsciiRune(ch rune) bool {
	if ch >= 'a' && ch <= 'z' {
		return true
	}
	if ch >= 'A' && ch <= 'Z' {
		return true
	}
	if ch >= '0' && ch <= '9' {
		return true
	}
	if ch == '-' || ch == '_' || ch == '.' {
		return true
	}

	return false
}
