package dlog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/alioth-center/cornerstone/logger"
	"github.com/alioth-center/cornerstone/trace"
	gormLogger "gorm.io/gorm/logger"
)

type databaseLogger struct {
	logLevel  logger.Level
	writer    logger.LogWriter
	tracer    trace.Tracer
	enableSQL bool
}

func (l *databaseLogger) LogMode(level gormLogger.LogLevel) gormLogger.Interface {
	switch level {
	case gormLogger.Silent:
		l.logLevel = logger.LevelFatal
	case gormLogger.Error:
		l.logLevel = logger.LevelError
	case gormLogger.Warn:
		l.logLevel = logger.LevelWarn
	case gormLogger.Info:
		l.logLevel = logger.LevelInfo
	}

	return l
}

func (l *databaseLogger) Info(ctx context.Context, s string, i ...any) {
	l.writeLog(ctx, logger.LevelInfo, s, i...)
}

func (l *databaseLogger) Warn(ctx context.Context, s string, i ...any) {
	l.writeLog(ctx, logger.LevelWarn, s, i...)
}

func (l *databaseLogger) Error(ctx context.Context, s string, i ...any) {
	l.writeLog(ctx, logger.LevelError, s, i...)
}

func (l *databaseLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	sql, affected := fc()
	l.writeSQL(ctx, begin, sql, affected, err)
}

func (l *databaseLogger) writeLog(ctx context.Context, level logger.Level, format string, args ...any) {
	if level < l.logLevel || ctx == nil {
		return
	}

	// prepare log content, if trace info exists in context, add them to log content
	content := LogContent{}
	if background, success := l.tracer.GetTrace(ctx); success {
		content.Trace, content.Service, content.Instance = background.TraceID, background.Service, background.Instance
	}
	content.Level, content.Message = level.String(), fmt.Sprintf(format, args...)

	// encode log content to json, if failed, write the error message instead
	buffer := &bytes.Buffer{}
	if encodeErr := json.NewEncoder(buffer).Encode(content); encodeErr != nil {
		buffer = bytes.NewBufferString(fmt.Sprintf(`[database-logger] encode log content failed: %s, content: %+v`, encodeErr.Error(), content))
	}

	l.writer.WriteLog(buffer)
}

func (l *databaseLogger) writeSQL(ctx context.Context, started time.Time, sql string, affected int64, err error) {
	if !l.enableSQL || ctx == nil {
		return
	}

	// prepare log content, if trace info exists in context, add them to log content
	content := LogContent{}
	if background, success := l.tracer.GetTrace(ctx); success {
		content.Trace, content.Service, content.Instance = background.TraceID, background.Service, background.Instance
	}
	content.Level, content.Message, content.SQL, content.ExecuteTime, content.RowsAffected = logger.LevelInfo.String(), "sql executed", sql, time.Since(started).String(), affected
	if err != nil {
		content.ExecuteError = err.Error()
	}

	// encode log content to json, if failed, write the error message instead
	buffer := &bytes.Buffer{}
	if encodeErr := json.NewEncoder(buffer).Encode(content); encodeErr != nil {
		buffer = bytes.NewBufferString(fmt.Sprintf(`[database-logger] encode log content failed: %s, content: %+v`, encodeErr.Error(), content))
	}

	l.writer.WriteLog(buffer)
}

// NewDatabaseLogger creates a new GORM database logger with the given log level, writer, tracer, and SQL logging option
func NewDatabaseLogger(logLevel logger.Level, writer logger.LogWriter, tracer trace.Tracer, enableSQL bool) gormLogger.Interface {
	return &databaseLogger{
		logLevel:  logLevel,
		writer:    writer,
		tracer:    tracer,
		enableSQL: enableSQL,
	}
}
