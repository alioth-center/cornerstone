package logger

import "bytes"

type LogWriter interface {
	// WriteLog writes the given log content to the log destination
	WriteLog(content *bytes.Buffer)

	// Close closes the log writer
	Close() error
}

type Rotator interface {
	// IndexKey returns the rotated index key
	IndexKey() string
}
