package dlog

// LogContent represents the structure of a database log entry
type LogContent struct {
	Trace        string `json:"trace"`
	Level        string `json:"level"`
	Service      string `json:"service"`
	Instance     string `json:"instance"`
	Message      string `json:"message"`
	SQL          string `json:"sql"`
	RowsAffected int64  `json:"rows_affected"`
	ExecuteTime  string `json:"execute_time"`
	ExecuteError string `json:"execute_error,omitempty"`
}
