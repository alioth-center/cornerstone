package srvlog

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alioth-center/cornerstone/trace"
)

type field struct {
	content Content
}

func (f *field) Messagef(format string, args ...any) Field {
	if len(args) == 0 {
		// no arguments, set message directly
		f.content.Message = format
	} else {
		// format message with arguments
		f.content.Message = fmt.Sprintf(format, args...)
	}

	return f
}

func (f *field) Data(data any) Field {
	f.content.Content = data

	return f
}

func (f *field) Labels(key string, values ...string) Field {
	switch len(values) {
	case 0:
		// no values, do nothing
		return f
	case 1:
		// single value, set directly
		f.content.Labels[key] = values[0]
	default:
		// multiple values, join with commas
		f.content.Labels[key] = strings.Join(values, ",")
	}

	return f
}

func (f *field) ErrorWithCause(err error, causeKey string, format string, args ...any) Field {
	return f.Messagef(format, args...).Data(err.Error()).Labels("cause", causeKey)
}

func (f *field) Format() *Content {
	return &f.content
}

// NewField creates a new log field with the given tracer and context
func NewField(ctx context.Context) Field {
	// use default tracer to trace given context
	tracer := trace.DefaultTracer()

	// initialize log content with caller and timestamp
	content := Content{
		LogPoint:  tracer.Caller(),
		Timestamp: time.Now().Format(time.RFC3339),
		Labels:    map[string]string{},
	}

	// if trace info exists in context, add them to log content
	if background, success := tracer.GetTrace(ctx); success {
		content.Trace = background.TraceID
		content.Service = background.Service
		content.Instance = background.Instance
		content.TimeCost = time.Since(background.TracedAt).String()
	}

	return &field{content: content}
}
