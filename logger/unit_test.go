package logger_test

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alioth-center/cornerstone/logger"
)

func TestLevel_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		level logger.Level
		want  string
	}{
		{name: "debug", level: logger.LevelDebug, want: "debug"},
		{name: "info", level: logger.LevelInfo, want: "info"},
		{name: "warn", level: logger.LevelWarn, want: "warn"},
		{name: "error", level: logger.LevelError, want: "error"},
		{name: "fatal", level: logger.LevelFatal, want: "fatal"},
		{name: "below_range", level: logger.Level(-1), want: "unknown"},
		{name: "above_range", level: logger.Level(99), want: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.level.String()
			if got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  logger.Level
	}{
		{name: "debug", input: "debug", want: logger.LevelDebug},
		{name: "info", input: "info", want: logger.LevelInfo},
		{name: "warn", input: "warn", want: logger.LevelWarn},
		{name: "error", input: "error", want: logger.LevelError},
		{name: "fatal", input: "fatal", want: logger.LevelFatal},
		{name: "trim_and_lower", input: "  InFo  ", want: logger.LevelInfo},
		{name: "unknown_defaults_debug", input: "trace", want: logger.LevelDebug},
		{name: "empty_defaults_debug", input: "", want: logger.LevelDebug},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := logger.ParseLevel(tt.input)
			if got != tt.want {
				t.Fatalf("ParseLevel(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestNormalRotator_IndexKey(t *testing.T) {
	t.Parallel()

	basePath := "/tmp/logs/app.log"
	rotator := logger.NewNormalRotator(basePath)

	if got := rotator.IndexKey(); got != basePath {
		t.Fatalf("IndexKey() = %q, want %q", got, basePath)
	}
}

func TestTimeRotator_IndexKey(t *testing.T) {
	t.Parallel()

	basePath := "/tmp/logs"
	prefix := "app-"
	layout := "2006010215"

	rotator := logger.NewTimeRotator(basePath, prefix, layout)
	key := rotator.IndexKey()

	if !strings.HasPrefix(key, filepath.Join(basePath, prefix)) {
		t.Fatalf("IndexKey() = %q, want prefix %q", key, filepath.Join(basePath, prefix))
	}

	wantLen := len(filepath.Join(basePath, prefix)) + len(time.Now().Format(layout))
	if len(key) != wantLen {
		t.Fatalf("IndexKey() length = %d, want %d", len(key), wantLen)
	}
}

func TestNewAlloyWriter_PanicOnInvalidConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		config *logger.AlloyWriterConfig
	}{
		{name: "nil_config", config: nil},
		{name: "empty_endpoint", config: &logger.AlloyWriterConfig{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			defer func() {
				if r := recover(); r == nil {
					t.Fatal("expected panic, got nil")
				}
			}()

			_ = logger.NewAlloyWriter(tt.config)
		})
	}
}

func TestAlloyWriter_SendAndHeaders(t *testing.T) {
	resultChan := make(chan struct {
		authHeader  string
		contentType string
		body        string
	}, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawBody, _ := io.ReadAll(r.Body)
		resultChan <- struct {
			authHeader  string
			contentType string
			body        string
		}{
			authHeader:  r.Header.Get("Authorization"),
			contentType: r.Header.Get("Content-Type"),
			body:        string(rawBody),
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	writer := logger.NewAlloyWriter(&logger.AlloyWriterConfig{
		Endpoint:    server.URL,
		BearerToken: "token-123",
		Timeout:     2 * time.Second,
	})

	payload := `{"message":"hello"}`
	writer.WriteLog(bytes.NewBufferString(payload))

	var result struct {
		authHeader  string
		contentType string
		body        string
	}
	select {
	case result = <-resultChan:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for alloy writer request")
	}

	if result.authHeader != "Bearer token-123" {
		t.Fatalf("Authorization header = %q, want %q", result.authHeader, "Bearer token-123")
	}
	if result.contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want %q", result.contentType, "application/json")
	}
	if result.body != payload {
		t.Fatalf("body = %q, want %q", result.body, payload)
	}
}

func TestAlloyWriter_BasicAuthHeader(t *testing.T) {
	authHeaderChan := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeaderChan <- r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	writer := logger.NewAlloyWriter(&logger.AlloyWriterConfig{
		Endpoint: server.URL,
		Username: "alice",
		Password: "secret",
	})

	writer.WriteLog(bytes.NewBufferString(`{"ok":true}`))

	var authHeader string
	select {
	case authHeader = <-authHeaderChan:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for alloy writer request")
	}

	want := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:secret"))
	if authHeader != want {
		t.Fatalf("Authorization header = %q, want %q", authHeader, want)
	}
}

func TestFileWriter_WriteAndClose(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "app.log")

	writer := logger.NewFileWriter(logger.NewNormalRotator(target))

	lines := []string{"line1\n", "line2\n", "line3\n"}
	for _, line := range lines {
		writer.WriteLog(bytes.NewBufferString(line))
	}

	deadline := time.Now().Add(2 * time.Second)
	var got string
	for {
		data, err := os.ReadFile(target)
		if err == nil {
			got = string(data)
			break
		}

		if !os.IsNotExist(err) {
			t.Fatalf("ReadFile() error = %v", err)
		}

		if time.Now().After(deadline) {
			t.Fatalf("log file not created before timeout: %s", target)
		}

		time.Sleep(10 * time.Millisecond)
	}
	for _, line := range lines {
		if !strings.Contains(got, line) {
			t.Fatalf("final log content %q does not contain %q", got, line)
		}
	}
}

func BenchmarkParseLevel(b *testing.B) {
	cases := []string{"debug", "info", "warn", "error", "fatal", "unknown"}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = logger.ParseLevel(cases[i%len(cases)])
	}
}

func BenchmarkLevelString(b *testing.B) {
	levels := []logger.Level{
		logger.LevelDebug,
		logger.LevelInfo,
		logger.LevelWarn,
		logger.LevelError,
		logger.LevelFatal,
		logger.Level(-1),
	}
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = levels[i%len(levels)].String()
	}
}

func BenchmarkFileWriter_WriteLog(b *testing.B) {
	tmpDir := b.TempDir()
	target := filepath.Join(tmpDir, "bench.log")
	writer := logger.NewFileWriter(logger.NewNormalRotator(target))
	defer func() { _ = writer.Close() }()

	payload := []byte(`{"level":"info","message":"benchmark"}` + "\n")
	bufPool := sync.Pool{
		New: func() any {
			return bytes.NewBuffer(make([]byte, 0, len(payload)))
		},
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		buf := bufPool.Get().(*bytes.Buffer)
		buf.Reset()
		_, _ = buf.Write(payload)
		writer.WriteLog(buf)
	}
}

func BenchmarkAlloyWriter_WriteLog(b *testing.B) {
	var reqCount atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqCount.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	writer := logger.NewAlloyWriter(&logger.AlloyWriterConfig{
		Endpoint: server.URL,
		Timeout:  5 * time.Second,
	})
	defer func() { _ = writer.Close() }()

	payload := []byte(`{"level":"info","message":"benchmark"}`)
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		writer.WriteLog(bytes.NewBuffer(payload))
	}

	b.StopTimer()
	_ = reqCount.Load()
}
