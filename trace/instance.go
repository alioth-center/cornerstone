package trace

import "sync"

var (
	defaultTracer Tracer
	initLock      sync.Once
)

func InitDefaultTracer(instance, service string) {
	initLock.Do(func() {
		defaultTracer = NewTracer(instance, service)
	})
}

func SetDefaultTracer(tracer Tracer) {
	if tracer == nil {
		panic("cannot set default tracer as nil")
	}

	initLock.Do(func() {
		defaultTracer = tracer
	})
}

func DefaultTracer() Tracer {
	if defaultTracer == nil {
		panic("cannot use default tracer before init")
	}

	return defaultTracer
}
