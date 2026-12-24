package requester_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/alioth-center/cornerstone/requester"
)

// ============================================================================
// Request Builder Tests
// ============================================================================

func TestNewRequest(t *testing.T) {
	tests := []struct {
		name      string
		marshaler func(data any) (body *bytes.Buffer, err error)
	}{
		{
			name:      "with custom marshaler",
			marshaler: jsonMarshaler,
		},
		{
			name:      "with nil marshaler",
			marshaler: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := requester.NewRequest(tt.marshaler)
			if req == nil {
				t.Error("NewRequest() returned nil")
			}
		})
	}
}

func TestNewJsonRequest(t *testing.T) {
	req := requester.NewJsonRequest()
	if req == nil {
		t.Error("NewJsonRequest() returned nil")
	}
}

// ============================================================================
// Request Build Tests
// ============================================================================

func TestRequest_Build_Success(t *testing.T) {
	tests := []struct {
		name       string
		setupReq   func(r requester.Request)
		wantMethod string
		wantURL    string
		wantHeader map[string]string
		wantQuery  map[string]string
	}{
		{
			name: "basic GET request",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodGet).
					RequestURL("http://example.com/test")
			},
			wantMethod: http.MethodGet,
			wantURL:    "http://example.com/test",
		},
		{
			name: "request with custom header",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodGet).
					RequestURL("http://example.com/test").
					Header("X-Custom-Header", "custom-value")
			},
			wantMethod: http.MethodGet,
			wantURL:    "http://example.com/test",
			wantHeader: map[string]string{"X-Custom-Header": "custom-value"},
		},
		{
			name: "request with query parameters",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodGet).
					RequestURL("http://example.com/test").
					Query("foo", "bar").
					Query("baz", "qux")
			},
			wantMethod: http.MethodGet,
			wantURL:    "http://example.com/test",
			wantQuery:  map[string]string{"foo": "bar", "baz": "qux"},
		},
		{
			name: "POST request with JSON data",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodPost).
					RequestURL("http://example.com/test").
					Data(map[string]string{"key": "value"})
			},
			wantMethod: http.MethodPost,
			wantURL:    "http://example.com/test",
		},
		{
			name: "request with custom User-Agent should not be overwritten",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodGet).
					RequestURL("http://example.com/test").
					Header("User-Agent", "MyCustomAgent/1.0")
			},
			wantMethod: http.MethodGet,
			wantURL:    "http://example.com/test",
			wantHeader: map[string]string{"User-Agent": "MyCustomAgent/1.0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := requester.NewJsonRequest()
			tt.setupReq(req)

			httpReq, err := req.Build()
			if err != nil {
				t.Fatalf("Build() error = %v", err)
			}

			if httpReq.Method != tt.wantMethod {
				t.Errorf("Method = %q, want %q", httpReq.Method, tt.wantMethod)
			}

			// Check URL without query for comparison
			if httpReq.URL.Scheme+"://"+httpReq.URL.Host+httpReq.URL.Path != tt.wantURL {
				t.Errorf("URL = %q, want %q", httpReq.URL.String(), tt.wantURL)
			}

			// Check headers
			for key, wantValue := range tt.wantHeader {
				if gotValue := httpReq.Header.Get(key); gotValue != wantValue {
					t.Errorf("Header[%q] = %q, want %q", key, gotValue, wantValue)
				}
			}

			// Check query parameters
			for key, wantValue := range tt.wantQuery {
				if gotValue := httpReq.URL.Query().Get(key); gotValue != wantValue {
					t.Errorf("Query[%q] = %q, want %q", key, gotValue, wantValue)
				}
			}
		})
	}
}

func TestRequest_Build_DefaultUserAgent(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test")

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	userAgent := httpReq.Header.Get("User-Agent")
	if userAgent != "CornerstoneClient/v1.0.0" {
		t.Errorf("User-Agent = %q, want %q", userAgent, "CornerstoneClient/v1.0.0")
	}
}

func TestRequest_Build_Errors(t *testing.T) {
	tests := []struct {
		name     string
		setupReq func(r requester.Request)
		wantErr  error
	}{
		{
			name: "nil context",
			setupReq: func(r requester.Request) {
				r.Method(http.MethodGet).RequestURL("http://example.com")
			},
			wantErr: requester.ErrNilRequestContext,
		},
		{
			name: "nil method",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).RequestURL("http://example.com")
			},
			wantErr: requester.ErrNilRequestMethod,
		},
		{
			name: "nil URL",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).Method(http.MethodGet)
			},
			wantErr: requester.ErrNilRequestURL,
		},
		{
			name: "nil marshaler with data",
			setupReq: func(r requester.Request) {
				r.Context(context.Background()).
					Method(http.MethodPost).
					RequestURL("http://example.com").
					Data(map[string]string{"key": "value"})
			},
			wantErr: requester.ErrNilDataMarshaler,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use NewRequest with nil marshaler for the marshaler error test
			var req requester.Request
			if tt.name == "nil marshaler with data" {
				req = requester.NewRequest(nil)
			} else {
				req = requester.NewJsonRequest()
			}
			tt.setupReq(req)

			_, err := req.Build()
			if err == nil {
				t.Fatal("Build() expected error, got nil")
			}
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Build() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestRequest_Build_InvalidURL(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("://invalid-url")

	_, err := req.Build()
	if err == nil {
		t.Error("Build() expected error for invalid URL, got nil")
	}
}

// ============================================================================
// Request Fluent API Tests
// ============================================================================

func TestRequest_FluentAPI(t *testing.T) {
	req := requester.NewJsonRequest()

	// Test that all methods return the same request object for chaining
	result := req.Context(context.Background())
	if result == nil {
		t.Error("Context() returned nil")
	}

	result = req.Method(http.MethodGet)
	if result == nil {
		t.Error("Method() returned nil")
	}

	result = req.Data(map[string]string{"key": "value"})
	if result == nil {
		t.Error("Data() returned nil")
	}

	result = req.Query("foo", "bar")
	if result == nil {
		t.Error("Query() returned nil")
	}

	result = req.Header("X-Test", "value")
	if result == nil {
		t.Error("Header() returned nil")
	}

	result = req.RequestURL("http://example.com")
	if result == nil {
		t.Error("RequestURL() returned nil")
	}
}

// ============================================================================
// Client Tests
// ============================================================================

func TestNewClient(t *testing.T) {
	rawClient := http.Client{}
	client := requester.NewClient(rawClient, http.DefaultTransport)

	if client == nil {
		t.Error("NewClient() returned nil")
	}
}

func TestClient_RawClient(t *testing.T) {
	rawClient := http.Client{}
	client := requester.NewClient(rawClient, http.DefaultTransport)

	returnedRawClient := client.RawClient()
	if returnedRawClient == nil {
		t.Error("RawClient() returned nil")
	}
}

func TestClient_DoRequest_Success(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify default User-Agent is set
		if ua := r.Header.Get("User-Agent"); ua != "CornerstoneClient/v1.0.0" {
			t.Errorf("Expected User-Agent %q, got %q", "CornerstoneClient/v1.0.0", ua)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	client := requester.NewClient(http.Client{}, http.DefaultTransport)

	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL(server.URL + "/test")

	resp, err := client.DoRequest(req)
	if err != nil {
		t.Fatalf("DoRequest() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestClient_DoRequest_BuildError(t *testing.T) {
	client := requester.NewClient(http.Client{}, http.DefaultTransport)

	req := requester.NewJsonRequest()
	// Missing required fields will cause Build() to fail
	req.Context(context.Background())

	_, err := client.DoRequest(req)
	if err == nil {
		t.Error("DoRequest() expected error for invalid request, got nil")
	}
}

func TestClient_DoRawRequest_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	client := requester.NewClient(http.Client{}, http.DefaultTransport)

	httpReq, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, server.URL, nil)
	resp, err := client.DoRawRequest(httpReq)
	if err != nil {
		t.Fatalf("DoRawRequest() error = %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

// ============================================================================
// Middleware Tests
// ============================================================================

func TestMiddlewareChain_Build(t *testing.T) {
	var executionOrder []string

	middleware1 := func(next http.RoundTripper) http.RoundTripper {
		return requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
			executionOrder = append(executionOrder, "middleware1-before")
			resp, err := next.RoundTrip(req)
			executionOrder = append(executionOrder, "middleware1-after")
			return resp, err
		})
	}

	middleware2 := func(next http.RoundTripper) http.RoundTripper {
		return requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
			executionOrder = append(executionOrder, "middleware2-before")
			resp, err := next.RoundTrip(req)
			executionOrder = append(executionOrder, "middleware2-after")
			return resp, err
		})
	}

	chain := requester.MiddlewareChain{middleware1, middleware2}
	transport := chain.Build(http.DefaultTransport)

	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
	_, _ = transport.RoundTrip(req)

	// Middleware should execute in order: middleware1 -> middleware2 -> default transport
	expected := []string{
		"middleware1-before",
		"middleware2-before",
		"middleware2-after",
		"middleware1-after",
	}

	if len(executionOrder) != len(expected) {
		t.Fatalf("Execution order length = %d, want %d", len(executionOrder), len(expected))
	}

	for i, want := range expected {
		if executionOrder[i] != want {
			t.Errorf("Execution order[%d] = %q, want %q", i, executionOrder[i], want)
		}
	}
}

func TestMiddlewareChain_Use(t *testing.T) {
	middleware := func(next http.RoundTripper) http.RoundTripper {
		return next
	}

	chain := requester.MiddlewareChain{middleware}
	newChain := chain.Use(middleware, middleware)

	if len(newChain) != 3 {
		t.Errorf("Use() chain length = %d, want %d", len(newChain), 3)
	}
}

func TestTripperFunc(t *testing.T) {
	called := false
	tripper := requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
		called = true
		return &http.Response{StatusCode: http.StatusOK}, nil
	})

	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)
	resp, err := tripper.RoundTrip(req)

	if err != nil {
		t.Fatalf("RoundTrip() error = %v", err)
	}
	if !called {
		t.Error("TripperFunc was not called")
	}
	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

// ============================================================================
// Integration Tests
// ============================================================================

func TestClient_FullRequestFlow(t *testing.T) {
	// Create a test server that echoes the request details
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Read request body
		body, _ := io.ReadAll(r.Body)

		response := map[string]interface{}{
			"method":  r.Method,
			"path":    r.URL.Path,
			"query":   r.URL.Query(),
			"headers": r.Header,
			"body":    string(body),
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	// Create client with middleware
	var loggedMessages []string
	loggingMiddleware := func(next http.RoundTripper) http.RoundTripper {
		return requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
			loggedMessages = append(loggedMessages, "request started")
			resp, err := next.RoundTrip(req)
			loggedMessages = append(loggedMessages, "request completed")
			return resp, err
		})
	}

	rawClient := http.Client{}
	client := requester.NewClient(rawClient, http.DefaultTransport, loggingMiddleware)

	// Build request
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodPost).
		RequestURL(server.URL+"/api/test").
		Query("param1", "value1").
		Header("X-Custom-Header", "custom-value").
		Data(map[string]string{"dataKey": "dataValue"})

	// Execute request
	resp, err := client.DoRequest(req)
	if err != nil {
		t.Fatalf("DoRequest() error = %v", err)
	}
	defer resp.Body.Close()

	// Verify response
	if resp.StatusCode != http.StatusOK {
		t.Errorf("StatusCode = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	// Verify middleware was executed
	if len(loggedMessages) != 2 {
		t.Errorf("logged messages count = %d, want %d", len(loggedMessages), 2)
	}
}

// ============================================================================
// Helper Functions
// ============================================================================

func jsonMarshaler(data any) (body *bytes.Buffer, err error) {
	body = &bytes.Buffer{}
	err = json.NewEncoder(body).Encode(data)
	return body, err
}

// ============================================================================
// Table-driven test for HTTP methods
// ============================================================================

func TestRequest_HttpMethods(t *testing.T) {
	methods := []string{
		http.MethodGet,
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
		http.MethodHead,
		http.MethodOptions,
	}

	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			req := requester.NewJsonRequest()
			req.Context(context.Background()).
				Method(method).
				RequestURL("http://example.com/test")

			httpReq, err := req.Build()
			if err != nil {
				t.Fatalf("Build() error = %v", err)
			}

			if httpReq.Method != method {
				t.Errorf("Method = %q, want %q", httpReq.Method, method)
			}
		})
	}
}

// ============================================================================
// Edge Cases
// ============================================================================

func TestRequest_Build_EmptyData(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test").
		Data(nil) // nil data should not cause error

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if httpReq.Body != nil {
		t.Error("Expected nil body for nil data")
	}
}

func TestRequest_Query_Multiple(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test").
		Query("foo", "bar").
		Query("foo", "baz") // Same key, different value

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	values := httpReq.URL.Query()["foo"]
	if len(values) != 2 {
		t.Errorf("Query values for 'foo' = %v, want 2 values", values)
	}
}

func TestRequest_Header_Multiple(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test").
		Header("X-Custom", "value1").
		Header("X-Custom", "value2") // Same key, different value

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	values := httpReq.Header.Values("X-Custom")
	if len(values) != 2 {
		t.Errorf("Header values for 'X-Custom' = %v, want 2 values", values)
	}
}

func TestRequest_Build_WithContext(t *testing.T) {
	ctx := context.WithValue(context.Background(), "test-key", "test-value")

	req := requester.NewJsonRequest()
	req.Context(ctx).
		Method(http.MethodGet).
		RequestURL("http://example.com/test")

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	if httpReq.Context().Value("test-key") != "test-value" {
		t.Error("Context value not preserved in built request")
	}
}

// ============================================================================
// URL Parsing Tests
// ============================================================================

func TestRequest_Build_URLWithExistingQuery(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test?existing=param").
		Query("new", "value")

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	// The original query params should be replaced, not merged (based on current implementation)
	// This test documents the current behavior
	query := httpReq.URL.Query()
	if query.Get("new") != "value" {
		t.Errorf("Query 'new' = %q, want %q", query.Get("new"), "value")
	}
}

// ============================================================================
// Benchmark Tests
// ============================================================================

func BenchmarkRequest_Build(b *testing.B) {
	for i := 0; i < b.N; i++ {
		req := requester.NewJsonRequest()
		req.Context(context.Background()).
			Method(http.MethodPost).
			RequestURL("http://example.com/test").
			Query("foo", "bar").
			Header("X-Custom", "value").
			Data(map[string]string{"key": "value"})

		_, _ = req.Build()
	}
}

func BenchmarkClient_DoRequest(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := requester.NewClient(http.Client{}, http.DefaultTransport)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := requester.NewJsonRequest()
		req.Context(context.Background()).
			Method(http.MethodGet).
			RequestURL(server.URL)

		_, _ = client.DoRequest(req)
	}
}

// ============================================================================
// URL Validation Test
// ============================================================================

func TestRequest_Build_URLWithSpecialCharacters(t *testing.T) {
	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test/path%20with%20spaces")

	httpReq, err := req.Build()
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}

	// Go's URL parser automatically decodes percent-encoded path segments
	// The path is still correct and will be re-encoded when making the request
	expectedPath := "/test/path with spaces"
	if httpReq.URL.Path != expectedPath {
		t.Errorf("Path = %q, want %q", httpReq.URL.Path, expectedPath)
	}
}

// ============================================================================
// Marshaler Error Test
// ============================================================================

type failingMarshaler struct{}

func (f *failingMarshaler) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal error")
}

func TestRequest_Build_MarshalerError(t *testing.T) {
	req := requester.NewRequest(func(data any) (body *bytes.Buffer, err error) {
		return nil, errors.New("custom marshal error")
	})

	req.Context(context.Background()).
		Method(http.MethodPost).
		RequestURL("http://example.com/test").
		Data(map[string]string{"key": "value"})

	_, err := req.Build()
	if err == nil {
		t.Error("Build() expected error for failing marshaler, got nil")
	}
}

// ============================================================================
// Request With Transport Error Test
// ============================================================================

func TestClient_DoRequest_TransportError(t *testing.T) {
	// Create a client with a failing transport
	failingTransport := requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
		return nil, &url.Error{Op: "Get", URL: req.URL.String(), Err: errors.New("connection refused")}
	})

	rawClient := http.Client{}
	client := requester.NewClient(rawClient, failingTransport)

	req := requester.NewJsonRequest()
	req.Context(context.Background()).
		Method(http.MethodGet).
		RequestURL("http://example.com/test")

	_, err := client.DoRequest(req)
	if err == nil {
		t.Error("DoRequest() expected transport error, got nil")
	}
}
