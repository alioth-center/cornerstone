package values

import (
	"bytes"
	"io"
	"net/http"
)

func CloseResponseBody(response *http.Response) {
	if response == nil {
		return
	}
	if response.Body == nil {
		return
	}

	_ = response.Body.Close()
}

func IgnoreError(_ error) {}

func IgnoreErrorFunc(fn func() error) {
	_ = fn()
}

func ReadString(reader io.Reader) string {
	if reader == nil {
		return ""
	}

	reading, readErr := io.ReadAll(reader)
	if readErr != nil {
		return ""
	}

	return string(reading)
}

func ReadBuffer(reader io.Reader) *bytes.Buffer {
	if reader == nil {
		return bytes.NewBuffer(nil)
	}

	reading, readErr := io.ReadAll(reader)
	if readErr != nil {
		return bytes.NewBuffer(nil)
	}

	return bytes.NewBuffer(reading)
}

func ReadBufferLimit(reader io.Reader, size int64) (*bytes.Buffer, bool) {
	if reader == nil {
		return bytes.NewBuffer(nil), false
	}

	buf := bytes.NewBuffer(nil)
	n, err := io.CopyN(buf, reader, size+1)
	if err != nil && err != io.EOF {
		return bytes.NewBuffer(nil), false
	}

	if n > size {
		buf.Truncate(int(size))

		return buf, true
	}

	return buf, false
}

func CopyPtr[T any](source *T) (dest *T) {
	if source == nil {
		return nil
	}
	copied := *source

	return &copied
}
