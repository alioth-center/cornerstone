package srvlog

type Field interface {
	// Messagef sets a formatted message
	Messagef(format string, args ...any) Field

	// Data sets arbitrary data
	Data(data any) Field

	// Labels sets a single label, if multiple values are provided, they will be joined with commas
	Labels(key string, values ...string) Field

	// Format returns the content of the field
	Format() *Content

	// ErrorWithCause shortcut of
	//	field.Messagef(format, args...).Data(err.Error()).Labels("cause", causeKey)
	ErrorWithCause(err error, causeKey string, format string, args ...any) Field
}

type ServiceLogger interface {
	// Debug logs a debug level message
	Debug(field Field)

	// Info logs an info level message
	Info(field Field)

	// Warn logs a warn level message
	Warn(field Field)

	// Error logs an error level message
	Error(field Field)

	// Fatal logs a fatal level message
	Fatal(field Field)
}
