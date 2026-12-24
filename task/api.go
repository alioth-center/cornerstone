package task

import "context"

// Task defines the interface for a scheduled task
type Task interface {
	// Execute runs the task with the given context
	Execute(ctx context.Context)

	// Interval returns the tick interval for the task
	Interval() TickInterval
}

// Scheduler defines the interface for a task scheduler
type Scheduler interface {
	// Register adds a new task to the scheduler
	// Each registered entry skips triggers while its previous Execute call is running.
	// Skipped triggers are discarded; execution resumes on a subsequent interval.
	Register(task Task)

	// Start begins the scheduler's tick loop and blocks until stopped
	Start()

	// Stop gracefully stops the scheduler
	Stop()
}
