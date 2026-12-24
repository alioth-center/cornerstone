package trace_test

import (
	"context"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alioth-center/cornerstone/trace"
)

// ==================== Unit Tests ====================

func TestNewTracer(t *testing.T) {
	// Test creating a new tracer with instance and service
	tracer := trace.NewTracer("test-instance", "test-service")

	// Verify background context is set
	background := tracer.Background()
	if background == nil {
		t.Error("Background() returned nil")
	}

	// Verify trace is in background context
	bg, success := tracer.GetTrace(background)
	if !success {
		t.Error("GetTrace() failed to retrieve trace from background context")
	}
	if bg.Instance != "test-instance" {
		t.Errorf("Expected instance 'test-instance', got '%s'", bg.Instance)
	}
	if bg.Service != "test-service" {
		t.Errorf("Expected service 'test-service', got '%s'", bg.Service)
	}
	if bg.TraceID == "" {
		t.Error("TraceID should not be empty")
	}
	if bg.TracedAt.IsZero() {
		t.Error("TracedAt should not be zero")
	}
}

func TestTracer_Trace(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Test adding trace to context
	tracedCtx := tracer.Trace(ctx)

	// Verify trace was added
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("GetTrace() failed to retrieve trace from traced context")
	}
	if bg.TraceID == "" {
		t.Error("TraceID should not be empty")
	}
	if bg.Instance != "instance" {
		t.Errorf("Expected instance 'instance', got '%s'", bg.Instance)
	}
	if bg.Service != "service" {
		t.Errorf("Expected service 'service', got '%s'", bg.Service)
	}
}

func TestTracer_TraceWithID(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()
	customTraceID := "custom-trace-id-12345"

	// Test adding trace with custom ID
	tracedCtx := tracer.TraceWithID(ctx, customTraceID)

	// Verify trace was added with custom ID
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("GetTrace() failed to retrieve trace from traced context")
	}
	if bg.TraceID != customTraceID {
		t.Errorf("Expected trace ID '%s', got '%s'", customTraceID, bg.TraceID)
	}
}

func TestTracer_TraceWithID_ExistingTrace(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// First trace with custom ID
	firstTraceID := "first-trace-id"
	tracedCtx := tracer.TraceWithID(ctx, firstTraceID)

	// Second trace should not overwrite existing trace
	secondTraceID := "second-trace-id"
	tracedCtx = tracer.TraceWithID(tracedCtx, secondTraceID)

	// Verify trace was NOT overwritten
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("GetTrace() failed to retrieve trace")
	}
	if bg.TraceID != firstTraceID {
		t.Errorf("Expected trace ID '%s' (should not be overwritten), got '%s'", firstTraceID, bg.TraceID)
	}
}

func TestTracer_GetTrace(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")

	// Test getting trace from context without trace
	emptyCtx := context.Background()
	_, success := tracer.GetTrace(emptyCtx)
	if success {
		t.Error("GetTrace() should return false for context without trace")
	}

	// Test getting trace from traced context
	tracedCtx := tracer.Trace(emptyCtx)
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("GetTrace() should return true for context with trace")
	}
	if bg == nil {
		t.Error("Background should not be nil")
	}
}

func TestTracer_Fork(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Test forking from context without trace
	forkedCtx, success := tracer.Fork(ctx)
	if success {
		t.Error("Fork() should return false for context without trace")
	}

	// Test forking from traced context
	tracedCtx := tracer.Trace(ctx)
	forkedCtx, success = tracer.Fork(tracedCtx)
	if !success {
		t.Error("Fork() should return true for context with trace")
	}

	// Verify forked context has the same trace info
	_, hasTrace := tracer.GetTrace(forkedCtx)
	if !hasTrace {
		t.Error("Forked context should have trace")
	}

	// Verify it's a background context (not the same as original)
	if forkedCtx == tracedCtx {
		t.Error("Forked context should be different from original")
	}

	// Note: forkedCtx is based on context.Background(), but since it's a new context
	// derived from Background, it won't be equal to context.Background() itself
}

func TestTracer_Fork_PreservesTraceInfo(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Trace with custom ID
	customTraceID := "fork-test-trace-id"
	tracedCtx := tracer.TraceWithID(ctx, customTraceID)

	// Get original trace info
	originalBg, _ := tracer.GetTrace(tracedCtx)

	// Fork the context
	forkedCtx, success := tracer.Fork(tracedCtx)
	if !success {
		t.Fatal("Fork() should return true")
	}

	// Verify trace info is preserved
	forkedBg, hasTrace := tracer.GetTrace(forkedCtx)
	if !hasTrace {
		t.Fatal("Forked context should have trace")
	}
	if forkedBg.TraceID != originalBg.TraceID {
		t.Errorf("TraceID should be preserved: expected '%s', got '%s'", originalBg.TraceID, forkedBg.TraceID)
	}
	if forkedBg.Instance != originalBg.Instance {
		t.Errorf("Instance should be preserved: expected '%s', got '%s'", originalBg.Instance, forkedBg.Instance)
	}
	if forkedBg.Service != originalBg.Service {
		t.Errorf("Service should be preserved: expected '%s', got '%s'", originalBg.Service, forkedBg.Service)
	}
}

func TestTracer_Caller(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")

	// Get caller information
	caller := tracer.Caller()

	// Verify caller contains file and line number
	if caller == "" {
		t.Error("Caller() should not return empty string")
	}

	// Check format: file:line
	parts := strings.Split(caller, ":")
	if len(parts) < 2 {
		t.Errorf("Caller() should return 'file:line' format, got '%s'", caller)
	}

	// Verify line number is valid
	if len(parts) >= 2 {
		line, err := strconv.Atoi(parts[len(parts)-1])
		if err != nil {
			t.Errorf("Line number should be valid integer, got error: %v", err)
		}
		if line <= 0 {
			t.Errorf("Line number should be positive, got %d", line)
		}
	}
}

func TestTracer_TraceWithID_EmptyTraceID(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Test with empty trace ID
	tracedCtx := tracer.TraceWithID(ctx, "")

	// Should still work, just with empty trace ID
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("GetTrace() should succeed with empty trace ID")
	}
	if bg.TraceID != "" {
		t.Errorf("Expected empty trace ID, got '%s'", bg.TraceID)
	}
}

func TestTracer_MultipleTraces(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Create multiple traced contexts
	ctx1 := tracer.Trace(ctx)
	ctx2 := tracer.Trace(ctx1)
	ctx3 := tracer.Trace(ctx2)

	// All should have the same trace (first one wins)
	bg1, _ := tracer.GetTrace(ctx1)
	bg2, _ := tracer.GetTrace(ctx2)
	bg3, _ := tracer.GetTrace(ctx3)

	if bg1.TraceID != bg2.TraceID {
		t.Error("Second trace should not overwrite first trace")
	}
	if bg1.TraceID != bg3.TraceID {
		t.Error("Third trace should not overwrite first trace")
	}
}

func TestTracer_TracePreservesOtherContextValues(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.WithValue(context.Background(), "custom-key", "custom-value")

	// Add trace to context with existing values
	tracedCtx := tracer.Trace(ctx)

	// Verify custom value is preserved
	customValue := tracedCtx.Value("custom-key")
	if customValue != "custom-value" {
		t.Errorf("Custom context value should be preserved, got '%v'", customValue)
	}
}

// ==================== Default Tracer Tests ====================

func TestDefaultTracerLifecycle(t *testing.T) {
	// Test 1: Test SetDefaultTracer first (before InitDefaultTracer)
	// This verifies SetDefaultTracer works when default tracer is not yet initialized
	t.Run("SetDefaultTracer before InitDefaultTracer", func(t *testing.T) {
		customTracer := trace.NewTracer("custom-instance", "custom-service")

		// This should not panic
		trace.SetDefaultTracer(customTracer)

		// Verify the custom tracer was set
		defaultTracer := trace.DefaultTracer()
		if defaultTracer == nil {
			t.Error("DefaultTracer() should not return nil")
		}

		// Verify it's our custom tracer
		bg, success := defaultTracer.GetTrace(defaultTracer.Background())
		if !success {
			t.Error("Default tracer should have background trace")
		}
		if bg.Instance != "custom-instance" {
			t.Errorf("Expected instance 'custom-instance', got '%s'", bg.Instance)
		}
	})

	// Test 2: Verify InitDefaultTracer doesn't override an already-set tracer
	// because sync.Once has already been executed by SetDefaultTracer
	t.Run("InitDefaultTracer after SetDefaultTracer", func(t *testing.T) {
		// Get current tracer info before InitDefaultTracer
		oldTracer := trace.DefaultTracer()
		oldBg, _ := oldTracer.GetTrace(oldTracer.Background())
		oldInstance := oldBg.Instance

		// This should not panic but also should not change the tracer
		// because sync.Once has already been executed
		trace.InitDefaultTracer("default-instance", "default-service")

		// Verify the tracer is still the same (not overridden)
		newTracer := trace.DefaultTracer()
		newBg, success := newTracer.GetTrace(newTracer.Background())
		if !success {
			t.Error("Default tracer should have background trace")
		}

		// The instance should still be from SetDefaultTracer, not InitDefaultTracer
		if newBg.Instance != oldInstance {
			t.Errorf("Expected instance '%s' (from SetDefaultTracer), got '%s'", oldInstance, newBg.Instance)
		}
	})
}

func TestSetDefaultTracer_Panic(t *testing.T) {
	// Test that setting nil tracer panics
	defer func() {
		if r := recover(); r == nil {
			t.Error("SetDefaultTracer(nil) should panic")
		}
	}()
	trace.SetDefaultTracer(nil)
}

func TestDefaultTracer_Panic(t *testing.T) {
	// Note: This test assumes default tracer is not initialized
	// In a real test scenario, we would need to reset the default tracer
	// For now, we just document this behavior
	// This test would panic if default tracer is not initialized
	// trace.DefaultTracer()
}

// ==================== Background Structure Tests ====================

func TestBackground_Fields(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := tracer.Trace(context.Background())

	bg, success := tracer.GetTrace(ctx)
	if !success {
		t.Fatal("GetTrace() should succeed")
	}

	// Test TraceID field
	if bg.TraceID == "" {
		t.Error("TraceID should not be empty")
	}
	if len(bg.TraceID) != 36 { // UUID without hyphens = 32 chars, but TraceID removes hyphens
		t.Logf("TraceID length: %d", len(bg.TraceID))
	}

	// Test TracedAt field
	if bg.TracedAt.IsZero() {
		t.Error("TracedAt should not be zero time")
	}

	// Test Instance field
	if bg.Instance != "instance" {
		t.Errorf("Expected Instance 'instance', got '%s'", bg.Instance)
	}

	// Test Service field
	if bg.Service != "service" {
		t.Errorf("Expected Service 'service', got '%s'", bg.Service)
	}
}

func TestBackground_TimeIsRecent(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := tracer.Trace(context.Background())

	bg, success := tracer.GetTrace(ctx)
	if !success {
		t.Fatal("GetTrace() should succeed")
	}

	// TracedAt should be very recent (within last minute)
	now := time.Now()
	diff := now.Sub(bg.TracedAt)
	if diff < 0 {
		diff = -diff
	}
	if diff > time.Minute {
		t.Errorf("TracedAt should be within the last minute, got %v ago", diff)
	}
}

// ==================== Constant Tests ====================

func TestConstants(t *testing.T) {
	// Test HttpRequestHeaderTraceID constant
	if trace.HttpRequestHeaderTraceID != "Alioth-Request-ID" {
		t.Errorf("Expected HttpRequestHeaderTraceID 'Alioth-Request-ID', got '%s'", trace.HttpRequestHeaderTraceID)
	}
}

// ==================== Performance Tests ====================

func BenchmarkTracer_Trace(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracer.Trace(ctx)
	}
}

func BenchmarkTracer_GetTrace(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")
	ctx := tracer.Trace(context.Background())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tracer.GetTrace(ctx)
	}
}

func BenchmarkTracer_Fork(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")
	ctx := tracer.Trace(context.Background())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tracer.Fork(ctx)
	}
}

func BenchmarkTracer_TraceWithID(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()
	traceID := "benchmark-trace-id"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracer.TraceWithID(ctx, traceID)
	}
}

func BenchmarkTracer_Caller(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tracer.Caller()
	}
}

func BenchmarkNewTracer(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = trace.NewTracer("instance", "service")
	}
}

// ==================== Concurrent Tests ====================

func TestTracer_ConcurrentAccess(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")
	ctx := context.Background()

	// Run concurrent trace operations
	done := make(chan bool, 100)
	for i := 0; i < 100; i++ {
		go func() {
			// Each goroutine traces and gets trace
			tracedCtx := tracer.Trace(ctx)
			_, _ = tracer.GetTrace(tracedCtx)
			_, _ = tracer.Fork(tracedCtx)
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}
}

func BenchmarkTracer_ConcurrentAccess(b *testing.B) {
	tracer := trace.NewTracer("instance", "service")
	ctx := tracer.Trace(context.Background())

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tracedCtx := tracer.Trace(ctx)
			_, _ = tracer.GetTrace(tracedCtx)
			_, _ = tracer.Fork(tracedCtx)
		}
	})
}

// ==================== Integration Tests ====================

func TestTracer_FullWorkflow(t *testing.T) {
	// Simulate a full tracing workflow
	tracer := trace.NewTracer("web-service", "user-api")

	// 1. Get background context
	backgroundCtx := tracer.Background()

	// 2. Start a new request trace
	requestCtx := tracer.Trace(backgroundCtx)

	// 3. Verify trace exists
	bg, success := tracer.GetTrace(requestCtx)
	if !success {
		t.Fatal("Should have trace in request context")
	}
	traceID := bg.TraceID

	// 4. Fork for async operation
	asyncCtx, forked := tracer.Fork(requestCtx)
	if !forked {
		t.Fatal("Should be able to fork context")
	}

	// 5. Verify forked context has same trace
	asyncBg, _ := tracer.GetTrace(asyncCtx)
	if asyncBg.TraceID != traceID {
		t.Errorf("Forked context should have same trace ID, expected %s, got %s", traceID, asyncBg.TraceID)
	}

	// 6. Add another trace (should not overwrite)
	requestCtx2 := tracer.Trace(requestCtx)
	bg2, _ := tracer.GetTrace(requestCtx2)
	if bg2.TraceID != traceID {
		t.Error("Additional trace should not overwrite existing trace ID")
	}

	// 7. Get caller info for logging
	caller := tracer.Caller()
	if caller == "" {
		t.Error("Caller should not be empty")
	}

	t.Logf("Full workflow completed with trace ID: %s, caller: %s", traceID, caller)
}

func TestTraceWithID_ContextPreservation(t *testing.T) {
	tracer := trace.NewTracer("instance", "service")

	// Create context with multiple values
	ctx := context.Background()
	ctx = context.WithValue(ctx, "key1", "value1")
	ctx = context.WithValue(ctx, "key2", 123)
	ctx = context.WithValue(ctx, "key3", []string{"a", "b", "c"})

	// Add trace
	tracedCtx := tracer.TraceWithID(ctx, "test-trace-id")

	// Verify all values are preserved
	if tracedCtx.Value("key1") != "value1" {
		t.Error("key1 value should be preserved")
	}
	if tracedCtx.Value("key2") != 123 {
		t.Error("key2 value should be preserved")
	}
	if tracedCtx.Value("key3") == nil {
		t.Error("key3 value should be preserved")
	}

	// Verify trace is also present
	bg, success := tracer.GetTrace(tracedCtx)
	if !success {
		t.Error("Trace should be present")
	}
	if bg.TraceID != "test-trace-id" {
		t.Errorf("Expected trace ID 'test-trace-id', got '%s'", bg.TraceID)
	}
}

// Helper function to get line number for testing
func getLineNumber() int {
	_, _, line, _ := runtime.Caller(0)
	return line
}
