package task

import "time"

// TickInterval defines the interval between task executions
type TickInterval time.Duration

const (
	TickIntervalVeryFast = TickInterval(time.Second * 15)
	TickIntervalFast     = TickInterval(time.Minute)
	TickIntervalMedium   = TickInterval(time.Minute * 15)
	TickIntervalLong     = TickInterval(time.Hour)
	TickIntervalVeryLong = TickInterval(time.Hour * 24)
)
