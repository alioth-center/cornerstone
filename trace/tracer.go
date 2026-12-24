package trace

import (
	"context"
	"runtime"
	"strconv"
	"time"

	"github.com/alioth-center/cornerstone/utils/generate"
	"github.com/alioth-center/cornerstone/utils/values"
)

type tracer struct {
	background context.Context
	instance   string
	service    string
}

func (t *tracer) Background() context.Context {
	return t.background
}

func (t *tracer) Trace(ctx context.Context) context.Context {
	return t.TraceWithID(ctx, generate.TraceID())
}

func (t *tracer) TraceWithID(ctx context.Context, traceID string) context.Context {
	// if trace already exists in context, return the original context
	if _, success := t.GetTrace(ctx); success {
		return ctx
	}

	// add new trace information to context
	return context.WithValue(ctx, traceTypeBackground, &Background{
		TraceID:  traceID,
		TracedAt: time.Now(),
		Instance: t.instance,
		Service:  t.service,
	})
}

func (t *tracer) GetTrace(ctx context.Context) (background *Background, success bool) {
	return values.GetStructFromContext[*Background](ctx, traceTypeBackground)
}

func (t *tracer) Fork(ctx context.Context) (fork context.Context, success bool) {
	background, check := t.GetTrace(ctx)
	if !check {
		return ctx, false
	}

	return context.WithValue(context.Background(), traceTypeBackground, background), true
}

func (t *tracer) Caller() string {
	_, file, line, _ := runtime.Caller(2)

	return file + ":" + strconv.Itoa(line)
}

// NewTracer creates a new Tracer with the given instance and service names
func NewTracer(instance, service string) Tracer {
	t := tracer{
		instance: instance,
		service:  service,
	}
	t.background = t.Trace(context.Background())

	return &t
}
