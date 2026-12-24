package task

import (
	"sync"

	"github.com/alioth-center/cornerstone/trace"
)

var (
	defaultScheduler Scheduler
	initLock         sync.Once
)

// InitDefaultScheduler initializes the default scheduler with the given tick interval
func InitDefaultScheduler(tracer trace.Tracer, tick TickInterval) {
	initLock.Do(func() {
		defaultScheduler = NewScheduler(tracer, tick)
	})
}

// SetDefaultScheduler sets the default scheduler
func SetDefaultScheduler(scheduler Scheduler) {
	if scheduler == nil {
		panic("cannot set default scheduler as nil")
	}

	initLock.Do(func() {
		defaultScheduler = scheduler
	})
}

// DefaultScheduler returns the default scheduler
func DefaultScheduler() Scheduler {
	if defaultScheduler == nil {
		panic("cannot use default scheduler before init")
	}

	return defaultScheduler
}
