package main

import (
    "fmt"
    "strings"
    "time"
)

// ParseLog converts a raw log line into a structured LogEntry.
// Expected format: "TIMESTAMP LEVEL SERVICE MESSAGE"
func ParseLog(line string) (LogEntry, error) {
    fields := strings.Fields(line)

    if len(fields) < 4 {
        return LogEntry{}, fmt.Errorf("expected at least 4 fields, got %d", len(fields))
    }

    timestamp, err := time.Parse(time.RFC3339, fields[0])
    if err != nil {
        return LogEntry{}, fmt.Errorf("invalid timestamp: %w", err)
    }

    return LogEntry{
        Timestamp: timestamp,
        Level:     strings.ToUpper(fields[1]),
        Service:   fields[2],
        Message:   strings.Join(fields[3:], " "),
    }, nil
}