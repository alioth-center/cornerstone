package sqlite

import (
	"net/url"
	"strconv"
	"strings"
	"time"
)

const DriverName = "sqlite"

type Option struct {
	MaxIdleConnections    int
	MaxOpenConnections    int
	MaxConnectionLifeTime time.Duration
	// FilePath is the path to the SQLite database file
	// Use ":memory:" for an in-memory database
	FilePath string
	// JournalMode sets the journal mode for the database
	// Common values: DELETE, TRUNCATE, PERSIST, MEMORY, WAL, OFF
	JournalMode string
	// BusyTimeout sets the timeout for waiting for a locked database
	BusyTimeout time.Duration
}

// DataSource represents a SQLite data source for read/write separation
type DataSource struct {
	// FilePath is the path to the SQLite database file
	// Use ":memory:" for an in-memory database
	FilePath string
	// JournalMode sets the journal mode for the database
	JournalMode string
	// BusyTimeout sets the timeout for waiting for a locked database
	BusyTimeout time.Duration
}

// dsn returns the SQLite DSN connection string
func (o *DataSource) dsn() string {
	dsn := o.FilePath
	params := make([]string, 0)

	if o.JournalMode != "" {
		params = append(params, "_journal_mode="+url.QueryEscape(o.JournalMode))
	}
	if o.BusyTimeout > 0 {
		params = append(params, "_busy_timeout="+formatDuration(o.BusyTimeout))
	}

	if len(params) > 0 {
		if strings.Contains(dsn, "?") {
			dsn += "&"
		} else {
			dsn += "?"
		}
		for i, p := range params {
			if i > 0 {
				dsn += "&"
			}
			dsn += p
		}
	}

	return dsn
}

// formatDuration formats a duration for SQLite busy_timeout parameter (in milliseconds)
func formatDuration(d time.Duration) string {
	return strconv.FormatInt(d.Milliseconds(), 10)
}
