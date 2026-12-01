package health

import (
	"strings"
	"time"
)

type CommitEntry struct {
	Date    time.Time
	Subject string
}

type Report struct {
	Commits int
	Span    int
	Cadence float64
	Avg     float64
	Label   string
}

var typeVerbs = map[string]bool{
	"add":      true,
	"update":   true,
	"fix":      true,
	"delete":   true,
	"docs":     true,
	"refactor": true,
}

var topicKeywords = map[string]bool{
	"readme":     true,
	"workflow":   true,
	"reflection": true,
	"feature":    true,
	"merge":      true,
	"conflict":   true,
	"branch":     true,
	"history":    true,
	"cadence":    true,
	"score":      true,
	"analyzer":   true,
	"rotation":   true,
	"parser":     true,
	"commit":     true,
	"commits":    true,
}

func ScoreMessage(subject string) int {
	trimmed := strings.TrimSpace(subject)
	if trimmed == "" {
		return 0
	}

	words := strings.Fields(trimmed)
	score := 0

	if len(words) >= 3 {
		score++
	}

	firstToken := strings.ToLower(strings.TrimSuffix(words[0], ":"))
	if typeVerbs[firstToken] {
		score++
	}

	if hasFileOrTopicRef(words) {
		score++
	}

	return score
}

func hasFileOrTopicRef(words []string) bool {
	for _, w := range words {
		clean := strings.Trim(w, ".,:;!?()[]{}\x27\"")
		lower := strings.ToLower(clean)
		if strings.Contains(clean, ".") || strings.Contains(clean, "/") {
			return true
		}
		if topicKeywords[lower] {
			return true
		}
	}
	return false
}

func HistoryLabel(avg float64) string {
	if avg >= 2.5 {
		return "tidy"
	}
	if avg >= 1.5 {
		return "acceptable"
	}
	return "messy"
}

func ParseLogLine(line string) (CommitEntry, bool) {
	parts := strings.SplitN(strings.TrimSpace(line), "|", 2)
	if len(parts) != 2 {
		return CommitEntry{}, false
	}
	dt, err := time.Parse("2006-01-02", strings.TrimSpace(parts[0]))
	if err != nil {
		return CommitEntry{}, false
	}
	subj := strings.TrimSpace(parts[1])
	if subj == "" {
		return CommitEntry{}, false
	}
	return CommitEntry{Date: dt, Subject: subj}, true
}

func Analyze(entries []CommitEntry) Report {
	n := len(entries)
	if n == 0 {
		return Report{Label: HistoryLabel(0)}
	}

	minDate := entries[0].Date
	maxDate := entries[0].Date
	totalScore := 0

	for _, e := range entries {
		if e.Date.Before(minDate) {
			minDate = e.Date
		}
		if e.Date.After(maxDate) {
			maxDate = e.Date
		}
		totalScore += ScoreMessage(e.Subject)
	}

	days := int(maxDate.Sub(minDate).Hours() / 24)
	if days < 1 {
		days = 1
	}

	cadence := float64(n) / float64(days)
	avg := float64(totalScore) / float64(n)

	return Report{
		Commits: n,
		Span:    days,
		Cadence: cadence,
		Avg:     avg,
		Label:   HistoryLabel(avg),
	}
}
