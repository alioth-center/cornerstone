package generate

import (
	"strings"

	"github.com/google/uuid"
)

// UUID generates a new UUID string
func UUID() string {
	return uuid.NewString()
}

// TraceID generates a new Trace ID by removing hyphens from a UUID
func TraceID() string {
	return strings.ReplaceAll(UUID(), "-", "")
}
