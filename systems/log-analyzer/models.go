package main

import "time"

// LogEntry represents a single parsed log line with structured fields.
type LogEntry struct {
    Timestamp time.Time
    Level     string
    Service   string
    Message   string
}