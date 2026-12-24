package storage_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/alioth-center/cornerstone/requester"
	"github.com/alioth-center/cornerstone/storage"
	"github.com/alioth-center/cornerstone/trace"
)

type closeSensitiveBody struct {
	io.Reader
	closed bool
}

func (b *closeSensitiveBody) Read(p []byte) (int, error) {
	if b.closed {
		return 0, errors.New("http: read on closed response body")
	}
	return b.Reader.Read(p)
}

func (b *closeSensitiveBody) Close() error {
	b.closed = true
	return nil
}

func TestS3StorageReadFile(t *testing.T) {
	want := "object contents"
	body := &closeSensitiveBody{Reader: strings.NewReader(want)}
	transport := requester.TripperFunc(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.Method == http.MethodHead && req.URL.Path == "/bucket/missing.txt":
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
		case req.Method == http.MethodHead && req.URL.Path == "/bucket/object.txt":
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
		case req.Method == http.MethodGet && req.URL.Path == "/bucket/object.txt":
			return &http.Response{StatusCode: http.StatusOK, Body: body, ContentLength: int64(len(want))}, nil
		default:
			t.Fatalf("unexpected S3 request: %s %s", req.Method, req.URL.Path)
			return nil, nil
		}
	})
	store, err := storage.NewS3Storage(&storage.S3Config{
		Endpoint:        "https://s3.example.test",
		Region:          "us-east-1",
		Bucket:          "bucket",
		AccessKeyID:     "test-key",
		SecretAccessKey: "test-secret",
	}, newMockLogger(), requester.NewClient(http.Client{}, transport))
	if err != nil {
		t.Fatal(err)
	}
	ctx := trace.DefaultTracer().Background()

	t.Run("existing object", func(t *testing.T) {
		got, err := store.ReadFile(ctx, "object.txt")
		if err != nil {
			t.Fatal(err)
		}
		if got.String() != want {
			t.Fatalf("ReadFile returned incorrect contents (got %d bytes, want %d)", got.Len(), len(want))
		}
		if !body.closed {
			t.Fatal("response body was left open")
		}
	})

	t.Run("missing object", func(t *testing.T) {
		got, err := store.ReadFile(ctx, "missing.txt")
		if got != nil || !errors.Is(err, storage.ErrStorageResourceNotExist) {
			t.Fatalf("ReadFile for missing object returned (%v, %v), want (nil, ErrStorageResourceNotExist)", got, err)
		}
	})
}
