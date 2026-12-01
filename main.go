package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"

	"example.com/repohealth/internal/health"
)

func main() {
	cmd := exec.Command("git", "log", "--pretty=format:%ad|%s", "--date=short")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to read git log: %v\n", err)
		os.Exit(1)
	}

	var entries []health.CommitEntry
	scanner := bufio.NewScanner(&out)
	for scanner.Scan() {
		if entry, ok := health.ParseLogLine(scanner.Text()); ok {
			entries = append(entries, entry)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "scanner error: %v\n", err)
		os.Exit(1)
	}

	rep := health.Analyze(entries)
	fmt.Println("=== Repo Health ===")
	fmt.Printf("Commits: %d\n", rep.Commits)
	fmt.Printf("Span: %d days\n", rep.Span)
	fmt.Printf("Cadence: %.2f commits/day\n", rep.Cadence)
	fmt.Printf("Average message score: %.1f / 3\n", rep.Avg)
	fmt.Printf("History: %s\n", rep.Label)
}
