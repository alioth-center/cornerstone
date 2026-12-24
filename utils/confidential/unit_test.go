package confidential_test

import (
	"testing"

	"github.com/alioth-center/cornerstone/utils/confidential"
)

func TestUnsensitive(t *testing.T) {
	testCases := []struct {
		name         string
		input        string
		placeholder  rune
		prefixLength int
		suffixLength int
		want         string
	}{
		{"empty-input", "", '*', 3, 4, ""},
		{"short-input", "1234", '*', 3, 4, "****"},
		{"exact-boundary", "1234567", '*', 3, 4, "*******"},
		{"above-boundary", "12345678", '*', 3, 4, "123*5678"},
		{"custom-lengths", "1234567890", '#', 2, 3, "12#####890"},
		{"custom-boundary", "12345", '#', 2, 3, "#####"},
		{"custom-above-boundary", "123456", '#', 2, 3, "12#456"},
		{"zero-prefix", "1234567890", '*', 0, 4, "******7890"},
		{"zero-suffix", "1234567890", '*', 3, 0, "123*******"},
		{"zero-prefix-and-suffix", "1234567890", '*', 0, 0, "**********"},
		{"prefix-longer-than-input", "1234", '*', 10, 0, "****"},
		{"suffix-longer-than-input", "1234", '*', 0, 10, "****"},
		{"space-placeholder", "1234567890", ' ', 4, 4, "1234  7890"},
		{"unicode-placeholder", "1234567890", '🔒', 4, 4, "1234🔒🔒7890"},
		{"unicode-placeholder-short-input", "123", '🔒', 4, 4, "🔒🔒🔒"},
		{"allowed-punctuation-in-middle", "aZ0_-.9zA", '*', 3, 3, "aZ0***9zA"},
		{"allowed-punctuation-at-ends", "_-.abc.-_", '*', 3, 3, "_-.***.-_"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := confidential.Unsensitive(tc.input, tc.placeholder, tc.prefixLength, tc.suffixLength)
			if got != tc.want {
				t.Fatalf("wanted %q, got %q", tc.want, got)
			}
		})
	}
}

func TestDefaultUnsensitive(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"empty-input", "", ""},
		{"single-character", "a", "*"},
		{"short-input", "1234", "****"},
		{"below-boundary", "123456", "******"},
		{"exact-boundary", "1234567", "*******"},
		{"above-boundary", "12345678", "123*5678"},
		{"nine-characters", "123456789", "123**6789"},
		{"long-input", "1234567890", "123***7890"},
		{"allowed-character-classes", "aZ0_-.9zA", "aZ0**.9zA"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := confidential.DefaultUnsensitive(tc.input)
			if got != tc.want {
				t.Fatalf("wanted %q, got %q", tc.want, got)
			}
		})
	}
}

func TestUnsensitiveUnsupportedInput(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{"short-non-ascii-input", "中文"},
		{"long-non-ascii-input", "中文密码"},
		{"emoji-input", "😀😁😂"},
		{"non-ascii-at-start", "中123456789"},
		{"non-ascii-in-masked-region", "1234中5678"},
		{"non-ascii-at-end", "123456789中"},
		{"invalid-utf8-input", "1234\x805678"},
		{"space", "1234 5678"},
		{"tab", "1234\t5678"},
		{"newline", "1234\n5678"},
		{"nul", "1234\x005678"},
		{"ascii-delete", "\x7f"},
		{"at-sign", "1234@5678"},
		{"slash", "1234/5678"},
		{"plus", "1234+5678"},
		{"equals", "1234=5678"},
		{"asterisk", "1234*5678"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("custom", func(t *testing.T) {
				got := confidential.Unsensitive(tc.input, '#', 0, 0)
				if got != tc.input {
					t.Fatalf("wanted unchanged input %q, got %q", tc.input, got)
				}
			})
			t.Run("default", func(t *testing.T) {
				got := confidential.DefaultUnsensitive(tc.input)
				if got != tc.input {
					t.Fatalf("wanted unchanged input %q, got %q", tc.input, got)
				}
			})
		})
	}
}

// BenchmarkUnsensitive benchmarks the Unsensitive function.
func BenchmarkUnsensitive(b *testing.B) {
	b.Run("short input", func(b *testing.B) {
		for b.Loop() {
			_ = confidential.Unsensitive("aZ09", '*', 3, 4)
		}
	})

	b.Run("normal input", func(b *testing.B) {
		for b.Loop() {
			_ = confidential.Unsensitive("aZ09_-.123456789", '*', 3, 4)
		}
	})
}

// BenchmarkDefaultUnsensitive benchmarks the DefaultUnsensitive function.
func BenchmarkDefaultUnsensitive(b *testing.B) {
	b.Run("short input", func(b *testing.B) {
		for b.Loop() {
			_ = confidential.DefaultUnsensitive("aZ09")
		}
	})

	b.Run("normal input", func(b *testing.B) {
		for b.Loop() {
			_ = confidential.DefaultUnsensitive("aZ09_-.123456789")
		}
	})
}
