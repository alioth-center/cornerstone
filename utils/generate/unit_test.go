package generate_test

import (
	"strings"
	"testing"

	"github.com/alioth-center/cornerstone/utils/generate"
)

// TestRandomString tests the RandomString function
func TestRandomString(t *testing.T) {
	t.Run("zero length", func(t *testing.T) {
		result := generate.RandomString(0, generate.HexEncoding)
		if result != "" {
			t.Errorf("expected empty string for zero length, got: %s", result)
		}
	})

	t.Run("negative length", func(t *testing.T) {
		result := generate.RandomString(-1, generate.HexEncoding)
		if result != "" {
			t.Errorf("expected empty string for negative length, got: %s", result)
		}
	})

	t.Run("hex encoding returns hex characters", func(t *testing.T) {
		result := generate.RandomString(16, generate.HexEncoding)
		if len(result) != 16 {
			t.Errorf("expected length 16, got: %d", len(result))
		}
		// Hex characters are 0-9 and a-f
		if !isHexString(result) {
			t.Errorf("expected hex string, got: %s", result)
		}
	})

	t.Run("base64 encoding returns base64 characters", func(t *testing.T) {
		result := generate.RandomString(16, generate.Base64Encoding)
		if len(result) != 16 {
			t.Errorf("expected length 16, got: %d", len(result))
		}
		// Base64 URL encoding uses A-Z, a-z, 0-9, - and _
		if !isBase64URLString(result) {
			t.Errorf("expected base64 URL string, got: %s", result)
		}
	})

	t.Run("numeric encoding returns numeric characters", func(t *testing.T) {
		result := generate.RandomString(16, generate.NumericEncoding)
		if len(result) != 16 {
			t.Errorf("expected length 16, got: %d", len(result))
		}
		// Numeric characters are 0-9
		if !isNumericString(result) {
			t.Errorf("expected numeric string, got: %s", result)
		}
	})

	t.Run("different calls return different results", func(t *testing.T) {
		result1 := generate.RandomString(32, generate.HexEncoding)
		result2 := generate.RandomString(32, generate.HexEncoding)
		if result1 == result2 {
			t.Error("expected different results for different calls")
		}
	})

	t.Run("default encoding falls back to hex", func(t *testing.T) {
		result := generate.RandomString(16, generate.StringEncoding(99))
		if len(result) != 16 {
			t.Errorf("expected length 16, got: %d", len(result))
		}
		if !isHexString(result) {
			t.Errorf("expected hex string, got: %s", result)
		}
	})
}

// TestUUID tests the UUID function
func TestUUID(t *testing.T) {
	t.Run("generates valid UUID", func(t *testing.T) {
		result := generate.UUID()
		// UUID format: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
		if len(result) != 36 {
			t.Errorf("expected length 36, got: %d", len(result))
		}
		// Check UUID has hyphens in correct positions
		if result[8] != '-' || result[13] != '-' || result[18] != '-' || result[23] != '-' {
			t.Errorf("expected UUID format with hyphens, got: %s", result)
		}
	})

	t.Run("different calls return different UUIDs", func(t *testing.T) {
		result1 := generate.UUID()
		result2 := generate.UUID()
		if result1 == result2 {
			t.Error("expected different UUIDs for different calls")
		}
	})

	t.Run("generated UUID is valid version 4", func(t *testing.T) {
		result := generate.UUID()
		// Version 4 UUID has '4' in the 14th position (index 13)
		if result[14] != '4' {
			t.Errorf("expected version 4 UUID, got: %s", result)
		}
	})
}

// TestTraceID tests the TraceID function
func TestTraceID(t *testing.T) {
	t.Run("generates valid TraceID", func(t *testing.T) {
		result := generate.TraceID()
		// TraceID is UUID without hyphens, so 32 characters
		if len(result) != 32 {
			t.Errorf("expected length 32, got: %d", len(result))
		}
		// Should not contain hyphens
		if strings.Contains(result, "-") {
			t.Errorf("expected no hyphens in TraceID, got: %s", result)
		}
	})

	t.Run("different calls return different TraceIDs", func(t *testing.T) {
		result1 := generate.TraceID()
		result2 := generate.TraceID()
		if result1 == result2 {
			t.Error("expected different TraceIDs for different calls")
		}
	})

	t.Run("TraceID is UUID without hyphens", func(t *testing.T) {
		// TraceID should be a valid UUID format without hyphens
		traceID := generate.TraceID()
		// Should be 32 characters
		if len(traceID) != 32 {
			t.Errorf("expected length 32, got: %d", len(traceID))
		}
		// Should only contain hex characters
		if !isHexString(traceID) {
			t.Errorf("expected hex string, got: %s", traceID)
		}
	})
}

// Benchmark tests

// BenchmarkRandomStringHex benchmarks RandomString with hex encoding
func BenchmarkRandomStringHex(b *testing.B) {
	b.Run("length 64", func(b *testing.B) {
		for b.Loop() {
			_ = generate.RandomString(64, generate.HexEncoding)
		}
	})
}

// BenchmarkRandomStringBase64 benchmarks RandomString with base64 encoding
func BenchmarkRandomStringBase64(b *testing.B) {
	b.Run("length 64", func(b *testing.B) {
		for b.Loop() {
			_ = generate.RandomString(64, generate.Base64Encoding)
		}
	})
}

// BenchmarkRandomStringNumeric benchmarks RandomString with numeric encoding
func BenchmarkRandomStringNumeric(b *testing.B) {
	b.Run("length 64", func(b *testing.B) {
		for b.Loop() {
			_ = generate.RandomString(64, generate.NumericEncoding)
		}
	})
}

// BenchmarkUUID benchmarks the UUID function
func BenchmarkUUID(b *testing.B) {
	for b.Loop() {
		_ = generate.UUID()
	}
}

// BenchmarkTraceID benchmarks the TraceID function
func BenchmarkTraceID(b *testing.B) {
	for b.Loop() {
		_ = generate.TraceID()
	}
}

// Helper functions

func isHexString(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func isBase64URLString(s string) bool {
	for _, c := range s {
		if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func isNumericString(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
