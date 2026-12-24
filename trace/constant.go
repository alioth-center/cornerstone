package trace

import (
	"time"
)

type traceType int

const (
	traceTypeBackground traceType = 0
)

const (
	HttpRequestHeaderTraceID = "Alioth-Request-ID"
)

// Background defines the structure for background tracing information
type Background struct {
	TraceID  string
	TracedAt time.Time
	Instance string
	Service  string
}
