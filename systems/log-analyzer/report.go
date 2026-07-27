package main

import (
    "fmt"
    "strings"
)

// severityOrder defines display priority (most severe first).
var severityOrder = []string{
    "ERROR",
    "WARNING",
    "INFO",
    "DEBUG",
}

// PrintSummary displays a formatted summary of log level counts.
// Includes count, percentage, and a visual bar chart.
func PrintSummary(counts map[string]int) {
    if len(counts) == 0 {
        fmt.Println("No logs to summarize.")
        return
    }

    total := 0
    maxCount := 0
    for _, count := range counts {
        total += count
        if count > maxCount {
            maxCount = count
        }
    }

    fmt.Println("\n📊 Log Level Summary")
    fmt.Println(strings.Repeat("─", 40))

    for _, level := range severityOrder {
        count := counts[level]
        percentage := float64(count) / float64(total) * 100

        barLength := int(float64(count) / float64(maxCount) * 20)
        if barLength == 0 && count > 0 {
            barLength = 1
        }
        bar := strings.Repeat("█", barLength)

        fmt.Printf("%-8s %3d  %5.1f%%  %s\n", level, count, percentage, bar)
    }

    fmt.Println(strings.Repeat("─", 40))
    fmt.Printf("TOTAL: %d log entries\n", total)
}