package health

import (
	"math"
	"testing"
	"time"
)

func TestScoreMessage(t *testing.T) {
	cases := []struct {
		msg  string
		want int
	}{
		{msg: "add: parser for stack input in parser.go", want: 3},
		{msg: "wip", want: 0},
		{msg: "update README", want: 2},
		{msg: "fix bug in parser", want: 3},
	}
	for _, tc := range cases {
		got := ScoreMessage(tc.msg)
		if got != tc.want {
			t.Errorf("ScoreMessage(%q) = %d, want %d", tc.msg, got, tc.want)
		}
	}
}

func TestHistoryLabel(t *testing.T) {
	cases := []struct {
		avg  float64
		want string
	}{
		{avg: 2.5, want: "tidy"},
		{avg: 2.8, want: "tidy"},
		{avg: 2.0, want: "acceptable"},
		{avg: 1.5, want: "acceptable"},
		{avg: 1.4, want: "messy"},
		{avg: 0.0, want: "messy"},
	}
	for _, tc := range cases {
		got := HistoryLabel(tc.avg)
		if got != tc.want {
			t.Errorf("HistoryLabel(%.2f) = %q, want %q", tc.avg, got, tc.want)
		}
	}
}

func TestAnalyzeCadenceAndSpan(t *testing.T) {
	d1, _ := time.Parse("2006-01-02", "2026-12-01")
	d2, _ := time.Parse("2006-01-02", "2026-12-03")
	entries := []CommitEntry{
		{Date: d1, Subject: "add: initial readme in README.md"},
		{Date: d2, Subject: "fix: resolve merge conflict in README.md"},
	}
	rep := Analyze(entries)
	if rep.Commits != 2 {
		t.Fatalf("Commits = %d, want 2", rep.Commits)
	}
	if rep.Span != 2 {
		t.Fatalf("Span = %d, want 2", rep.Span)
	}
	if math.Abs(rep.Cadence-1.0) > 1e-9 {
		t.Fatalf("Cadence = %f, want 1.0", rep.Cadence)
	}
}
