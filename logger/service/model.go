package srvlog

// Content defines the structure of a log entry
type Content struct {
	Trace     string            `json:"trace"`
	Level     string            `json:"level"`
	LogPoint  string            `json:"log_point"`
	Service   string            `json:"service"`
	Instance  string            `json:"instance"`
	Timestamp string            `json:"ts"`
	TimeCost  string            `json:"tc"`
	Message   string            `json:"message"`
	Content   any               `json:"content,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}
