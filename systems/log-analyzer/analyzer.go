package main

// CountLevels returns a frequency map of log levels.
func CountLevels(logs []LogEntry) map[string]int {
    counts := make(map[string]int)
    for _, log := range logs {
        counts[log.Level]++
    }
    return counts
}