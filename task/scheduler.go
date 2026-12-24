package task

import (
	"sync"
	"time"

	"github.com/alioth-center/cornerstone/concurrent"
	"github.com/alioth-center/cornerstone/trace"
)

type taskEntry struct {
	task         Task
	lastTickTime time.Time
	executing    bool
	mu           sync.Mutex
}

type scheduler struct {
	tracer   trace.Tracer
	tasks    concurrent.Map[string, *taskEntry]
	tick     TickInterval
	running  bool
	stopChan chan struct{}
	mu       sync.Mutex
}

func (s *scheduler) Register(task Task) {
	now := time.Now()
	entry := &taskEntry{
		task:         task,
		lastTickTime: now,
	}
	s.tasks.Set(s.tracer.Caller(), entry)
}

func (s *scheduler) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()

		return
	}
	s.running = true
	s.stopChan = make(chan struct{})
	s.mu.Unlock()

	ticker := time.NewTicker(time.Duration(s.tick))
	defer ticker.Stop()

	for {
		select {
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.tickAll()
		}
	}
}

func (s *scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	close(s.stopChan)
	s.running = false
}

func (s *scheduler) tickAll() {
	s.tasks.Each(func(_ string, entry *taskEntry) {
		now := time.Now()
		entry.mu.Lock()
		interval := time.Duration(entry.task.Interval())
		if now.Sub(entry.lastTickTime) < interval {
			entry.mu.Unlock()

			return
		}

		// Advance the schedule even when this trigger is skipped.
		entry.lastTickTime = now
		if entry.executing {
			entry.mu.Unlock()

			return
		}
		entry.executing = true
		entry.mu.Unlock()

		// Reserve execution before starting the goroutine to prevent overlap.
		go s.executeTask(entry)
	})
}

func (s *scheduler) executeTask(entry *taskEntry) {
	defer func() {
		entry.mu.Lock()
		entry.executing = false
		entry.mu.Unlock()
	}()

	entry.task.Execute(s.tracer.Background())
}

// NewScheduler creates a new Scheduler with the given tick interval
func NewScheduler(tracer trace.Tracer, tick TickInterval) Scheduler {
	return &scheduler{
		tracer: tracer,
		tasks:  concurrent.NewRwMap[string, *taskEntry](),
		tick:   tick,
	}
}
