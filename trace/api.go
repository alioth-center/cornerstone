package trace

import "context"

type Tracer interface {
	// Background returns a background context with tracing information
	Background() context.Context

	// Trace adds tracing information to the given context
	Trace(ctx context.Context) context.Context

	// TraceWithID adds tracing information with the given trace ID to the context
	TraceWithID(ctx context.Context, traceID string) context.Context

	// GetTrace retrieves the tracing information from the given context
	GetTrace(ctx context.Context) (background *Background, success bool)

	// Fork creates a forked context for tracing from the given context, only if tracing is enabled
	Fork(ctx context.Context) (fork context.Context, success bool)

	// Caller returns the caller information for tracing
	Caller() string
}
