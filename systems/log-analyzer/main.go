package main

import (
    "fmt"
    "os"
    "strings"
)

// Run executes the log analysis pipeline.
// It returns an error if any stage fails.
func Run(filename string) error {
    // Stage 1: Read file
    rawLogs, err := ReadLogFile(filename)
    if err != nil {
        return fmt.Errorf("failed to read file: %w", err)
    }

    // Stage 2: Parse logs
    var parsed []LogEntry
    for i, raw := range rawLogs {
        // Skip empty lines
        if strings.TrimSpace(raw) == "" {
            continue
        }

        entry, err := ParseLog(raw)
        if err != nil {
            // Continue processing even if one log line is malformed.
            // A single bad entry shouldn't prevent analysis of the rest.
            fmt.Fprintf(os.Stderr, "⚠️  line %d: %v\n", i+1, err)
            continue
        }
        parsed = append(parsed, entry)
    }

    if len(parsed) == 0 {
        return fmt.Errorf("no valid log entries found")
    }

    // Stage 3: Analyze
    counts := CountLevels(parsed)

    // Stage 4: Report
    PrintSummary(counts)

    return nil
}

func main() {
    if len(os.Args) != 2 {
        fmt.Println("Usage: go run . <logfile>")
        fmt.Println("Example: go run . security.log")
        os.Exit(1)
    }

    if err := Run(os.Args[1]); err != nil {
        fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
        os.Exit(1)
    }
}