package values_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/alioth-center/cornerstone/utils/values"
)

// TestGetStructFromContext tests the GetStructFromContext function
func TestGetStructFromContext(t *testing.T) {
	type TestStruct struct {
		Name string
		Age  int
	}

	t.Run("get struct from context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "key", TestStruct{Name: "test", Age: 25})
		value, exist := values.GetStructFromContext[TestStruct](ctx, "key")
		if !exist {
			t.Error("expected to find value in context")
		}
		if value.Name != "test" || value.Age != 25 {
			t.Errorf("unexpected value: %+v", value)
		}
	})

	t.Run("key not found in context", func(t *testing.T) {
		ctx := context.Background()
		_, exist := values.GetStructFromContext[TestStruct](ctx, "key")
		if exist {
			t.Error("expected not to find value in context")
		}
	})

	t.Run("wrong type in context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "key", "not a struct")
		_, exist := values.GetStructFromContext[TestStruct](ctx, "key")
		if exist {
			t.Error("expected not to find value due to type mismatch")
		}
	})

	t.Run("nil value in context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "key", nil)
		_, exist := values.GetStructFromContext[TestStruct](ctx, "key")
		if exist {
			t.Error("expected not to find value when context value is nil")
		}
	})

	t.Run("get string from context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "key", "hello world")
		value, exist := values.GetStructFromContext[string](ctx, "key")
		if !exist {
			t.Error("expected to find string in context")
		}
		if value != "hello world" {
			t.Errorf("unexpected value: %s", value)
		}
	})

	t.Run("get int from context", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "key", 42)
		value, exist := values.GetStructFromContext[int](ctx, "key")
		if !exist {
			t.Error("expected to find int in context")
		}
		if value != 42 {
			t.Errorf("unexpected value: %d", value)
		}
	})
}

// TestCloseResponseBody tests the CloseResponseBody function
func TestCloseResponseBody(t *testing.T) {
	t.Run("nil response", func(t *testing.T) {
		// Should not panic
		values.CloseResponseBody(nil)
	})

	t.Run("nil body", func(t *testing.T) {
		resp := &http.Response{Body: nil}
		// Should not panic
		values.CloseResponseBody(resp)
	})

	t.Run("close body successfully", func(t *testing.T) {
		body := io.NopCloser(strings.NewReader("test"))
		resp := &http.Response{Body: body}
		// Should not panic and should complete without error
		values.CloseResponseBody(resp)
	})
}

// TestReadString tests the ReadString function
func TestReadString(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		result := values.ReadString(nil)
		if result != "" {
			t.Errorf("expected empty string, got: %s", result)
		}
	})

	t.Run("read string successfully", func(t *testing.T) {
		reader := strings.NewReader("hello world")
		result := values.ReadString(reader)
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("read empty string", func(t *testing.T) {
		reader := strings.NewReader("")
		result := values.ReadString(reader)
		if result != "" {
			t.Errorf("expected empty string, got: %s", result)
		}
	})

	t.Run("read multiline string", func(t *testing.T) {
		reader := strings.NewReader("line1\nline2\nline3")
		result := values.ReadString(reader)
		if result != "line1\nline2\nline3" {
			t.Errorf("unexpected result: %s", result)
		}
	})
}

// TestReadBuffer tests the ReadBuffer function
func TestReadBuffer(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		buf := values.ReadBuffer(nil)
		if buf == nil {
			t.Error("expected non-nil buffer")
		}
		if buf.Len() != 0 {
			t.Errorf("expected empty buffer, got length: %d", buf.Len())
		}
	})

	t.Run("read buffer successfully", func(t *testing.T) {
		reader := strings.NewReader("hello world")
		buf := values.ReadBuffer(reader)
		if buf.String() != "hello world" {
			t.Errorf("expected 'hello world', got: %s", buf.String())
		}
	})

	t.Run("read empty buffer", func(t *testing.T) {
		reader := strings.NewReader("")
		buf := values.ReadBuffer(reader)
		if buf.Len() != 0 {
			t.Errorf("expected empty buffer, got length: %d", buf.Len())
		}
	})

	t.Run("read binary data", func(t *testing.T) {
		data := []byte{0x00, 0x01, 0x02, 0xFF}
		reader := bytes.NewReader(data)
		buf := values.ReadBuffer(reader)
		if !bytes.Equal(buf.Bytes(), data) {
			t.Errorf("unexpected buffer content: %v", buf.Bytes())
		}
	})
}

// TestIgnoreError tests the IgnoreError function
func TestIgnoreError(t *testing.T) {
	t.Run("ignore nil error", func(t *testing.T) {
		// Should not panic
		values.IgnoreError(nil)
	})

	t.Run("ignore actual error", func(t *testing.T) {
		// Should not panic
		values.IgnoreError(io.ErrUnexpectedEOF)
	})

	t.Run("ignore custom error", func(t *testing.T) {
		// Should not panic
		values.IgnoreError(io.EOF)
	})
}

// TestCopyPtr tests the CopyPtr function
func TestCopyPtr(t *testing.T) {
	t.Run("nil pointer", func(t *testing.T) {
		var source *int
		result := values.CopyPtr(source)
		if result != nil {
			t.Error("expected nil result for nil source")
		}
	})

	t.Run("int pointer", func(t *testing.T) {
		value := 42
		source := &value
		result := values.CopyPtr(source)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if *result != 42 {
			t.Errorf("expected 42, got: %d", *result)
		}
		// Verify it's a copy
		*result = 100
		if *source != 42 {
			t.Error("expected source to be unchanged after modifying copy")
		}
	})

	t.Run("string pointer", func(t *testing.T) {
		value := "hello"
		source := &value
		result := values.CopyPtr(source)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if *result != "hello" {
			t.Errorf("expected 'hello', got: %s", *result)
		}
		// Verify it's a copy
		*result = "world"
		if *source != "hello" {
			t.Error("expected source to be unchanged after modifying copy")
		}
	})

	t.Run("struct pointer", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		value := TestStruct{Name: "test", Age: 25}
		source := &value
		result := values.CopyPtr(source)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if result.Name != "test" || result.Age != 25 {
			t.Errorf("unexpected result: %+v", *result)
		}
		// Verify it's a copy
		result.Name = "modified"
		if source.Name != "test" {
			t.Error("expected source to be unchanged after modifying copy")
		}
	})

	t.Run("slice pointer", func(t *testing.T) {
		value := []int{1, 2, 3}
		source := &value
		result := values.CopyPtr(source)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if len(*result) != 3 {
			t.Errorf("expected slice length 3, got: %d", len(*result))
		}
	})

	t.Run("map pointer", func(t *testing.T) {
		value := map[string]int{"a": 1, "b": 2}
		source := &value
		result := values.CopyPtr(source)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if (*result)["a"] != 1 {
			t.Errorf("unexpected result: %v", *result)
		}
	})
}

// TestReadBufferLimit tests the ReadBufferLimit function
func TestReadBufferLimit(t *testing.T) {
	t.Run("nil reader", func(t *testing.T) {
		buf, truncated := values.ReadBufferLimit(nil, 10)
		if buf == nil {
			t.Error("expected non-nil buffer")
		}
		if buf.Len() != 0 {
			t.Errorf("expected empty buffer, got length: %d", buf.Len())
		}
		if truncated {
			t.Error("expected not truncated for nil reader")
		}
	})

	t.Run("read within limit", func(t *testing.T) {
		reader := strings.NewReader("hello")
		buf, truncated := values.ReadBufferLimit(reader, 10)
		if buf.String() != "hello" {
			t.Errorf("expected 'hello', got: %s", buf.String())
		}
		if truncated {
			t.Error("expected not truncated when within limit")
		}
	})

	t.Run("read exactly at limit", func(t *testing.T) {
		reader := strings.NewReader("hello")
		buf, truncated := values.ReadBufferLimit(reader, 5)
		if buf.String() != "hello" {
			t.Errorf("expected 'hello', got: %s", buf.String())
		}
		if truncated {
			t.Error("expected not truncated when exactly at limit")
		}
	})

	t.Run("read exceeding limit", func(t *testing.T) {
		reader := strings.NewReader("hello world")
		buf, truncated := values.ReadBufferLimit(reader, 5)
		if buf.String() != "hello" {
			t.Errorf("expected 'hello', got: %s", buf.String())
		}
		if !truncated {
			t.Error("expected truncated when exceeding limit")
		}
	})

	t.Run("read empty reader", func(t *testing.T) {
		reader := strings.NewReader("")
		buf, truncated := values.ReadBufferLimit(reader, 10)
		if buf.Len() != 0 {
			t.Errorf("expected empty buffer, got length: %d", buf.Len())
		}
		if truncated {
			t.Error("expected not truncated for empty reader")
		}
	})

	t.Run("zero limit", func(t *testing.T) {
		reader := strings.NewReader("hello")
		buf, truncated := values.ReadBufferLimit(reader, 0)
		if buf.Len() != 0 {
			t.Errorf("expected empty buffer with zero limit, got length: %d", buf.Len())
		}
		if !truncated {
			t.Error("expected truncated with zero limit and non-empty content")
		}
	})
}

// TestNil tests the Nil function
func TestNil(t *testing.T) {
	t.Run("nil int", func(t *testing.T) {
		zero := values.Nil[int]()
		if zero != 0 {
			t.Errorf("expected 0, got: %d", zero)
		}
	})

	t.Run("nil string", func(t *testing.T) {
		zero := values.Nil[string]()
		if zero != "" {
			t.Errorf("expected empty string, got: %s", zero)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		zero := values.Nil[[]int]()
		if zero != nil {
			t.Errorf("expected nil slice, got: %v", zero)
		}
	})

	t.Run("nil map", func(t *testing.T) {
		zero := values.Nil[map[string]int]()
		if zero != nil {
			t.Errorf("expected nil map, got: %v", zero)
		}
	})

	t.Run("nil pointer", func(t *testing.T) {
		zero := values.Nil[*int]()
		if zero != nil {
			t.Errorf("expected nil pointer, got: %v", zero)
		}
	})

	t.Run("nil struct", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		zero := values.Nil[TestStruct]()
		if zero.Name != "" || zero.Age != 0 {
			t.Errorf("expected zero struct, got: %+v", zero)
		}
	})

	t.Run("nil bool", func(t *testing.T) {
		zero := values.Nil[bool]()
		if zero != false {
			t.Errorf("expected false, got: %v", zero)
		}
	})

	t.Run("nil float64", func(t *testing.T) {
		zero := values.Nil[float64]()
		if zero != 0.0 {
			t.Errorf("expected 0.0, got: %f", zero)
		}
	})
}

// TestTrimStringPrefixes tests the TrimStringPrefixes function
func TestTrimStringPrefixes(t *testing.T) {
	t.Run("trim single prefix", func(t *testing.T) {
		result := values.TrimStringPrefixes("hello world", "hello ")
		if result != "world" {
			t.Errorf("expected 'world', got: %s", result)
		}
	})

	t.Run("trim multiple prefixes", func(t *testing.T) {
		result := values.TrimStringPrefixes("prefix1prefix2content", "prefix1", "prefix2")
		if result != "content" {
			t.Errorf("expected 'content', got: %s", result)
		}
	})

	t.Run("no matching prefix", func(t *testing.T) {
		result := values.TrimStringPrefixes("hello world", "xyz")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		result := values.TrimStringPrefixes("", "prefix")
		if result != "" {
			t.Errorf("expected empty string, got: %s", result)
		}
	})

	t.Run("empty prefixes", func(t *testing.T) {
		result := values.TrimStringPrefixes("hello world")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("prefix not at start", func(t *testing.T) {
		result := values.TrimStringPrefixes("hello world", "world")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("partial prefix match", func(t *testing.T) {
		result := values.TrimStringPrefixes("hello", "he")
		if result != "llo" {
			t.Errorf("expected 'llo', got: %s", result)
		}
	})
}

// TestTrimStringSuffixes tests the TrimStringSuffixes function
func TestTrimStringSuffixes(t *testing.T) {
	t.Run("trim single suffix", func(t *testing.T) {
		result := values.TrimStringSuffixes("hello world", " world")
		if result != "hello" {
			t.Errorf("expected 'hello', got: %s", result)
		}
	})

	t.Run("trim multiple suffixes", func(t *testing.T) {
		result := values.TrimStringSuffixes("contentsuffix1suffix2", "suffix2", "suffix1")
		if result != "content" {
			t.Errorf("expected 'content', got: %s", result)
		}
	})

	t.Run("no matching suffix", func(t *testing.T) {
		result := values.TrimStringSuffixes("hello world", "xyz")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("empty string", func(t *testing.T) {
		result := values.TrimStringSuffixes("", "suffix")
		if result != "" {
			t.Errorf("expected empty string, got: %s", result)
		}
	})

	t.Run("empty suffixes", func(t *testing.T) {
		result := values.TrimStringSuffixes("hello world")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("suffix not at end", func(t *testing.T) {
		result := values.TrimStringSuffixes("hello world", "hello")
		if result != "hello world" {
			t.Errorf("expected 'hello world', got: %s", result)
		}
	})

	t.Run("partial suffix match", func(t *testing.T) {
		result := values.TrimStringSuffixes("hello", "lo")
		if result != "hel" {
			t.Errorf("expected 'hel', got: %s", result)
		}
	})

	t.Run("trim file extension", func(t *testing.T) {
		// Note: suffixes are trimmed in order, so both .go and .txt are removed
		result := values.TrimStringSuffixes("file.txt.go", ".go", ".txt")
		if result != "file" {
			t.Errorf("expected 'file', got: %s", result)
		}
	})
}

// Benchmark tests

// BenchmarkGetStructFromContext benchmarks the GetStructFromContext function
func BenchmarkGetStructFromContext(b *testing.B) {
	type TestStruct struct {
		Name string
		Age  int
	}

	ctx := context.WithValue(context.Background(), "key", TestStruct{Name: "test", Age: 25})

	b.Run("found", func(b *testing.B) {
		for b.Loop() {
			_, _ = values.GetStructFromContext[TestStruct](ctx, "key")
		}
	})
}

// BenchmarkCloseResponseBody benchmarks the CloseResponseBody function
func BenchmarkCloseResponseBody(b *testing.B) {
	b.Run("with body", func(b *testing.B) {
		for b.Loop() {
			body := io.NopCloser(strings.NewReader("test"))
			resp := &http.Response{Body: body}
			values.CloseResponseBody(resp)
		}
	})
}

// BenchmarkReadString benchmarks the ReadString function
func BenchmarkReadString(b *testing.B) {
	content := strings.Repeat("hello world ", 100)
	b.Run("large string", func(b *testing.B) {
		for b.Loop() {
			reader := strings.NewReader(content)
			_ = values.ReadString(reader)
		}
	})
}

// BenchmarkReadBuffer benchmarks the ReadBuffer function
func BenchmarkReadBuffer(b *testing.B) {
	content := strings.Repeat("hello world ", 100)
	b.Run("large buffer", func(b *testing.B) {
		for b.Loop() {
			reader := strings.NewReader(content)
			_ = values.ReadBuffer(reader)
		}
	})
}

// BenchmarkReadBufferLimit benchmarks the ReadBufferLimit function
func BenchmarkReadBufferLimit(b *testing.B) {
	content := strings.Repeat("hello world ", 100)
	b.Run("exceeding limit", func(b *testing.B) {
		for b.Loop() {
			reader := strings.NewReader(content)
			_, _ = values.ReadBufferLimit(reader, 50)
		}
	})
}

// BenchmarkIgnoreError benchmarks the IgnoreError function
func BenchmarkIgnoreError(b *testing.B) {
	b.Run("actual error", func(b *testing.B) {
		for b.Loop() {
			values.IgnoreError(io.EOF)
		}
	})
}

// BenchmarkCopyPtr benchmarks the CopyPtr function
func BenchmarkCopyPtr(b *testing.B) {
	b.Run("struct pointer", func(b *testing.B) {
		type TestStruct struct {
			Name string
			Age  int
		}
		value := TestStruct{Name: "test", Age: 25}
		source := &value
		for b.Loop() {
			_ = values.CopyPtr(source)
		}
	})
}

// BenchmarkNil benchmarks the Nil function
func BenchmarkNil(b *testing.B) {
	b.Run("struct", func(b *testing.B) {
		type TestStruct struct {
			Name string
			Age  int
		}
		for b.Loop() {
			_ = values.Nil[TestStruct]()
		}
	})
}

// BenchmarkTrimStringPrefixes benchmarks the TrimStringPrefixes function
func BenchmarkTrimStringPrefixes(b *testing.B) {
	b.Run("multiple prefixes", func(b *testing.B) {
		str := "p1p2p3content"
		for b.Loop() {
			_ = values.TrimStringPrefixes(str, "p1", "p2", "p3")
		}
	})
}

// BenchmarkTrimStringSuffixes benchmarks the TrimStringSuffixes function
func BenchmarkTrimStringSuffixes(b *testing.B) {
	b.Run("multiple suffixes", func(b *testing.B) {
		str := "contents1s2s3"
		for b.Loop() {
			_ = values.TrimStringSuffixes(str, "s3", "s2", "s1")
		}
	})
}

// TestValueOfPtr tests the ValueOfPtr function
func TestValueOfPtr(t *testing.T) {
	t.Run("non-nil int pointer", func(t *testing.T) {
		value := 42
		result := values.ValueOfPtr(&value, 0)
		if result != 42 {
			t.Errorf("expected 42, got: %d", result)
		}
	})

	t.Run("nil int pointer with fallback", func(t *testing.T) {
		var ptr *int
		result := values.ValueOfPtr(ptr, 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("non-nil string pointer", func(t *testing.T) {
		value := "hello"
		result := values.ValueOfPtr(&value, "fallback")
		if result != "hello" {
			t.Errorf("expected 'hello', got: %s", result)
		}
	})

	t.Run("nil string pointer with fallback", func(t *testing.T) {
		var ptr *string
		result := values.ValueOfPtr(ptr, "fallback")
		if result != "fallback" {
			t.Errorf("expected fallback 'fallback', got: %s", result)
		}
	})

	t.Run("non-nil struct pointer", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		value := TestStruct{Name: "test", Age: 25}
		fallback := TestStruct{Name: "fallback", Age: 0}
		result := values.ValueOfPtr(&value, fallback)
		if result.Name != "test" || result.Age != 25 {
			t.Errorf("unexpected result: %+v", result)
		}
	})

	t.Run("nil struct pointer with fallback", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		var ptr *TestStruct
		fallback := TestStruct{Name: "fallback", Age: 0}
		result := values.ValueOfPtr(ptr, fallback)
		if result.Name != "fallback" {
			t.Errorf("expected fallback, got: %+v", result)
		}
	})

	t.Run("non-nil slice pointer", func(t *testing.T) {
		value := []int{1, 2, 3}
		fallback := []int{4, 5, 6}
		result := values.ValueOfPtr(&value, fallback)
		if len(result) != 3 || result[0] != 1 {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("nil slice pointer with fallback", func(t *testing.T) {
		var ptr *[]int
		fallback := []int{4, 5, 6}
		result := values.ValueOfPtr(ptr, fallback)
		if len(result) != 3 {
			t.Errorf("expected fallback slice, got: %v", result)
		}
	})

	t.Run("non-nil bool pointer", func(t *testing.T) {
		value := true
		result := values.ValueOfPtr(&value, false)
		if result != true {
			t.Errorf("expected true, got: %v", result)
		}
	})

	t.Run("nil bool pointer with fallback", func(t *testing.T) {
		var ptr *bool
		result := values.ValueOfPtr(ptr, true)
		if result != true {
			t.Errorf("expected fallback true, got: %v", result)
		}
	})

	t.Run("non-nil float pointer", func(t *testing.T) {
		value := 3.14
		result := values.ValueOfPtr(&value, 0.0)
		if result != 3.14 {
			t.Errorf("expected 3.14, got: %f", result)
		}
	})

	t.Run("nil float pointer with fallback", func(t *testing.T) {
		var ptr *float64
		result := values.ValueOfPtr(ptr, 2.71)
		if result != 2.71 {
			t.Errorf("expected fallback 2.71, got: %f", result)
		}
	})
}

// TestValueOfAny tests the ValueOfAny function
func TestValueOfAny(t *testing.T) {
	t.Run("int conversion success", func(t *testing.T) {
		var input any = 42
		result := values.ValueOfAny(input, 0)
		if result != 42 {
			t.Errorf("expected 42, got: %d", result)
		}
	})

	t.Run("int conversion failure with fallback", func(t *testing.T) {
		var input any = "not an int"
		result := values.ValueOfAny(input, 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("string conversion success", func(t *testing.T) {
		var input any = "hello"
		result := values.ValueOfAny(input, "fallback")
		if result != "hello" {
			t.Errorf("expected 'hello', got: %s", result)
		}
	})

	t.Run("string conversion failure with fallback", func(t *testing.T) {
		var input any = 123
		result := values.ValueOfAny(input, "fallback")
		if result != "fallback" {
			t.Errorf("expected fallback 'fallback', got: %s", result)
		}
	})

	t.Run("nil input with fallback", func(t *testing.T) {
		var input any = nil
		result := values.ValueOfAny(input, "fallback")
		if result != "fallback" {
			t.Errorf("expected fallback 'fallback', got: %s", result)
		}
	})

	t.Run("struct conversion success", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		var input any = TestStruct{Name: "test", Age: 25}
		fallback := TestStruct{Name: "fallback", Age: 0}
		result := values.ValueOfAny(input, fallback)
		if result.Name != "test" || result.Age != 25 {
			t.Errorf("unexpected result: %+v", result)
		}
	})

	t.Run("struct conversion failure with fallback", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		var input any = "not a struct"
		fallback := TestStruct{Name: "fallback", Age: 0}
		result := values.ValueOfAny(input, fallback)
		if result.Name != "fallback" {
			t.Errorf("expected fallback, got: %+v", result)
		}
	})

	t.Run("slice conversion success", func(t *testing.T) {
		var input any = []int{1, 2, 3}
		fallback := []int{4, 5, 6}
		result := values.ValueOfAny(input, fallback)
		if len(result) != 3 || result[0] != 1 {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("slice conversion failure with fallback", func(t *testing.T) {
		var input any = "not a slice"
		fallback := []int{4, 5, 6}
		result := values.ValueOfAny(input, fallback)
		if len(result) != 3 {
			t.Errorf("expected fallback slice, got: %v", result)
		}
	})

	t.Run("map conversion success", func(t *testing.T) {
		var input any = map[string]int{"a": 1, "b": 2}
		fallback := map[string]int{"c": 3}
		result := values.ValueOfAny(input, fallback)
		if result["a"] != 1 {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("map conversion failure with fallback", func(t *testing.T) {
		var input any = "not a map"
		fallback := map[string]int{"c": 3}
		result := values.ValueOfAny(input, fallback)
		if result["c"] != 3 {
			t.Errorf("expected fallback map, got: %v", result)
		}
	})

	t.Run("bool conversion success", func(t *testing.T) {
		var input any = true
		result := values.ValueOfAny(input, false)
		if result != true {
			t.Errorf("expected true, got: %v", result)
		}
	})

	t.Run("bool conversion failure with fallback", func(t *testing.T) {
		var input any = "not a bool"
		result := values.ValueOfAny(input, true)
		if result != true {
			t.Errorf("expected fallback true, got: %v", result)
		}
	})

	t.Run("float64 conversion success", func(t *testing.T) {
		var input any = 3.14
		result := values.ValueOfAny(input, 0.0)
		if result != 3.14 {
			t.Errorf("expected 3.14, got: %f", result)
		}
	})

	t.Run("float64 conversion failure with fallback", func(t *testing.T) {
		var input any = "not a float"
		result := values.ValueOfAny(input, 2.71)
		if result != 2.71 {
			t.Errorf("expected fallback 2.71, got: %f", result)
		}
	})

	t.Run("int to float64 type mismatch", func(t *testing.T) {
		var input any = 42 // int, not float64
		result := values.ValueOfAny(input, 0.0)
		if result != 0.0 {
			t.Errorf("expected fallback 0.0 due to type mismatch, got: %f", result)
		}
	})

	t.Run("pointer conversion success", func(t *testing.T) {
		value := 42
		var input any = &value
		var fallback *int = nil
		result := values.ValueOfAny(input, fallback)
		if result == nil {
			t.Fatal("expected non-nil result")
		}
		if *result != 42 {
			t.Errorf("expected 42, got: %d", *result)
		}
	})
}

// TestValueOfAnyMap tests the ValueOfAnyMap function
func TestValueOfAnyMap(t *testing.T) {
	t.Run("key exists with correct type", func(t *testing.T) {
		m := map[string]any{
			"key": 42,
		}
		result := values.ValueOfAnyMap(m, "key", 0)
		if result != 42 {
			t.Errorf("expected 42, got: %d", result)
		}
	})

	t.Run("key exists with wrong type", func(t *testing.T) {
		m := map[string]any{
			"key": "not an int",
		}
		result := values.ValueOfAnyMap(m, "key", 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("key does not exist", func(t *testing.T) {
		m := map[string]any{
			"other": 42,
		}
		result := values.ValueOfAnyMap(m, "key", 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("empty map", func(t *testing.T) {
		m := map[string]any{}
		result := values.ValueOfAnyMap(m, "key", 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("nil map", func(t *testing.T) {
		var m map[string]any
		result := values.ValueOfAnyMap(m, "key", 100)
		if result != 100 {
			t.Errorf("expected fallback 100, got: %d", result)
		}
	})

	t.Run("nil value in map", func(t *testing.T) {
		m := map[string]any{
			"key": nil,
		}
		result := values.ValueOfAnyMap(m, "key", 100)
		if result != 100 {
			t.Errorf("expected fallback 100 for nil value, got: %d", result)
		}
	})

	t.Run("string key string value", func(t *testing.T) {
		m := map[string]any{
			"key": "hello",
		}
		result := values.ValueOfAnyMap(m, "key", "fallback")
		if result != "hello" {
			t.Errorf("expected 'hello', got: %s", result)
		}
	})

	t.Run("int key", func(t *testing.T) {
		m := map[int]any{
			1: "value1",
			2: "value2",
		}
		result := values.ValueOfAnyMap(m, 1, "fallback")
		if result != "value1" {
			t.Errorf("expected 'value1', got: %s", result)
		}
	})

	t.Run("struct value in map", func(t *testing.T) {
		type TestStruct struct {
			Name string
			Age  int
		}
		m := map[string]any{
			"key": TestStruct{Name: "test", Age: 25},
		}
		fallback := TestStruct{Name: "fallback", Age: 0}
		result := values.ValueOfAnyMap(m, "key", fallback)
		if result.Name != "test" || result.Age != 25 {
			t.Errorf("unexpected result: %+v", result)
		}
	})

	t.Run("slice value in map", func(t *testing.T) {
		m := map[string]any{
			"key": []int{1, 2, 3},
		}
		fallback := []int{4, 5, 6}
		result := values.ValueOfAnyMap(m, "key", fallback)
		if len(result) != 3 || result[0] != 1 {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("map value in map", func(t *testing.T) {
		m := map[string]any{
			"key": map[string]int{"a": 1, "b": 2},
		}
		fallback := map[string]int{"c": 3}
		result := values.ValueOfAnyMap(m, "key", fallback)
		if result["a"] != 1 {
			t.Errorf("unexpected result: %v", result)
		}
	})

	t.Run("bool value in map", func(t *testing.T) {
		m := map[string]any{
			"key": true,
		}
		result := values.ValueOfAnyMap(m, "key", false)
		if result != true {
			t.Errorf("expected true, got: %v", result)
		}
	})

	t.Run("float64 value in map", func(t *testing.T) {
		m := map[string]any{
			"key": 3.14,
		}
		result := values.ValueOfAnyMap(m, "key", 0.0)
		if result != 3.14 {
			t.Errorf("expected 3.14, got: %f", result)
		}
	})

	t.Run("multiple keys in map", func(t *testing.T) {
		m := map[string]any{
			"key1": 1,
			"key2": 2,
			"key3": 3,
		}
		result := values.ValueOfAnyMap(m, "key2", 0)
		if result != 2 {
			t.Errorf("expected 2, got: %d", result)
		}
	})
}

// BenchmarkValueOfPtr benchmarks the ValueOfPtr function
func BenchmarkValueOfPtr(b *testing.B) {
	b.Run("non-nil struct pointer", func(b *testing.B) {
		type TestStruct struct {
			Name string
			Age  int
		}
		value := TestStruct{Name: "test", Age: 25}
		ptr := &value
		fallback := TestStruct{Name: "fallback", Age: 0}
		for b.Loop() {
			_ = values.ValueOfPtr(ptr, fallback)
		}
	})
}

// BenchmarkValueOfAny benchmarks the ValueOfAny function
func BenchmarkValueOfAny(b *testing.B) {
	b.Run("struct conversion success", func(b *testing.B) {
		type TestStruct struct {
			Name string
			Age  int
		}
		var input any = TestStruct{Name: "test", Age: 25}
		fallback := TestStruct{Name: "fallback", Age: 0}
		for b.Loop() {
			_ = values.ValueOfAny(input, fallback)
		}
	})
}

// BenchmarkValueOfAnyMap benchmarks the ValueOfAnyMap function
func BenchmarkValueOfAnyMap(b *testing.B) {
	b.Run("large map", func(b *testing.B) {
		m := make(map[string]any)
		for i := range 1000 {
			m[string(rune('a'+i%26))+string(rune('a'+i/26))] = i
		}
		m["target"] = 42
		for b.Loop() {
			_ = values.ValueOfAnyMap(m, "target", 0)
		}
	})
}

// BenchmarkIsReadableAsciiString benchmarks the IsReadableAsciiString function.
func BenchmarkIsReadableAsciiString(b *testing.B) {
	b.Run("valid input", func(b *testing.B) {
		for b.Loop() {
			_ = values.IsReadableAsciiString("aZ09_-.123456789")
		}
	})

	b.Run("invalid input", func(b *testing.B) {
		for b.Loop() {
			_ = values.IsReadableAsciiString("aZ09@123")
		}
	})
}

// BenchmarkIsReadableAsciiRune benchmarks the IsReadableAsciiRune function.
func BenchmarkIsReadableAsciiRune(b *testing.B) {
	b.Run("valid input", func(b *testing.B) {
		for b.Loop() {
			_ = values.IsReadableAsciiRune('a')
		}
	})

	b.Run("invalid input", func(b *testing.B) {
		for b.Loop() {
			_ = values.IsReadableAsciiRune('@')
		}
	})
}
