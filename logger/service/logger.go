package srvlog

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/alioth-center/cornerstone/logger"
)

type serviceLogger struct {
	level  logger.Level
	writer logger.LogWriter
}

func (s *serviceLogger) Debug(field Field) {
	s.log(logger.LevelDebug, field)
}

func (s *serviceLogger) Info(field Field) {
	s.log(logger.LevelInfo, field)
}

func (s *serviceLogger) Warn(field Field) {
	s.log(logger.LevelWarn, field)
}

func (s *serviceLogger) Error(field Field) {
	s.log(logger.LevelError, field)
}

func (s *serviceLogger) Fatal(field Field) {
	s.log(logger.LevelFatal, field)
}

func (s *serviceLogger) log(level logger.Level, field Field) {
	if level < s.level {
		return
	}

	content := field.Format()
	content.Level = level.String()
	buffer := &bytes.Buffer{}
	if marshalErr := json.NewEncoder(buffer).Encode(content); marshalErr != nil {
		buffer = bytes.NewBufferString(fmt.Sprintf(`encode log content failed: %s, content: %+v`, marshalErr.Error(), content))
	}

	s.writer.WriteLog(buffer)
}

// NewServiceLogger creates a new service logger with the given level and writer
func NewServiceLogger(level logger.Level, writer logger.LogWriter) ServiceLogger {
	return &serviceLogger{level: level, writer: writer}
}
