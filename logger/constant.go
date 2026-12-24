package logger

import "strings"

var levelStrings = [...]string{"debug", "info", "warn", "error", "fatal"}

const (
	LevelDebug Level = 0 // LevelDebug level designates fine-grained informational events that are most useful to debug an application.
	LevelInfo  Level = 1 // LevelInfo level designates informational messages that highlight the progress of the application at coarse-grained level.
	LevelWarn  Level = 2 // LevelWarn level designates potentially harmful situations.
	LevelError Level = 3 // LevelError level designates error events that might still allow the application to continue running.
	LevelFatal Level = 4 // LevelFatal level designates very severe error events that will presumably lead the application to abort.
)

// Level defines the severity of the log message
type Level int8

// String returns the string representation of the logging level
func (lv Level) String() string {
	if lv < LevelDebug || lv > LevelFatal {
		return "unknown"
	}

	return levelStrings[lv]
}

// ParseLevel parses the given string and returns the corresponding Level value
func ParseLevel(s string) Level {
	switch strings.TrimSpace(strings.ToLower(s)) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn":
		return LevelWarn
	case "error":
		return LevelError
	case "fatal":
		return LevelFatal
	default:
		return LevelDebug
	}
}
